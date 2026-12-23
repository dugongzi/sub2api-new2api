<template>
  <article class="channel-card">
    <div class="channel-heading">
      <h3 class="truncate" :title="card.name">{{ card.name }}</h3>
      <span v-if="formatRateRange(card.rate_min, card.rate_max)" class="multiplier">{{ t('channelStatus.board.multiplier') }} {{ formatRateRange(card.rate_min, card.rate_max) }}</span>
    </div>

    <div v-if="card.state === 'pending'" class="probe-meta" role="status">{{ t('channelStatus.board.pending') }}</div>
    <template v-else>
      <section>
        <div v-if="!card.active.length" class="probe-meta">
          <span class="mode active">{{ t('channelStatus.board.active') }}</span>
          {{ card.active_configured ? t('monitorCommon.status.unknown') : t('channelStatus.board.notConfigured') }}
        </div>
        <div v-for="probe in card.active" :key="probe.monitor_id" class="mb-2 last:mb-0">
          <button type="button" class="block w-full rounded text-left focus-visible:outline-teal-500" @click="emit('monitorClick', { monitorId: probe.monitor_id, card, mode: 'active' })">
            <span class="probe-meta">
              <span class="mode active">{{ t('channelStatus.board.active') }}</span>
              <span class="min-w-0 flex-1 truncate font-mono">{{ probe.model }}</span>
              <span class="latency" :class="statusTextClass(latestActive(probe)?.status)">{{ latestActive(probe)?.latency_ms == null ? '—' : formatLatencyWithUnit(latestActive(probe)?.latency_ms ?? null) }}</span>
            </span>
            <BoardTimeline class="strip" :aria-label="t('channelStatus.board.activeTimeline')">
              <span v-for="(point, index) in probe.timeline" :key="index" class="h-4 min-w-0 flex-1 rounded-[2px]" :class="statusBarClass(point.status)" :title="point.checked_at ? `${formatRelative(point.checked_at)} · ${statusLabel(point.status)} · ${formatLatencyWithUnit(point.latency_ms)}` : t('monitorCommon.status.unknown')"></span>
            </BoardTimeline>
          </button>
        </div>
      </section>

      <section class="passive-probe">
        <div class="probe-meta" :title="card.passive.configured ? passiveSummary(card) : undefined">
          <span class="mode passive">{{ t('channelStatus.board.passive') }}</span>
          <span v-if="!card.passive.configured">{{ t('channelStatus.board.notConfigured') }}</span>
          <span v-else>
            <template v-if="card.passive.recent_health">
              {{ t('channelStatus.board.recentRequestSuccessRate', { minutes: Math.round(passiveHealth(card).window_seconds / 60) }) }}
              <strong :class="statusTextClass(passiveHealth(card).status)">{{ recentSuccessRateText(card) }}</strong>
              <small v-if="card.passive.success_rate != null" class="ml-1 text-gray-500 dark:text-gray-400">
                {{ t('channelStatus.board.windowSuccessRate', { rate: card.passive.success_rate.toFixed(2) }) }}
              </small>
              <small v-if="passiveHealth(card).sample_count < passiveHealth(card).min_samples" class="ml-1">
                {{ t('channelStatus.board.samplesPending', { count: passiveHealth(card).sample_count, min: passiveHealth(card).min_samples }) }}
              </small>
            </template>
            <template v-else>
              {{ t('channelStatus.board.requestSuccessRate') }}
              <strong :class="statusTextClass(passiveHealth(card).status)">{{ recentSuccessRateText(card) }}</strong>
            </template>
          </span>
          <div v-if="card.passive.configured" class="ml-auto flex flex-wrap gap-1">
            <button v-for="id in card.passive.monitor_ids" :key="id" type="button" class="detail-trigger" :title="t('channelStatus.board.monitorDetails', { id })" @click="emit('monitorClick', { monitorId: id, card, mode: 'passive' })"><span aria-hidden="true">↗</span><span class="sr-only">{{ t('channelStatus.board.monitorDetails', { id }) }}</span></button>
          </div>
        </div>
        <template v-if="card.passive.configured">
          <BoardTimeline class="strip" :aria-label="t('channelStatus.board.passiveTimeline')">
            <span v-for="(point, index) in card.passive.timeline" :key="index" class="h-4 min-w-0 flex-1 rounded-[2px]" :class="statusBarClass(point.status)" :title="passiveTooltip(point)"></span>
          </BoardTimeline>

        </template>
      </section>
    </template>
    <time v-if="card.generated_at" :datetime="card.generated_at" class="probe-meta" :class="{ 'text-amber-600': card.state === 'stale' }">
      {{ t(card.state === 'stale' ? 'channelStatus.board.staleAt' : 'channelStatus.board.asOf', { time: dateFormat.format(new Date(card.generated_at)) }) }}
    </time>
  </article>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatMultiplier } from '@/core/utils/formatters'
