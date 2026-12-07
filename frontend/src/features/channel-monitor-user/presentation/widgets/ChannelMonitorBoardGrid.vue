<template>
  <section class="board">
    <div class="filters" role="group" :aria-label="t('channelStatus.filterProvider')">
      <h2>{{ t('channelStatus.filterProvider') }}</h2>
      <div class="platform-options">
        <button type="button" :aria-pressed="selectedProvider === 'all'" @click="selectedProvider = 'all'">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M3 3h7v7H3zm11 0h7v7h-7zM3 14h7v7H3zm11 0h7v7h-7z" /></svg>{{ t('channelStatus.allProviders') }}
        </button>
        <button v-for="provider in providers" :key="provider" type="button" :data-provider="provider" :aria-pressed="selectedProvider === provider" @click="selectedProvider = provider">
          <PlatformIcon :platform="provider" size="md" />{{ platformLabel(provider) }}
        </button>
      </div>
    </div>

    <div v-if="incomplete" class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
      {{ t('channelStatus.board.incomplete') }}
    </div>

    <div v-if="(initialLoading ?? true) && loading && cards.length === 0" class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3" aria-live="polite">
      <div v-for="slot in 3" :key="slot" class="h-40 animate-pulse rounded-xl border border-gray-200 bg-white/70 dark:border-dark-700 dark:bg-dark-800/60"></div>
    </div>

    <div v-else-if="visibleGroups.length === 0 && !loading && !incomplete" class="rounded-xl border border-gray-200 bg-white p-8 text-center text-sm text-gray-500 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-400">
      {{ selectedProvider === 'all' ? t('channelStatus.empty.description') : t('channelStatus.empty.platform') }}
    </div>

    <section v-for="group in visibleGroups" :key="group.provider" class="platform-card" :data-provider="group.provider">
      <header class="platform-head">
        <span class="brand-mark"><PlatformIcon :platform="group.provider" size="md" /></span>
        <h2>{{ platformLabel(group.provider) }}</h2>
        <span class="channel-count">{{ t(group.cards.every(card => card.target_type === 'channel') ? 'channelStatus.board.channelCount' : 'channelStatus.board.targetCount', { n: group.cards.length }) }}</span>
        <span v-if="group.rateRange" class="rate-range"><small>{{ t('channelStatus.board.rateRange') }}</small> {{ group.rateRange }}</span>
        <div class="sort-wrap" @keydown.esc="openSort = null" @focusout="closeSortOnBlur">
          <button type="button" class="sort-control" :aria-expanded="openSort === group.provider" :aria-label="t('channelStatus.board.sort')" @click="openSort = openSort === group.provider ? null : group.provider">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M4 7h16M7 12h10m-7 5h4m4-3 2 2 2-2" /></svg>
          </button>
          <div v-if="openSort === group.provider" class="sort-menu">
            <strong>{{ t('channelStatus.board.sort') }}</strong>
            <button v-for="[value, label] in sortOptions" :key="value" type="button" :aria-pressed="(sortByProvider[group.provider] ?? 'latency-asc') === value" @click="selectSort(group.provider, value)">{{ t(label) }}</button>
          </div>
        </div>
      </header>

      <div class="channel-grid">
        <article v-for="card in group.cards" :key="card.key" class="channel-card">
          <div class="channel-heading">
            <h3 class="truncate" :title="card.name">{{ card.name }}</h3>
            <span v-if="formatRateRange(card.rate_min, card.rate_max)" class="multiplier">{{ t('channelStatus.board.multiplier') }} {{ formatRateRange(card.rate_min, card.rate_max) }}</span>
          </div>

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
                <span class="strip" :aria-label="t('channelStatus.board.activeTimeline')">
                <span v-for="(point, index) in probe.timeline" :key="index" class="h-4 min-w-0 flex-1 rounded-[2px]" :class="statusBarClass(point.status)" :title="point.checked_at ? `${formatRelative(point.checked_at)} · ${statusLabel(point.status)} · ${formatLatencyWithUnit(point.latency_ms)}` : t('monitorCommon.status.unknown')"></span>
                </span>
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
              <div class="strip" :aria-label="t('channelStatus.board.passiveTimeline')">
                <span v-for="(point, index) in card.passive.timeline" :key="index" class="h-4 min-w-0 flex-1 rounded-[2px]" :class="statusBarClass(point.status)" :title="passiveTooltip(point)"></span>
              </div>

            </template>
          </section>
        </article>
      </div>
    </section>
    <div
      v-if="loading && cards.length > 0"
      class="stream-loading"
      role="status"
      aria-live="polite"
      data-testid="channel-monitor-stream-loading"
    >
      <span class="stream-spinner" aria-hidden="true"></span>
      <span>{{ t('channelStatus.board.loadingMore') }}</span>
    </div>
    <footer v-if="visibleGroups.length" class="legend">
      <span v-for="status in ['operational', 'degraded', 'failed', 'unknown']" :key="status"><i :class="statusBarClass(status)"></i>{{ statusLabel(status as ChannelMonitorBoardActiveBucket['status']) }}</span>
    </footer>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMultiplier } from '@/core/utils/formatters'
