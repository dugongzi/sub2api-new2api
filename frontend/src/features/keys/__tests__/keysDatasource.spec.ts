import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

const { get, post, put } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn() }))

vi.mock('@/core/networks/client', () => ({
  apiClient: {
    get,
    post,
    put,
  },
}))

import { bulkUpdate, create, getClientIp } from '../data/datasources/keysDatasource'

describe('keys datasource', () => {
  beforeEach(() => {
    post.mockReset()
    put.mockReset()
    post.mockResolvedValue({ data: {} })
    put.mockResolvedValue({ data: {} })
  })

  it('keeps the routing scheme when submitting a concurrency limit and forwards IP cancellation', async () => {
    const { signal } = new AbortController()
    get.mockResolvedValueOnce({ data: { ip: '192.0.2.5' } })
    expect(await getClientIp(signal)).toBe('192.0.2.5')
    expect(get).toHaveBeenCalledWith('/keys/client-ip', { signal })
    await create('test', undefined, undefined, [], [], 0, undefined, undefined, undefined, 12, 4)
    expect(post.mock.calls[0][1]).toMatchObject({ routing_scheme_id: 12, concurrency_limit: 4 })
  })

  it('updates each selected key once and preserves partial failures', async () => {
    const failure = { response: { status: 403, data: { detail: 'Forbidden' } } }
    put.mockImplementation((url: string) => url === '/keys/2'
      ? Promise.reject(failure)
      : Promise.resolve({ data: { id: Number(url.split('/').pop()) } }))
    const updates = { group_id: 12, quota: 0, expires_at: '', ip_whitelist: [] }

    const result = await bulkUpdate([1, 2, 1, 3], updates)

    expect(put.mock.calls).toEqual([
      ['/keys/1', updates], ['/keys/2', updates], ['/keys/3', updates],
    ])
    expect(result).toEqual({ succeededIds: [1, 3], failures: [{ id: 2, error: failure }] })
  })

  it('limits in-flight requests to five and continues after a failed batch member', async () => {
    const settle: Array<() => void> = []
    let inFlight = 0
    let peak = 0
    put.mockImplementation(() => new Promise((resolve, reject) => {
      inFlight++
      peak = Math.max(peak, inFlight)
      const index = settle.length
      settle.push(() => {
        inFlight--
        if (index === 0) reject(new Error('network error'))
        else resolve({ data: {} })
      })
    }))

    const pending = bulkUpdate([1, 2, 3, 4, 5, 6, 7], { status: 'inactive' })
    expect(put).toHaveBeenCalledTimes(5)
    settle.slice(0, 4).forEach((finish) => finish())
    await flushPromises()
    expect(put).toHaveBeenCalledTimes(5)
    settle[4]!()
    await flushPromises()
    expect(put).toHaveBeenCalledTimes(7)
    settle.slice(5).forEach((finish) => finish())
    const result = await pending

    expect(peak).toBe(5)
    expect(result.succeededIds).toEqual([2, 3, 4, 5, 6, 7])
    expect(result.failures.map(({ id }) => id)).toEqual([1])
  })

  it('does not send requests when no keys are selected', async () => {
    expect(await bulkUpdate([], { quota: 0 })).toEqual({ succeededIds: [], failures: [] })
    expect(put).not.toHaveBeenCalled()
  })

  it('sends ordered bindings and explicit zero limits to each selected key', async () => {
    const changes = {
      routing_scheme_id: 0 as const,
      group_id: 3,
      group_bindings: [{ group_id: 3, max_rate_multiplier: null }, { group_id: 1, max_rate_multiplier: 2 }],
      concurrency_limit: 0
    }
    await bulkUpdate([1, 2], changes)
    expect(put).toHaveBeenNthCalledWith(1, '/keys/1', changes)
    expect(put).toHaveBeenNthCalledWith(2, '/keys/2', changes)
  })

  it('sends ordered group bindings together with the legacy primary group', async () => {
    const groupBindings = [
      { group_id: 7, max_rate_multiplier: 1.2 },
      { group_id: 8, max_rate_multiplier: null },
    ]

    await create('routing key', 7, undefined, [], [], 0, undefined, undefined, groupBindings)

    expect(post).toHaveBeenCalledWith('/keys', {
      name: 'routing key',
      group_id: 7,
      group_bindings: groupBindings,
    })
  })
})