import type { ChannelMonitorBoardCard, ChannelMonitorBoardPassiveBucket } from '../../data/datasources/channelMonitorUserDatasource'
import { useChannelMonitorFormat } from '../composables/useChannelMonitorFormat'
import { statusBarClass, statusTextClass } from '../monitorStatusColors'
import { latestActive } from '../boardLatency'
import BoardTimeline from './BoardTimeline.vue'

defineProps<{ card: ChannelMonitorBoardCard }>()
const emit = defineEmits<{
  (e: 'monitorClick', value: { monitorId: number; card: ChannelMonitorBoardCard; mode: 'active' | 'passive' }): void
}>()

const { t } = useI18n()
const { statusLabel, formatLatencyWithUnit } = useChannelMonitorFormat()

function formatRateRange(min: number | null, max: number | null): string {
  if (min == null || max == null) return ''
  const lower = `${formatMultiplier(min)}x`
  return Math.abs(min - max) < 0.000001 ? lower : `${lower}–${formatMultiplier(max)}x`
}

function formatRelative(value: string): string {
  const elapsed = Math.max(0, Date.now() - Date.parse(value))
  const minutes = Math.floor(elapsed / 60_000)
  if (minutes < 1) return t('common.justNow')
  if (minutes < 60) return t('channelStatus.board.minutesAgo', { n: minutes })
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return t('channelStatus.board.hoursAgo', { n: hours })
  return t('channelStatus.board.daysAgo', { n: Math.floor(hours / 24) })
}

function passiveSummary({ passive }: ChannelMonitorBoardCard): string {
  const health = passive.recent_health
  const success = health?.success_count ?? passive.success_count
  const failure = health?.failure_count ?? passive.failure_count
  const avgTTFT = health?.avg_ttft_ms ?? passive.avg_ttft_ms
  const counts = t('channelStatus.board.requestCounts', { success, failed: failure })
  return avgTTFT == null ? counts : `${counts} · TTFT ${formatLatencyWithUnit(avgTTFT)}`
}

function passiveHealth(card: ChannelMonitorBoardCard) {
  return card.passive.recent_health ?? {
    window_seconds: 0,
    min_samples: 0,
    status: card.passive.status,
    sample_count: card.passive.success_count + card.passive.failure_count,
    success_count: card.passive.success_count,
    failure_count: card.passive.failure_count,
    success_rate: card.passive.success_rate,
    avg_ttft_ms: card.passive.avg_ttft_ms,
  }
}

function recentSuccessRateText(card: ChannelMonitorBoardCard): string {
  const rate = passiveHealth(card).success_rate
  return rate == null ? t('monitorCommon.status.unknown') : `${rate.toFixed(2)}%`
}

const dateFormat = new Intl.DateTimeFormat(undefined, { year: 'numeric', month: 'numeric', day: 'numeric', hour: 'numeric', minute: '2-digit', second: '2-digit' })

function passiveTooltip(point: ChannelMonitorBoardPassiveBucket): string {
  const total = point.success_count + point.failure_count
  const rate = total ? `${(point.success_count * 100 / total).toFixed(2)}%` : t('monitorCommon.status.unknown')
  return `${Number.isFinite(Date.parse(point.bucket_start)) ? dateFormat.format(Date.parse(point.bucket_start)) : '\u2014'} · ${statusLabel(point.status)} · ${rate} · ${point.success_count}/${total}`
}
</script>

<style scoped>
.channel-heading, .probe-meta { display: flex; align-items: center; }
.channel-card { min-width: 0; padding: 10px 11px; border: 1px solid var(--line); border-radius: 9px; background: color-mix(in srgb,var(--subtle) 60%,transparent); }
.channel-heading { justify-content: space-between; gap: 8px; margin-bottom: 7px; }
.channel-heading h3 { font-size: 13px; font-weight: 650; }
.multiplier { padding: 2px 7px; border-radius: 5px; background: var(--surface); font-size: 10px; }
.probe-meta { gap: 7px; color: var(--muted); font-size: 10px; }
.mode, .latency { flex: none; padding: 2px 7px; border-radius: 5px; font-weight: 650; }
.mode.active { color: #0369a1; background: #e0f2fe; }
.mode.passive { color: #7e22ce; background: #f3e8ff; }
.latency { background: color-mix(in srgb,currentColor 14%,var(--surface)); }
.passive-probe { margin-top: 7px; padding-top: 6px; border-top: 1px solid var(--line); }
.strip { display: flex; height: 13px; gap: 2px; margin-top: 6px; padding: 2px 3px; border: 1px solid var(--line); border-radius: 4px; background: var(--subtle); }
.strip > span { height: 100%; }
.passive-probe .bg-emerald-400 { background: #6ee7b7; }
</style>
