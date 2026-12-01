import type {
  ClaudeResetCredits,
  ClaudeResetOutcome
} from '../dtos/claudeResetCreditsDtos'
import { apiClient } from '@/core/networks/client'

export async function getClaudeResetCredits(id: number): Promise<ClaudeResetCredits> {
  const { data } = await apiClient.get<ClaudeResetCredits>(
    `/admin/accounts/${id}/claude/reset-credits`
  )
  return data
}

// Reuse the same key when retrying an uncertain confirmation to avoid consuming
// a second upstream reset credit.
export async function redeemClaudeResetCredit(
  id: number,
  idempotencyKey: string
): Promise<ClaudeResetOutcome> {
  const { data } = await apiClient.post<ClaudeResetOutcome>(
    `/admin/accounts/${id}/claude/reset-credits/redeem`,
    undefined,
    { headers: { 'Idempotency-Key': idempotencyKey } }
  )
  return data
}

export type {
  ClaudeResetCredit,
  ClaudeResetCredits,
  ClaudeResetOutcome,
  ClaudeResetOutcomeKind
} from '../dtos/claudeResetCreditsDtos'
