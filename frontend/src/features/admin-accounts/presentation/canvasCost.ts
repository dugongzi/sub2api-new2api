import type { Entity } from '../data/datasources/accountGroupCanvas'

type CostAccount = Pick<Entity, 'rate_multiplier' | 'account_rate_multiplier'>

// An account's cost inside a group, matching the backend profit gate: the upstream rate the
// server resolved into rate_multiplier, unless the group opts into the account's own rate.
export const canvasCost = (account?: CostAccount | null, group?: Pick<Entity, 'profit_use_account_rate'> | null) =>
  group?.profit_use_account_rate ? account?.account_rate_multiplier : account?.rate_multiplier
