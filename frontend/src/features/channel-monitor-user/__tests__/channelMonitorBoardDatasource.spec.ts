import { expect, it, vi } from 'vitest'
import { getBoardSnapshot } from '../data/datasources/channelMonitorUserDatasource'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/core/networks/client', () => ({ apiClient: { get } }))

it.each([true, false])('uses a bounded snapshot request, shared=%s', async shared => {
  const signal = new AbortController().signal
  get.mockResolvedValueOnce({ data: { days: 7, items: [] } })
  await getBoardSnapshot({ shared, days: 7, signal })
  expect(get).toHaveBeenLastCalledWith(shared ? '/channel-status-share/snapshot' : '/channel-monitors/snapshot', {
    params: { days: 7 }, signal, timeout: 10000,
  })
  get.mockResolvedValueOnce({ data: { days: 30, items: [] } })
  await expect(getBoardSnapshot({ shared, days: 7, signal })).rejects.toThrow()
})
