<template>
  <AppLayout>
    <AccountsTableView :context="accountTableViewContext" />
    <AccountInspectorDrawer
      :show="inspectorAccount !== null"
      :account="inspectorAccount"
      :presentation="accountTableViewContext"
      :upstream="accountTableViewContext"
      :row-actions="accountTableViewContext"
      :is-blocked-by-modal="showTempUnsched"
      @close="inspectorAccount = null"
      @edit="inspectorAccount = null; handleEdit($event)"
      @test="inspectorAccount = null; handleTest($event)"
      @stats="inspectorAccount = null; handleViewStats($event)"
      @refresh-token="inspectorAccount = null; handleRefresh($event)"
      @recover-state="inspectorAccount = null; handleRecoverState($event)"
      @delete="inspectorAccount = null; handleDelete($event)"
    />
    <Teleport to="body">
      <AccountGroupCanvas v-if="showCanvas" ref="canvas" @close="showCanvas = false" @saved="reload" @create="kind => kind === 'account' ? showCreate = true : canvasGroups?.openCreate()" @edit="editCanvasNode" @more="(id, event) => openAccountDetail({ id }, account => openMenu(account, event))" />
    </Teleport>
    <CanvasGroupEditors v-if="showCanvas" ref="canvasGroups" :groups="groups" @saved="refreshCanvasGroup" />
    <UpstreamModelSyncResultsDialog :show="showModelSyncResults" :running="syncingUpstreamModels" :results="modelSyncResults" :completed="modelSyncCompleted" :total="modelSyncTotal" @close="showModelSyncResults = false" />
    <CreateAccountModal :show="showCreate" :proxies="proxies" :groups="groups" @close="showCreate = false" @created="handleAccountsCreated" />
    <EditAccountModal :show="showEdit" :account="edAcc" :proxies="proxies" :groups="groups" @close="showEdit = false" @updated="handleAccountUpdated" />
    <ReAuthAccountModal :show="showReAuth" :account="reAuthAcc" @close="closeReAuthModal" @reauthorized="handleAccountUpdated" />
    <AccountTestModal :show="showTest" :account="testingAcc" @close="closeTestModal" />
    <AccountStatsModal :show="showStats" :account="statsAcc" @close="closeStatsModal" />
    <ScheduledTestsPanel :show="showSchedulePanel" :account-id="scheduleAcc?.id ?? null" :model-options="scheduleModelOptions" @close="closeSchedulePanel" />
    <AccountActionMenu :show="menu.show" :account="menu.acc" :anchor-rect="menu.anchorRect" @close="menu.show = false" @test="handleTest" @sync-cpa="handleSyncCPA" @stats="handleViewStats" @schedule="handleSchedule" @duplicate="handleDuplicateAccount" @reauth="handleReAuth" @refresh-token="handleRefresh" @recover-state="handleRecoverState" @reset-quota="handleResetQuota" @set-privacy="handleSetPrivacy" @create-spark-shadow="handleCreateSparkShadow" />
    <SyncFromCrsModal :show="showSync" @close="showSync = false" @synced="handleSyncCompleted" />
    <ImportDataModal :show="showImportData" @close="showImportData = false" @imported="handleDataImported" />
    <BulkEditAccountModal
      :show="showBulkEdit"
      :account-ids="selIds"
      :selected-platforms="selPlatforms"
      :selected-types="selTypes"
      :target="bulkEditTarget ?? undefined"
      :proxies="proxies"
      :groups="groups"
      @close="showBulkEdit = false"
      @updated="handleBulkUpdated"
    />
    <TempUnschedStatusModal :show="showTempUnsched" :account="tempUnschedAcc" @close="showTempUnsched = false" @reset="handleTempUnschedReset" />
    <ConfirmDialog :show="showDeleteDialog" :title="t('admin.accounts.deleteAccount')" :message="t('admin.accounts.deleteConfirm', { name: deletingAcc?.name })" :confirm-text="t('common.delete')" :cancel-text="t('common.cancel')" :danger="true" @confirm="confirmDelete" @cancel="showDeleteDialog = false" />
    <ConfirmDialog :show="showCreateShadowDialog" :title="t('admin.accounts.createSparkShadow')" :message="t('admin.accounts.createSparkShadowConfirm', { name: creatingShadowAcc?.name })" @confirm="confirmCreateSparkShadow" @cancel="showCreateShadowDialog = false" />
    <ConfirmDialog :show="showExportDataDialog" :title="t('admin.accounts.dataExport')" :message="t('admin.accounts.dataExportConfirmMessage')" :confirm-text="t('admin.accounts.dataExportConfirm')" :cancel-text="t('common.cancel')" @confirm="handleExportData" @cancel="showExportDataDialog = false">
      <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
        <input type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500" v-model="includeProxyOnExport" />
        <span>{{ t('admin.accounts.dataExportIncludeProxies') }}</span>
      </label>
    </ConfirmDialog>
    <ErrorPassthroughRulesModal :show="showErrorPassthrough" @close="showErrorPassthrough = false" />
    <TLSFingerprintProfilesModal :show="showTLSFingerprintProfiles" @close="handleTLSFingerprintProfilesClosed" />
    <TotpStepUpDialog :controller="accountExportStepUp" />
  </AppLayout>
</template>

