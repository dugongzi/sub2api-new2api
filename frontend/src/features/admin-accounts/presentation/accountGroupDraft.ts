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

export function canvasCandidateParams<T extends { kind: string; id: number }>(start: T, cursor?: string) {
  return { source_kind: start.kind, source_id: start.id, cursor }
}

export function canvasGraphParams<T extends { cursor?: string; focus_kind?: string; focus_id?: number; platform?: string }>(params: T) {
  const result = { ...params }
  if (result.focus_kind == null || !Number.isInteger(result.focus_id) || result.focus_id! <= 0) {
    delete result.focus_kind
    delete result.focus_id
  }
  if (result.platform === '') delete result.platform
  return Object.fromEntries(Object.entries(result).filter(([, value]) => value !== undefined)) as Partial<T>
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

export function canvasExportParams<T extends { cursor?: string; version: string }>(scope: 'batch' | 'filtered', graph: T, platform: string) {
  return {
    scope,
    ...(platform ? { platform } : {}),
    ...(scope === 'batch' && graph.cursor ? { cursor: graph.cursor } : {}),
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
