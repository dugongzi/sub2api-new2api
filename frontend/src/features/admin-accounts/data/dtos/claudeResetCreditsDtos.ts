export interface ClaudeResetCredit {
  label: string
  resets_left: number
  starts_at?: string
  expires_at?: string
  clears: string[]
  percent_used: Record<string, number>
  blocking: string[]
  use_requires_limit: boolean
  redeemable: boolean
}

export interface ClaudeResetCredits {
  eligible: boolean
  available_count: number
  credits: ClaudeResetCredit[]
  cooldown_until?: string
  weekly_resets_at?: string
  fetched_at: string
}

export type ClaudeResetOutcomeKind =
  | 'reset'
  | 'already_used'
  | 'not_limited'
  | 'cooldown'
  | 'ineligible'
  | 'unknown'

export interface ClaudeResetOutcome {
  outcome: ClaudeResetOutcomeKind
  reason?: string
  cleared?: string[]
  cooldown_until?: string
  credits?: ClaudeResetCredits
  replayed: boolean
}
