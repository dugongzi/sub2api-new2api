import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
}))

vi.mock('@/core/networks/client', () => ({
  apiClient: { get, post },
}))

import {
  authorizePassword,
  createFromSSO,
  getCapabilities,
  getGrokSSOImportTimeout,
  validateSSOToken,
} from '@/features/admin-accounts/data/datasources/grokDatasource'

describe('admin Grok OAuth capabilities', () => {
  it.each([false, true])('reads password_auth_enabled=%s via GET', async (enabled) => {
    get.mockReset().mockResolvedValue({ data: { password_auth_enabled: enabled } })

    expect(await getCapabilities()).toStrictEqual({ password_auth_enabled: enabled })
    expect(get.mock.calls).toEqual([['/admin/grok/oauth/capabilities']])
  })
})

describe('admin Grok single-account authorization API', () => {
  beforeEach(() => {
    post.mockReset()
  })

  it('preserves password whitespace and applies the authorization timeout', async () => {
    post.mockResolvedValueOnce({ data: { access_token: 'access-token' } })

    await authorizePassword(' user@example.com ----  password with spaces  ', 7)

    expect(post).toHaveBeenCalledWith(
      '/admin/grok/oauth/password',
      { email: 'user@example.com', password: '  password with spaces  ', proxy_id: 7 },
      { timeout: 120_000 },
    )
  })

  it('submits the SSO cookie as-is and applies the authorization timeout', async () => {
    post.mockResolvedValueOnce({ data: { access_token: 'access-token' } })

    await validateSSOToken('  sso-cookie  ', 7)

    expect(post).toHaveBeenCalledWith(
      '/admin/grok/oauth/sso-token',
      { sso_token: '  sso-cookie  ', proxy_id: 7 },
      { timeout: 120_000 },
    )
  })
})

describe('admin Grok SSO import API', () => {
  beforeEach(() => {
    post.mockReset()
    post.mockResolvedValue({ data: { created: [], failed: [] } })
  })

  it.each([
    [1, 180_000],
    [3, 180_000],
    [4, 270_000],
    [7, 360_000],
  ])('uses a timeout sized for %i keys', async (keyCount, expectedTimeout) => {
    expect(getGrokSSOImportTimeout(keyCount)).toBe(expectedTimeout)

    await createFromSSO({
      sso_tokens: Array.from({ length: keyCount }, (_, index) => `sso-${index + 1}`),
    })

    expect(post).toHaveBeenCalledWith(
      '/admin/grok/sso-to-oauth',
      expect.objectContaining({ sso_tokens: expect.any(Array) }),
      { timeout: expectedTimeout },
    )
  })
})