<script setup lang="ts">
import { loadInitialAccountFilterState, saveAccountFilterState } from "../accountFilterState"
import { ref, reactive, computed, onMounted, onUnmounted, toRaw, watch } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { createManualRefreshTracker } from '../composables/manualRefreshTracker'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/core/stores/appStore'
import { useAuthStore } from '@/features/auth'
import { useAccountDetail } from '../composables/useAccountDetail'
import * as accountQueries from '@/features/admin-accounts/data/datasources/adminAccountQueries'
import * as accountActions from '@/features/admin-accounts/data/datasources/adminAccountActions'
import { getAllWithCount } from '@/features/admin-proxies/data/datasources/adminProxiesDatasource'
import { getAll as getAllGroups } from '@/features/admin-groups/data/datasources/adminGroupQueries'
import { useTableLoader } from '@/common/composables/useTableLoader'
import { useSwipeSelect, type SwipeSelectVirtualContext } from '@/common/composables/useSwipeSelect'
import { useTableSelection } from '@/common/composables/useTableSelection'
import { accountMatchesFilters, fetchAllAccountIds } from '@/features/admin-accounts/presentation/composables/accountSelection'
import {
  ACCOUNT_SORT_STORAGE_KEY,
  loadInitialAccountSortState,
  type AccountSortOrder,
  type AccountSortState
} from '@/features/admin-accounts/presentation/accountSortState'
import { useStepUp, isStepUpBlocked, isStepUpCancelled, stepUpBlockReason } from '@/common/composables/useStepUp'
import TotpStepUpDialog from '@/features/auth/totpStepUpDialog'
import AppLayout from '@/common/widgets/layout/AppLayout.vue'
import type DataTable from '@/common/widgets/data/DataTable.vue'
import ConfirmDialog from '@/common/widgets/feedback/ConfirmDialog.vue'
import { CreateAccountModal, EditAccountModal, BulkEditAccountModal, SyncFromCrsModal, TempUnschedStatusModal } from '@/features/admin-accounts/presentation/widgets'
import AccountsTableView from '@/features/admin-accounts/presentation/widgets/AccountsTableView.vue'
import UpstreamModelSyncResultsDialog from '@/features/admin-accounts/presentation/widgets/UpstreamModelSyncResultsDialog.vue'
import { useAccountUpstreamModelSync } from '@/features/admin-accounts/presentation/composables/useAccountUpstreamModelSync'
import AccountActionMenu from '@/features/admin-accounts/presentation/widgets/AccountActionMenu.vue'
import ImportDataModal from '@/features/admin-accounts/presentation/widgets/ImportDataDialog.vue'
import ReAuthAccountModal from '@/features/admin-accounts/presentation/widgets/AdminReAuthAccountDialog.vue'
import AccountTestModal from '@/features/admin-accounts/presentation/widgets/AdminAccountTestDialog.vue'
import AccountStatsModal from '@/features/admin-accounts/presentation/widgets/AdminAccountStatsDialog.vue'
import ScheduledTestsPanel from '@/features/admin-accounts/presentation/widgets/ScheduledTestsPanel.vue'
import type { SelectOption } from '@/common/widgets/forms/Select.vue'
import ErrorPassthroughRulesModal from '@/features/admin-settings/presentation/widgets/ErrorPassthroughRulesDialog.vue'
import TLSFingerprintProfilesModal from '@/features/admin-settings/presentation/widgets/TLSFingerprintProfilesDialog.vue'
import { buildGrokUsageRefreshKey, buildAccountUsageRefreshKey } from '@/core/utils/accountUsageRefresh'
import { getFloatingPanelPosition } from '@/core/utils/floatingPanel'
import { useAccountsUpstreamBilling } from '@/features/admin-accounts/presentation/composables/useAccountsUpstreamBilling'
import { useAccountTablePresentation } from '@/features/admin-accounts/presentation/composables/useAccountTablePresentation'
import AccountInspectorDrawer from '../widgets/AccountInspectorDrawer.vue'
import { useAccountRefreshPreferences } from '../composables/useAccountRefreshPreferences'
import { useAccountStatusSummary } from '../composables/useAccountStatusSummary'
import { useAccountColumnPreferences } from '@/features/admin-accounts/presentation/composables/useAccountColumnPreferences'
import { provideAccountUsageCache } from '../composables/useAccountUsageCache'
import { useAccountTodayStats } from '@/features/admin-accounts/presentation/composables/useAccountTodayStats'
import { useAccountsOpenAIUsagePush, type OpenAIUsageLiveTransport } from '@/features/admin-accounts/presentation/composables/useAccountsOpenAIUsagePush'
import type { AccountTableViewContext } from '@/features/admin-accounts/presentation/accountTableViewContext'
import { buildAccountQueryFiltersFromState, mergeRuntimeFields } from '@/features/admin-accounts/presentation/accountListTransforms'
import { extractApiErrorMessage } from '@/core/utils/apiError'
import type { Account, AccountListItem, AccountPlatform, AccountType, Proxy as AccountProxy, AdminGroup } from '@/types'
import type { OpenAIQuotaUsage } from '@/features/admin-accounts/data/dtos/openAIQuotaDtos'
import type { ClaudeModel } from '@/features/admin-accounts/data/dtos/adminAccountDtos'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
provideAccountUsageCache(() => authStore.user?.id)

import { defineAsyncComponent } from 'vue'
const AccountGroupCanvas = defineAsyncComponent(() => import('../widgets/AccountGroupCanvas.vue'))
const CanvasGroupEditors = defineAsyncComponent(() => import('@/features/admin-groups/GroupEditorHost.vue'))
const showCanvas = ref(false)
const canvas = ref<InstanceType<typeof AccountGroupCanvas>>()
const canvasGroups = ref<InstanceType<typeof CanvasGroupEditors>>()
async function editCanvasNode(kind: 'account' | 'group', id: number) {
  try {
    if (kind === 'group') await canvasGroups.value?.openEdit(id)
    else await openAccountDetail({ id }, account => { edAcc.value = account; showEdit.value = true })
  } catch (error) { appStore.showError(extractApiErrorMessage(error, t('common.error'))) }
}
async function refreshCanvasGroup(id?: number) {
  canvas.value?.refreshed('group', id ? [id] : [])
  try { groups.value = await getAllGroups() } catch (error) { appStore.showError(extractApiErrorMessage(error, t('common.error'))) }
}
const proxies = ref<AccountProxy[]>([])
const groups = ref<AdminGroup[]>([])
const accountTableRef = ref<HTMLElement | null>(null)
const dataTableRef = ref<InstanceType<typeof DataTable> | null>(null)
type AccountBulkEditTarget =
  | {
      mode: 'selected'
      accountIds: number[]
      selectedPlatforms: AccountPlatform[]
      selectedTypes: AccountType[]
    }
  | {
      mode: 'filtered'
      filters: ReturnType<typeof buildBulkEditFilterSnapshot>
      previewCount: number
      selectedPlatforms: AccountPlatform[]
      selectedTypes: AccountType[]
    }
const selPlatforms = computed<AccountPlatform[]>(() => {
  const platforms = new Set(
    accounts.value
      .filter(a => isSelected(a.id))
      .map(a => a.platform)
  )
  return [...platforms]
})
const selTypes = computed<AccountType[]>(() => {
  const types = new Set(
    accounts.value
      .filter(a => isSelected(a.id))
      .map(a => a.type)
  )
  return [...types]
})
const showCreate = ref(false)
const showEdit = ref(false)
const showSync = ref(false)
const showImportData = ref(false)
const showExportDataDialog = ref(false)
const includeProxyOnExport = ref(true)
const showBulkEdit = ref(false)

// Apply the latest successful refresh even when overlapping requests finish out of order.
let proxiesLoadSeq = 0
let proxiesAppliedSeq = 0
const loadProxies = async (): Promise<void> => {
  const seq = ++proxiesLoadSeq
  try {
    const list: AccountProxy[] = await getAllWithCount()
    if (seq > proxiesAppliedSeq) {
      proxiesAppliedSeq = seq
      proxies.value = list
    }
  } catch (error: unknown) {
    console.error('Failed to load proxies:', error)
  }
}
watch([showCreate, showEdit, showBulkEdit], (open: boolean[], wasOpen: boolean[] | undefined) => {
  if (open.some((isOpen: boolean, i: number) => isOpen && !wasOpen?.[i])) void loadProxies()
})
// Batch creation can partially succeed and keep the dialog open for the
// remaining items, so refresh counts on every successful creation too.
const handleAccountsCreated = (ids: number[] = []): void => {
  canvas.value?.refreshed('account', ids)
  void reload()
  void loadProxies()
}

const bulkEditTarget = ref<AccountBulkEditTarget | null>(null)
const showTempUnsched = ref(false)
const showDeleteDialog = ref(false)
const showCreateShadowDialog = ref(false)
const showReAuth = ref(false)
const showTest = ref(false)
const showStats = ref(false)
const showErrorPassthrough = ref(false)
const showTLSFingerprintProfiles = ref(false)
const edAcc = ref<Account | null>(null)
const tempUnschedAcc = ref<Account | null>(null)
const deletingAcc = ref<Account | null>(null)
const creatingShadowAcc = ref<Account | null>(null)
const reAuthAcc = ref<Account | null>(null)
const testingAcc = ref<Account | null>(null)
const statsAcc = ref<Account | null>(null)
const showSchedulePanel = ref(false)
const scheduleAcc = ref<Account | null>(null)
const scheduleModelOptions = ref<SelectOption[]>([])
const togglingSchedulable = ref<number | null>(null)
const menu = reactive<{show:boolean, acc:Account|null, anchorRect:DOMRect|null}>({ show: false, acc: null, anchorRect: null })
const exportingData = ref(false)
const {
  probingUpstreamBilling,
  queryingUpstreamQuota,
  upstreamQuotaResults,
  upstreamQuotaErrors,
  bulkQueryingUpstreamQuota,
  bulkQueryingOpenAIQuota,
    bulkResettingOpenAIQuota,
  bulkOpenAIQuotaResults,
  upstreamBillingFeedback,
  upstreamQuotaFeedback,
  upstreamBillingProbeGloballyEnabled,
  upstreamBillingNow,
  upstreamBillingRateETag,
  registerQuotaHydrationWatch,
  invalidateUpstreamQuotaState,
  refreshUpstreamBillingRates,
  handleProbeUpstreamBilling,
  handleQueryUpstreamQuota,
  handleBulkProbeUpstreamBilling,
  handleBulkQueryUpstreamQuota,
  handleBulkQueryOpenAIQuota,
    handleBulkResetOpenAIQuota,
  disposeUpstreamBilling
} = useAccountsUpstreamBilling({
  currentAdminID: () => authStore.user?.id ?? null,
  getAccounts: () => accounts.value,
  setAccounts: nextAccounts => { accounts.value = nextAccounts },
  getSelectedAccountIDs: () => selIds.value,
  getPagination: () => pagination,
  getParams: () => params as Record<string, unknown>,
  getSortState: () => sortState,
  isLoading: () => loading.value,
  isAnyModalOpen: () => isAnyModalOpen.value,
  isActionMenuOpen: () => menu.show,
  isToolsDropdownOpen: () => showAccountToolsDropdown.value,
  isAutoRefreshDropdownOpen: () => showAutoRefreshDropdown.value,
  syncAccountListDerivedParams: () => syncAccountListDerivedParams(),
  loadAccounts: options => load(options),
  syncAccountRefs: account => syncAccountRefs(account),
  patchAccountInList: account => patchAccountInList(account),
  showError: message => appStore.showError(message),
  showSuccess: message => appStore.showSuccess(message),
  showProgress: message => appStore.showToast('info', message),
    hideProgress: toastID => appStore.hideToast(toastID),
    clearSelection: () => clearSelection()
})

