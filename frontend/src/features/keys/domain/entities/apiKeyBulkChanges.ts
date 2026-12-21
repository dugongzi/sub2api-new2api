import type { ApiKeyGroupBinding } from '@/types'

/** User-selected API key fields to apply to every selected key. */
export interface ApiKeyBulkChanges {
  group_id?: number | null
  group_bindings?: ApiKeyGroupBinding[]
  routing_scheme_id?: 0
  concurrency_limit?: number
  status?: 'active' | 'inactive'
  quota?: number
  rate_limit_5h?: number
  rate_limit_1d?: number
  rate_limit_7d?: number
  expires_at?: string | null
  ip_whitelist?: string[]
  ip_blacklist?: string[]
}
