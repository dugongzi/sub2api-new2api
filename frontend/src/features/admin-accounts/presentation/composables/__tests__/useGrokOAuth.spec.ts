import { beforeEach, describe, expect, it, vi } from 'vitest'

const showError = vi.fn()

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    showError
  })
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => {
      const messages: Record<string, string> = {
        'admin.accounts.oauth.grok.failedToExchangeCode': 'Grok 授权码兑换失败',
        'admin.accounts.oauth.grok.failedToValidateSSO': '验证 Grok SSO Cookie 失败',
        'admin.accounts.oauth.grok.failedToAuthorizePassword': 'Grok 密码授权失败',
        'admin.accounts.oauth.grok.pleaseEnterSSOToken': '请输入 SSO Cookie',
        'admin.accounts.oauth.grok.pleaseEnterPassword': '请输入 email----password',
        'admin.accounts.oauth.grok.errors.GROK_OAUTH_INVALID_STATE':
          'Grok OAuth state 与当前会话不匹配。请粘贴同一次生成的授权链接返回的回调 URL。'
      }
      return messages[key] ?? key
    }
  })
}))

vi.mock('@/features/admin-accounts/data/datasources/grokDatasource', () => ({
  generateAuthUrl: vi.fn(),
  exchangeCode: vi.fn(),
  refreshGrokToken: vi.fn(),
  validateSSOToken: vi.fn(),
  authorizePassword: vi.fn()
}))

import { useGrokOAuth } from '@/features/admin-accounts/presentation/composables/useGrokOAuth'
import {
  authorizePassword,
  exchangeCode,
  validateSSOToken
} from '@/features/admin-accounts/data/datasources/grokDatasource'

beforeEach(() => {
  vi.mocked(exchangeCode).mockReset()
  vi.mocked(validateSSOToken).mockReset()
  vi.mocked(authorizePassword).mockReset()
  showError.mockReset()
})

describe('useGrokOAuth.exchangeAuthCode', () => {
  it('uses only the state on the current callback, even after a valid paste', async () => {
    const oauth = useGrokOAuth()
    oauth.state.value = 'issued'
    const submit = (code: string) => oauth.exchangeAuthCode({ sessionId: 'session-id', code })
    const code = 'http://localhost/callback?code=example&state=issued'
    vi.mocked(exchangeCode).mockClear().mockResolvedValueOnce({ access_token: 'synthetic' })
    expect(await submit(code)).toEqual({ access_token: 'synthetic' })
    expect(exchangeCode).toHaveBeenCalledWith({ session_id: 'session-id', state: 'issued', code })
    for (const input of ['code=example', 'code=example&state=old', 'code=example&state=issued&state=old']) {
      expect(await submit(input)).toBeNull()
    }
    expect(exchangeCode).toHaveBeenCalledTimes(1)
  })

  it('shows a state mismatch recovery hint from structured backend errors', async () => {
    vi.mocked(exchangeCode).mockRejectedValueOnce({
      status: 400,
      reason: 'GROK_OAUTH_INVALID_STATE',
      message: 'invalid oauth state'
    })
    const oauth = useGrokOAuth()

    oauth.state.value = 'issued'
    const tokenInfo = await oauth.exchangeAuthCode({
      code: 'http://localhost/callback?code=example&state=issued',
      sessionId: 'session-id'
    })

    expect(tokenInfo).toBeNull()
    expect(oauth.error.value).toBe(
      'Grok OAuth state 与当前会话不匹配。请粘贴同一次生成的授权链接返回的回调 URL。'
    )
  })
})

describe('useGrokOAuth.validateSSOToken', () => {
  it('trims the SSO cookie before validation and returns the token info', async () => {
    const oauth = useGrokOAuth()
    vi.mocked(validateSSOToken).mockResolvedValueOnce({ access_token: 'sso-access' })

    const tokenInfo = await oauth.validateSSOToken('  sso-cookie  ', 7)

    expect(tokenInfo).toEqual({ access_token: 'sso-access' })
    expect(validateSSOToken).toHaveBeenCalledWith('sso-cookie', 7)
    expect(oauth.error.value).toBe('')
    expect(oauth.loading.value).toBe(false)
  })

  it('rejects a blank SSO cookie without calling the API', async () => {
    const oauth = useGrokOAuth()

    expect(await oauth.validateSSOToken('   ')).toBeNull()
    expect(validateSSOToken).not.toHaveBeenCalled()
    expect(oauth.error.value).toBe('请输入 SSO Cookie')
  })

  it('reports a failed conversion when the response has no usable access token', async () => {
    const oauth = useGrokOAuth()
    vi.mocked(validateSSOToken).mockResolvedValueOnce({})

    expect(await oauth.validateSSOToken('sso-cookie')).toBeNull()
    expect(oauth.error.value).toBe('验证 Grok SSO Cookie 失败')
    // The error is surfaced inline via the flow component; the toast is reserved for thrown errors.
    expect(showError).not.toHaveBeenCalled()
  })
})

describe('useGrokOAuth.authorizePassword', () => {
  it('forwards the raw email----password input and returns the token info', async () => {
    const oauth = useGrokOAuth()
    vi.mocked(authorizePassword).mockResolvedValueOnce({ access_token: 'pw-access' })

    const tokenInfo = await oauth.authorizePassword(' user@example.com ---- password ', 7)

    expect(tokenInfo).toEqual({ access_token: 'pw-access' })
    // The composable forwards the raw input; the datasource splits email/password
    // and keeps password whitespace intact.
    expect(authorizePassword).toHaveBeenCalledWith(' user@example.com ---- password ', 7)
    expect(oauth.error.value).toBe('')
  })

  it('rejects a blank input without calling the API', async () => {
    const oauth = useGrokOAuth()

    expect(await oauth.authorizePassword('  ')).toBeNull()
    expect(authorizePassword).not.toHaveBeenCalled()
    expect(oauth.error.value).toBe('请输入 email----password')
  })

  it('reports the authorization failure and shows the error toast', async () => {
    const oauth = useGrokOAuth()
    // No message/error field so the i18n fallback message applies.
    vi.mocked(authorizePassword).mockRejectedValueOnce({ status: 500 })

    expect(await oauth.authorizePassword('user@example.com----pw')).toBeNull()
    expect(oauth.error.value).toBe('Grok 密码授权失败')
    expect(showError).toHaveBeenCalledWith('Grok 密码授权失败')
    expect(oauth.loading.value).toBe(false)
  })
})

describe('useGrokOAuth.buildCredentials', () => {
  it('builds OAuth credentials without forcing base_url or leaking sso/password', () => {
    const oauth = useGrokOAuth()

    const credentials = oauth.buildCredentials({
      access_token: 'access-token',
      token_type: 'Bearer',
      expires_at: 1_900_000_000,
      client_id: 'client-id',
      scope: 'openid grok-cli:access',
      email: 'grok@example.com',
      password: 'super-secret',
      sso_token: 'sso-cookie',
      sso: 'sso-cookie',
      'sso-rw': 'sso-cookie'
    } as any)

    expect(credentials.access_token).toBe('access-token')
    expect(credentials.email).toBe('grok@example.com')
    // System/CLI mode chooses the correct host; do not pin public API URL.
    expect(credentials.base_url).toBeUndefined()
    expect(credentials).not.toHaveProperty('password')
    expect(credentials).not.toHaveProperty('sso_token')
    expect(credentials).not.toHaveProperty('sso')
    expect(credentials).not.toHaveProperty('sso-rw')
  })
})
