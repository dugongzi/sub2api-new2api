/**
 * Axios HTTP Client Configuration
 * Base client with interceptors for authentication, token refresh, and error handling
 */

import axios, { AxiosInstance, AxiosError, InternalAxiosRequestConfig, AxiosResponse } from 'axios'
import type { ApiResponse } from '@/types'
import { getLocale } from '@/core/i18n'
import {
  ADMIN_UI_REQUEST_HEADER,
  USER_UI_REQUEST_HEADER,
  shouldMarkAdminUIRequest,
  shouldMarkUserUIRequest,
} from './adminUIRequest'
import { getAPIBaseURL } from './url'
import {
  getAccessToken,
  clearTokenMemory
} from './tokenStore'
import { currentSession, refreshBrowserSession, SessionChangedError } from './sessionRefresh'
import { safeLocalStorage, safeSessionStorage } from '@/core/utils/safeStorage'
export { buildApiUrl, buildGatewayUrl } from './url'

// ==================== Axios Instance Configuration ====================

export const apiClient: AxiosInstance = axios.create({
  baseURL: getAPIBaseURL(),
  withCredentials: true,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

/** Gateway requests authenticate solely with the caller's API key, including on our own origin. */
export function requestGatewayWithApiKey(
  url: string,
  apiKey: string,
  options: Pick<RequestInit, 'method' | 'body' | 'signal'> & { headers?: Record<string, string> } = {},
): Promise<Response> {
  return fetch(url, {
    method: 'GET',
    ...options,
    headers: { ...options.headers, Authorization: `Bearer ${apiKey}` },
    credentials: 'omit',
    redirect: 'error',
    referrerPolicy: 'no-referrer',
    cache: 'no-store',
  })
}

export function getGatewayWithApiKey(url: string, apiKey: string, signal?: AbortSignal): Promise<Response> {
  return requestGatewayWithApiKey(url, apiKey, { headers: { Accept: 'application/json' }, signal })
}

/** Fetch an authenticated API response without buffering it through Axios. */
export async function requestApiEventStream(url: string, signal?: AbortSignal): Promise<Response> {
  const session = currentSession()
  const request = (token: string | null) => fetch(url, {
    method: 'GET',
    credentials: 'include',
    cache: 'no-store',
    signal,
    headers: {
      Accept: 'text/event-stream',
      'Accept-Language': getLocale(),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      [USER_UI_REQUEST_HEADER]: '1',
    },
  })

  let response = await request(getAccessToken())
  if (response.status !== 401 || signal?.aborted) return response
  try { await response.body?.cancel() } catch { /* The unauthorized body is intentionally discarded. */ }
  if (session !== currentSession()) throw new SessionChangedError()
  await refreshBrowserSession()
  if (signal?.aborted) throw new DOMException('The request was aborted', 'AbortError')
  if (session !== currentSession()) throw new SessionChangedError()
  response = await request(getAccessToken())
  return response
}

type SessionRequest = InternalAxiosRequestConfig & { _retry?: boolean; _session?: string }

// ==================== Request Interceptor ====================

// Get user's timezone
const getUserTimezone = (): string => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone
  } catch {
    return 'UTC'
  }
}