// Account tools dropdown
const showAccountToolsDropdown = ref(false)
const accountToolsDropdownRef = ref<HTMLElement | null>(null)
const accountToolsTriggerRef = ref<HTMLElement | null>(null)
const accountToolsDropdownPosition = reactive({
  top: null as number | null,
  bottom: null as number | null,
  left: 16,
  width: 320,
  maxHeight: 0
})
const accountToolsDropdownStyle = computed(() => ({
  top: accountToolsDropdownPosition.top == null ? 'auto' : `${accountToolsDropdownPosition.top}px`,
  bottom: accountToolsDropdownPosition.bottom == null ? 'auto' : `${accountToolsDropdownPosition.bottom}px`,
  left: `${accountToolsDropdownPosition.left}px`,
  width: `${accountToolsDropdownPosition.width}px`
}))
const {
  rowDensity, estimateRowHeight, activeViewPreset, applyViewPreset, setRowDensity, resetColumnPreferences,
  hiddenColumns,
  loadSavedColumns,
  toggleColumn,
  isColumnVisible,
  shouldIncludeSchedulerScore,
  syncAccountListDerivedParams
} = useAccountColumnPreferences({
  getParams: () => params as Record<string, unknown>,
  refreshTodayStats: () => refreshTodayStatsBatch(),
  reloadAccounts: () => load()
})

const sortState = reactive<AccountSortState>(loadInitialAccountSortState())

// Auto refresh settings
const showAutoRefreshDropdown = ref(false)
const autoRefreshDropdownRef = ref<HTMLElement | null>(null)
const { autoRefreshIntervals, autoRefreshEnabled, autoRefreshIntervalSeconds,
  loadSavedAutoRefresh, saveAutoRefreshToStorage } = useAccountRefreshPreferences()
const autoRefreshCountdown = ref(0)
const autoRefreshETag = ref<string | null>(null)
const autoRefreshFetching = ref(false)
const AUTO_REFRESH_SILENT_WINDOW_MS = 15000
const autoRefreshSilentUntil = ref(0)
const hasPendingListSync = ref(false)
const usageManualRefreshToken = ref(0)

const {
  todayStatsByAccountId,
  todayStatsLoading,
  todayStatsError,
  pendingTodayStatsRefresh,
  refreshTodayStatsBatch
} = useAccountTodayStats({
  getAccounts: () => accounts.value,
  shouldSkip: () => hiddenColumns.has('today_stats') && hiddenColumns.has('usage')
})

if (typeof window !== 'undefined') {
  loadSavedColumns()
  loadSavedAutoRefresh()
}

const setAutoRefreshEnabled = (enabled: boolean) => {
  autoRefreshEnabled.value = enabled
  saveAutoRefreshToStorage()
  if (enabled) {
    autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
    resumeAutoRefresh()
  } else {
    pauseAutoRefresh()
    autoRefreshCountdown.value = 0
  }
}

const setAutoRefreshInterval = (seconds: (typeof autoRefreshIntervals)[number]) => {
  autoRefreshIntervalSeconds.value = seconds
  saveAutoRefreshToStorage()
  if (autoRefreshEnabled.value) {
    autoRefreshCountdown.value = seconds
  }
}

let listGeneration = 0
const resetAutoRefreshCache = () => {
  listGeneration++
  autoRefreshETag.value = null
  upstreamBillingRateETag.value = null
}

const { statusSummary, statusSummaryLoading, refreshStatusSummary } = useAccountStatusSummary({
  getParams: () => params
})
const {
  items: accounts,
  loading,
  params,
  pagination,
  load: baseLoad,
  reload: baseReload,
  debouncedReload: baseDebouncedReload,
  handlePageChange: baseHandlePageChange,
  handlePageSizeChange: baseHandlePageSizeChange
} = useTableLoader<AccountListItem, any>({
  fetchFn: (page, pageSize, filters, options) => {
    // The debounced reload can start after a poll for the previous page.
    resetAutoRefreshCache()
    void refreshStatusSummary()
    return accountQueries.list(page, pageSize, filters, options)
  },
  initialParams: {
    ...loadInitialAccountFilterState(),
    lite: '1',
    type: '',
    oauth_quota: '',
    plan_type: '',
    excel_bps: '',
    privacy_mode: '',
    group: '',
    search: '',
    include_scheduler_score: shouldIncludeSchedulerScore() ? '1' : '0',
    sort_by: sortState.sort_by,
    sort_order: sortState.sort_order
  }
})

const liveOpenAIQuotaResults = reactive(new Map<number, OpenAIQuotaUsage>())
const liveOpenAIQuotaTransports = reactive(new Map<number, OpenAIUsageLiveTransport>())

useAccountsOpenAIUsagePush({
  getAccounts: () => accounts.value,
  onQuota: (accountID, quota) => {
    liveOpenAIQuotaResults.set(accountID, quota)
    upstreamBillingNow.value = Date.now()
  },
  onTransport: (accountID, transport) => {
    liveOpenAIQuotaTransports.set(accountID, transport)
  },
  onStopped: (accountID) => {
    liveOpenAIQuotaResults.delete(accountID)
    liveOpenAIQuotaTransports.delete(accountID)
  }
})

registerQuotaHydrationWatch(accounts)

const {
  selectedSet,
  selectedIds: selIds,
  allVisibleSelected,
  isSelected,
  setSelectedIds,
  select,
  deselect,
  toggle: toggleSel,
  clear: clearSelectedIds,
  removeMany: removeSelectedAccounts,
  toggleVisible,
  selectVisible: selectCurrentPage,
  batchUpdate
} = useTableSelection<Account>({
  rows: accounts,
  getId: (account) => account.id
})

const selectingAllResults = ref(false)
const selectedAllResultIDs = ref<Set<number> | null>(null)
const selectionRequestVersion = ref(0)
const allResultsSelected = computed(() => {
  const snapshot = selectedAllResultIDs.value
  if (!snapshot || snapshot.size === 0 || snapshot.size !== selectedSet.value.size) return false
  return Array.from(snapshot).every(id => selectedSet.value.has(id))
})

const clearSelection = () => {
  selectionRequestVersion.value++
  selectingAllResults.value = false
  selectedAllResultIDs.value = null
  clearSelectedIds()
}

const selectPage = () => {
  selectCurrentPage()
}

const swipeVirtualContext: SwipeSelectVirtualContext = {
  getVirtualizer: () => dataTableRef.value?.virtualizer ?? null,
  getSortedData: () => dataTableRef.value?.sortedData ?? accounts.value,
  getRowId: (row: any) => row.id,
}

