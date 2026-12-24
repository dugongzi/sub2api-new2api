<template>
  <section v-if="offer" class="my-3 space-y-2 rounded-xl border border-primary-200 bg-primary-50 p-4 text-sm text-primary-900 dark:border-primary-800 dark:bg-primary-900/20 dark:text-primary-100">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <strong>{{ t('activityCenter.quota.range', { low: offer.rule.min_inflate_pct, high: offer.rule.max_inflate_pct }) }}</strong>
      <span>{{ t('activityCenter.quota.available') }} · {{ offer.stats.available }}</span>
    </div>
    <p>{{ t('activityCenter.quota.rule', { ...offer.rule.quota }) }}</p>
    <p v-if="offer.stats.remaining !== '0' && !offer.rule.quota?.freeze">{{ t('activityCenter.quota.nextStep', { remaining: offer.stats.remaining, grant: offer.rule.quota?.grant }) }}</p>
    <p v-else>{{ t('activityCenter.quota.ends') }}</p>
    <label v-if="canUse" class="flex items-center gap-2"><input v-model="enabled" type="checkbox" />{{ t('activityCenter.quota.use') }}</label>
    <p v-if="canUse && enabled && online && amount">{{ t('activityCenter.quota.preview', { low: credit(offer.rule.min_inflate_pct), high: credit(offer.rule.max_inflate_pct) }) }}</p>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/core/stores/appStore'
import type { ActivityCampaignConfig, UserActivityCampaign } from '@/types'
import api from '../../data/datasources/activityCenterDatasource'
const props = defineProps<{ campaign?:UserActivityCampaign; online?:boolean; amount?:number; base?:number }>()
const enabled = defineModel<boolean>({ default:true })
const { t } = useI18n()
const app = useAppStore()
const campaigns = ref<UserActivityCampaign[]>([])
async function refresh() {
  if (props.campaign || !app.cachedPublicSettings?.activity_center_enabled) return
  try { campaigns.value = await api.list() } catch { campaigns.value = [] }
}
onMounted(refresh)
defineExpose({ refresh })
const offer = computed(() => {
  const items = props.campaign ? [props.campaign] : campaigns.value
  return items.flatMap(item => {
    const stats = item.recharge?.inflation
    if (!stats) return []
    try {
      const config:ActivityCampaignConfig = JSON.parse(item.config_json)
      const rule = config.inflate || config.redeem
      if (!rule?.quota || (!props.campaign && !(props.online ? rule.quota.online : rule.quota.codes))) return []
      return [{rule, stats, eligible:item.recharge?.eligible}]
    } catch { return [] }
  }).sort((a,b) => b.rule.priority-a.rule.priority)[0]
})
const principal = computed(() => Number((props.amount || 0).toFixed(8)))
const canUse = computed(() => {
  const o = offer.value
  return o && o.eligible && o.stats.available > 0 && (props.online ? principal.value >= Number(o.rule.min_value) && principal.value <= Number(o.rule.max_value) : o.rule.quota?.codes)
})
function credit(pct:string) {
  const cap = Number(offer.value?.rule.quota?.bonus_cap) || Infinity
  return Number(((props.base || 0) + Math.min(cap, principal.value*Number(pct)/100)).toFixed(8))
}
</script>
