import type { ApiKey, Group } from '@/types'

export const isManagedWebKey = (key: ApiKey): boolean =>
  Boolean(key.is_managed || !key.key)

export const collapseManagedWebKeys = (items: ApiKey[]): ApiKey[] => {
  const managedItems = items.filter(isManagedWebKey)
  if (managedItems.length <= 1) return items

  const primary = { ...managedItems[0] }
  const keyIDs = new Set<number>()
  const groupMap = new Map<number, Group>()
  let currentConcurrency = 0
  let quotaUsed = 0
  let usage5h = 0
  let usage1d = 0
  let usage7d = 0
  let hasActive = false

  for (const item of managedItems) {
    for (const id of (item.aggregated_key_ids?.length ? item.aggregated_key_ids : [item.id])) {
      keyIDs.add(id)
    }
    for (const g of item.aggregated_groups ?? (item.group ? [item.group] : [])) {
      if (g && !groupMap.has(g.id)) groupMap.set(g.id, g)
    }
    currentConcurrency += Number(item.current_concurrency ?? 0)
    quotaUsed += Number(item.quota_used ?? 0)
    usage5h += Number(item.usage_5h ?? 0)
    usage1d += Number(item.usage_1d ?? 0)
    usage7d += Number(item.usage_7d ?? 0)
    if (item.status === 'active') hasActive = true
  }

  const merged: ApiKey = {
    ...primary,
    key: '',
    is_managed: true,
    status: hasActive ? 'active' : primary.status,
    current_concurrency: currentConcurrency,
    quota_used: quotaUsed,
    usage_5h: usage5h,
    usage_1d: usage1d,
    usage_7d: usage7d,
    aggregated_key_ids: [...keyIDs].sort((a, b) => a - b),
    aggregated_groups: [...groupMap.values()].sort((a, b) => a.name.localeCompare(b.name)),
  }

  let emitted = false
  const out: ApiKey[] = []
  for (const item of items) {
    if (isManagedWebKey(item)) {
      if (!emitted) {
        out.push(merged)
        emitted = true
      }
      continue
    }
    out.push(item)
  }
  return out
}