useSwipeSelect(accountTableRef, {
  isSelected,
  select,
  deselect,
  batchUpdate
}, swipeVirtualContext)

type AccountLoadOptions = {
  refreshTodayStats?: boolean
}

const load = async (options: AccountLoadOptions = {}) => {
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  pendingTodayStatsRefresh.value = false
  await baseLoad()
  if (options.refreshTodayStats !== false) await refreshTodayStatsBatch()
}

const reload = async () => {
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  pendingTodayStatsRefresh.value = false
  await baseReload()
  await refreshTodayStatsBatch()
}

const {
  pause: pauseUpstreamBillingRateRefresh,
  resume: resumeUpstreamBillingRateRefresh
} = useIntervalFn(
  () => { void refreshUpstreamBillingRates() },
  5 * 60_000,
  { immediate: false }
)

const debouncedReload = () => {
  saveAccountFilterState({ platform: params.platform, status: params.status })
  clearSelection()
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  pendingTodayStatsRefresh.value = true
  resetAutoRefreshCache()
  baseDebouncedReload()
}

const handlePageChange = (page: number) => {
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  pendingTodayStatsRefresh.value = true
  baseHandlePageChange(page)
}

const handlePageSizeChange = (size: number) => {
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  pendingTodayStatsRefresh.value = true
  baseHandlePageSizeChange(size)
}

const handleSort = (key: string, order: AccountSortOrder) => {
  sortState.sort_by = key
  sortState.sort_order = order
  const requestParams = params as any
  requestParams.sort_by = key
  requestParams.sort_order = order
  syncAccountListDerivedParams()
  pagination.page = 1
  hasPendingListSync.value = false
  pendingTodayStatsRefresh.value = true
  load()
}

watch(loading, (isLoading, wasLoading) => {
  if (wasLoading && !isLoading) {
    upstreamBillingNow.value = Date.now()
  }
  if (wasLoading && !isLoading && pendingTodayStatsRefresh.value) {
    pendingTodayStatsRefresh.value = false
    refreshTodayStatsBatch().catch((error) => {
      console.error('Failed to refresh account today stats after table load:', error)
    })
  }
})

const isAnyModalOpen = computed(() => {
  return (
    inspectorAccount.value !== null ||
    showCreate.value ||
    showEdit.value ||
    showSync.value ||
    showImportData.value ||
    showExportDataDialog.value ||
    showBulkEdit.value ||
    showTempUnsched.value ||
    showDeleteDialog.value ||
    showReAuth.value ||
    showTest.value ||
    showStats.value ||
    showSchedulePanel.value ||
    showErrorPassthrough.value ||
    showTLSFingerprintProfiles.value
  )
})

const enterAutoRefreshSilentWindow = () => {
  autoRefreshSilentUntil.value = Date.now() + AUTO_REFRESH_SILENT_WINDOW_MS
  autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
}

const inAutoRefreshSilentWindow = () => {
  return Date.now() < autoRefreshSilentUntil.value
}

const shouldReplaceAutoRefreshRow = (current: Account, next: Account) => {
  return (
    current.updated_at !== next.updated_at ||
    current.current_concurrency !== next.current_concurrency ||
    current.session_id_growth_per_minute !== next.session_id_growth_per_minute ||
    current.current_window_cost !== next.current_window_cost ||
    current.active_sessions !== next.active_sessions ||
    JSON.stringify(current.cpa_capacity) !== JSON.stringify(next.cpa_capacity) ||
    current.hourly_usage?.total_requests !== next.hourly_usage?.total_requests ||
    current.hourly_usage?.avg_first_token_ms !== next.hourly_usage?.avg_first_token_ms ||
    current.hourly_usage?.success_rate !== next.hourly_usage?.success_rate ||
    current.hourly_usage?.error_4xx !== next.hourly_usage?.error_4xx ||
    current.hourly_usage?.error_5xx !== next.hourly_usage?.error_5xx ||
    current.schedulable !== next.schedulable ||
    current.status !== next.status ||
    current.rate_limit_reset_at !== next.rate_limit_reset_at ||
    current.overload_until !== next.overload_until ||
    current.temp_unschedulable_until !== next.temp_unschedulable_until ||
    current.stream_degraded !== next.stream_degraded ||
    current.stream_degradation_level !== next.stream_degradation_level ||
    current.stream_next_probe_at !== next.stream_next_probe_at ||
    buildAccountUsageRefreshKey(current) !== buildAccountUsageRefreshKey(next) ||
    buildGrokUsageRefreshKey(current) !== buildGrokUsageRefreshKey(next)
  )
}

const syncAccountRefs = (nextAccount: Account) => {
  if (reAuthAcc.value?.id === nextAccount.id) reAuthAcc.value = nextAccount
  if (tempUnschedAcc.value?.id === nextAccount.id) tempUnschedAcc.value = nextAccount
  if (deletingAcc.value?.id === nextAccount.id) deletingAcc.value = nextAccount
  if (menu.acc?.id === nextAccount.id) menu.acc = nextAccount
}

const mergeAccountsIncrementally = (nextRows: Account[]) => {
  const currentRows = accounts.value
  const currentByID = new Map(currentRows.map(row => [row.id, row]))
  let changed = nextRows.length !== currentRows.length
  const mergedRows = nextRows.map((nextRow) => {
    const currentRow = currentByID.get(nextRow.id)
    if (!currentRow) {
      changed = true
      return nextRow
    }
    if (shouldReplaceAutoRefreshRow(currentRow, nextRow)) {
      changed = true
      syncAccountRefs(nextRow)
      return nextRow
    }
    return currentRow
  })
  if (!changed) {
    for (let i = 0; i < mergedRows.length; i += 1) {
      if (mergedRows[i].id !== currentRows[i]?.id) {
        changed = true
        break
      }
    }
  }
  if (changed) {
    accounts.value = mergedRows
  }
}

const refreshAccountsIncrementally = async () => {
  if (autoRefreshFetching.value) return
  syncAccountListDerivedParams()
  autoRefreshFetching.value = true
  const generation = listGeneration
  try {
    const result = await accountQueries.listWithEtag(
      pagination.page,
      pagination.page_size,
      toRaw(params),
      { etag: autoRefreshETag.value }
    )

    if (generation !== listGeneration) return
    if (!result.notModified || result.etag) autoRefreshETag.value = result.etag
    if (!result.notModified && result.data) {
      void refreshStatusSummary()
      pagination.total = result.data.total || 0
      pagination.pages = result.data.pages || 0
      mergeAccountsIncrementally(result.data.items || [])
      hasPendingListSync.value = false
    }
    upstreamBillingNow.value = Date.now()

    await refreshTodayStatsBatch()
  } catch (error) {
    console.error('Auto refresh failed:', error)
  } finally {
    autoRefreshFetching.value = false
  }
}

const handleManualRefresh = async () => {
  await Promise.all([load(), loadUpstreamBillingProbeGlobalState()])
  // Force usage cells to refetch /usage on explicit user refresh.
  usageManualRefreshToken.value += 1
}

const loadUpstreamBillingProbeGlobalState = async () => {
  try {
    const settings = await accountQueries.getUpstreamBillingProbeSettings()
    upstreamBillingProbeGloballyEnabled.value = settings.enabled
  } catch (error) {
    console.error('Failed to load upstream billing probe settings:', error)
  }
}

const closeAccountToolsDropdown = () => {
  showAccountToolsDropdown.value = false
}

const updateAccountToolsDropdownPosition = () => {
  const trigger = accountToolsTriggerRef.value
  if (!trigger) return

  const position = getFloatingPanelPosition(
    trigger.getBoundingClientRect(),
    document.documentElement.clientWidth || window.innerWidth,
    window.innerHeight
  )
  Object.assign(accountToolsDropdownPosition, position)
}

