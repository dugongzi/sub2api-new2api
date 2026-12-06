import type { Entity } from '../data/datasources/accountGroupCanvas'

type CostAccount = Pick<Entity, 'rate_multiplier' | 'account_rate_multiplier' | 'cost_source'>

// An account's cost inside a group, matching the backend profit gate: the upstream rate the
// server resolved into rate_multiplier. A manually entered upstream rate always takes precedence.
export const canvasCost = (account?: CostAccount | null, group?: Pick<Entity, 'profit_use_account_rate'> | null) =>
  account?.cost_source === 'manual'
    ? account.rate_multiplier
    : group?.profit_use_account_rate ? account?.account_rate_multiplier : account?.rate_multiplier
