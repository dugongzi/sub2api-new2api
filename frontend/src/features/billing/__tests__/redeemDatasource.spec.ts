import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getHistory } from '../data/datasources/redeemDatasource'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/core/networks/client', () => ({ apiClient: { get } }))

describe('recent redemption history', () => {
  beforeEach(() => vi.clearAllMocks())

  it('requests the authenticated history array without query parameters', async () => {
    const events = [{ id: 4, value: 7 }, { id: 4, value: 12 }]
    get.mockResolvedValue({ data: events })
    expect(await getHistory()).toEqual(events)
    expect(get).toHaveBeenCalledWith('/redeem/history')
  })
})
