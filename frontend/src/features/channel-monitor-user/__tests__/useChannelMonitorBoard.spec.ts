import { effectScope, ref, type EffectScope } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type {
  ChannelMonitorBoardCard,
  StreamChannelMonitorBoardOptions,
} from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'

const { stream } = vi.hoisted(() => ({ stream: vi.fn() }))
vi.mock('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource', async () => ({
  ...await vi.importActual<typeof import('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource')>('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'),
  streamChannelMonitorBoard: (...args: unknown[]) => stream(...args),
}))

import { ChannelMonitorBoardHTTPError } from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'
import { useChannelMonitorBoard } from '@/features/channel-monitor-user/presentation/composables/useChannelMonitorBoard'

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

const result = { target_count: 1, status: 'operational' as const }
const meta = (days: 7 | 15 | 30) => ({ days, start_at: 'a', end_at: 'b', timeline_points: 20 })
const scopes: EffectScope[] = []
const completed = (items: ChannelMonitorBoardCard[]) => async (options: StreamChannelMonitorBoardOptions) => {
  await options.onMeta?.(meta(options.days))
  await options.onCards?.(items)
  const done = { ...result, target_count: items.length }
  await options.onDone?.(done)
  return done
}

function mountBoard(shared = false) {
  const scope = effectScope()
  scopes.push(scope)
  let board!: ReturnType<typeof useChannelMonitorBoard>
  const onError = vi.fn()
  scope.run(() => { board = useChannelMonitorBoard(shared, ref(7), onError) })
  return { board, onError }
}

describe('useChannelMonitorBoard silent refresh', () => {
  afterEach(() => {
    for (const scope of scopes.splice(0)) scope.stop()
    stream.mockReset()
  })

  it('updates received cards in place and removes absent cards only after a complete snapshot', async () => {
    const first = [card('board-a', 'A'), card('board-b', 'B')]
    stream.mockImplementationOnce(completed(first))
    const { board } = mountBoard()
    await board.reload()

    let release!: () => void
    const wait = new Promise<void>(resolve => { release = resolve })
    stream.mockImplementationOnce(async (options: StreamChannelMonitorBoardOptions) => {
      await options.onMeta?.(meta(options.days))
      await options.onCards?.([card('board-b', 'B updated')])
      await wait
      const done = { target_count: 1, status: 'operational' as const }
      await options.onDone?.(done)
      return done
    })

    const refreshing = board.reload({ silent: true })
    await Promise.resolve()
    expect(board.loading.value).toBe(true)
    expect(board.initialLoading.value).toBe(false)
    expect(board.cards.value.map(item => item.name)).toEqual(['A', 'B updated'])
    expect(board.overallStatus.value).toBe('operational')

    release()
    await refreshing
    expect(board.cards.value.map(item => item.name)).toEqual(['B updated'])
    expect(board.incomplete.value).toBe(false)
  })

  it('does not remove an unobserved card when server target count disagrees with received stable keys', async () => {
    const first = [card('board-a', 'A'), card('board-b', 'B')]
    stream.mockImplementationOnce(completed(first)).mockImplementationOnce(async (options: StreamChannelMonitorBoardOptions) => {
      await options.onMeta?.(meta(options.days))
      await options.onCards?.([card('board-b', 'B updated')])
      const done = { target_count: 3, status: 'operational' as const }
      await options.onDone?.(done)
      return done
    })
    const { board } = mountBoard()
    await board.reload()
    await board.reload({ silent: true })

    expect(board.cards.value.map(item => item.name)).toEqual(['A', 'B updated'])
    expect(board.overallStatus.value).toBe('unavailable')
    expect(board.incomplete.value).toBe(true)
  })

  it('keeps the last complete snapshot after an ordinary silent refresh failure', async () => {
    const first = [card('board-a', 'A')]
    stream.mockImplementationOnce(completed(first)).mockRejectedValueOnce(new Error('network down'))
    const { board, onError } = mountBoard()
    await board.reload()
    await board.reload({ silent: true })

    expect(board.cards.value.map(item => item.name)).toEqual(['A'])
    expect(board.overallStatus.value).toBe('operational')
    expect(board.incomplete.value).toBe(true)
    expect(onError).not.toHaveBeenCalled()
  })

  it('clears a shared snapshot when share authorization is revoked', async () => {
    stream.mockImplementationOnce(completed([card('board-a', 'private to share')]))
      .mockRejectedValueOnce(new ChannelMonitorBoardHTTPError(404, 'share disabled'))
    const { board, onError } = mountBoard(true)
    await board.reload()
    await board.reload({ silent: true })

    expect(board.cards.value).toEqual([])
    expect(board.overallStatus.value).toBe('unavailable')
    expect(board.incomplete.value).toBe(true)
    expect(onError).not.toHaveBeenCalled()
  })
})

it('ends a stalled refresh and retains the completed snapshot', async () => {
  vi.useFakeTimers()
  try {
    const { board } = mountBoard()
    stream.mockImplementationOnce(completed([card('board-a', 'Original')]))
    await board.reload()
    stream.mockImplementationOnce(({ signal }: StreamChannelMonitorBoardOptions) =>
      new Promise((_, reject) => signal?.addEventListener('abort', () => reject(new DOMException('timeout', 'AbortError')))))
    const pending = board.reload({ silent: true })
    await vi.advanceTimersByTimeAsync(60_000)
    await pending
    expect(board.loading.value).toBe(false)
    expect(board.incomplete.value).toBe(true)
    expect(board.cards.value[0].name).toBe('Original')
  } finally {
    vi.useRealTimers()
  }
})
