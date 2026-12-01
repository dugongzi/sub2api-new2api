import axios from 'axios'
import type { ApiResponse } from '@/types'
import { getAPIBaseURL } from './url'
import {
  getSessionVersion,
  setRefreshedAccessToken,
  setTokenExpiresAtMemory,
} from './tokenStore'
import { safeLocalStorage } from '@/core/utils/safeStorage'

export interface SessionRefreshResult {
  access_token: string
  refresh_token: string
  expires_in: number
  token_type: string
}

const AUTH_REFRESH_LOCK = 'sub2api-auth-refresh'
const AUTH_REFRESH_LEASE_KEY = 'sub2api_auth_refresh_lease'
const AUTH_REFRESH_LEASE_MS = 35000
let refreshInFlight: { session: string; promise: Promise<SessionRefreshResult> } | null = null

export function currentSession(): string {
  // Only the cached account ID matters. A profile edit is not a login change.
  let userID: unknown
  try {
    userID = JSON.parse(safeLocalStorage.getItem('auth_user') || 'null')?.id
  } catch { /* A missing or invalid profile has no account ID. */ }
  return `${getSessionVersion()}:${userID ?? ''}`
}

export class SessionChangedError extends Error {
  readonly status = 401
  readonly code = 'AUTH_SESSION_CHANGED'
  constructor() { super('Authentication session changed while refreshing.') }
}

function assertCurrent(session: string): void {
  if (session !== currentSession()) throw new SessionChangedError()
}

async function requestSessionRefresh(session: string): Promise<SessionRefreshResult> {
  assertCurrent(session)
  const response = await axios.post<ApiResponse<SessionRefreshResult>>(
    `${getAPIBaseURL()}/auth/refresh`,
    undefined,
    {
      headers: { 'Content-Type': 'application/json' },
      timeout: 30000,
      withCredentials: true,
    },
  )
  assertCurrent(session)
  const envelope = response.data
  if (!envelope || envelope.code !== 0 || !envelope.data) {
    throw new Error(envelope?.message || 'Token refresh failed')
  }

  const result = envelope.data
  if (!result.access_token) throw new Error('Token refresh failed')
  setRefreshedAccessToken(result.access_token)
  setTokenExpiresAtMemory(Date.now() + result.expires_in * 1000)
  return result
}

async function requestWithCrossTabLock(session: string): Promise<SessionRefreshResult> {
  if (typeof navigator !== 'undefined' && navigator.locks?.request) {
    return navigator.locks.request(AUTH_REFRESH_LOCK, { mode: 'exclusive' }, () => requestSessionRefresh(session))
  }
  return requestWithStorageLease(session)
}

function waitForLease(delayMs: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, delayMs))
}

async function requestWithStorageLease(session: string): Promise<SessionRefreshResult> {
  const owner = typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
    ? crypto.randomUUID()
    : `${Date.now()}-${Math.random()}`
  const deadline = Date.now() + AUTH_REFRESH_LEASE_MS * 2

  try {
    safeLocalStorage.getItem(AUTH_REFRESH_LEASE_KEY)
  } catch {
    // Storage can be disabled by browser policy; fall back to the request.
    return requestSessionRefresh(session)
  }

  while (Date.now() < deadline) {
    const now = Date.now()
    let current: { owner?: string; expires_at?: number } | null = null
    try {
      current = JSON.parse(safeLocalStorage.getItem(AUTH_REFRESH_LEASE_KEY) || 'null')
    } catch {
      current = null
    }

    if (!current?.owner || !current.expires_at || current.expires_at <= now) {
      let acquired = false
      try {
        safeLocalStorage.setItem(AUTH_REFRESH_LEASE_KEY, JSON.stringify({
          owner,
          expires_at: now + AUTH_REFRESH_LEASE_MS,
        }))
        const confirmed = JSON.parse(safeLocalStorage.getItem(AUTH_REFRESH_LEASE_KEY) || 'null') as { owner?: string } | null
        acquired = confirmed?.owner === owner
      } catch {
        return requestSessionRefresh(session)
      }
      if (acquired) {
        try {
          return await requestSessionRefresh(session)
        } finally {
          try {
            const latest = JSON.parse(safeLocalStorage.getItem(AUTH_REFRESH_LEASE_KEY) || 'null') as { owner?: string } | null
            if (latest?.owner === owner) {
              safeLocalStorage.removeItem(AUTH_REFRESH_LEASE_KEY)
            }
          } catch {
            // The lease expires automatically if storage becomes unavailable.
          }
        }
      }
    }

    await waitForLease(75 + Math.floor(Math.random() * 75))
  }

  throw new Error('Timed out waiting for session refresh coordination')
}

// One request is shared inside a tab. Web Locks serialize rotation across
// same-origin tabs; older browsers use a short-lived non-secret storage lease.
// The RT itself remains HttpOnly and is never persisted by JavaScript.
export function refreshBrowserSession(): Promise<SessionRefreshResult> {
  const session = currentSession()
  if (refreshInFlight?.session === session) return refreshInFlight.promise
  const promise = requestWithCrossTabLock(session).catch((error) => {
    assertCurrent(session)
    throw error
  }).finally(() => {
    if (refreshInFlight?.promise === promise) refreshInFlight = null
  })
  refreshInFlight = { session, promise }
  return promise
}
