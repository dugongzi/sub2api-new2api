import { computed, onScopeDispose, ref, shallowRef, type Ref } from 'vue'
import { getBoardSnapshot, type BoardSnapshot } from '../../data/datasources/channelMonitorUserDatasource'

export type ChannelMonitorBoardWindow = BoardSnapshot['days']
export type ChannelMonitorBoardOverallStatus = 'operational' | 'degraded' | 'unavailable'
export type ChannelMonitorBoardReloadOptions = { silent?: boolean }

export function useChannelMonitorBoard(
  shared: boolean,
  days: Ref<ChannelMonitorBoardWindow>,
  onError: (error: unknown) => void,
) {
  const snapshot = shallowRef<BoardSnapshot>()
  const cards = computed(() => snapshot.value?.items ?? [])
  const loading = ref(false)
  const failed = ref(false)
  const initialLoading = computed(() => !snapshot.value)
  const incomplete = computed(() => failed.value || !!snapshot.value?.pending || !!snapshot.value?.stale)
  const overallStatus = computed<ChannelMonitorBoardOverallStatus>(() => {
    if (incomplete.value) return 'unavailable'
    const status = snapshot.value?.status
    if (status === 'operational') return status
    if (status === 'degraded' || status === 'failed' || status === 'error') return 'degraded'
    return 'unavailable'
  })
  let controller: AbortController | undefined
  let timer: ReturnType<typeof setTimeout> | undefined
  let attempts = 0

  function schedule(delay: number) {
    timer = setTimeout(() => {
      if (document.hidden) schedule(10_000)
      else void reload({ silent: true })
    }, delay)
  }

  function cancel() {
    clearTimeout(timer)
    controller?.abort()
    controller = undefined
    loading.value = false
  }
  onScopeDispose(cancel)

  async function reload({ silent = false }: ChannelMonitorBoardReloadOptions = {}) {
    cancel()
    const current = new AbortController()
    controller = current
    const window = days.value
    if (snapshot.value?.days !== window) snapshot.value = undefined
    if (!silent) attempts = 0
    loading.value = true
    try {
      const data = await getBoardSnapshot({ shared, days: window, signal: current.signal, version: snapshot.value?.version })
      if (current.signal.aborted || days.value !== window) return
      if (!data.unchanged) snapshot.value = data
      failed.value = false
      if (data.pending || data.stale) schedule([5000, 10000, 30000][Math.min(attempts++, 2)])
      else attempts = 0
    } catch (error) {
      if (current.signal.aborted || days.value !== window) return
      failed.value = true
      const status = (error as { status?: number })?.status ?? 0
      if ([401, 403, 404].includes(status)) snapshot.value = undefined
      else if (!status || status >= 500 || status === 408 || status === 429) {
        schedule(status === 429 ? 60_000 : [3000, 10000, 30000][Math.min(attempts++, 2)])
      }
      if (!silent && !snapshot.value) onError(error)
    } finally {
      if (controller === current) {
        loading.value = false
        controller = undefined
      }
    }
  }
  return { cards, loading, initialLoading, incomplete, overallStatus, reload, cancel }
}
