import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AccountUsageInfo, GrokBillingSummary, UsageProgress } from '@/types'
import { getUsage } from '../data/datasources/adminAccountQueries'
import { queryQuota } from '../data/datasources/grokDatasource'
import { estimateWindowTotalCost } from '../presentation/usageWindowCost'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/core/networks/client', () => ({ apiClient: { get } }))

const monthly: UsageProgress = { utilization: 25, remaining_seconds: 60, resets_at: null }
const billing = {
  prepaid_balance: 0, monthly_limit: 150, monthly_used: 0.78,
  on_demand_cap: 25, on_demand_used: 0, top_up_method: 'manual', is_unified_billing_user: false,
} satisfies GrokBillingSummary

describe('admin account usage DTOs', () => {
  beforeEach(() => { get.mockReset() })

  it('reads the monthly window and optional billing fields through the passive admin endpoint', async () => {
    const usage: AccountUsageInfo = {
      updated_at: null, five_hour: null, seven_day: null, seven_day_sonnet: null,
      thirty_day: monthly, grok_billing: billing,
    }
    get.mockResolvedValueOnce({ data: usage })
    const data = await getUsage(17, 'passive')
    expect(get).toHaveBeenCalledWith('/admin/accounts/17/usage', { params: { source: 'passive' } })
    expect(data.thirty_day).toEqual(monthly)
    expect(data.grok_billing).toEqual(billing)
  })

  it('retains observed zero and false through the admin quota endpoint', async () => {
    get.mockResolvedValueOnce({ data: { billing } })
    const { billing: result } = await queryQuota(17)
    expect(get).toHaveBeenCalledWith('/admin/grok/accounts/17/quota')
    expect(result?.on_demand_used).toBe(0)
    expect(result?.is_unified_billing_user).toBe(false)
  })

  it('accepts omitted or redacted fields and avoids extrapolating local-only usage', async () => {
    const local = { ...monthly, utilization_unknown: true, window_stats: { requests: 3, tokens: 12, cost: 1 } }
    get.mockResolvedValueOnce({ data: { five_hour: local, grok_billing: { used_percent: 25 } } })
    const data = await getUsage(17)
    expect(data.thirty_day).toBeUndefined()
    expect(data.grok_billing?.monthly_used).toBeUndefined()
    expect(estimateWindowTotalCost(data.five_hour)).toBeNull()
  })
})
