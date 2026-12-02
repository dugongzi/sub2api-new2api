<template>
  <UsageProgressBar
    v-if="monthlyPercent != null"
    label="30d"
    :utilization="monthlyPercent"
    :resets-at="billing?.billing_period_end || usage.thirty_day?.resets_at || (isWeekly ? null : billing?.period_end)"
    :window-stats="usage.grok_local_usage_monthly ?? usage.thirty_day?.window_stats"
    color="emerald"
  />
  <div v-if="showPrepaid || showUsedLimit" class="flex flex-wrap items-center gap-1.5 text-[10px] text-gray-500 dark:text-gray-400">
    <span v-if="showPrepaid" class="rounded bg-emerald-50 px-1 py-0.5 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">
      {{ t('common.availableBalance') }} {{ formatCurrency(billing?.prepaid_balance) }}
    </span>
    <span v-if="showUsedLimit">{{ t('payment.admin.monthlyLimit') }} {{ formatCurrency(used) }} / {{ formatCurrency(limit) }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCurrency } from '@/core/utils/format'
import type { AccountUsageInfo } from '@/types'
import UsageProgressBar from './UsageProgressBar.vue'

const props = defineProps<{ usage: AccountUsageInfo }>()
const { t } = useI18n()
const billing = computed(() => props.usage.grok_billing)
const isWeekly = computed(() => billing.value?.period_type?.toLowerCase() === 'weekly')

function observed(value?: number | null): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

function dollars(amount?: number | null, cents?: number | null) {
  if (observed(amount)) return amount
  return observed(cents) ? cents / 100 : null
}

const used = computed(() => dollars(billing.value?.monthly_used, billing.value?.used_cents))
const limit = computed(() => dollars(billing.value?.monthly_limit, billing.value?.monthly_limit_cents))
const showPrepaid = computed(() => observed(billing.value?.prepaid_balance) && billing.value.prepaid_balance > 0)
// A scoped response can retain the limit and percentage while redacting the amount spent.
const showUsedLimit = computed(() => used.value != null && limit.value != null && limit.value > 0)
const monthlyPercent = computed(() => {
  const month = props.usage.thirty_day
  if (isWeekly.value && limit.value == null && !month) return null
  let percent = billing.value?.used_percent
  if (!observed(percent) && used.value != null && limit.value != null && limit.value > 0) {
    percent = 100 * used.value / limit.value
  }
  if (!observed(percent) && !month?.utilization_unknown) percent = month?.utilization
  return observed(percent) ? Math.max(0, Math.min(100, percent)) : null
})
</script>
