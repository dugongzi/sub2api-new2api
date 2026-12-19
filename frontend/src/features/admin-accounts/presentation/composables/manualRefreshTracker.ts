export function createManualRefreshTracker() {
  const recent = new Map<number, number>()
  return (accountId: number, now = Date.now()) => {
    for (const [id, started] of recent) {
      if (now - started >= 60_000) recent.delete(id)
    }
    const repeated = recent.has(accountId)
    recent.set(accountId, now)
    return repeated
  }
}
