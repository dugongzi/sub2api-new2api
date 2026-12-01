export type OpenCodeGoUsageStatus = 'ok' | 'unauthorized' | 'failed'

export interface OpenCodeGoUsageWindow {
  status?: string
  percent: number
  resets_at?: string
}

export interface OpenCodeGoUsageData {
  rolling?: OpenCodeGoUsageWindow
  weekly?: OpenCodeGoUsageWindow
  monthly?: OpenCodeGoUsageWindow
}

export interface OpenCodeGoUsageSnapshot {
  status: OpenCodeGoUsageStatus
  data?: OpenCodeGoUsageData
  fetched_at?: string
  last_attempt_at?: string
  next_refresh_at?: string
  failure_count?: number
  http_status?: number
  last_error?: string
}

export interface OpenCodeGoUsageState {
  account_id: number
  eligible: boolean
  auto_refresh_enabled: boolean
  snapshot?: OpenCodeGoUsageSnapshot
}

export interface OpenCodeGoUsageSettings {
  enabled: boolean
  /** Max wait while model requests keep arriving (minutes). */
  interval_minutes: number
  /** Trailing quiet period after the latest model request (minutes). */
  debounce_minutes: number
}