import type {
  ChannelMonitorBoardActiveBucket,
  ChannelMonitorBoardCard,
  ChannelMonitorBoardPassiveBucket,
  Provider,
} from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'
import { useChannelMonitorFormat } from '@/features/channel-monitor-user/presentation/composables/useChannelMonitorFormat'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import { GROUP_PLATFORM_OPTIONS } from '@/core/constants/platforms'
import { platformLabel } from '@/core/utils/platformColors'

const props = defineProps<{
  cards: ChannelMonitorBoardCard[]
  loading: boolean
  initialLoading?: boolean
  incomplete: boolean
}>()

const emit = defineEmits<{
  (e: 'monitorClick', value: { monitorId: number; card: ChannelMonitorBoardCard; mode: 'active' | 'passive' }): void
}>()

const { t } = useI18n()
const { statusLabel, formatLatencyWithUnit } = useChannelMonitorFormat()
const openSort = ref<Provider | null>(null)
const frozenOrderByProvider = ref(new Map<Provider, string[]>())
const sortOptions = [
  ['latency-asc', 'channelStatus.board.latencyAsc'], ['latency-desc', 'channelStatus.board.latencyDesc'],
  ['rate-asc', 'channelStatus.board.rateAsc'], ['rate-desc', 'channelStatus.board.rateDesc'],
] as const
function closeSortOnBlur(event: FocusEvent) {
  if (!(event.currentTarget as HTMLElement).contains(event.relatedTarget as Node | null)) openSort.value = null
}
function selectSort(provider: Provider, value: string) {
  sortByProvider[provider] = value
  frozenOrderByProvider.value.delete(provider)
  openSort.value = null
}
const selectedProvider = ref('all')
const sortByProvider = reactive<Record<string, string>>({})

const providers = GROUP_PLATFORM_OPTIONS.map(option => option.value)

watch(() => props.loading, isLoading => {
  if (!isLoading) {
    frozenOrderByProvider.value = new Map()
    return
  }
  const groups = new Map<Provider, ChannelMonitorBoardCard[]>()
  for (const card of props.cards) {
    const items = groups.get(card.provider) ?? []
    items.push(card)
    groups.set(card.provider, items)
  }
  frozenOrderByProvider.value = new Map([...groups].map(([provider, cards]) => [
    provider,
    sortCards(cards, sortByProvider[provider] ?? 'latency-asc').map(card => card.key),
  ]))
}, { flush: 'sync' })

const visibleCards = computed(() => props.cards.filter(card => selectedProvider.value === 'all' || card.provider === selectedProvider.value))

const visibleGroups = computed(() => {
  const groups = new Map<Provider, ChannelMonitorBoardCard[]>()
  for (const card of visibleCards.value) {
    const items = groups.get(card.provider) ?? []
    items.push(card)
    groups.set(card.provider, items)
  }
  return [...groups.entries()].map(([provider, cards]) => ({
    provider,
    cards: visibleCardsForProvider(provider, cards),
    rateRange: groupRateRange(cards),
  }))
})

function visibleCardsForProvider(provider: Provider, cards: ChannelMonitorBoardCard[]): ChannelMonitorBoardCard[] {
  if (!props.loading) return sortCards(cards, sortByProvider[provider] ?? 'latency-asc')
  if (sortByProvider[provider]) return sortCards(cards, sortByProvider[provider])
  const frozenOrder = frozenOrderByProvider.value.get(provider)
  if (!frozenOrder) return cards
  const rank = new Map(frozenOrder.map((key, index) => [key, index]))
  return [...cards].sort((left, right) =>
    (rank.get(left.key) ?? Number.MAX_SAFE_INTEGER) - (rank.get(right.key) ?? Number.MAX_SAFE_INTEGER)
  )
}

