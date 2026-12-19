<template>
  <AppLayout>
    <div class="mx-auto w-full max-w-[1436px]">
      <MonitorHero
        :overall-status="overallStatus"
        :interval-seconds="DEFAULT_INTERVAL_SECONDS"
        :window="currentWindow"
        :loading="loading"
        :auto-refresh="autoRefresh"
        :show-share-button="showShareButton"
        @update:window="handleWindowChange"
        @refresh="reload()"
        @copy-share-link="copyShareLink"
      />
      <ChannelMonitorBoardGrid
        :cards="cards"
        :loading="loading"
        :initial-loading="initialLoading"
        :incomplete="incomplete"
        @monitor-click="openMonitorDetail"
      />
    </div>

    <MonitorDetailDialog
      show-ranking
      :show="showDetail"
      :monitor-id="detailTarget?.id ?? null"
      :title="detailTitle"
      @close="closeDetail"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/core/stores/appStore'
import { useAuthStore } from '@/features/auth'
import { extractApiErrorMessage } from '@/core/utils/apiError'
import type { ChannelMonitorBoardCard } from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'
import type { UserMonitorView } from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'
import AppLayout from '@/common/widgets/layout/AppLayout.vue'
import { ChannelMonitorBoardGrid, MonitorDetailDialog, MonitorHero, useChannelMonitorBoard, type MonitorWindow } from '@/features/channel-monitor-user'
import { DEFAULT_INTERVAL_SECONDS } from '@/core/constants/channelMonitor'
import { useAutoRefresh } from '@/common/composables/useAutoRefresh'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const currentWindow = ref<MonitorWindow>('7d')
const { cards, loading, initialLoading, incomplete, overallStatus, reload, cancel } = useChannelMonitorBoard(false, computed(() => Number.parseInt(currentWindow.value, 10) as 7 | 15 | 30), (error) => {
  appStore.showError(extractApiErrorMessage(error, t('channelStatus.loadError')))
})
const showDetail = ref(false)
const detailTarget = ref<UserMonitorView | null>(null)

const autoRefresh = useAutoRefresh({
  defaultEnabled: true,
  storageKey: 'channel-status-auto-refresh',
  intervals: [30, 60, 120] as const,
  defaultInterval: DEFAULT_INTERVAL_SECONDS,
  onRefresh: () => reload({ silent: true }),
  shouldPause: () => document.hidden || loading.value,
})

const detailTitle = computed(() => detailTarget.value?.name || t('channelStatus.detailTitle'))
const shareURL = computed(() => `${window.location.origin}/monitor/public`)
const showShareButton = computed(() => authStore.isAdmin &&
  appStore.cachedPublicSettings?.channel_monitor_enabled !== false &&
  appStore.cachedPublicSettings?.channel_monitor_public_share_enabled === true)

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

async function copyShareLink() {
  const url = shareURL.value
  try {
    await navigator.clipboard.writeText(url)
    appStore.showSuccess(t('channelStatus.share.copied'))
  } catch {
    const input = document.createElement('input')
    input.value = url
    input.setAttribute('readonly', 'readonly')
    input.style.position = 'fixed'
    input.style.opacity = '0'
    document.body.appendChild(input)
    input.select()
    const copied = document.execCommand('copy')
    document.body.removeChild(input)
    if (copied) appStore.showSuccess(t('channelStatus.share.copied'))
    else appStore.showError(t('channelStatus.share.copyFailed'))
  }
}

watch(() => appStore.cachedPublicSettings?.channel_monitor_enabled, (enabled) => {
  if (enabled === false) autoRefresh.stop()
  else if (autoRefresh.enabled.value) autoRefresh.start()
})

onMounted(() => {
  void reload()
  if (appStore.cachedPublicSettings?.channel_monitor_enabled !== false) {
    autoRefresh.setEnabled(autoRefresh.enabled.value)
  }
})

onBeforeUnmount(() => cancel())
</script>