apiClient.interceptors.request.use(
  (config: SessionRequest) => {
    const session = currentSession()
    if (config._retry && config._session !== session) throw new SessionChangedError()
    config._session = session
    // Refresh requests use the HttpOnly cookie. API requests use the in-memory access token.
    const token = getAccessToken()
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }

    // Attach locale for backend translations
    if (config.headers) {
      config.headers['Accept-Language'] = getLocale()
    }

    // Attach timezone for all GET requests (backend may use it for default date ranges)
    if (config.method === 'get') {
      if (!config.params) {
        config.params = {}
      }
      config.params.timezone = getUserTimezone()
    }

    if (config.headers) {
      const requestURL = String(config.url || '')
      if (shouldMarkAdminUIRequest(requestURL)) {
        config.headers[ADMIN_UI_REQUEST_HEADER] = '1'
      }
      if (shouldMarkUserUIRequest(requestURL)) {
        config.headers[USER_UI_REQUEST_HEADER] = '1'
      }
    }

    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// ==================== Response Interceptor ====================

const parseRetryAfterSeconds = (headers: unknown): number | undefined => {
  const raw = (headers as Record<string, unknown> | undefined)?.['retry-after']
  if (typeof raw !== 'string' || !/^\d+$/.test(raw.trim())) return undefined
  const seconds = Number(raw.trim())
  return Number.isSafeInteger(seconds) ? seconds : undefined
}


apiClient.interceptors.response.use(
  (response: AxiosResponse) => {
    // Unwrap standard API response format { code, message, data }
    const apiResponse = response.data as ApiResponse<unknown>
    if (apiResponse && typeof apiResponse === 'object' && 'code' in apiResponse) {
      if (apiResponse.code === 0) {
        // Success - return the data portion
        response.data = apiResponse.data
      } else {
        // API error
        const resp = apiResponse as unknown as Record<string, unknown>
        return Promise.reject({
          status: response.status,
          code: apiResponse.code,
          message: apiResponse.message || 'Unknown error',
          reason: resp.reason,
          metadata: resp.metadata,
        })
      }
    }
    return response
  },
  async (error: AxiosError<ApiResponse<unknown>>) => {
    // Request cancellation: keep the original axios cancellation error so callers can ignore it.
    // Otherwise we'd misclassify it as a generic "network error".
    if (error instanceof SessionChangedError) return Promise.reject(error)
    if (error.code === 'ERR_CANCELED' || axios.isCancel(error)) {
      return Promise.reject(error)
    }

    const originalRequest = error.config as SessionRequest

    // Handle common errors
    if (error.response) {
      const { status, data } = error.response
      const url = String(error.config?.url || '')

      // Validate `data` shape to avoid HTML error pages breaking our error handling.
      const apiData = (typeof data === 'object' && data !== null ? data : {}) as Record<string, any>

      // Ops monitoring disabled: treat as feature-flagged 404, and proactively redirect away
      // from ops pages to avoid broken UI states.
      if (status === 404 && apiData.message === 'Ops monitoring is disabled') {
        try {
          safeLocalStorage.setItem('ops_monitoring_enabled_cached', 'false')
        } catch {
          // ignore localStorage failures
        }
        try {
          window.dispatchEvent(new CustomEvent('ops-monitoring-disabled'))
        } catch {
          // ignore event failures
        }

        if (window.location.pathname.startsWith('/admin/ops')) {
          window.location.href = '/admin/settings'
        }

        return Promise.reject({
          status,
          code: 'OPS_DISABLED',
          message: apiData.message || error.message,
          url
        })
      }

      if (status === 423 && apiData.code === 'ADMIN_COMPLIANCE_ACK_REQUIRED') {
        try {
          window.dispatchEvent(new CustomEvent('admin-compliance-required', {
            detail: apiData.metadata || {}
          }))
        } catch {
          // ignore event failures
        }

        return Promise.reject({
          status,
          code: apiData.code,
          message: apiData.message || error.message,
          metadata: apiData.metadata,
        })
      }

      // 401: Try to refresh via the HttpOnly cookie
      // This handles TOKEN_EXPIRED, INVALID_TOKEN, TOKEN_REVOKED, etc.
      if (status === 401 && !originalRequest._retry) {
        const session = originalRequest._session ?? currentSession()
        if (session !== currentSession()) throw new SessionChangedError()
        const isAuthEndpoint =
          url.includes('/auth/login') || url.includes('/auth/register') || url.includes('/auth/refresh')

        // If this is not an auth endpoint, try to refresh via the cookie.
        if (!isAuthEndpoint) {
          originalRequest._retry = true
          originalRequest._session = session
          try {
            // A concurrent request may already have rotated the token for this session.
            const sent = originalRequest.headers?.Authorization
            const token = getAccessToken()
            if (!token || !sent || sent === `Bearer ${token}`) await refreshBrowserSession()
            if (session !== currentSession()) throw new SessionChangedError()
            return apiClient(originalRequest)
          } catch (refreshError) {
            if (session !== currentSession() || refreshError instanceof SessionChangedError) {
              throw new SessionChangedError()
            }

            // A temporary refresh transport failure must not destroy a valid
            // browser session. Keep the in-memory token and let the caller
            // retry; only an explicit 401/invalid-refresh response below
            // should transition the UI to the login state.
            if (axios.isAxiosError(refreshError)) {
              const refreshStatus = refreshError.response?.status ?? 0
              if (refreshStatus === 0 || refreshStatus === 429 || refreshStatus >= 500) {
                return Promise.reject({
                  status: refreshStatus,
                  code: 'TOKEN_REFRESH_UNAVAILABLE',
                  message: refreshError.response?.data?.message || refreshError.message,
                })
              }
            }
            if (refreshError instanceof Error && /network|timeout|timed out|temporar/i.test(refreshError.message)) {
              return Promise.reject({
                status: 0,
                code: 'TOKEN_REFRESH_UNAVAILABLE',
                message: refreshError.message,
              })
            }

            // Clear tokens and redirect to login
            clearTokenMemory()
            safeLocalStorage.removeItem('auth_user')
            safeSessionStorage.setItem('auth_expired', '1')

            if (!window.location.pathname.includes('/login')) {
              window.location.href = '/login'
            }

            return Promise.reject({
              status: 401,
              code: 'TOKEN_REFRESH_FAILED',
              message: 'Session expired. Please log in again.'
            })
          }
        }

        // No refresh token or is auth endpoint - clear auth and redirect
        const hasToken = !!getAccessToken()
        const headers = error.config?.headers as Record<string, unknown> | undefined
        const authHeader = headers?.Authorization ?? headers?.authorization
        const sentAuth =
          typeof authHeader === 'string'
            ? authHeader.trim() !== ''
            : Array.isArray(authHeader)
              ? authHeader.length > 0
              : !!authHeader

        clearTokenMemory()
        safeLocalStorage.removeItem('auth_user')
        if ((hasToken || sentAuth) && !isAuthEndpoint) {
          safeSessionStorage.setItem('auth_expired', '1')
        }
        // Only redirect if not already on login page
        if (!window.location.pathname.includes('/login')) {
          window.location.href = '/login'
        }
      }

      // Return structured error
      return Promise.reject({
        status,
        code: apiData.code,
        reason: apiData.reason,
        error: apiData.error,
        message: apiData.message || apiData.detail || error.message,
        metadata: apiData.metadata,
        retry_after_seconds: parseRetryAfterSeconds(error.response.headers),
      })
    }

    // Network error
    return Promise.reject({
      status: 0,
      code: error.code || 'ERR_NETWORK',
      message: 'Network error. Please check your connection.'
    })
  }
)

export default apiClient