function sortCards(cards: ChannelMonitorBoardCard[], mode: string): ChannelMonitorBoardCard[] {
  const descending = mode.endsWith('-desc')
  const byRate = mode.startsWith('rate-')
  return [...cards].sort((a, b) => {
    const left = byRate ? a.rate_min : latestLatency(a)
    const right = byRate ? b.rate_min : latestLatency(b)
    if (left == null && right == null) return a.key.localeCompare(b.key)
    if (left == null) return 1
    if (right == null) return -1
    return (left - right) * (descending ? -1 : 1) || a.key.localeCompare(b.key)
  })
}

function latestLatency(card: ChannelMonitorBoardCard): number | null {
  let latestAt = -1
  let latency: number | null = null
  for (const probe of card.active) {
    const point = latestActive(probe)
    if (!point?.checked_at) continue
    const checkedAt = Date.parse(point.checked_at)
    if (checkedAt > latestAt) {
      latestAt = checkedAt
      latency = point.latency_ms
    }
  }
  return latency
}

function latestActive(probe: ChannelMonitorBoardCard['active'][number]): ChannelMonitorBoardActiveBucket | null {
  for (let i = probe.timeline.length - 1; i >= 0; i--) {
    if (probe.timeline[i].checked_at) return probe.timeline[i]
  }
  return null
}

function formatRateRange(min: number | null, max: number | null): string {
  if (min == null || max == null) return ''
  const lower = `${formatMultiplier(min)}x`
  return Math.abs(min - max) < 0.000001 ? lower : `${lower}–${formatMultiplier(max)}x`
}

function groupRateRange(cards: ChannelMonitorBoardCard[]): string {
  const rates = cards.flatMap(card => [card.rate_min, card.rate_max]).filter((rate): rate is number => rate != null)
  if (rates.length === 0) return ''
  return `${formatMultiplier(Math.min(...rates))}x – ${formatMultiplier(Math.max(...rates))}x`
}

function statusBarClass(status: string): string {
  switch (status) {
    case 'operational': return 'bg-emerald-400 dark:bg-emerald-500'
    case 'degraded': return 'bg-amber-400 dark:bg-amber-500'
    case 'failed':
    case 'error': return 'bg-rose-500 dark:bg-rose-500'
    default: return 'bg-gray-200 dark:bg-dark-700'
  }
}

