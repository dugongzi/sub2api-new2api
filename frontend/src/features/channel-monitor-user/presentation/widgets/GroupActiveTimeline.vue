<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChannelMonitorBoardActiveBucket } from '../../data/datasources/channelMonitorUserDatasource'
import { useChannelMonitorFormat } from '../composables/useChannelMonitorFormat'
import { statusBarClass, statusTextClass } from '../monitorStatusColors'

const props = defineProps<{ points?: ChannelMonitorBoardActiveBucket[] }>()
const { t } = useI18n()
const { statusLabel, formatLatencyWithUnit } = useChannelMonitorFormat()
const latest = computed(() => props.points?.slice().reverse().find(point => point.checked_at))

function describe(point: ChannelMonitorBoardActiveBucket) {
  if (!point.checked_at) return t('monitorCommon.status.unknown')
  return [new Date(point.checked_at).toLocaleString(), statusLabel(point.status),
    point.latency_ms == null ? '' : formatLatencyWithUnit(point.latency_ms)].filter(Boolean).join(' · ')
}
</script>

<template>
  <span v-if="points?.length" class="mt-1.5 flex min-w-0 flex-wrap items-center gap-2 text-xs" data-test="group-active-timeline">
    <span class="rounded bg-sky-100 px-1.5 py-0.5 text-sky-700 dark:bg-sky-900/50 dark:text-sky-300">
      {{ t('channelStatus.board.active') }}
    </span>
    <span role="img" :aria-label="t('channelStatus.board.activeTimeline')"
      class="flex h-3.5 min-w-20 flex-1 gap-px rounded border border-gray-200 p-0.5 dark:border-dark-600">
      <span v-for="(point, index) in points" :key="index" :title="describe(point)"
        class="min-w-0 flex-1 rounded-[1px]" :class="statusBarClass(point.status)" />
    </span>
    <span class="whitespace-nowrap tabular-nums" :class="statusTextClass(latest?.status)">
      {{ statusLabel(latest?.status ?? 'unknown') }}
      <template v-if="latest?.latency_ms != null"> · {{ formatLatencyWithUnit(latest.latency_ms) }}</template>
    </span>
  </span>
</template>
