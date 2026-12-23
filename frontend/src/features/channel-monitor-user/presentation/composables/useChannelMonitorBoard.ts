import { computed, ref, shallowRef, type Ref } from 'vue'
import {
  streamChannelMonitorBoard,
  ChannelMonitorBoardHTTPError,
  type ChannelMonitorBoardCard,
  type ChannelMonitorBoardDone,
  type ChannelMonitorBoardMeta,
} from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'

export type ChannelMonitorBoardWindow = 7 | 15 | 30
export type ChannelMonitorBoardOverallStatus = 'operational' | 'degraded' | 'unavailable'
export type ChannelMonitorBoardReloadOptions = { silent?: boolean }

export function useChannelMonitorBoard(
  shared: boolean,
  days: Ref<ChannelMonitorBoardWindow>,
  onError: (error: unknown) => void,
) {
  const cards = shallowRef<ChannelMonitorBoardCard[]>([])
  const loading = ref(false)
  const complete = ref(false)
  const failed = ref(false)
  const meta = ref<ChannelMonitorBoardMeta | null>(null)
  const result = ref<ChannelMonitorBoardDone | null>(null)
  const initialLoading = ref(true)
  const reconciliationPending = ref(false)
  const incomplete = computed(() => !loading.value && (reconciliationPending.value || failed.value || (!complete.value && cards.value.length > 0)))
  let controller: AbortController | null = null
  let requestVersion = 0
  let activeRequest: BoardRequest | null = null

  type BoardRequest = {
    version: number
    days: ChannelMonitorBoardWindow
    preserveSnapshot: boolean
    baseCards: ChannelMonitorBoardCard[]
    baseMeta: ChannelMonitorBoardMeta | null
    baseResult: ChannelMonitorBoardDone | null
    baseComplete: boolean
    baseFailed: boolean
    baseReconciliationPending: boolean
    receivedCards: ChannelMonitorBoardCard[]
    receivedOrder: number[]
    receivedOrderSet: Set<number>
    receivedIndexByKey: Map<string, number>
    receivedCount: number
    legacyKeys: boolean | null
    stageOnly: boolean
    pendingMeta: ChannelMonitorBoardMeta | null
    done: boolean
  }

  let completedWindow: ChannelMonitorBoardWindow | null = null

  function isCurrentRequest(request: BoardRequest, current: AbortController): boolean {
    return request.version === requestVersion && activeRequest === request && !current.signal.aborted
  }

  function restoreSnapshot(request: BoardRequest): void {
    if (!request.preserveSnapshot) return
    cards.value = request.baseCards
    meta.value = request.baseMeta
    result.value = request.baseResult
    complete.value = request.baseComplete
    failed.value = request.baseFailed
    reconciliationPending.value = request.baseReconciliationPending
  }

  function legacyCardPosition(key: string): number | null {
    const match = /^card-(\d+)$/.exec(key)
    if (!match) return null
    const position = Number(match[1]) - 1
    return Number.isSafeInteger(position) && position >= 0 ? position : null
  }

  function mergeBatch(request: BoardRequest, batch: ChannelMonitorBoardCard[]): void {
    if (request.legacyKeys == null) {
      request.legacyKeys = batch.some(card => !card.key.startsWith('board-'))
      // A rolling upgrade from card-N keys to board-HMAC keys cannot reliably
      // match targets while a snapshot is displayed. Stage the new generation
      // off-screen and replace it only after a complete done frame.
      const snapshotUsesLegacyKeys = request.baseCards.some(card => legacyCardPosition(card.key) != null)
      const responseUsesStableKeys = batch.some(card => card.key.startsWith('board-'))
      request.stageOnly = request.preserveSnapshot && (request.legacyKeys || (snapshotUsesLegacyKeys && responseUsesStableKeys))
      if (request.stageOnly) {
        request.receivedCards = []
        request.receivedOrder = []
        request.receivedOrderSet.clear()
        request.receivedIndexByKey.clear()
      }
    }

    for (const [batchIndex, incoming] of batch.entries()) {
      let index: number
      if (request.legacyKeys) {
        index = legacyCardPosition(incoming.key) ?? request.receivedCount + batchIndex
        while (request.receivedCards.length < index) request.receivedCards.push(incoming)
      } else {
        const existing = request.receivedIndexByKey.get(incoming.key)
        if (existing != null) {
          index = existing
        } else {
          index = request.receivedCards.length
          request.receivedIndexByKey.set(incoming.key, index)
          request.receivedCards.push(incoming)
        }
      }
      request.receivedCards[index] = incoming
      if (!request.receivedOrderSet.has(index)) {
        request.receivedOrderSet.add(index)
        request.receivedOrder.push(index)
      }
    }
    request.receivedCount += batch.length
    if (!request.stageOnly) cards.value = request.receivedCards.slice()
  }

  async function reload(options: ChannelMonitorBoardReloadOptions = {}): Promise<void> {
    if (activeRequest) restoreSnapshot(activeRequest)
    controller?.abort()
    const current = new AbortController()
    controller = current
    const version = ++requestVersion
    const requestDays = days.value
    const preserveSnapshot = completedWindow === requestDays && complete.value && result.value != null
    const request: BoardRequest = {
      version,
      days: requestDays,
      preserveSnapshot,
      baseCards: cards.value.slice(),
      baseMeta: meta.value,
      baseResult: result.value,
      baseComplete: complete.value,
      baseFailed: failed.value,
      baseReconciliationPending: reconciliationPending.value,
      receivedCards: preserveSnapshot ? cards.value.slice() : [],
      receivedOrder: [],
      receivedOrderSet: new Set<number>(),
      receivedIndexByKey: new Map((preserveSnapshot ? cards.value : []).map((card, index) => [card.key, index])),
      receivedCount: 0,
      legacyKeys: null,
      stageOnly: false,
      pendingMeta: null,
      done: false,
    }
    activeRequest = request
    loading.value = true
    initialLoading.value = !preserveSnapshot
    failed.value = false
    if (!preserveSnapshot) {
      cards.value = []
      meta.value = null
      complete.value = false
      result.value = null
      reconciliationPending.value = false
    }
    let stalled = false
    let timer: ReturnType<typeof setTimeout>
    function resetDeadline() {
      clearTimeout(timer)
      timer = setTimeout(() => {
        stalled = true
        current.abort()
      }, 60_000)
    }
    resetDeadline()
    try {
      await streamChannelMonitorBoard({
        shared,
        days: requestDays,
        signal: current.signal,
        onMeta: (value) => {
          if (!isCurrentRequest(request, current)) return
          resetDeadline()
          request.pendingMeta = value
          if (!preserveSnapshot) meta.value = value
        },
        onCards: (batch) => {
          // The server flushes small batches as independent network events;
          // update after each event instead of building one full-page DOM tree.
          if (!isCurrentRequest(request, current)) return
          resetDeadline()
          mergeBatch(request, batch)
        },
        onDone: (value) => {
          if (!isCurrentRequest(request, current)) return
          request.done = true
          meta.value = request.pendingMeta ?? meta.value
          const incomingCards = request.receivedOrder
            .map(index => request.receivedCards[index])
            .filter((card): card is ChannelMonitorBoardCard => Boolean(card))
          const authoritative = incomingCards.length === value.target_count
          if (authoritative) {
            cards.value = incomingCards
            result.value = value
            complete.value = true
            completedWindow = requestDays
            failed.value = false
            reconciliationPending.value = false
          } else if (preserveSnapshot) {
            // A directory mutation may make keyset pages inconsistent mid-stream.
            // Keep the old completed snapshot (plus stable-key updates already
            // shown) but do not prune unseen targets or publish the new overall
            // health as if it were a complete snapshot.
            if (request.stageOnly) restoreSnapshot(request)
            else cards.value = request.receivedCards
            result.value = request.baseResult
            complete.value = request.baseComplete
            failed.value = request.baseFailed
            reconciliationPending.value = true
          } else {
            cards.value = incomingCards
            result.value = null
            complete.value = false
            failed.value = true
            reconciliationPending.value = true
          }
        },
      })
    } catch (error: unknown) {
      const failure = error as { name?: string; code?: string }
      if (activeRequest !== request || request.done) return
      if (!stalled && (current.signal.aborted || failure?.name === 'AbortError' || failure?.code === 'ERR_CANCELED')) return
      const accessRevoked = shared && error instanceof ChannelMonitorBoardHTTPError && [401, 403, 404].includes(error.status)
      if (accessRevoked) {
        // Do not leave a public/share snapshot visible after access is revoked.
        cards.value = []
        meta.value = null
        result.value = null
        complete.value = false
        completedWindow = null
        reconciliationPending.value = false
        failed.value = true
      } else if (preserveSnapshot) {
        restoreSnapshot(request)
        failed.value = true
      } else {
        failed.value = true
      }
      if (!options.silent) onError(error)
    } finally {
      clearTimeout(timer!)
      if (version === requestVersion && activeRequest === request) {
        loading.value = false
        initialLoading.value = false
        controller = null
        activeRequest = null
      }
    }
  }

  function cancel(): void {
    if (activeRequest) restoreSnapshot(activeRequest)
    requestVersion++
    controller?.abort()
    controller = null
    activeRequest = null
    loading.value = false
    initialLoading.value = false
  }

  return { cards, loading, initialLoading, complete, incomplete, meta, result, overallStatus: computed<ChannelMonitorBoardOverallStatus>(() => {
    if (!complete.value || result.value == null || reconciliationPending.value) return 'unavailable'
    if (result.value.status === 'operational') return 'operational'
    if (result.value.status === 'degraded' || result.value.status === 'failed' || result.value.status === 'error') return 'degraded'
    return 'unavailable'
  }), reload, cancel }
}
