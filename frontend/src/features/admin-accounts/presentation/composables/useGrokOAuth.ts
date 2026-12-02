import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/core/stores/appStore'
import {
  authorizePassword as authorizeGrokPassword,
  exchangeCode as exchangeGrokCode,
  generateAuthUrl as generateGrokAuthUrl,
  refreshGrokToken,
  validateSSOToken as validateGrokSSOToken
} from '@/features/admin-accounts/data/datasources/grokDatasource'
import type {
  GrokAuthUrlRequest,
  GrokExchangeCodeRequest,
  GrokTokenInfo
} from '@/features/admin-accounts/data/datasources/grokDatasource'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/core/utils/apiError'

export function useGrokOAuth() {
  const appStore = useAppStore()
  const { t } = useI18n()

  const authUrl = ref('')
  const sessionId = ref('')
  const state = ref('')
  const loading = ref(false)
  const error = ref('')

  const resetState = () => {
    authUrl.value = ''
    sessionId.value = ''
    state.value = ''
    loading.value = false
    error.value = ''
  }

  const generateAuthUrl = async (proxyId: number | null | undefined): Promise<boolean> => {
    loading.value = true
    authUrl.value = ''
    sessionId.value = ''
    state.value = ''
    error.value = ''

    try {
      const payload: GrokAuthUrlRequest = {}
      if (proxyId) payload.proxy_id = proxyId

      const response = await generateGrokAuthUrl(payload)
      authUrl.value = response.auth_url
      sessionId.value = response.session_id
      state.value = response.state
      return true
    } catch (err: any) {
      error.value = extractApiErrorMessage(err, t('admin.accounts.oauth.grok.failedToGenerateUrl'))
      appStore.showError(error.value)
      return false
    } finally {
      loading.value = false
    }
  }

  const exchangeAuthCode = async (params: {
    code: string
    sessionId: string
    proxyId?: number | null
  }): Promise<GrokTokenInfo | null> => {
    const code = params.code?.trim()
    // Preserve the pasted callback for the server's independent session check.
    let query: URLSearchParams
    try {
      query = /^https?:\/\//i.test(code) ? new URL(code).searchParams : new URLSearchParams(code)
    } catch {
      error.value = t('admin.accounts.oauth.grok.missingExchangeParams')
      return null
    }
    const callbackState = query.get('state')
    if (!callbackState || query.getAll('state').length !== 1 || callbackState !== state.value) {
      error.value = t('admin.accounts.oauth.grok.errors.GROK_OAUTH_INVALID_STATE')
      return null
    }
    if (query.getAll('code').length !== 1 || !query.get('code')?.trim() || !params.sessionId) {
      error.value = t('admin.accounts.oauth.grok.missingExchangeParams')
      return null
    }

    loading.value = true
    error.value = ''

    try {
      const payload: GrokExchangeCodeRequest = {
        session_id: params.sessionId,
        state: callbackState,
        code
      }
      if (params.proxyId) payload.proxy_id = params.proxyId

      const result = await exchangeGrokCode(payload)
      if (typeof result?.access_token !== 'string' || !result.access_token.trim()) {
        error.value = t('admin.accounts.oauth.grok.failedToExchangeCode')
        return null
      }
      return result
    } catch (err: any) {
      error.value = extractI18nErrorMessage(
        err,
        t,
        'admin.accounts.oauth.grok.errors',
        t('admin.accounts.oauth.grok.failedToExchangeCode')
      )
      appStore.showError(error.value)
      return null
    } finally {
      loading.value = false
    }
  }

  const validateRefreshToken = async (
    refreshToken: string,
    proxyId?: number | null
  ): Promise<GrokTokenInfo | null> => {
    if (!refreshToken.trim()) {
      error.value = t('admin.accounts.oauth.grok.pleaseEnterRefreshToken')
      return null
    }

    loading.value = true
    error.value = ''

    try {
      const result = await refreshGrokToken(refreshToken.trim(), proxyId)
      if (typeof result?.access_token !== 'string' || !result.access_token.trim()) {
        error.value = t('admin.accounts.oauth.grok.failedToValidateRT')
        return null
      }
      return result
    } catch (err: any) {
      error.value = extractI18nErrorMessage(
        err,
        t,
        'admin.accounts.oauth.grok.errors',
        t('admin.accounts.oauth.grok.failedToValidateRT')
      )
      return null
    } finally {
      loading.value = false
    }
  }

  const validateSSOToken = async (
    ssoToken: string,
    proxyId?: number | null
  ): Promise<GrokTokenInfo | null> => {
    if (!ssoToken.trim()) {
      error.value = t('admin.accounts.oauth.grok.pleaseEnterSSOToken')
      return null
    }

    loading.value = true
    error.value = ''

    try {
      const result = await validateGrokSSOToken(ssoToken.trim(), proxyId)
      if (typeof result?.access_token !== 'string' || !result.access_token.trim()) {
        error.value = t('admin.accounts.oauth.grok.failedToValidateSSO')
        return null
      }
      return result
    } catch (err: any) {
      error.value = extractI18nErrorMessage(
        err,
        t,
        'admin.accounts.oauth.grok.errors',
        t('admin.accounts.oauth.grok.failedToValidateSSO')
      )
      appStore.showError(error.value)
      return null
    } finally {
      loading.value = false
    }
  }

  const authorizePassword = async (
    emailAndPassword: string,
    proxyId?: number | null
  ): Promise<GrokTokenInfo | null> => {
    if (!emailAndPassword.trim()) {
      error.value = t('admin.accounts.oauth.grok.pleaseEnterPassword')
      return null
    }

    loading.value = true
    error.value = ''

    try {
      const result = await authorizeGrokPassword(emailAndPassword, proxyId)
      if (typeof result?.access_token !== 'string' || !result.access_token.trim()) {
        error.value = t('admin.accounts.oauth.grok.failedToAuthorizePassword')
        return null
      }
      return result
    } catch (err: any) {
      error.value = extractI18nErrorMessage(
        err,
        t,
        'admin.accounts.oauth.grok.errors',
        t('admin.accounts.oauth.grok.failedToAuthorizePassword')
      )
      appStore.showError(error.value)
      return null
    } finally {
      loading.value = false
    }
  }

  const buildCredentials = (tokenInfo: GrokTokenInfo): Record<string, unknown> => {
    const credentials: Record<string, unknown> = {
      access_token: tokenInfo.access_token,
      token_type: tokenInfo.token_type,
      expires_at: tokenInfo.expires_at,
      client_id: tokenInfo.client_id,
      scope: tokenInfo.scope,
      email: tokenInfo.email,
      sub: tokenInfo.sub,
      team_id: tokenInfo.team_id,
      subscription_tier: tokenInfo.subscription_tier,
      entitlement_status: tokenInfo.entitlement_status
    }
    if (tokenInfo.refresh_token) credentials.refresh_token = tokenInfo.refresh_token
    if (tokenInfo.id_token) credentials.id_token = tokenInfo.id_token
    // Never persist the raw password/SSO credentials used to obtain the tokens.
    const blocked = new Set(['sso_token', 'password', 'sso', 'sso-rw'])
    return Object.fromEntries(
      Object.entries(credentials).filter(
        ([key, value]) => !blocked.has(key) && value !== undefined && value !== ''
      )
    )
  }

  const buildExtraInfo = (tokenInfo: GrokTokenInfo): Record<string, unknown> => {
    const extra: Record<string, unknown> = {}
    if (tokenInfo.email) extra.email = tokenInfo.email
    if (tokenInfo.subscription_tier) extra.subscription_tier = tokenInfo.subscription_tier
    if (tokenInfo.entitlement_status) extra.entitlement_status = tokenInfo.entitlement_status
    return extra
  }

  return {
    authUrl,
    sessionId,
    state,
    loading,
    error,
    resetState,
    generateAuthUrl,
    exchangeAuthCode,
    validateRefreshToken,
    validateSSOToken,
    authorizePassword,
    buildCredentials,
    buildExtraInfo
  }
}
