import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getHistory } from '../data/datasources/redeemDatasource'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/core/networks/client', () => ({ apiClient: { get } }))

describe('paginated redemption history', () => {
  beforeEach(() => vi.clearAllMocks())

  it('requests the selected page from the authenticated history route', async () => {
    const events = [{ id: 4, value: 7 }, { id: 4, value: 12 }]
    const page = {items: events, total: 34, page: 2, page_size: 20, pages: 2}
    get.mockResolvedValue({ data: page })
    expect(await getHistory(2, 20)).toEqual(page)
    expect(get).toHaveBeenCalledWith('/redeem/history', {params: {page: 2, page_size: 20}})
  })
})
