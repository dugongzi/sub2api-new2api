const staleAfter = 15 * 60_000
const debounce = 5 * 60_000
const recent = new Map<number, number>()

export function claimStaleCNQuotaProbe(id: number, updatedAt: string, hasTiers: boolean, now = Date.now()): boolean {
  const timestamp = Date.parse(updatedAt)
  if (hasTiers && Number.isFinite(timestamp) && now - timestamp <= staleAfter) return false
  for (const [accountId, last] of recent) {
    if (now - last < debounce) break
    recent.delete(accountId)
  }
  if (recent.has(id)) return false
  recent.set(id, now)
  return true
}