const toggleAccountToolsDropdown = () => {
  const nextVisible = !showAccountToolsDropdown.value
  showAutoRefreshDropdown.value = false
  if (nextVisible) updateAccountToolsDropdownPosition()
  showAccountToolsDropdown.value = nextVisible
}

const openSyncFromCrs = () => {
  closeAccountToolsDropdown()
  showSync.value = true
}

const openImportData = () => {
  closeAccountToolsDropdown()
  showImportData.value = true
}

const openExportDataDialogFromMenu = () => {
  closeAccountToolsDropdown()
  openExportDataDialog()
}

const openErrorPassthrough = () => {
  closeAccountToolsDropdown()
  showErrorPassthrough.value = true
}

const openTLSFingerprintProfiles = () => {
  closeAccountToolsDropdown()
  showTLSFingerprintProfiles.value = true
}

const handleSyncCompleted = () => {
  invalidateUpstreamQuotaState()
  showSync.value = false
  reload()
}

const handleTLSFingerprintProfilesClosed = () => {
  // A profile can change the outbound TLS identity without changing the account row.
  invalidateUpstreamQuotaState()
  showTLSFingerprintProfiles.value = false
}

const syncPendingListChanges = async () => {
  hasPendingListSync.value = false
  await load()
  // Keep behavior consistent with manual refresh.
  usageManualRefreshToken.value += 1
}

const { pause: pauseAutoRefresh, resume: resumeAutoRefresh } = useIntervalFn(
  async () => {
    if (!autoRefreshEnabled.value) return
    if (document.hidden) return
    if (loading.value || autoRefreshFetching.value) return
    if (isAnyModalOpen.value) return
    if (menu.show || showAccountToolsDropdown.value || showAutoRefreshDropdown.value) return
    if (inAutoRefreshSilentWindow()) {
      autoRefreshCountdown.value = Math.max(
        0,
        Math.ceil((autoRefreshSilentUntil.value - Date.now()) / 1000)
      )
      return
    }

    if (autoRefreshCountdown.value <= 0) {
      autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
      await refreshAccountsIncrementally()
      return
    }

    autoRefreshCountdown.value -= 1
  },
  1000,
  { immediate: false }
)

const {
  accountDisplayEmail,
  accountHomepageUrl,
  getAccountPlanType,
  getOpenAIAuthMode,
  getAntigravityTierLabel,
  getAntigravityTierClass,
  getOpenAICompactMeta,
  getOpenAICompactTitle,
  autoRefreshIntervalLabel,
  getSchedulerScoreRows,
  formatSchedulerScoreGroup,
  formatSchedulerScore,
  formatStickySchedulerScore,
  formatExpiresAt,
  isExpired,
  proxyExpiryBadge,
  proxyExpiryText,
  toggleableColumns,
  cols
} = useAccountTablePresentation(hiddenColumns)

const openAccountDetail = useAccountDetail(error =>
  appStore.showError(extractApiErrorMessage(error, t('common.error')))
)
const handleEdit = (row: AccountListItem) => openAccountDetail(row, detail => {
  edAcc.value = detail
  showEdit.value = true
})
const openMenu = (a: Account, e: MouseEvent) => {
  menu.acc = a
  const target = e.currentTarget as HTMLElement | null
  menu.anchorRect = target?.getBoundingClientRect() ?? new DOMRect(e.clientX, e.clientY, 0, 0)
  menu.show = true
}
const toggleSelectAllVisible = (event: Event) => {
  const target = event.target as HTMLInputElement
  toggleVisible(target.checked)
}
const handleBulkDelete = async () => {
  const accountIDs = [...selIds.value]
  if (!confirm(t('admin.accounts.bulkDeleteConfirm', { count: accountIDs.length }))) return
  try {
    const result = await accountActions.batchDelete(accountIDs)
    const successIDs = result.success_ids ?? []
    successIDs.forEach(id => invalidateUpstreamQuotaState(id))
    if (result.failed > 0) {
      appStore.showError(t('admin.accounts.bulkDeletePartial', { success: result.success, failed: result.failed }))
      selectedAllResultIDs.value = null
      setSelectedIds(result.failed_ids?.length ? result.failed_ids : accountIDs)
    } else {
      appStore.showSuccess(t('admin.accounts.bulkDeleteSuccess', { count: result.success }))
      clearSelection()
    }
    await reload()
  } catch (error) {
    console.error('Failed to bulk delete accounts:', error)
    appStore.showError(t('admin.accounts.bulkDeleteFailed'))
  }
}
const handleBulkResetStatus = async () => {
  if (!confirm(t('common.confirm'))) return
  try {
    const result = await accountActions.batchClearError(selIds.value)
    if (result.failed > 0) {
      appStore.showError(t('admin.accounts.bulkActions.partialSuccess', { success: result.success, failed: result.failed }))
    } else {
      appStore.showSuccess(t('admin.accounts.bulkActions.resetStatusSuccess', { count: result.success }))
      clearSelection()
    }
    reload()
  } catch (error) {
    console.error('Failed to bulk reset status:', error)
    appStore.showError(String(error))
  }
}
const { syncingUpstreamModels, showModelSyncResults, modelSyncResults, modelSyncCompleted, modelSyncTotal, syncAccountModels } = useAccountUpstreamModelSync(results => {
  setSelectedIds(results.filter(result => result.status !== 'success').map(result => result.account_id))
  reload()
})
const handleBulkSyncUpstreamModels = () => syncAccountModels([...selIds.value])

const handleBulkRefreshToken = async () => {
  if (!confirm(t('common.confirm'))) return
  const accountIds = [...selIds.value]
  try {
    const result = await accountActions.batchRefresh(accountIds)
    if (result.failed > 0) {
      appStore.showError(t('admin.accounts.bulkActions.partialSuccess', { success: result.success, failed: result.failed }))
      const failedIds = result.errors?.map((error) => error.account_id) ?? result.failed_ids ?? []
      setSelectedIds(failedIds.length > 0 ? failedIds : accountIds)
    } else {
      appStore.showSuccess(t('admin.accounts.bulkActions.refreshTokenSuccess', { count: result.success }))
      clearSelection()
    }
    reload()
  } catch (error) {
    console.error('Failed to bulk refresh token:', error)
    appStore.showError(String(error))
  }
}

