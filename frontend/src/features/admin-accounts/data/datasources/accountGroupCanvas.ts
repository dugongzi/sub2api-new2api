import { apiClient } from '@/core/networks/client'

const root = '/admin/account-group-canvas'
export type Kind = 'account' | 'group'
export interface Entity { id: number; name: string; platform: string; type?: string; version?: string; status?: string | null; schedulable?: boolean | null; ungrouped?: boolean | null; min_spread?: number | null; max_spread?: number | null; min_margin?: number | null; profit_enabled?: boolean | null; profit_threshold?: number | null; profit_control_enabled?: boolean | null; profit_min_margin?: number | null; profit_safety_buffer?: number | null; profit_use_account_rate?: boolean | null; rate_multiplier?: number | null; account_rate_multiplier?: number | null; cost_source?: 'probe' | 'manual' | 'account' | null; priority?: number | null; relation_count?: number | null; orderable?: boolean | null; expired?: boolean | null; require_oauth_only?: boolean | null; notes?: string; description?: string }
export interface Target extends Entity { kind: Kind; connected?: boolean; /** Candidates only: priority of the saved link to the start node. */ link_priority?: number | null }
export interface CanvasDetails extends Target {
  relations: (Target & { priority: number; models?: string[] | null })[]
  routing?: { enabled: boolean; rules: { pattern: string; targets: { id?: number; name?: string }[] }[] }
  profit?: { profit_control_enabled?: boolean | null; profit_min_margin?: number | null; profit_safety_buffer?: number | null; min_spread: number | null; max_spread: number | null; min_margin: number | null }
}
// models narrows what the account serves in this group; absent means it inherits the account's own models.
export interface Relation { account_id: number; group_id: number; priority: number; models?: string[] | null }
export interface Graph { accounts: Entity[]; groups: Entity[]; edges: Relation[]; cursor?: string; next_cursor?: string; prev_cursor?: string; version: string; group_versions?: Record<number, string>; total_accounts?: number; total_batches?: number; page_size?: number }
export interface Membership { type: 'add' | 'remove'; group_id: number; account_id: number }
export interface Order { type: 'reorder'; group_id: number; account_ids: number[] }
export interface MembershipModels { type: 'models'; group_id: number; account_id: number; models: string[] }
export type CanvasOperation = Membership | Order | MembershipModels
export interface Member { models?: string[] | null; rate_multiplier?: number | null; platform?: string; status?: string | null; schedulable?: boolean | null; ungrouped?: boolean | null; account_id: number; name: string; priority: number }
export interface Page<T> { items: T[]; next_cursor?: string; total: number; page_size?: number; version: string; totals?: Record<Kind, number> }
type Params = Record<string, string | number | undefined>
async function read<T>(path: string, params: Params = {}): Promise<T> {
  return (await apiClient.get<T>(`${root}/${path}`, { params })).data
}
export const canvasApi = {
  graph: (params: Params) => read<Graph>('graph', params),
  candidates: (params: Params) => read<Page<Target>>('candidates', params),
  navigation: (params: Params) => read<Page<Target>>('navigation', params),
  search: (q: string, kind?: Kind, platform?: string) => read<{ items: Target[] }>('search', { q, kind, platform, limit: 12 }),
  routing: (id: number) => read<{ enabled: boolean; rules: { pattern: string; targets: { id?: number; name?: string }[] }[] }>(`groups/${id}/model-routing`),
  profit: (id: number) => read<{ profit_enabled?: boolean | null; profit_threshold?: number | null; profit_control_enabled?: boolean | null; profit_min_margin?: number | null; profit_safety_buffer?: number | null; min_spread: number | null; max_spread: number | null; min_margin: number | null }>(`groups/${id}/profit`),
  details: (kind: Kind, id: number) => read<CanvasDetails>(`details/${kind}/${id}`),
  export: (params: Params) => read<Graph>('export', params),
  members: (id: number, cursor?: string) => read<Page<Member>>(`groups/${id}/members`, { cursor }),
  save: (versions: Record<number, string>, operations: CanvasOperation[]) => apiClient.post(`${root}/changes`, { group_versions: versions, operations })
}
