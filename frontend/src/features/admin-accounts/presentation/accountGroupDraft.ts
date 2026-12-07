import type { Entity, Membership, Relation } from '../data/datasources/accountGroupCanvas'

export function validEdges(accounts: Pick<Entity, 'id'>[], groups: Pick<Entity, 'id'>[], edges: Relation[]) {
  const accountIDs = new Set(accounts.map(item => item.id))
  const groupIDs = new Set(groups.map(item => item.id))
  return edges.filter(edge => accountIDs.has(edge.account_id) && groupIDs.has(edge.group_id))
}

export function shouldStageMembership(candidate: { connected?: boolean } | undefined, removed: boolean) {
  return removed || !candidate?.connected
}

export function canvasSelectionIntent<T extends { kind: string; id: number }>(selected: T | undefined, pending: T | undefined, item: T): 'browse' | 'start' | 'connect' {
  const same = (left: T | undefined, right: T) => left?.kind === right.kind && left.id === right.id
  if (pending) {
    if (same(pending, item)) return 'start'
    if (pending.kind !== item.kind) return 'connect'
    return 'browse'
  }
  return same(selected, item) ? 'start' : 'browse'
}

export function canvasCandidateSource<T extends { kind: string; id: number }>(pending: T | undefined, fallback: T) {
  return pending ?? fallback
}

// Sizes the canvas asks the server for (prototype: canvasBatchSize 6, candidatePageSize 10); the server only bounds them.
export const CANVAS_BATCH_SIZE = 6
export const CANVAS_CANDIDATE_PAGE_SIZE = 10

export function canvasCandidateParams<T extends { kind: string; id: number }>(start: T, cursor?: string, batch?: { cursor?: string; platform?: string; size?: number }) {
  const params: Record<string, string | number | undefined> = { source_kind: start.kind, source_id: start.id, cursor, page_size: CANVAS_CANDIDATE_PAGE_SIZE }
  if (batch) {
    params.batch_cursor = batch.cursor || '0'
    // Must equal the drawn batch, so candidates exclude exactly the nodes already on the canvas.
    params.batch_size = batch.size || CANVAS_BATCH_SIZE
    if (batch.platform) params.platform = batch.platform
  }
  return params
}

export function canvasGraphParams<T extends { cursor?: string; focus_kind?: string; focus_id?: number; platform?: string; page_size?: number }>(params: T) {
  const result = { page_size: CANVAS_BATCH_SIZE, ...params }
  if (result.focus_kind == null || !Number.isInteger(result.focus_id) || result.focus_id! <= 0) {
    delete result.focus_kind
    delete result.focus_id
  }
  if (result.platform === '') delete result.platform
  return Object.fromEntries(Object.entries(result).filter(([, value]) => value !== undefined)) as Partial<T> & { page_size: number }
}

export function platformForLocate(current: string, platformExplicit: boolean, target?: string) {
  return platformExplicit ? current : target ?? current
}

export function isConfirmedUngrouped(value: boolean | null | undefined) {
  return value === true
}

export function findCanvasRelation<T extends { account_id: number; group_id: number }>(edges: T[], accountId: number, groupId: number) {
  return edges.find(edge => edge.account_id === accountId && edge.group_id === groupId)
}

export function proposedRelationPriority(relation: { account_id: number; priority: number }, order?: number[], added = false) {
  if (added) return -1
  if (order) {
    const index = order.indexOf(relation.account_id)
    if (index >= 0) return index + 1
  }
  return relation.priority
}

export function canvasExportParams<T extends { cursor?: string; version: string; page_size?: number }>(scope: 'batch' | 'filtered', graph: T, platform: string) {
  return {
    scope,
    ...(platform ? { platform } : {}),
    ...(scope === 'batch' && graph.cursor ? { cursor: graph.cursor } : {}),
    ...(scope === 'batch' ? { page_size: graph.page_size || CANVAS_BATCH_SIZE } : {}),
    version: graph.version,
  }
}

export function sortMembersByMargin<T extends { rate_multiplier?: number | null }>(members: T[], price?: number) {
  if (price == null) return [...members]
  return members.map((member, index) => ({ member, index, margin: member.rate_multiplier == null ? undefined : price - member.rate_multiplier }))
    .sort((a, b) => a.margin == null ? (b.margin == null ? a.index - b.index : 1) : b.margin == null ? -1 : b.margin - a.margin || a.index - b.index)
    .map(({ member }) => member)
}

export function canvasExportPayload(scope: string, version: string, accounts: Entity[], groups: Entity[], edges: Relation[]) {
  const project = ({ id, name, platform, rate_multiplier }: Entity) => ({ id, name, platform, rate_multiplier })
  return { scope, version, accounts: accounts.map(project), groups: groups.map(project), edges: validEdges(accounts, groups, edges).map(({ account_id, group_id, priority }) => ({ account_id, group_id, priority })) }
}