const updateSchedulableInList = (accountIds: number[], schedulable: boolean) => {
  if (accountIds.length === 0) return
  const idSet = new Set(accountIds)
  if (inspectorAccount.value && idSet.has(inspectorAccount.value.id)) inspectorAccount.value.schedulable = schedulable
  void refreshStatusSummary()
  accounts.value = accounts.value.map((account) => (idSet.has(account.id) ? { ...account, schedulable } : account))
}
const normalizeBulkSchedulableResult = (
  result: {
    success?: number
    failed?: number
    success_ids?: number[]
    failed_ids?: number[]
    results?: Array<{ account_id: number; success: boolean }>
  },
  accountIds: number[]
) => {
  const responseSuccessIds = Array.isArray(result.success_ids) ? result.success_ids : []
  const responseFailedIds = Array.isArray(result.failed_ids) ? result.failed_ids : []
  if (responseSuccessIds.length > 0 || responseFailedIds.length > 0) {
    return {
      successIds: responseSuccessIds,
      failedIds: responseFailedIds,
      successCount: typeof result.success === 'number' ? result.success : responseSuccessIds.length,
      failedCount: typeof result.failed === 'number' ? result.failed : responseFailedIds.length,
      hasIds: true,
      hasCounts: true
    }
  }

  const results = Array.isArray(result.results) ? result.results : []
  if (results.length > 0) {
    const successIds = results.filter(item => item.success).map(item => item.account_id)
    const failedIds = results.filter(item => !item.success).map(item => item.account_id)
    return {
      successIds,
      failedIds,
      successCount: typeof result.success === 'number' ? result.success : successIds.length,
      failedCount: typeof result.failed === 'number' ? result.failed : failedIds.length,
      hasIds: true,
      hasCounts: true
    }
  }

  const hasExplicitCounts = typeof result.success === 'number' || typeof result.failed === 'number'
  const successCount = typeof result.success === 'number' ? result.success : 0
  const failedCount = typeof result.failed === 'number' ? result.failed : 0
  if (hasExplicitCounts && failedCount === 0 && successCount === accountIds.length && accountIds.length > 0) {
    return {
      successIds: accountIds,
      failedIds: [],
      successCount,
      failedCount,
      hasIds: true,
      hasCounts: true
    }
  }

  return {
    successIds: [],
    failedIds: [],
    successCount,
    failedCount,
    hasIds: false,
    hasCounts: hasExplicitCounts
  }
}
const handleBulkToggleSchedulable = async (schedulable: boolean) => {
  const accountIds = [...selIds.value]
  try {
    const result = await accountActions.bulkUpdate(accountIds, { schedulable })
    const { successIds, failedIds, successCount, failedCount, hasIds, hasCounts } = normalizeBulkSchedulableResult(result, accountIds)
    if (!hasIds && !hasCounts) {
      appStore.showError(t('admin.accounts.bulkSchedulableResultUnknown'))
      setSelectedIds(accountIds)
      load().catch((error) => {
        console.error('Failed to refresh accounts:', error)
      })
      return
    }
    if (successIds.length > 0) {
      updateSchedulableInList(successIds, schedulable)
    }
    if (successCount > 0 && failedCount === 0) {
      const message = schedulable
        ? t('admin.accounts.bulkSchedulableEnabled', { count: successCount })
        : t('admin.accounts.bulkSchedulableDisabled', { count: successCount })
      appStore.showSuccess(message)
    }
    if (failedCount > 0) {
      const message = hasCounts || hasIds
        ? t('admin.accounts.bulkSchedulablePartial', { success: successCount, failed: failedCount })
        : t('admin.accounts.bulkSchedulableResultUnknown')
      appStore.showError(message)
      setSelectedIds(failedIds.length > 0 ? failedIds : accountIds)
    } else {
      if (hasIds) clearSelection()
      else setSelectedIds(accountIds)
    }
  } catch (error) {
    console.error('Failed to bulk toggle schedulable:', error)
    appStore.showError(t('common.error'))
  }
}
const buildBulkEditFilterSnapshot = () => {
  const rawParams = toRaw(params) as Record<string, unknown>
  const sortOrder: AccountSortOrder = rawParams.sort_order === 'desc' ? 'desc' : 'asc'
  const excelBps: '' | 'enabled' | 'disabled' = rawParams.excel_bps === 'enabled' || rawParams.excel_bps === 'disabled'
    ? rawParams.excel_bps
    : ''
  return {
    platform: typeof rawParams.platform === 'string' ? rawParams.platform : '',
    type: typeof rawParams.type === 'string' ? rawParams.type : '',
    status: typeof rawParams.status === 'string' ? rawParams.status : '',
    oauth_quota: typeof rawParams.oauth_quota === 'string' ? rawParams.oauth_quota : '',
    plan_type: typeof rawParams.plan_type === 'string' ? rawParams.plan_type : '',
    excel_bps: excelBps,
    group: typeof rawParams.group === 'string' ? rawParams.group : '',
    search: typeof rawParams.search === 'string' ? rawParams.search : '',
    privacy_mode: typeof rawParams.privacy_mode === 'string' ? rawParams.privacy_mode : '',
    sort_by: typeof rawParams.sort_by === 'string' ? rawParams.sort_by : '',
    sort_order: sortOrder
  }
}

const handleSelectAllResults = async () => {
  if (selectingAllResults.value || pagination.total === 0) return

  const requestVersion = ++selectionRequestVersion.value
  const filters = buildBulkEditFilterSnapshot()
  selectingAllResults.value = true
  try {
    const ids = await fetchAllAccountIds(
      (page, pageSize, requestFilters) => accountQueries.list(
        page,
        pageSize,
        requestFilters as Parameters<typeof accountQueries.list>[2],
      ),
      filters,
    )
    if (requestVersion !== selectionRequestVersion.value) return
    setSelectedIds(ids)
    selectedAllResultIDs.value = new Set(ids)
  } catch (error) {
    if (requestVersion !== selectionRequestVersion.value) return
    console.error('Failed to select all account results:', error)
    appStore.showError(t('admin.accounts.bulkActions.selectAllFailed'))
  } finally {
    if (requestVersion === selectionRequestVersion.value) {
      selectingAllResults.value = false
    }
  }
}

const collectSelectionMetadata = (rows: Account[]) => {
  const selectedPlatforms = Array.from(new Set(rows.map(account => account.platform)))
  const selectedTypes = Array.from(new Set(rows.map(account => account.type)))
  return { selectedPlatforms, selectedTypes }
}

const openBulkEditSelected = () => {
  bulkEditTarget.value = {
    mode: 'selected',
    accountIds: [...selIds.value],
    selectedPlatforms: [...selPlatforms.value],
    selectedTypes: [...selTypes.value]
  }
  showBulkEdit.value = true
}

const openBulkEditFiltered = async () => {
  const filters = buildBulkEditFilterSnapshot()
  const preview = await accountQueries.list(1, 100, filters)
  const { selectedPlatforms, selectedTypes } = collectSelectionMetadata(preview.items)
  bulkEditTarget.value = {
    mode: 'filtered',
    filters,
    previewCount: preview.total,
    selectedPlatforms,
    selectedTypes
  }
  showBulkEdit.value = true
}

const handleBulkUpdated = () => {
  invalidateUpstreamQuotaState()
  showBulkEdit.value = false
  bulkEditTarget.value = null
  clearSelection()
  reload()
}
const handleDataImported = () => {
  invalidateUpstreamQuotaState()
  showImportData.value = false
  reload()
}
const buildAccountQueryFilters = () => buildAccountQueryFiltersFromState(toRaw(params), sortState)

const syncPaginationAfterLocalRemoval = () => {
  const nextTotal = Math.max(0, pagination.total - 1)
  pagination.total = nextTotal
  pagination.pages = nextTotal > 0 ? Math.ceil(nextTotal / pagination.page_size) : 0

  const maxPage = Math.max(1, pagination.pages || 1)

  if (pagination.page > maxPage) {
    pagination.page = maxPage
  }
  // 行被本地移除后不立刻全量补页，改为提示用户手动同步。
  hasPendingListSync.value = nextTotal > 0
}

