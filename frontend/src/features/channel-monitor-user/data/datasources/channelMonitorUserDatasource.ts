/**
 * User-facing Channel Monitor API endpoints
 * Read-only views for end users to inspect channel availability/status.
 */

import { apiClient, buildApiUrl, requestApiEventStream } from '@/core/networks/client'
import type { Provider, MonitorMode, MonitorStatus } from '@/features/admin-channel-monitor/data/datasources/adminChannelMonitorDatasource'

export type { Provider, MonitorMode, MonitorStatus } from '@/features/admin-channel-monitor/data/datasources/adminChannelMonitorDatasource'

export interface UserMonitorExtraModel {
  model: string
  status: MonitorStatus
  latency_ms: number | null
}

export interface MonitorTimelinePoint {
  status: MonitorStatus
  latency_ms: number | null
  ping_latency_ms: number | null
  checked_at: string
}

export interface UserMonitorView {
  id: number
  name: string
  provider: Provider
  monitor_mode?: MonitorMode
  group_name: string
  primary_model: string
  primary_status: MonitorStatus
  primary_latency_ms: number | null
  primary_ping_latency_ms: number | null
  availability_7d: number
  extra_models: UserMonitorExtraModel[]
  timeline: MonitorTimelinePoint[]
}

export interface UserMonitorListResponse {
  items: UserMonitorView[]
}

export interface UserMonitorModelDetail {
  model: string
  latest_status: MonitorStatus
  latest_latency_ms: number | null
  availability_7d: number
  availability_15d: number
  availability_30d: number
  avg_latency_7d_ms: number | null
}

export interface UserMonitorDetail {
  id: number
  name: string
  provider: Provider
  monitor_mode?: MonitorMode
  group_name: string
  models: UserMonitorModelDetail[]
}

export interface ChannelMonitorBoardActiveBucket {
  status: MonitorStatus
  latency_ms: number | null
  checked_at: string | null
}

export interface ChannelMonitorBoardPassiveBucket {
  status: MonitorStatus
  success_count: number
  failure_count: number
  avg_ttft_ms: number | null
  bucket_start: string
}

export interface ChannelMonitorBoardProbe {
  monitor_id: number
  name: string
  model: string
  timeline: ChannelMonitorBoardActiveBucket[]
}

export interface ChannelMonitorBoardRecentHealth {
  window_seconds: number
  min_samples: number
  status: MonitorStatus
  sample_count: number
  success_count: number
  failure_count: number
  success_rate: number | null
  avg_ttft_ms: number | null
}

export interface ChannelMonitorBoardPassive {
  configured: boolean
  monitor_ids: number[]
  success_count: number
  failure_count: number
  success_rate: number | null
  status: MonitorStatus
  avg_ttft_ms: number | null
  /** Optional for compatibility with older backend nodes. */
  recent_health?: ChannelMonitorBoardRecentHealth
  timeline: ChannelMonitorBoardPassiveBucket[]
}

export interface ChannelMonitorBoardCard {
  key: string
  provider: Provider
  target_type: 'channel' | 'group'
  name: string
  rate_min: number | null
  rate_max: number | null
  active_configured: boolean
  active: ChannelMonitorBoardProbe[]
  passive: ChannelMonitorBoardPassive
}

export interface ChannelMonitorBoardMeta {
  days: 7 | 15 | 30
  start_at: string
  end_at: string
  timeline_points: number
}

export interface ChannelMonitorBoardDone {
  target_count: number
  status: MonitorStatus
}

export class ChannelMonitorBoardStreamError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'ChannelMonitorBoardStreamError'
  }
}

export class ChannelMonitorBoardHTTPError extends Error {
  constructor(readonly status: number, message: string) {
    super(message)
    this.name = 'ChannelMonitorBoardHTTPError'
  }
}
export class ChannelMonitorBoardIncompleteError extends Error {
  constructor() {
    super('Channel monitor status stream ended before completion')
    this.name = 'ChannelMonitorBoardIncompleteError'
  }
}

export interface StreamChannelMonitorBoardOptions {
  shared?: boolean
  days: 7 | 15 | 30
  signal?: AbortSignal
  onMeta?: (meta: ChannelMonitorBoardMeta) => void | Promise<void>
  onCards?: (cards: ChannelMonitorBoardCard[]) => void | Promise<void>
  onDone?: (result: ChannelMonitorBoardDone) => void | Promise<void>
}

