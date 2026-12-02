import type { AccountUsageInfo } from '@/types'
import type { GrokQuotaProbeResult } from '../data/datasources/grokDatasource'

export function mergeGrokUsageProbe(
  current: AccountUsageInfo,
  result: GrokQuotaProbeResult,
): AccountUsageInfo {
  const snapshot = result.snapshot
  const statusCode = snapshot?.status_code ?? result.status_code
  const hasActiveProbeSnapshot = snapshot != null && (
    result.source === 'active_probe' ||
    result.source === 'hybrid_probe' ||
    snapshot.observation_source === 'active_probe'
  )
  const probeSucceeded = hasActiveProbeSnapshot &&
    statusCode != null && statusCode >= 200 && statusCode < 300
  const snapshotEntitlement = snapshot?.entitlement_status?.trim()
  const currentEntitlement = current.grok_entitlement_status?.trim()
  const entitlementStatus = snapshotEntitlement || (
    probeSucceeded && currentEntitlement?.toLowerCase() === 'forbidden'
      ? undefined
      : current.grok_entitlement_status
  )
  return {
    ...current,
    grok_billing: result.billing ?? current.grok_billing,
    grok_local_usage_24h: result.local_usage_24h ?? current.grok_local_usage_24h,
    grok_local_usage_7d: result.local_usage_7d ?? current.grok_local_usage_7d,
    grok_local_usage_monthly: result.local_usage_monthly ?? current.grok_local_usage_monthly,
    grok_request_quota: snapshot?.requests ?? current.grok_request_quota,
    grok_token_quota: snapshot?.tokens ?? current.grok_token_quota,
    grok_retry_after_seconds: snapshot?.retry_after_seconds ?? current.grok_retry_after_seconds,
    grok_entitlement_status: entitlementStatus,
    grok_quota_snapshot_state: result.billing
      ? 'billing_observed'
      : snapshot?.headers_observed
        ? 'observed'
        : current.grok_quota_snapshot_state,
    grok_last_quota_probe_at: result.billing?.fetched_at ?? snapshot?.last_probe_at ?? current.grok_last_quota_probe_at,
    grok_last_headers_seen_at: snapshot?.last_headers_seen_at ?? current.grok_last_headers_seen_at,
    grok_last_status_code: result.status_code ?? snapshot?.status_code ?? current.grok_last_status_code,
    is_forbidden: probeSucceeded ? false : current.is_forbidden,
    forbidden_reason: probeSucceeded ? undefined : current.forbidden_reason,
    forbidden_type: probeSucceeded ? undefined : current.forbidden_type,
    validation_url: probeSucceeded ? undefined : current.validation_url,
    needs_verify: probeSucceeded ? false : current.needs_verify,
    is_banned: probeSucceeded ? false : current.is_banned,
    error: result.billing || snapshot ? undefined : current.error,
    error_code: result.billing || snapshot ? undefined : current.error_code
  }
}
