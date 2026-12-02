import { describe, expect, it, vi } from 'vitest'

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    showError: vi.fn()
  })
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => {
      const messages: Record<string, string> = {
        'admin.accounts.oauth.grok.failedToExchangeCode': 'Grok 授权码兑换失败',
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
  refreshGrokToken: vi.fn()
}))

import { useGrokOAuth } from '@/features/admin-accounts/presentation/composables/useGrokOAuth'
import { exchangeCode } from '@/features/admin-accounts/data/datasources/grokDatasource'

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
