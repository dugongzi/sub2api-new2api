<template>
  <div class="min-h-screen bg-gray-50 dark:bg-dark-950">
    <main class="mx-auto max-w-[1500px] px-4 pb-10 pt-4 min-[601px]:px-8 min-[601px]:pb-14 min-[601px]:pt-6">
      <h1 class="sr-only">{{ t('channelStatus.title') }}</h1>
      <section>
        <MonitorHero
          :overall-status="overallStatus"
          :interval-seconds="DEFAULT_INTERVAL_SECONDS"
          :window="currentWindow"
          :loading="loading"
          :auto-refresh="autoRefresh"
          @update:window="handleWindowChange"
          @refresh="reload()"
        />
      </section>

      <section>
        <ChannelMonitorBoardGrid
          :cards="cards"
          :loading="loading"
          :initial-loading="initialLoading"
          :incomplete="incomplete"
          @monitor-click="openMonitorDetail"
        />
      </section>

      <MonitorDetailDialog
        :show="showDetail"
        :monitor-id="detailTarget?.id ?? null"
        :title="detailTitle"
        :fetch-detail="fetchSharedChannelMonitorDetail"
        @close="closeDetail"
      />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/core/stores/appStore'
import { extractApiErrorMessage } from '@/core/utils/apiError'
import {
  statusShared as fetchSharedChannelMonitorDetail,
  type ChannelMonitorBoardCard,
  type UserMonitorView,
} from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'
import { ChannelMonitorBoardGrid, MonitorDetailDialog, MonitorHero, type MonitorWindow } from '@/features/channel-monitor-user'
import { DEFAULT_INTERVAL_SECONDS } from '@/core/constants/channelMonitor'
import { useAutoRefresh } from '@/common/composables/useAutoRefresh'
import { useChannelMonitorBoard } from '@/features/channel-monitor-user/presentation/composables/useChannelMonitorBoard'

const { t } = useI18n()
const appStore = useAppStore()
const currentWindow = ref<MonitorWindow>('7d')
const { cards, loading, initialLoading, incomplete, overallStatus, reload, cancel } = useChannelMonitorBoard(true, computed(() => Number.parseInt(currentWindow.value, 10) as 7 | 15 | 30), (error) => {
  appStore.showError(extractApiErrorMessage(error, t('channelStatus.loadError')))
})
const showDetail = ref(false)
const detailTarget = ref<UserMonitorView | null>(null)

const autoRefresh = useAutoRefresh({
  storageKey: 'channel-status-share-auto-refresh',
  intervals: [30, 60, 120] as const,
  defaultInterval: DEFAULT_INTERVAL_SECONDS,
  onRefresh: () => reload({ silent: true }),
  shouldPause: () => document.hidden || loading.value,
})

const detailTitle = computed(() => detailTarget.value?.name || t('channelStatus.detailTitle'))

function handleWindowChange(value: MonitorWindow) {
  currentWindow.value = value
  void reload()
}

function openMonitorDetail({ monitorId, card }: { monitorId: number; card: ChannelMonitorBoardCard }) {
  detailTarget.value = {
    id: monitorId,
    name: card.name,
    provider: card.provider,
    monitor_mode: 'active',
    group_name: card.target_type === 'group' ? card.name : '',
    primary_model: '',
    primary_status: 'unknown',
    primary_latency_ms: null,
    primary_ping_latency_ms: null,
    availability_7d: 0,
    extra_models: [],
    timeline: [],
  }
  showDetail.value = true
}

function closeDetail() {
  showDetail.value = false
  detailTarget.value = null
}

watch(() => appStore.cachedPublicSettings?.channel_monitor_enabled, (enabled) => {
  if (enabled === false) autoRefresh.stop()
  else if (autoRefresh.enabled.value) autoRefresh.start()
})

onMounted(() => {
  void reload()
  if (appStore.cachedPublicSettings?.channel_monitor_enabled !== false) autoRefresh.setEnabled(true)
})

onBeforeUnmount(() => cancel())
</script>
