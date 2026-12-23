/**
 * User-facing Channel Monitor API endpoints
 * Read-only views for end users to inspect channel availability/status.
 */

import { apiClient } from '@/core/networks/client'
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
  generated_at?: string
  state?: 'pending' | 'ready' | 'stale'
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

export interface BoardSnapshot {
  version?: string
  unchanged?: boolean
  days: 7 | 15 | 30
  items: ChannelMonitorBoardCard[]
  status: MonitorStatus
  pending: number
  stale: number
}

export interface BoardRequest {
  version?: string
  shared: boolean
  days: BoardSnapshot['days']
  signal: AbortSignal
}

export async function getBoardSnapshot({ shared, days, signal, version }: BoardRequest): Promise<BoardSnapshot> {
  const url = shared ? '/channel-status-share/snapshot' : '/channel-monitors/snapshot'
  const { data } = await apiClient.get<BoardSnapshot>(url, { params: { days, version }, signal, timeout: 10_000 })
  if ((data?.unchanged && (!version || data.version !== version)) || data?.days !== days || !Array.isArray(data.items) || !data.items.every(card =>
    card?.key && Array.isArray(card.active) && Array.isArray(card.passive?.timeline)
  )) throw new Error('Invalid channel snapshot')
  return data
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
