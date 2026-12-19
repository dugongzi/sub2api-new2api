import type { UsageProgress, WindowStats } from '@/types'

type CostWindow = Pick<UsageProgress, 'utilization' | 'utilization_unknown' | 'window_stats'>

export function estimateWindowTotalCost(window?: CostWindow | null) {
  const utilization = window?.utilization
  const currentCost = window?.window_stats?.cost
  if (
    window?.utilization_unknown ||
    typeof utilization !== 'number' ||
    typeof currentCost !== 'number' ||
    !Number.isFinite(utilization) ||
    !Number.isFinite(currentCost) ||
    utilization <= 0 ||
    currentCost <= 0
  ) {
    return null
  }

  const estimate = (currentCost * 100) / utilization
  return Number.isFinite(estimate) && estimate > 0 ? estimate : null
}

// OpenAI exposes arbitrary bucket lengths, but local billing only supplies
// a matching weekly cost for an exact seven-day window.
export function estimateWeeklyWindowTotalCost(
  durationMinutes: number,
  utilization: number,
  stats?: WindowStats | null
) {
  if (durationMinutes !== 7 * 24 * 60) return null
  return estimateWindowTotalCost({ utilization, window_stats: stats })
}
