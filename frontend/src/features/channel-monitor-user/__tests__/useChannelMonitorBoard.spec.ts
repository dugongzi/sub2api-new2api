import { effectScope, ref } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ChannelMonitorBoardCard } from '../data/datasources/channelMonitorUserDatasource'
import { useChannelMonitorBoard } from '../presentation/composables/useChannelMonitorBoard'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('../data/datasources/channelMonitorUserDatasource', () => ({ getBoardSnapshot: get }))

function card(key: string, name: string): ChannelMonitorBoardCard {
  return {
    key,
    provider: 'openai',
    target_type: 'group',
    name,
    rate_min: 1,
    rate_max: 1,
    active_configured: false,
    active: [],
    passive: {
      configured: false,
      monitor_ids: [],
      success_count: 0,
      failure_count: 0,
      success_rate: null,
      status: 'unknown',
      avg_ttft_ms: null,
      timeline: [],
    },
  }
}


const data = { days: 7, status: 'operational', items: [card('board-a', 'Original')], pending: 0, stale: 0 }

function setup() {
  vi.useFakeTimers()
  const scope = effectScope()
  const days = ref<7 | 15>(7)
  const board = scope.run(() => useChannelMonitorBoard(true, days, vi.fn()))!
  return { board, days, scope }
}

describe('board snapshots', () => {
  afterEach(() => { get.mockReset(); vi.useRealTimers() })
  it.each([401, 403, 404])('drops old data on access failure %i', async status => {
    const { board, scope } = setup()
    get.mockResolvedValueOnce(data).mockRejectedValueOnce({ status })
    await board.reload()
    await board.reload({ silent: true })
    expect(board.cards.value).toEqual([])
    expect(vi.getTimerCount()).toBe(0)
    scope.stop()
  })
  it('keeps authorized cards on unchanged responses and drops revoked targets', async () => {
    const { board, scope } = setup()
    get.mockResolvedValueOnce({ ...data, version: 'a' })
      .mockResolvedValueOnce({ ...data, version: 'a', unchanged: true, items: [] })
      .mockResolvedValueOnce({ ...data, version: 'b', items: [] })
    await board.reload()
    await board.reload()
    expect(get.mock.calls[1][0].version).toBe('a')
    expect(board.cards.value).toHaveLength(1)
    await board.reload()
    expect(board.cards.value).toEqual([])
    scope.stop()
  })
  it('retains cards across failures, backs off and recovers', async () => {
    const { board, scope } = setup()
    get.mockResolvedValueOnce(data).mockRejectedValueOnce({ status: 0 }).mockRejectedValueOnce({ status: 503 }).mockResolvedValueOnce(data)
    await board.reload()
    await board.reload({ silent: true })
    expect(board.cards.value[0].name).toBe('Original')
    expect(board.overallStatus.value).toBe('unavailable')
    await vi.advanceTimersByTimeAsync(12999)
    expect(get).toHaveBeenCalledTimes(3)
    await vi.advanceTimersByTimeAsync(1)
    expect(board.overallStatus.value).toBe('operational')
    scope.stop()
  })
  it('cancels an old window and pending retries on unmount', async () => {
    const { board, days, scope } = setup()
    let resolve!: (v: typeof data) => void
    get.mockReturnValueOnce(new Promise(r => { resolve = r })).mockResolvedValueOnce({ ...data, days: 15, items: [], pending: 1 })
    const first = board.reload()
    days.value = 15
    await board.reload()
    resolve(data)
    await first
    expect(get.mock.calls[0][0].signal.aborted).toBe(true)
    expect(board.cards.value).toEqual([])
    expect(board.incomplete.value).toBe(true)
    scope.stop()
    expect(vi.getTimerCount()).toBe(0)
  })
})