const patchAccountInList = (updatedAccount: Account) => {
  if (inspectorAccount.value?.id === updatedAccount.id) inspectorAccount.value = { ...inspectorAccount.value, ...updatedAccount }
  void refreshStatusSummary()
  const index = accounts.value.findIndex(account => account.id === updatedAccount.id)
  if (index === -1) return
  resetAutoRefreshCache()
  const mergedAccount = mergeRuntimeFields(accounts.value[index], updatedAccount)
  if (!accountMatchesFilters(mergedAccount, buildAccountQueryFilters())) {
    accounts.value = accounts.value.filter(account => account.id !== mergedAccount.id)
    syncPaginationAfterLocalRemoval()
    removeSelectedAccounts([mergedAccount.id])
    if (menu.acc?.id === mergedAccount.id) {
      menu.show = false
      menu.acc = null
    }
    return
  }
  const nextAccounts = [...accounts.value]
  nextAccounts[index] = mergedAccount
  accounts.value = nextAccounts
  syncAccountRefs(mergedAccount)
}
const handleAccountUpdated = (updatedAccount: Account) => {
  canvas.value?.accountUpdated(updatedAccount.id)
  invalidateUpstreamQuotaState(updatedAccount.id)
  patchAccountInList(updatedAccount)
  enterAutoRefreshSilentWindow()
}
const formatExportTimestamp = () => {
  const now = new Date()
  const pad2 = (value: number) => String(value).padStart(2, '0')
  return `${now.getFullYear()}${pad2(now.getMonth() + 1)}${pad2(now.getDate())}${pad2(now.getHours())}${pad2(now.getMinutes())}${pad2(now.getSeconds())}`
}
const openExportDataDialog = () => {
  includeProxyOnExport.value = true
  showExportDataDialog.value = true
}
const handleExportData = async () => {
  if (exportingData.value) return
  exportingData.value = true
  try {
    const dataPayload = await accountExportStepUp.run(() => accountActions.exportData(
      selIds.value.length > 0
        ? { ids: selIds.value, includeProxies: includeProxyOnExport.value }
        : {
            includeProxies: includeProxyOnExport.value,
            filters: buildAccountQueryFilters()
          }
    ))
    const timestamp = formatExportTimestamp()
    const filename = `sub2api-account-${timestamp}.json`
    const blob = new Blob([JSON.stringify(dataPayload, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    URL.revokeObjectURL(url)
    // spark 影子账号被后端排除出备份(其凭据透传母账号、调度配置不可经凭据型导入重建);
    // 跳过非零时明确提示用户,避免「下载成功但少了账号」的静默丢失。
    if (dataPayload.skipped_shadows && dataPayload.skipped_shadows > 0) {
      appStore.showWarning(t('admin.accounts.dataExportedSkippedShadows', { count: dataPayload.skipped_shadows }))
    } else {
      appStore.showSuccess(t('admin.accounts.dataExported'))
    }
  } catch (error: any) {
    if (isStepUpCancelled(error)) {
      // 用户主动取消 step-up 验证，静默返回，不弹错误提示。
    } else if (isStepUpBlocked(error)) {
      appStore.showError(
        stepUpBlockReason(error) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
          ? t('stepUp.adminApiKeyForbidden')
          : t('stepUp.notEnabled')
      )
    } else {
      appStore.showError(error?.message || t('admin.accounts.dataExportFailed'))
    }
  } finally {
    exportingData.value = false
    showExportDataDialog.value = false
  }
}
const accountExportStepUp = useStepUp()
const closeTestModal = () => { showTest.value = false; testingAcc.value = null }
const closeStatsModal = () => { showStats.value = false; statsAcc.value = null }
const closeReAuthModal = () => { showReAuth.value = false; reAuthAcc.value = null }
const handleTest = (row: AccountListItem) => openAccountDetail(row, detail => {
  testingAcc.value = detail
  showTest.value = true
})
const syncingCPAAccountIDs = new Set<number>()
const handleSyncCPA = async (a: Account) => {
  if (syncingCPAAccountIDs.has(a.id)) return
  syncingCPAAccountIDs.add(a.id)
  try {
    const capacity = await accountActions.syncCPACapacity(a.id)
    patchAccountInList({ ...a, cpa_capacity: capacity })
    appStore.showSuccess(t('admin.accounts.syncCPASuccess', {
      enabled: capacity.enabled_credentials,
      abnormal: capacity.abnormal_credentials,
      capacity: capacity.capacity_credentials ?? capacity.available_credentials,
    }))
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.accounts.syncCPAFailed'))
  } finally {
    syncingCPAAccountIDs.delete(a.id)
  }
}
const handleViewStats = (row: AccountListItem) => openAccountDetail(row, detail => {
  statsAcc.value = detail
  showStats.value = true
})
const handleSchedule = async (a: Account) => {
  scheduleAcc.value = a
  scheduleModelOptions.value = []
  showSchedulePanel.value = true
  try {
    const models = await accountQueries.getAvailableModels(a.id)
    scheduleModelOptions.value = models.map((m: ClaudeModel) => ({ value: m.id, label: m.display_name || m.id }))
  } catch {
    scheduleModelOptions.value = []
  }
}
const closeSchedulePanel = () => { showSchedulePanel.value = false; scheduleAcc.value = null; scheduleModelOptions.value = [] }
const handleReAuth = (a: Account) => { reAuthAcc.value = a; showReAuth.value = true }
const duplicatingAccountIDs = new Set<number>()
const handleDuplicateAccount = async (a: Account) => {
  if (duplicatingAccountIDs.has(a.id)) return
  duplicatingAccountIDs.add(a.id)
  try {
    const duplicateAccountResult = await accountActions.duplicate(a.id)
    appStore.showSuccess(t('admin.accounts.duplicateSuccess', { name: duplicateAccountResult.name }))
    reload()
  } catch (error: any) {
    console.error('Failed to duplicate account:', error)
    appStore.showError(error?.message || t('admin.accounts.duplicateFailed'))
  } finally {
    duplicatingAccountIDs.delete(a.id)
  }
}
const isRepeatedRefresh = createManualRefreshTracker()
const handleRefresh = async (a: Account) => {
  if (isRepeatedRefresh(a.id)) appStore.showWarning(t('admin.accounts.refreshTokenFrequentWarning'))
  try {
      const result = await accountActions.refreshCredentials(a.id)
      invalidateUpstreamQuotaState(a.id)
      patchAccountInList(result.account)
      enterAutoRefreshSilentWindow()
      if (result.warning) appStore.showWarning(result.message)
  } catch (error) {
    console.error('Failed to refresh credentials:', error)
  }
}
const handleRecoverState = async (a: Account) => {
  try {
    const updated = await accountActions.recoverState(a.id)
    patchAccountInList(updated)
    enterAutoRefreshSilentWindow()
    appStore.showSuccess(t('admin.accounts.recoverStateSuccess'))
  } catch (error: any) {
    console.error('Failed to recover account state:', error)
    appStore.showError(error?.message || t('admin.accounts.recoverStateFailed'))
  }
}
const handleResetQuota = async (a: Account) => {
  try {
    const updated = await accountActions.resetAccountQuota(a.id)
    patchAccountInList(updated)
    enterAutoRefreshSilentWindow()
    appStore.showSuccess(t('common.success'))
  } catch (error) {
    console.error('Failed to reset quota:', error)
  }
}

const privacyResultMessageKey = (account: Account): { type: 'success' | 'error'; key: string } => {
  const mode = typeof account.extra?.privacy_mode === 'string' ? account.extra.privacy_mode : ''
  if (account.platform === 'openai') {
    switch (mode) {
      case 'training_off':
        return { type: 'success', key: 'admin.accounts.privacyTrainingOff' }
      case 'training_set_cf_blocked':
        return { type: 'error', key: 'admin.accounts.privacyCfBlocked' }
      default:
        return { type: 'error', key: 'admin.accounts.privacyFailed' }
    }
  }
  if (account.platform === 'antigravity') {
    if (mode === 'privacy_set') {
      return { type: 'success', key: 'admin.accounts.privacyAntigravitySet' }
    }
    return { type: 'error', key: 'admin.accounts.privacyAntigravityFailed' }
  }
  return { type: 'error', key: 'admin.accounts.privacyFailed' }
}

const handleSetPrivacy = async (a: Account) => {
  try {
    const updated = await accountActions.setPrivacy(a.id)
    patchAccountInList(updated)
    enterAutoRefreshSilentWindow()
    const result = privacyResultMessageKey(updated)
    if (result.type === 'success') {
      appStore.showSuccess(t(result.key))
    } else {
      appStore.showError(t(result.key))
    }
  } catch (error: any) {
    console.error('Failed to set privacy:', error)
    appStore.showError(error?.response?.data?.message || t('admin.accounts.privacyFailed'))
  }
}
const onRevertFallback = async (a: Account) => {
  try {
    await accountActions.revertProxyFallback(a.id)
    invalidateUpstreamQuotaState(a.id)
    appStore.showSuccess(t('admin.accounts.revertProxySuccess'))
    reload()
  } catch (error: any) {
    console.error('Failed to revert proxy fallback:', error)
    appStore.showError(error?.response?.data?.message || t('admin.accounts.revertProxyFailed'))
  }
}
const handleCreateSparkShadow = (a: Account) => {
  creatingShadowAcc.value = a
  showCreateShadowDialog.value = true
}
const confirmCreateSparkShadow = async () => {
  const a = creatingShadowAcc.value
  if (!a) return
  try {
    await accountActions.createSparkShadow(a.id, { name: `${a.name} (Spark)` })
    showCreateShadowDialog.value = false
    creatingShadowAcc.value = null
    appStore.showSuccess(t('admin.accounts.createSparkShadowSuccess'))
    reload()
  } catch (error: any) {
    console.error('Failed to create spark shadow:', error)
    appStore.showError(error?.response?.data?.message || t('admin.accounts.createSparkShadowFailed'))
  }
}
const handleDelete = (a: Account) => { deletingAcc.value = a; showDeleteDialog.value = true }
const confirmDelete = async () => {
  if (!deletingAcc.value) return
  const accountID = deletingAcc.value.id
  try {
    await accountActions.deleteAccount(accountID)
    invalidateUpstreamQuotaState(accountID)
    showDeleteDialog.value = false
    deletingAcc.value = null
    reload()
  } catch (error) {
    console.error('Failed to delete account:', error)
  }
}
const handleToggleSchedulable = async (a: Account) => {
  const nextSchedulable = !a.schedulable
  togglingSchedulable.value = a.id
  try {
    const updated = await accountActions.setSchedulable(a.id, nextSchedulable)
    updateSchedulableInList([a.id], updated?.schedulable ?? nextSchedulable)
    enterAutoRefreshSilentWindow()
  } catch (error) {
    console.error('Failed to toggle schedulable:', error)
    appStore.showError(t('admin.accounts.failedToToggleSchedulable'))
  } finally {
    togglingSchedulable.value = null
  }
}
const handleShowTempUnsched = (a: Account) => { tempUnschedAcc.value = a; showTempUnsched.value = true }
const handleTempUnschedReset = async (updated: Account) => {
  showTempUnsched.value = false
  tempUnschedAcc.value = null
  patchAccountInList(updated)
  enterAutoRefreshSilentWindow()
}
const inspectorAccount = ref<Account | null>(null)
const inspectAccount = (account: AccountListItem) => openAccountDetail(account, detail => {
  inspectorAccount.value = detail
})
const selectAccountStatus = (status: string) => {
  params.status = status
  debouncedReload()
}
const accountTableViewContext = {
  inspectAccount, statusSummary, statusSummaryLoading, selectAccountStatus,
  rowDensity, estimateRowHeight, activeViewPreset, applyViewPreset, setRowDensity, resetColumnPreferences,
  params,
  groups,
  loading,
  debouncedReload,
  handleManualRefresh,
  showCreate,
  showCanvas,
  autoRefreshDropdownRef,
  showAutoRefreshDropdown,
  showAccountToolsDropdown,
  autoRefreshEnabled,
  autoRefreshCountdown,
  autoRefreshIntervals,
  autoRefreshIntervalSeconds,
  autoRefreshIntervalLabel,
  setAutoRefreshEnabled,
  setAutoRefreshInterval,
  accountToolsDropdownRef,
  accountToolsTriggerRef,
  accountToolsDropdownStyle,
  accountToolsDropdownPosition,
  toggleAccountToolsDropdown,
  openSyncFromCrs,
  openImportData,
  openExportDataDialogFromMenu,
  openErrorPassthrough,
  openTLSFingerprintProfiles,
  toggleableColumns,
  toggleColumn,
  isColumnVisible,
  hasPendingListSync,
  syncPendingListChanges,
  selIds,
  selectingAllResults,
  allResultsSelected,
  bulkQueryingUpstreamQuota,
  bulkQueryingOpenAIQuota,
    bulkResettingOpenAIQuota,
  handleBulkDelete,
  handleBulkResetStatus,
  handleBulkRefreshToken,
  syncingUpstreamModels,
  handleBulkSyncUpstreamModels,
  handleBulkQueryUpstreamQuota,
  handleBulkQueryOpenAIQuota,
    handleBulkResetOpenAIQuota,
  handleBulkProbeUpstreamBilling,
  openBulkEditSelected,
  openBulkEditFiltered,
  clearSelection,
  selectPage,
  handleSelectAllResults,
  handleBulkToggleSchedulable,
  accountTableRef,
  dataTableRef,
  cols,
  accounts,
  accountSortStorageKey: ACCOUNT_SORT_STORAGE_KEY,
  handleSort,
  pagination,
  handlePageChange,
  handlePageSizeChange,
  allVisibleSelected,
  toggleSelectAllVisible,
  isSelected,
  toggleSel,
  accountHomepageUrl,
  accountDisplayEmail,
  getOpenAIAuthMode,
  getAccountPlanType,
  getAntigravityTierLabel,
  getAntigravityTierClass,
  getOpenAICompactMeta,
  getOpenAICompactTitle,
  handleShowTempUnsched,
  togglingSchedulable,
  handleToggleSchedulable,
  handleAccountUpdated,
  todayStatsByAccountId,
  todayStatsLoading,
  todayStatsError,
  usageManualRefreshToken,
  bulkOpenAIQuotaResults,
  liveOpenAIQuotaResults,
  liveOpenAIQuotaTransports,
  upstreamQuotaResults,
  upstreamBillingNow,
  upstreamBillingProbeGloballyEnabled,
  probingUpstreamBilling,
  upstreamQuotaErrors,
  queryingUpstreamQuota,
  upstreamBillingFeedback,
  upstreamQuotaFeedback,
  handleProbeUpstreamBilling,
  handleQueryUpstreamQuota,
  proxyExpiryBadge,
  proxyExpiryText,
  onRevertFallback,
  getSchedulerScoreRows,
  formatSchedulerScoreGroup,
  formatSchedulerScore,
  formatStickySchedulerScore,
  formatExpiresAt,
  isExpired,
  handleEdit,
  handleDelete,
  openMenu
} satisfies AccountTableViewContext

// 表格滚动时关闭行操作菜单，并让顶部工具菜单继续贴紧触发按钮。
const handleScroll = (event: Event) => {
  if (event.target instanceof Element && event.target.closest('.action-menu-content')) return
  menu.show = false
  if (showAccountToolsDropdown.value) updateAccountToolsDropdownPosition()
}

const handleViewportResize = () => {
  if (showAccountToolsDropdown.value) updateAccountToolsDropdownPosition()
}

// 点击外部关闭顶部下拉菜单
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (accountToolsDropdownRef.value && !accountToolsDropdownRef.value.contains(target)) {
    showAccountToolsDropdown.value = false
  }
  if (autoRefreshDropdownRef.value && !autoRefreshDropdownRef.value.contains(target)) {
    showAutoRefreshDropdown.value = false
  }
}

onMounted(async () => {
  load()
  loadUpstreamBillingProbeGlobalState()
  resumeUpstreamBillingRateRefresh()
  await Promise.allSettled([
    loadProxies(),
    getAllGroups().then(result => { groups.value = result })
  ])
  window.addEventListener('scroll', handleScroll, true)
  window.addEventListener('resize', handleViewportResize)
  document.addEventListener('click', handleClickOutside)

  if (autoRefreshEnabled.value) {
    autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
    resumeAutoRefresh()
  } else {
    pauseAutoRefresh()
  }
})

onUnmounted(() => {
  listGeneration++
  disposeUpstreamBilling()
  pauseUpstreamBillingRateRefresh()
  window.removeEventListener('scroll', handleScroll, true)
  window.removeEventListener('resize', handleViewportResize)
  document.removeEventListener('click', handleClickOutside)
})
</script>
