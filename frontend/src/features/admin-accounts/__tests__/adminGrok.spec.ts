import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
}))

vi.mock('@/core/networks/client', () => ({
  apiClient: { get, post },
}))

import { getCapabilities, createFromSSO, getGrokSSOImportTimeout } from '@/features/admin-accounts/data/datasources/grokDatasource'

describe('admin Grok OAuth capabilities', () => {
  it.each([false, true])('reads password_auth_enabled=%s via GET', async (enabled) => {
    get.mockReset().mockResolvedValue({ data: { password_auth_enabled: enabled } })

    expect(await getCapabilities()).toStrictEqual({ password_auth_enabled: enabled })
    expect(get.mock.calls).toEqual([['/admin/grok/oauth/capabilities']])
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
