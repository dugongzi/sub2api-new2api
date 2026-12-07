<template>
  <BaseDialog :show="show" :title="t('modelPlaza.estimate.title')" width="wide" @close="$emit('close')">
    <form v-if="group && model" class="space-y-4" data-testid="plaza-estimate-form" @submit.prevent="calculate">
      <p class="font-medium">{{ group.name }} · {{ model.name }}</p>
      <p class="text-sm text-gray-500">{{ t(isToken ? 'modelPlaza.estimate.scope' : 'modelPlaza.estimate.unitScope') }}</p>
      <template v-if="isToken">
      <label class="block text-sm">
        {{ t('modelPlaza.estimate.sample') }}
        <textarea v-model="sample" class="input mt-1 w-full" rows="3" maxlength="100000" data-testid="plaza-estimate-sample" />
      </label>
      <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500">
        <button type="button" class="btn btn-secondary" :disabled="!sample" @click="counts.input_tokens = estimateTextTokens(sample)">{{ t('modelPlaza.estimate.useSample') }}</button>
        <span>{{ t('modelPlaza.estimate.heuristic') }}</span>
      </div>
      <div class="grid gap-3 sm:grid-cols-2">
        <label v-for="field in mainFields" :key="field" class="block text-sm">
          {{ fieldLabels[field] }}
          <input v-model.number="counts[field]" class="input mt-1 w-full" type="number" min="0" max="10000000" step="1" required :data-testid="'plaza-estimate-' + field" />
        </label>
      </div>
      <details v-if="cacheFields.length" class="rounded-lg border border-gray-200 p-3 dark:border-dark-700">
        <summary class="cursor-pointer text-sm">{{ t('modelPlaza.estimate.cache') }}</summary>
        <p class="my-2 text-xs text-gray-500">{{ t('modelPlaza.estimate.cacheHint') }}</p>
        <div class="grid gap-3 sm:grid-cols-2">
          <label v-for="field in cacheFields" :key="field" class="block text-sm">
            {{ fieldLabels[field] }}
            <input v-model.number="counts[field]" class="input mt-1 w-full" type="number" min="0" max="10000000" step="1" required :data-testid="'plaza-estimate-' + field" />
          </label>
        </div>
      </details>
      </template>
      <div v-else class="grid gap-3 sm:grid-cols-2">
        <label>{{ countLabel }}<input v-model.number="count" type="number" min="1" max="10000" step="1" required class="input mt-1" /></label>
        <label v-if="mode === 'video'">{{ t('modelPlaza.estimate.duration') }}<input v-model.number="duration" type="number" min="1" max="15" required class="input mt-1" /></label>
        <label v-if="mode === 'per_request' && model.pricing?.intervals?.length && !tiers.length">{{ t('modelPlaza.estimate.input_tokens') }}<input v-model.number="counts.input_tokens" type="number" min="0" max="10000000" required class="input mt-1" /></label>
        <label v-if="tiers.length">{{ t('modelPlaza.estimate.size') }}<select v-model="size" class="input mt-1"><option v-for="tier in tiers" :key="tier">{{ tier }}</option></select></label>
      </div>
      <p v-if="!valid" class="text-sm text-amber-600">{{ t('modelPlaza.estimate.validation') }}</p>
      <button class="btn btn-primary" type="submit" :disabled="!valid || loading" data-testid="plaza-estimate-submit">{{ t(loading ? 'modelPlaza.estimate.calculating' : 'modelPlaza.estimate.calculate') }}</button>
      <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
      <section v-if="result" aria-live="polite" class="space-y-2 rounded-xl bg-gray-50 p-4 dark:bg-dark-800" data-testid="plaza-estimate-result">
        <p class="text-lg font-semibold">{{ t('modelPlaza.estimate.total') }} {{ money(result.total_cost) }}</p>
        <p v-if="result.units">{{ unitsLabel(result.units) }}</p>
        <dl v-if="isToken" class="grid grid-cols-2 gap-2 text-sm">
          <template v-for="field in costFields" :key="field"><dt>{{ fieldLabels[field] }}</dt><dd class="text-right font-mono">{{ money(result[field]) }}</dd></template>
        </dl>
        <p class="text-xs text-gray-500">{{ t('modelPlaza.estimate.rates', { group: result.group_rate, peak: result.peak_multiplier, time: result.time_multiplier }) }}</p>
        <p v-if="isToken" class="text-xs text-gray-500">{{ t('modelPlaza.estimate.context', { tokens: result.context_tokens, tier: result.context_tier || t('modelPlaza.estimate.baseTier') }) }}</p>
        <p class="text-xs text-gray-500">{{ t('modelPlaza.estimate.at', { time: new Date(result.pricing_at).toLocaleString() }) }}</p>
      </section>
    </form>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import { formatScaled } from '@/core/utils/pricing'
import { estimateModelPlaza, type ModelPlazaGroup, type PlazaModel, type PlazaEstimate } from '../../data/datasources/modelPlazaDatasource'
import { estimateTextTokens } from '../utils/plazaEstimate'

