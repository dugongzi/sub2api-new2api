import { describe, expect, it } from 'vitest'
import { canvasCost } from '../presentation/canvasCost'

describe('canvas cost', () => {
  const account = { rate_multiplier: 0.9, account_rate_multiplier: 0.5 }

  it('costs by the upstream rate the server resolved by default', () => {
    expect(canvasCost(account, { profit_use_account_rate: false })).toBe(0.9)
    expect(canvasCost(account, null)).toBe(0.9)
  })

  it('costs by the account rate when the group opts in', () => {
    expect(canvasCost(account, { profit_use_account_rate: true })).toBe(0.5)
  })
})
