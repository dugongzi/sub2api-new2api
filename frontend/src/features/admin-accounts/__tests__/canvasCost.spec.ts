import { describe, expect, it } from 'vitest'
import { canvasCost } from '../presentation/canvasCost'

describe('canvas cost', () => {
  const account = { rate_multiplier: 0.9, account_rate_multiplier: 0.5, cost_source: 'probe' as const }

  it('costs by the upstream rate the server resolved by default', () => {
    expect(canvasCost(account, { profit_use_account_rate: false })).toBe(0.9)
    expect(canvasCost(account, null)).toBe(0.9)
  })

  it('costs by the account rate when the group opts in and no manual rate is set', () => {
    expect(canvasCost(account, { profit_use_account_rate: true })).toBe(0.5)
  })

  it('always costs by the manual rate even when the group opts into account rates', () => {
    const manual = { ...account, rate_multiplier: 0.7, cost_source: 'manual' as const }
    expect(canvasCost(manual, { profit_use_account_rate: false })).toBe(0.7)
    expect(canvasCost(manual, { profit_use_account_rate: true })).toBe(0.7)
  })

  it('treats zero as a manually entered rate', () => {
    expect(canvasCost({ ...account, rate_multiplier: 0, cost_source: 'manual' }, { profit_use_account_rate: true })).toBe(0)
  })
})