const props = defineProps<{ show: boolean; group: ModelPlazaGroup | null; model: PlazaModel | null }>()
defineEmits<{ close: [] }>()
const { t } = useI18n()
const emptyCounts = () => ({ input_tokens: 0, output_tokens: 0, cache_read_tokens: 0, cache_write_tokens: 0, cache_write_1h_tokens: 0, cache_write_12h_tokens: 0 })
const counts = reactive(emptyCounts())
const sample = ref('')
const result = ref<PlazaEstimate | null>(null)
const error = ref('')
const loading = ref(false)
const mainFields = ['input_tokens', 'output_tokens'] as const
const costFields = ['input_cost', 'output_cost', 'cache_write_cost', 'cache_read_cost'] as const
const cacheFields = computed(() => {
  const p = props.model?.pricing
  const tiers = [p, ...(p?.intervals ?? [])]
  return (['cache_read_tokens', 'cache_write_tokens', 'cache_write_1h_tokens', 'cache_write_12h_tokens'] as const)
    .filter(field => tiers.some(tier => tier?.[field.replace('_tokens', '_price') as 'cache_read_price' | 'cache_write_price' | 'cache_write_1h_price' | 'cache_write_12h_price'] != null))
})
const mode = computed(() => props.model?.pricing?.billing_mode || 'token')
const isToken = computed(() => mode.value === 'token')
const fieldLabels = computed(() => ({
  input_tokens: t('modelPlaza.estimate.input_tokens'),
  output_tokens: t('modelPlaza.estimate.output_tokens'),
  cache_read_tokens: t('modelPlaza.estimate.cache_read_tokens'),
  cache_write_tokens: t('modelPlaza.estimate.cache_write_tokens'),
  cache_write_1h_tokens: t('modelPlaza.estimate.cache_write_1h_tokens'),
  cache_write_12h_tokens: t('modelPlaza.estimate.cache_write_12h_tokens'),
  input_cost: t('modelPlaza.estimate.input_cost'),
  output_cost: t('modelPlaza.estimate.output_cost'),
  cache_write_cost: t('modelPlaza.estimate.cache_write_cost'),
  cache_read_cost: t('modelPlaza.estimate.cache_read_cost'),
}))
const countLabel = computed(() => {
  if (mode.value === 'image') return t('modelPlaza.estimate.count_image')
  if (mode.value === 'video') return t('modelPlaza.estimate.count_video')
  return t('modelPlaza.estimate.count_per_request')
})
function unitsLabel(n: number) {
  if (mode.value === 'image') return t('modelPlaza.estimate.units_image', { n })
  if (mode.value === 'video') return t('modelPlaza.estimate.units_video', { n })
  return t('modelPlaza.estimate.units_per_request', { n })
}
const count = ref(1)
const duration = ref(1)
const size = ref('')
const tiers = computed(() => {
  const labels = (props.model?.pricing?.intervals ?? []).map(iv => iv.tier_label).filter((v): v is string => !!v)
  if (labels.length) return [...new Set(labels)]
  return mode.value === 'image' ? ['1K', '2K', '4K'] : mode.value === 'video' ? ['480p', '720p', '1080p'] : []
})
const valid = computed(() => !isToken.value ? Number.isInteger(count.value) && count.value >= 1 && count.value <= 10000 && (mode.value !== 'video' || Number.isInteger(duration.value) && duration.value >= 1 && duration.value <= 15) : Object.values(counts).every(n => Number.isInteger(n) && n >= 0 && n <= 10000000) && Object.values(counts).reduce((a, b) => a + b, 0) <= 10000000 && !(counts.cache_write_1h_tokens > 0 && counts.cache_write_12h_tokens > 0))
let controller: AbortController | null = null
let revision = 0
function invalidate() { revision++; controller?.abort(); controller = null; result.value = null; error.value = ''; loading.value = false }
watch([count, duration, size], invalidate, { flush: 'sync' })
watch(counts, invalidate, { flush: 'sync' })
watch(() => [props.show, props.group?.id, props.model?.name, props.model?.platform], () => {
  invalidate()
  Object.assign(counts, emptyCounts())
  count.value = 1
  duration.value = 1
  size.value = tiers.value[0] ?? ''
  sample.value = ''
}, { immediate: true })
onBeforeUnmount(invalidate)
function money(value: number) { return formatScaled(value, 1, 6, props.model?.currency ?? '') }
async function calculate() {
  if (!valid.value || !props.group || !props.model) return
  invalidate()
  const current = revision
  controller = new AbortController()
  loading.value = true
  try {
    const quote = await estimateModelPlaza({ group_id: props.group.id, model: props.model.name, platform: props.model.platform, ...counts, ...(!isToken.value ? { count: count.value, size_tier: size.value, duration_seconds: mode.value === 'video' ? duration.value : 0 } : {}) }, controller.signal)
    if (current === revision) result.value = quote
  } catch {
    if (current === revision) error.value = t('modelPlaza.estimate.failed')
  } finally {
    if (current === revision) loading.value = false
  }
}
</script>