function statusTextClass(status?: string): string {
  switch (status) {
    case 'operational': return 'text-emerald-700 dark:text-emerald-300'
    case 'degraded': return 'text-amber-700 dark:text-amber-300'
    case 'failed':
    case 'error': return 'text-rose-700 dark:text-rose-300'
    default: return 'text-gray-400 dark:text-gray-500'
  }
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

function passiveTooltip(point: ChannelMonitorBoardPassiveBucket): string {
  const total = point.success_count + point.failure_count
  const rate = total ? `${(point.success_count * 100 / total).toFixed(2)}%` : t('monitorCommon.status.unknown')
  return `${new Date(point.bucket_start).toLocaleString()} · ${statusLabel(point.status)} · ${rate} · ${point.success_count}/${total}`
}
</script>

<style scoped>
.board {
  --surface: #fff;
  --subtle: #f9fafb;
  --line: #e5e7eb;
  --ink: #111827;
  --muted: #64748b;
  color: var(--ink);
  line-height: 1.5;
}
.dark .board { --surface: #1e293b; --subtle: #182234; --line: #334155; --ink: #f9fafb; --muted: #a5b4c7; }
.filters, .platform-options, .platform-head, .channel-heading, .probe-meta { display: flex; align-items: center; }
.filters { gap: 10px; margin-bottom: 12px; }
.filters h2 { flex: none; font-size: 13px; font-weight: 650; }
.platform-options { flex-wrap: wrap; gap: 6px; }
.platform-options button { display: inline-flex; align-items: center; gap: 6px; min-height: 34px; padding: 6px 12px; border: 1px solid var(--line); border-radius: 7px; background: var(--surface); color: var(--muted); font-size: 12px; font-weight: 500; }
.platform-options svg, .brand-mark { color: var(--brand, currentColor); }
.platform-options button[aria-pressed=true] { background: #14b8a6; border-color: #14b8a6; color: white; }
.platform-options button[aria-pressed=true] svg { color: inherit; }
[data-provider=anthropic] { --brand: #f97316; } [data-provider=openai] { --brand: #22c55e; } [data-provider=gemini] { --brand: #3b82f6; }
[data-provider=antigravity] { --brand: #a855f7; } [data-provider=grok] { --brand: #71717a; } [data-provider=kimi] { --brand: #ec4899; }
[data-provider=zhipu] { --brand: #6366f1; } [data-provider=deepseek] { --brand: #06b6d4; } [data-provider=minimax] { --brand: #f43f5e; }
[data-provider=opencode_go] { --brand: #f59e0b; } [data-provider=typesafe] { --brand: #0ea5e9; } [data-provider=multimodal] { --brand: #d946ef; }
[data-provider=command_code] { --brand: #64748b; } [data-provider=cline] { --brand: #8b5cf6; }
.platform-card { margin-bottom: 6px; border: 1px solid var(--line); border-radius: 10px; background: linear-gradient(135deg,var(--surface) 70%,var(--subtle)); box-shadow: 0 1px 3px #0f172a12; }
.platform-head { gap: 10px; padding: 8px 12px 0; margin-bottom: 6px; }
.brand-mark { display: grid; place-items: center; flex: none; width: 30px; height: 30px; margin-right: 8px; border-radius: 8px; background: color-mix(in srgb,var(--brand,gray) 12%,var(--surface)); }
.platform-head h2 { flex: 1; min-width: 0; overflow-wrap: anywhere; font-size: 14px; font-weight: 700; }
.channel-count, .rate-range, .multiplier { white-space: nowrap; border: 1px solid var(--line); color: var(--muted); }
.channel-count, .rate-range { padding: 4px 9px; border-radius: 999px; font-size: 11px; }
.channel-count { background: var(--subtle); }
.rate-range { margin-left: -4px; border-color: #99f6e4; background: #f0fdfa; color: #0f766e; font-weight: 650; }
.rate-range small { margin-right: 4px; font-size: 10px; font-weight: 400; }
.sort-control { display: grid; place-items: center; position: relative; width: 28px; height: 28px; border: 1px solid var(--line); border-radius: 7px; color: var(--muted); background: var(--surface); }
.sort-wrap { position: relative; flex: none; }
.sort-menu { position: absolute; z-index: 10; top: calc(100% + 5px); right: 0; width: 156px; padding: 7px; border: 1px solid var(--line); border-radius: 9px; background: var(--surface); box-shadow: 0 8px 22px #0f172a20; }
.sort-menu strong { display: block; padding: 5px 8px; color: var(--muted); font-size: 10px; }
.sort-menu button { display: block; width: 100%; padding: 7px 8px; border-radius: 5px; text-align: left; font-size: 11px; }
.sort-menu button:hover, .sort-menu button:focus-visible { background: var(--subtle); color: #0d9488; }
.channel-grid { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(100%,340px),1fr)); gap: 6px; padding: 0 12px 10px; }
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
.legend { display: flex; flex-wrap: wrap; gap: 13px; margin-top: 18px; color: var(--muted); font-size: 11px; }
.legend span { display: inline-flex; align-items: center; gap: 5px; }
.legend i { width: 6px; height: 6px; border-radius: 50%; }
.stream-loading { display: flex; align-items: center; justify-content: center; gap: 9px; margin: 12px 0; padding: 12px; border: 1px dashed var(--line); border-radius: 10px; color: var(--muted); font-size: 12px; }
.stream-spinner { width: 16px; height: 16px; flex: none; border: 2px solid currentColor; border-right-color: transparent; border-radius: 50%; animation: channel-monitor-spin .8s linear infinite; }
@keyframes channel-monitor-spin { to { transform: rotate(360deg); } }
@media(prefers-reduced-motion: reduce) { .stream-spinner { animation: none; } }
@media(max-width: 640px) { .rate-range small { display: none; } .platform-head { gap: 6px; } }
@media(max-width: 600px) { .filters { align-items: flex-start; flex-direction: column; gap: 8px; } .platform-options button { padding-inline: 9px; } }
</style>