/** Consume the server's incremental status-board SSE response. */
export async function streamChannelMonitorBoard(options: StreamChannelMonitorBoardOptions): Promise<ChannelMonitorBoardDone> {
  const base = options.shared ? '/channel-status-share/board' : '/channel-monitors/board'
  const response = await requestApiEventStream(
    buildApiUrl(`${base}?days=${options.days}`),
    options.signal,
  )
  if (!response.ok) {
    let message = `Failed to load channel status (${response.status})`
    try {
      const body = await response.json() as { message?: string; data?: { message?: string } }
      message = body.message || body.data?.message || message
    } catch { /* Non-JSON proxy errors use the status fallback. */ }
    throw new ChannelMonitorBoardHTTPError(response.status, message)
  }
  if (!response.body) throw new Error('The channel status stream has no response body')

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let completed: ChannelMonitorBoardDone | null = null
  let stoppedAfterDone = false

  const dispatch = async (frame: string) => {
    let event = 'message'
    const dataLines: string[] = []
    for (const line of frame.split(/\r\n|\r|\n/)) {
      if (!line || line.startsWith(':')) continue
      const separator = line.indexOf(':')
      const field = separator < 0 ? line : line.slice(0, separator)
      let value = separator < 0 ? '' : line.slice(separator + 1)
      if (value.startsWith(' ')) value = value.slice(1)
      if (field === 'event') event = value
      else if (field === 'data') dataLines.push(value)
    }
    if (dataLines.length === 0) return
    const payload = JSON.parse(dataLines.join('\n')) as Record<string, unknown>
    switch (event) {
      case 'meta':
        await options.onMeta?.(payload as unknown as ChannelMonitorBoardMeta)
        break
      case 'cards': {
        const items = payload.items
        if (Array.isArray(items)) await options.onCards?.(items as ChannelMonitorBoardCard[])
        break
      }
      case 'done':
        completed = payload as unknown as ChannelMonitorBoardDone
        await options.onDone?.(completed)
        break
      case 'error':
        throw new ChannelMonitorBoardStreamError(
          typeof payload.message === 'string' ? payload.message : 'Channel status stream failed',
        )
      default:
        break
    }
  }

  try {
    while (!stoppedAfterDone) {
      const { done, value } = await reader.read()
      if (options.signal?.aborted) throw new DOMException('The request was aborted', 'AbortError')
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      let boundary = /\r\n\r\n|\n\n|\r\r/.exec(buffer)
      while (boundary) {
        const frame = buffer.slice(0, boundary.index)
        buffer = buffer.slice(boundary.index + boundary[0].length)
        await dispatch(frame)
        if (completed) {
          stoppedAfterDone = true
          break
        }
        boundary = /\r\n\r\n|\n\n|\r\r/.exec(buffer)
      }
    }
    if (!completed) {
      buffer += decoder.decode()
      if (buffer.trim()) await dispatch(buffer)
    }
    if (completed) await reader.cancel()
  } catch (error) {
    try { await reader.cancel(error) } catch { /* The stream may already be closed. */ }
    throw error
  } finally {
    reader.releaseLock()
  }
  if (!completed) throw new ChannelMonitorBoardIncompleteError()
  return completed
}

/**
 * List all monitor views available to the current user.
 */
export async function list(options?: { signal?: AbortSignal }): Promise<UserMonitorListResponse> {
  const { data } = await apiClient.get<UserMonitorListResponse>('/channel-monitors', {
    signal: options?.signal,
  })
  return data
}

export async function listShared(options?: { signal?: AbortSignal }): Promise<UserMonitorListResponse> {
  const { data } = await apiClient.get<UserMonitorListResponse>('/channel-status-share', {
    signal: options?.signal,
  })
  return data
}

/**
 * Get detailed status (multi-window availability + latency) for a single monitor.
 */
export async function status(id: number): Promise<UserMonitorDetail> {
  const { data } = await apiClient.get<UserMonitorDetail>(`/channel-monitors/${id}/status`)
  return data
}

export async function statusShared(id: number): Promise<UserMonitorDetail> {
  const { data } = await apiClient.get<UserMonitorDetail>(`/channel-status-share/${id}/status`)
  return data
}

export async function statusBatch(ids: number[]): Promise<UserMonitorDetail[]> {
  const { data } = await apiClient.post<{ items: UserMonitorDetail[] }>(
    '/channel-monitors/status/batch',
    { ids }
  )
  return data.items
}

export async function statusBatchShared(ids: number[]): Promise<UserMonitorDetail[]> {
  const { data } = await apiClient.post<{ items: UserMonitorDetail[] }>(
    '/channel-status-share/status/batch',
    { ids }
  )
  return data.items
}

export type MonitorRankingWindow = '1h' | '24h'

export interface MonitorUserRankingItem {
  rank: number
  user_id?: number
  display_label: string
  is_self: boolean
  request_count: number
  success_count: number
  failure_count: number
  success_rate: number | null
  avg_ttft_ms: number | null
}

export interface MonitorUserRanking {
  enabled: boolean
  window: MonitorRankingWindow
  items: MonitorUserRankingItem[]
}

/**
 * Passive monitor user ranking. Non-admin viewers get masked labels and an
 * empty, disabled result unless the administrator enabled user ranking.
 */
export async function userRanking(
  id: number,
  window: MonitorRankingWindow,
  options?: { signal?: AbortSignal },
): Promise<MonitorUserRanking> {
  const { data } = await apiClient.get<MonitorUserRanking>(`/channel-monitors/${id}/user-ranking`, {
    params: { window },
    signal: options?.signal,
  })
  return data
}

export const channelMonitorUserAPI = {
  list,
  listShared,
  status,
  statusShared,
  statusBatch,
  statusBatchShared,
  userRanking,
}

export default channelMonitorUserAPI

export type GroupActiveTimelines = Partial<Record<number, ChannelMonitorBoardActiveBucket[]>>

export async function getGroupActiveTimelines(signal: AbortSignal): Promise<GroupActiveTimelines> {
  const { data } = await apiClient.get<GroupActiveTimelines>('/channel-monitors/group-active', { signal })
  return data
}
