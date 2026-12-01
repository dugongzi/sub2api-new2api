import { computed, type ComputedRef, type Ref } from 'vue'
import { parseApiKeys } from '@/features/admin-risk-control/presentation/composables/riskControlFormResolvers'
import type {
  ContentModerationAPIKeyStatus,
  ContentModerationRuntimeStatus,
  ModerationEngine,
} from '@/features/admin-risk-control/data/datasources/adminRiskControlDatasource'

interface APIKeyConfigState {
  engine: ModerationEngine
  api_key_configured: boolean
  api_key_count: number
  api_key_statuses: ContentModerationAPIKeyStatus[]
  api_keys_text: string
  api_keys_mode: 'append' | 'replace'
}

type Translate = (key: string, params?: Record<string, string | number>) => string

export function useRiskControlAPIKeyState(options: {
  config: APIKeyConfigState
  status: Ref<ContentModerationRuntimeStatus | null>
  testedStatuses: Ref<ContentModerationAPIKeyStatus[]>
  pendingDeleteHashes: Ref<string[]>
  expanded: Ref<boolean>
  testing: Ref<boolean>
  hasAuditInput: ComputedRef<boolean>
  translate: Translate
}) {
  const maxVisibleRows = 3
  const inputApiKeyCount = computed(() => parseApiKeys(options.config.api_keys_text).length)
  const pendingDeletedApiKeyCount = computed(() => options.pendingDeleteHashes.value.length)
  const apiKeysPlaceholder = computed(() => options.translate(
    options.config.api_keys_mode === 'replace'
      ? 'admin.riskControl.apiKeysPlaceholderReplace'
      : 'admin.riskControl.apiKeysPlaceholder',
  ))
  const apiKeysModeHint = computed(() => options.translate(
    options.config.api_keys_mode === 'replace'
      ? 'admin.riskControl.apiKeysModeReplaceHint'
      : 'admin.riskControl.apiKeysModeAppendHint',
  ))
  const storedApiKeyTestButtonText = computed(() => {
    if (options.testing.value) return options.translate('admin.riskControl.testingApiKeys')
    return options.hasAuditInput.value
      ? options.translate('admin.riskControl.testContentWithStoredApiKey')
      : options.translate('admin.riskControl.testStoredApiKeys')
  })
  const savedApiKeyRows = computed<ContentModerationAPIKeyStatus[]>(() => {
    const statusEngine = options.status.value?.engine ?? 'openai'
    const rows = statusEngine === options.config.engine && options.status.value?.api_key_statuses?.length
      ? options.status.value.api_key_statuses
      : options.config.api_key_statuses
    return Array.isArray(rows) ? rows : []
  })
  const apiKeyRows = computed(() => [...savedApiKeyRows.value, ...options.testedStatuses.value])
  const visibleApiKeyRows = computed(() => options.expanded.value
    ? apiKeyRows.value
    : apiKeyRows.value.slice(0, maxVisibleRows))
  const hiddenApiKeyRowCount = computed(() => Math.max(0, apiKeyRows.value.length - visibleApiKeyRows.value.length))
  const apiKeyRowKey = (row: ContentModerationAPIKeyStatus, index: number): string => (
    `${row.configured ? 'saved' : 'test'}-${row.key_hash || index}`
  )
  const canToggleApiKeyRows = computed(() => apiKeyRows.value.length > maxVisibleRows)
  const activeSavedApiKeyRows = computed(() => savedApiKeyRows.value.filter((row) => (
    !row.configured || !row.key_hash || !options.pendingDeleteHashes.value.includes(row.key_hash)
  )))
  const effectiveStoredApiKeyCount = computed(() => Math.max(
    0,
    options.config.api_key_count - options.pendingDeleteHashes.value.length,
  ))
  const apiKeyHealthBadges = computed(() => {
    const counts: Record<ContentModerationAPIKeyStatus['status'], number> = {
      ok: 0,
      error: 0,
      frozen: 0,
      unknown: 0,
    }
    for (const row of activeSavedApiKeyRows.value) counts[row.status] += 1
    if (activeSavedApiKeyRows.value.length === 0 && effectiveStoredApiKeyCount.value > 0) {
      counts.unknown = effectiveStoredApiKeyCount.value
    }
    return (['ok', 'frozen', 'error', 'unknown'] as const)
      .map((status) => ({ status, count: counts[status] }))
      .filter((item) => item.count > 0)
  })
  const apiKeyHealthSummary = computed(() => {
    if (!options.config.api_key_configured) return ''
    if (apiKeyHealthBadges.value.length === 0) return options.translate('admin.riskControl.apiKeyStatusUnknown')
    return apiKeyHealthBadges.value
      .map((badge) => `${options.translate(`admin.riskControl.apiKeyStatus${badge.status[0].toUpperCase()}${badge.status.slice(1)}`)} ${badge.count}`)
      .join(' · ')
  })

  return {
    activeSavedApiKeyRows,
    apiKeyHealthBadges,
    apiKeysModeHint,
    apiKeysPlaceholder,
    apiKeyHealthSummary,
    apiKeyRows,
    apiKeyRowKey,
    canToggleApiKeyRows,
    effectiveStoredApiKeyCount,
    hiddenApiKeyRowCount,
    inputApiKeyCount,
    pendingDeletedApiKeyCount,
    savedApiKeyRows,
    storedApiKeyTestButtonText,
    visibleApiKeyRows,
  }
}
