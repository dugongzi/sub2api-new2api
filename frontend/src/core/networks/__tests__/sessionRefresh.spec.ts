import axios from 'axios'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const refreshPayload = {
  access_token: 'access-2',
  refresh_token: 'refresh-2',
  expires_in: 3600,
  token_type: 'Bearer',
}

describe('browser session refresh coordination', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    vi.resetModules()
    localStorage.clear()
    Object.defineProperty(navigator, 'locks', {
      configurable: true,
      value: undefined,
    })
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('shares one refresh request between concurrent callers in a tab', async () => {
    let resolveRequest!: (value: unknown) => void
    const post = vi.spyOn(axios, 'post').mockReturnValue(new Promise((resolve) => {
      resolveRequest = resolve
    }))
    const { refreshBrowserSession } = await import('@/core/networks/sessionRefresh')

    const first = refreshBrowserSession()
    const second = refreshBrowserSession()
    expect(post).toHaveBeenCalledTimes(1)

    resolveRequest({ data: { code: 0, message: 'success', data: refreshPayload } })
    await expect(Promise.all([first, second])).resolves.toEqual([refreshPayload, refreshPayload])
  })

  it.each(['logout', 'switch user', 'same account profile edit'])(
    'checks session identity before accepting a refresh after %s', async action => {
      const store = await import('../tokenStore')
      store.setAccessToken('initial')
      localStorage.setItem('auth_user', JSON.stringify({ id: 1 }))
      const { refreshBrowserSession } = await import('../sessionRefresh')
      vi.spyOn(axios, 'post').mockImplementationOnce(async () => {
        if (action === 'logout') store.clearTokenMemory()
        else localStorage.setItem('auth_user', JSON.stringify({ id: action === 'switch user' ? 2 : 1, username: 'updated' }))
        return { data: { code: 0, data: refreshPayload } }
      })
      if (action === 'same account profile edit') {
        await expect(refreshBrowserSession()).resolves.toEqual(refreshPayload)
        expect(store.getAccessToken()).toBe(refreshPayload.access_token)
      } else {
        await expect(refreshBrowserSession()).rejects.toMatchObject({ code: 'AUTH_SESSION_CHANGED' })
        expect(store.getAccessToken()).toBe(action === 'logout' ? null : 'initial')
      }
      expect(localStorage.getItem('auth_token')).toBeNull()
      expect(localStorage.getItem('refresh_token')).toBeNull()
    },
  )

  it('uses a same-origin Web Lock before rotating the refresh cookie', async () => {
    const request = vi.fn(async (_name, _options, callback: () => Promise<unknown>) => callback())
    Object.defineProperty(navigator, 'locks', {
      configurable: true,
      value: { request },
    })
    vi.spyOn(axios, 'post').mockResolvedValue({
      data: { code: 0, message: 'success', data: refreshPayload },
    })
    const { refreshBrowserSession } = await import('@/core/networks/sessionRefresh')

    await expect(refreshBrowserSession()).resolves.toEqual(refreshPayload)
    expect(request).toHaveBeenCalledWith(
      'sub2api-auth-refresh',
      { mode: 'exclusive' },
      expect.any(Function),
    )
  })

  it('checks the caller session again when a queued Web Lock is granted', async () => {
    let grant!: () => Promise<unknown>
    const request = vi.fn((_name, _options, callback: () => Promise<unknown>) => {
      return new Promise((resolve, reject) => { grant = () => callback().then(resolve, reject) })
    })
    Object.defineProperty(navigator, 'locks', { configurable: true, value: { request } })
    const store = await import('../tokenStore')
    const { refreshBrowserSession } = await import('../sessionRefresh')
    const post = vi.spyOn(axios, 'post')
    const pending = refreshBrowserSession()
    store.clearTokenMemory()
    const rejected = expect(pending).rejects.toMatchObject({ code: 'AUTH_SESSION_CHANGED' })
    await grant()
    await rejected
    expect(post).not.toHaveBeenCalled()
  })

  it('serializes refreshes from separate document modules with the storage lease', async () => {
    vi.useFakeTimers()
    let resolveFirst!: (value: unknown) => void
    const post = vi.spyOn(axios, 'post')
      .mockReturnValueOnce(new Promise((resolve) => {
        resolveFirst = resolve
      }))
      .mockResolvedValueOnce({
        data: { code: 0, message: 'success', data: refreshPayload },
      })

    const firstDocument = await import('@/core/networks/sessionRefresh')
    const first = firstDocument.refreshBrowserSession()
    vi.resetModules()
    const secondDocument = await import('@/core/networks/sessionRefresh')
    const second = secondDocument.refreshBrowserSession()

    expect(post).toHaveBeenCalledTimes(1)
    resolveFirst({ data: { code: 0, message: 'success', data: refreshPayload } })
    await first
    await vi.advanceTimersByTimeAsync(200)
    await expect(second).resolves.toEqual(refreshPayload)
    expect(post).toHaveBeenCalledTimes(2)
    expect(localStorage.getItem('sub2api_auth_refresh_lease')).toBeNull()
  })

  it('releases the storage lease and clears single-flight state after failure', async () => {
    const post = vi.spyOn(axios, 'post')
      .mockRejectedValueOnce(new Error('refresh failed'))
      .mockResolvedValueOnce({
        data: { code: 0, message: 'success', data: refreshPayload },
      })
    const { refreshBrowserSession } = await import('@/core/networks/sessionRefresh')

    await expect(refreshBrowserSession()).rejects.toThrow('refresh failed')
    expect(localStorage.getItem('sub2api_auth_refresh_lease')).toBeNull()
    await expect(refreshBrowserSession()).resolves.toEqual(refreshPayload)
    expect(post).toHaveBeenCalledTimes(2)
  })
})
