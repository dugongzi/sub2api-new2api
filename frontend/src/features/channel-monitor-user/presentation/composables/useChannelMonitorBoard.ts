import { computed, ref, type Ref } from 'vue'
import {
  streamChannelMonitorBoard,
  type ChannelMonitorBoardCard,
  type ChannelMonitorBoardDone,
  type ChannelMonitorBoardMeta,
} from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'

export type ChannelMonitorBoardWindow = 7 | 15 | 30
export type ChannelMonitorBoardOverallStatus = 'operational' | 'degraded' | 'unavailable'

export function useChannelMonitorBoard(
  shared: boolean,
  days: Ref<ChannelMonitorBoardWindow>,
  onError: (error: unknown) => void,
) {
  const cards = ref<ChannelMonitorBoardCard[]>([])
  const loading = ref(false)
  const complete = ref(false)
  const failed = ref(false)
  const meta = ref<ChannelMonitorBoardMeta | null>(null)
  const result = ref<ChannelMonitorBoardDone | null>(null)
  const incomplete = computed(() => !loading.value && !complete.value && (cards.value.length > 0 || failed.value))
  let controller: AbortController | null = null
  let requestVersion = 0

  async function reload(): Promise<void> {
    controller?.abort()
    const current = new AbortController()
    controller = current
    const version = ++requestVersion
    loading.value = true
    complete.value = false
    failed.value = false
    result.value = null
    try {
      await streamChannelMonitorBoard({
        shared,
        days: days.value,
        signal: current.signal,
        onMeta: (value) => {
          if (version !== requestVersion) return
          meta.value = value
          cards.value = []
        },
        onCards: (batch) => {
          // The server flushes small batches as independent network events;
          // update after each event instead of building one full-page DOM tree.
          if (version !== requestVersion || current.signal.aborted) return
          cards.value.push(...batch)
        },
        onDone: (value) => {
          if (version !== requestVersion) return
          result.value = value
          complete.value = true
        },
      })
    } catch (error: unknown) {
      const failure = error as { name?: string; code?: string }
      if (!current.signal.aborted && failure?.name !== 'AbortError' && failure?.code !== 'ERR_CANCELED') {
        failed.value = true
        onError(error)
      }
    } finally {
      if (version === requestVersion) {
        loading.value = false
        controller = null
      }
    }
  }

  function cancel(): void {
    requestVersion++
    controller?.abort()
    controller = null
    loading.value = false
  }

  return { cards, loading, complete, incomplete, meta, result, overallStatus: computed<ChannelMonitorBoardOverallStatus>(() => {
    if (!complete.value || result.value == null) return 'unavailable'
    if (result.value.status === 'operational') return 'operational'
    if (result.value.status === 'degraded' || result.value.status === 'failed' || result.value.status === 'error') return 'degraded'
    return 'unavailable'
  }), reload, cancel }
}
