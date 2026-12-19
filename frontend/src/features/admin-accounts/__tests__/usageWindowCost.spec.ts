import { describe, expect, it } from 'vitest'
import { estimateWeeklyWindowTotalCost, estimateWindowTotalCost } from '../presentation/usageWindowCost'

const stats = { requests: 10, tokens: 1000, cost: 5 }

describe('usage window cost projection', () => {
  it('matches only the exact OpenAI weekly duration', () => {
    expect(estimateWeeklyWindowTotalCost(10080, 25, stats)).toBe(20)
    for (const minutes of [0, 300, 10079, 10081, 43200]) {
      expect(estimateWeeklyWindowTotalCost(minutes, 25, stats)).toBeNull()
    }
  })

  it('hides unavailable, nonpositive and nonfinite estimates', () => {
    expect(estimateWeeklyWindowTotalCost(10080, 50, null)).toBeNull()
    for (const value of [0, -1, NaN, Infinity]) {
      expect(estimateWeeklyWindowTotalCost(10080, value, stats)).toBeNull()
      expect(estimateWeeklyWindowTotalCost(10080, 50, { ...stats, cost: value })).toBeNull()
    }
    expect(estimateWeeklyWindowTotalCost(10080, Number.MIN_VALUE, stats)).toBeNull()
    expect(estimateWindowTotalCost({ utilization: 50, utilization_unknown: true, window_stats: stats })).toBeNull()
  })
})
