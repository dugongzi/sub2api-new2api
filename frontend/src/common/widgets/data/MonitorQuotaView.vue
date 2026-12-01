<template>
  <div v-if="snapshot" class="space-y-1" data-testid="monitor-quota-view">
    <!-- 套餐等级徽章（如智谱 plan level / Claude 订阅档） -->
    <div v-if="snapshot.plan_level" class="flex flex-wrap items-center gap-1.5">
      <span class="rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-600 dark:bg-dark-600 dark:text-gray-300">
        {{ snapshot.plan_level }}
      </span>
    </div>

    <!-- Quota windows -->
    <div v-if="snapshot.success && tierRows.length" class="space-y-1">
      <div v-for="row in tierRows" :key="row.key" data-testid="monitor-quota-tier" class="flex items-center gap-1 text-[10px]">
        <span :title="row.label">{{ row.label }}</span>
        <div class="h-1.5 w-8 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700">
          <div class="h-full" :class="row.color" :style="{ width: `${row.width}%` }" />
        </div>
        <span>{{ Math.round(row.tier.used_percent) }}%</span>
        <time v-if="row.tier.reset_at" :datetime="row.tier.reset_at">{{ row.countdown }}</time>
      </div>
    </div>

    <!-- 余额（国产 payg；支持多币种） -->
    <div v-if="snapshot.success && balanceRows.length" class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[10px]">
      <span
        v-for="b in balanceRows"
        :key="b.currency"
        :class="['font-medium', b.balance <= 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-600 dark:text-gray-300']"
      >
        {{ b.balance.toFixed(2) }} {{ b.currency }}
      </span>
    </div>

    <div v-if="!snapshot.success" class="truncate text-[10px] text-red-600 dark:text-red-400" :title="snapshot.error" data-testid="monitor-quota-error">
      {{ truncatedError }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorQuotaSnapshot, MonitorQuotaTier } from './monitorQuotaTypes'
import { useNow } from '@vueuse/core'
import { formatCountdown } from '@/core/utils/format'
import { quotaMessages } from './monitorQuotaMessages'

const props = defineProps<{ snapshot?: MonitorQuotaSnapshot | null }>()
const { t, te } = useI18n({ useScope: 'local', messages: quotaMessages })
const now = useNow({ interval: 60_000 })

// 已知的 window/label 机器 token → i18n key（monitorCommon.quota.*）。
const windowI18nKeys: Record<string, string> = {
  '5h': 'monitorCommon.quota.windows.5h',
  '7d': 'monitorCommon.quota.windows.7d',
  '7d-sonnet': 'monitorCommon.quota.windows.7dSonnet',
  '7d-fable': 'monitorCommon.quota.windows.7dFable',
  weekly: 'monitorCommon.quota.windows.weekly',
  daily: 'monitorCommon.quota.windows.daily',
  '30d': 'monitorCommon.quota.windows.30d',
  total: 'monitorCommon.quota.windows.total',
}

const labelI18nKeys: Record<string, string> = {
  requests: 'monitorCommon.quota.labels.requests',
  tokens: 'monitorCommon.quota.labels.tokens',
  shared: 'monitorCommon.quota.labels.shared',
  pro: 'monitorCommon.quota.labels.pro',
  flash: 'monitorCommon.quota.labels.flash',
}

function windowLabel(window: string): string {
  const key = windowI18nKeys[window]
  return key && te(key) ? t(key) : window
}

function tierLabel(tier: MonitorQuotaTier): string {
  const window = windowLabel(tier.window)
  if (!tier.label) return window
  const labelKey = labelI18nKeys[tier.label]
  const label = labelKey && te(labelKey) ? t(labelKey) : tier.label
  return `${label}/${window}`
}

const tierRows = computed(() => (props.snapshot?.tiers || []).map((tier, index) => ({
  key: `${tier.window}-${tier.label || ''}-${index}`,
  label: tierLabel(tier),
  width: Math.max(0, Math.min(100, tier.used_percent)),
  color: tier.used_percent >= 90 ? 'bg-red-500' : tier.used_percent >= 75 ? 'bg-amber-500' : 'bg-green-500',
  countdown: tier.reset_at && Date.parse(tier.reset_at) > now.value.getTime() ? formatCountdown(tier.reset_at) : '',
  tier,
})))

const balanceRows = computed(() => {
  const snapshot = props.snapshot
  if (!snapshot) return []
  if (snapshot.balances?.length) return snapshot.balances
  if (snapshot.balance != null) {
    return [{ currency: snapshot.currency || '?', balance: snapshot.balance }]
  }
  return []
})

const truncatedError = computed(() => {
  const error = props.snapshot?.error || t('monitorCommon.quota.unavailable')
  return error.length > 48 ? `${error.slice(0, 48)}…` : error
})
</script>