export function stageMembership(operations: Membership[], type: Membership['type'], account_id: number, group_id: number) {
  const previous = operations.find(op => op.account_id === account_id && op.group_id === group_id)
  if (!previous) return [...operations, { type, account_id, group_id }]
  return previous.type === type ? operations : operations.filter(op => op !== previous)
}

export function reconcileOrder(order: number[], members: number[]): number[] {
  const current = new Set(members)
  const preferred = new Set(order)
  return [...order.filter(id => current.has(id)), ...members.filter(id => !preferred.has(id))]
}

const edgePalette = ['#0d9488', '#7c3aed', '#2563eb', '#d97706', '#e11d48', '#0891b2', '#4f46e5', '#16a34a']

/** Stable per-relation color, matching the prototype's hash over the edge id. */
export function canvasEdgeColor(accountId: number, groupId: number) {
  const id = `${accountId}:${groupId}`
  let hash = 0
  for (const char of id) hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  return edgePalette[hash % edgePalette.length]
}

export type EdgeWarningLevel = '' | 'warn' | 'danger' | 'off'
/** Session-only node coordinates keyed by canvas node id, kept across reopening the canvas. */
export const canvasPositionMemory = new Map<string, { x: number; y: number }>()
type WarningAccount = { status?: string | null; schedulable?: boolean | null; expired?: boolean | null; type?: string; rate_multiplier?: number | null }
type WarningGroup = { rate_multiplier?: number | null; profit_control_enabled?: boolean | null; profit_enabled?: boolean | null; profit_min_margin?: number | null; profit_threshold?: number | null; require_oauth_only?: boolean | null }
export interface RelationWarning { level: 'danger' | 'warn'; key: string; values?: Record<string, string> }

export const formatCanvasMultiplier = (value: number) => String(Number(value.toPrecision(15)))

/** Prototype warning list for one link; keys live under admin.accounts.canvasPanel, `status` values are raw account statuses. */
export function relationWarnings(account: WarningAccount, group: WarningGroup, spread?: number | null): RelationWarning[] {
  const result: RelationWarning[] = []
  const price = group.rate_multiplier
  const threshold = group.profit_threshold ?? group.profit_min_margin
  if (spread != null && spread < 0) result.push({ level: 'danger', key: 'warnNegative', values: { value: formatCanvasMultiplier(spread) } })
  if (account.status === 'overloaded') result.push({ level: 'warn', key: 'warnOverloaded' })
  else if (account.status && account.status !== 'active') result.push({ level: 'danger', key: 'warnStatus', values: { status: account.status } })
  if (account.schedulable === false) result.push({ level: 'danger', key: 'warnUnschedulable' })
  if (account.expired) result.push({ level: 'danger', key: 'warnExpired' })
  if (group.require_oauth_only && account.type === 'apikey') result.push({ level: 'danger', key: 'warnOauthOnly' })
  if ((group.profit_enabled ?? group.profit_control_enabled) && threshold != null && price != null && price > 0 && spread != null && spread / price < threshold)
    result.push({ level: 'danger', key: 'warnMargin', values: { rate: (spread / price * 100).toFixed(0), min: (threshold * 100).toFixed(0) } })
  return result
}

export function relationWarningLevel(account: WarningAccount, group: WarningGroup, spread?: number | null): EdgeWarningLevel {
  const levels = relationWarnings(account, group, spread).map(warning => warning.level)
  return levels.includes('danger') ? 'danger' : levels.includes('warn') ? 'warn' : ''
}

export function relationBadge(level: EdgeWarningLevel, priority: number) {
  if (level === 'off') return '×'
  if (level === 'danger') return '!!'
  if (level === 'warn') return '!'
  return priority > 0 ? String(priority) : '—'
}

export function marginRangeClass(min?: number | null, max?: number | null): '' | 'good' | 'bad' | 'mixed' {
  if (min == null || max == null) return ''
  if (min >= 0) return 'good'
  if (max < 0) return 'bad'
  return 'mixed'
}

export function moveOrderItem(order: number[], accountId: number, position: number) {
  const ids = order.filter(id => id !== accountId)
  const index = Math.max(0, Math.min(ids.length, position - 1))
  ids.splice(index, 0, accountId)
  return ids
}

// Places a column of items near target heights (e.g. groups next to the accounts they serve):
// ordered by target then original order, each pushed down just enough to keep `gap`; items without a target follow at the end.
export function stackNearTargets(items: { id: string; target?: number; order: number }[], start: number, gap: number) {
  const sorted = [...items].sort((a, b) => (a.target ?? Infinity) - (b.target ?? Infinity) || a.order - b.order)
  const result = new Map<string, number>()
  let next = start
  for (const item of sorted) {
    const y = Math.max(next, item.target ?? next)
    result.set(item.id, y)
    next = y + gap
  }
  return result
}
