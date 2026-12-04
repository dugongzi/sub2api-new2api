import { useI18n } from 'vue-i18n'
import type { ContentModerationAPIKeyStatus } from '@/features/admin-risk-control/data/datasources/adminRiskControlDatasource'
import { formatDateTime as formatDateTimeValue } from '@/core/utils/format'

function formatDateTime(value: string): string {
  return formatDateTimeValue(value) || '-'
}

export function percent(value: number): string {
  if (!Number.isFinite(value)) return '-'
  return `${(value * 100).toFixed(1)}%`
}

export function percentWidth(value: number): string {
  if (!Number.isFinite(value)) return '0%'
  return `${Math.min(100, Math.max(0, value * 100)).toFixed(1)}%`
}

export function useRiskControlStatusFormat() {
  const { t } = useI18n()

  function apiKeyStatusLabel(statusValue: ContentModerationAPIKeyStatus['status']): string {
    const labels: Record<ContentModerationAPIKeyStatus['status'], string> = {
      ok: t('admin.riskControl.apiKeyStatusOk'),
      error: t('admin.riskControl.apiKeyStatusError'),
      frozen: t('admin.riskControl.apiKeyStatusFrozen'),
      unknown: t('admin.riskControl.apiKeyStatusUnknown'),
    }
    return labels[statusValue] ?? labels.unknown
  }

  function apiKeyStatusBadgeClass(statusValue: ContentModerationAPIKeyStatus['status']): string {
    const classes: Record<ContentModerationAPIKeyStatus['status'], string> = {
      ok: 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300',
      error: 'bg-amber-50 text-amber-700 dark:bg-amber-900/20 dark:text-amber-300',
      frozen: 'bg-red-50 text-red-700 dark:bg-red-900/20 dark:text-red-300',
      unknown: 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300',
    }
    return classes[statusValue] ?? classes.unknown
  }

  function apiKeyStatusDotClass(statusValue: ContentModerationAPIKeyStatus['status']): string {
    const classes: Record<ContentModerationAPIKeyStatus['status'], string> = {
      ok: 'bg-emerald-500',
      error: 'bg-amber-500',
      frozen: 'bg-red-500',
      unknown: 'bg-gray-400',
    }
    return classes[statusValue] ?? classes.unknown
  }

  function apiKeyStatusMeta(row: ContentModerationAPIKeyStatus): string {
    const parts: string[] = []
    parts.push(t('admin.riskControl.apiKeyFailureCount', { count: row.failure_count || 0 }))
    if (row.last_latency_ms > 0) {
      parts.push(t('admin.riskControl.apiKeyLatency', { ms: row.last_latency_ms }))
    }
    if (row.last_http_status > 0) {
      parts.push(t('admin.riskControl.apiKeyHTTPStatus', { status: row.last_http_status }))
    }
    if (row.frozen_until) {
      parts.push(t('admin.riskControl.apiKeyFrozenUntil', { time: formatDateTime(row.frozen_until) }))
    } else if (row.last_checked_at) {
      parts.push(t('admin.riskControl.apiKeyLastChecked', { time: formatDateTime(row.last_checked_at) }))
    } else {
      parts.push(t('admin.riskControl.apiKeyNotTested'))
    }
    return parts.join(' / ')
  }

  return { apiKeyStatusLabel, apiKeyStatusBadgeClass, apiKeyStatusDotClass, apiKeyStatusMeta }
}
