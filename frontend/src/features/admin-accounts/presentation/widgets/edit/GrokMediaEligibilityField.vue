<template>
  <div data-testid="grok-media-eligibility-card" class="space-y-2">
    <label for="grok-media-mode" class="input-label">{{ t(`${key}.title`) }}</label>
    <p class="input-hint">{{ t(`${key}.hint`) }}</p>
    <select id="grok-media-mode" v-model="mode" data-testid="grok-media-eligibility-mode" class="input" :disabled="!state || disabled">
      <option v-for="option in modes" :key="option" :value="option">{{ t(`${key}.${option}`) }}</option>
    </select>
    <p v-if="error" role="alert">{{ t(`${key}.loadFailed`) }}</p>
    <p v-else-if="!state">{{ t(`${key}.loading`) }}</p>
    <p v-else data-testid="grok-media-eligibility-status">
      {{ t(`${key}.current`) }} {{ t(`${key}.${state.eligible ? 'eligible' : 'ineligible'}`) }} · {{ t(`${key}.reasons.${state.reason}`) }}
    </p>
    <p v-if="mode === 'enabled'" class="input-hint">{{ t(`${key}.forceEnableWarning`) }}</p>
    <p v-else-if="mode === 'auto'" class="input-hint">{{ t(`${key}.autoHint`) }}</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Account } from '@/types'
import { getGrokMediaEligibility, updateGrokMediaEligibility, type GrokMediaEligibilityMode, type GrokMediaEligibilityState } from '../../../data/datasources/grokMediaEligibilityDatasource'

const props = defineProps<{ accountId: number; disabled: boolean }>()
const { t } = useI18n()
const key = 'admin.accounts.grokMediaEligibility'
const modes = ['auto', 'enabled', 'disabled'] as const
const mode = ref<GrokMediaEligibilityMode>('auto')
const state = ref<GrokMediaEligibilityState>()
const error = ref(false)
async function load() {
  try {
    state.value = await getGrokMediaEligibility(props.accountId)
    mode.value = state.value.mode
  } catch {
    error.value = true
    state.value = undefined
  }
}
onMounted(load)

async function save(id: number, updated: Account) {
  if (id !== props.accountId || !state.value || state.value.mode === mode.value) return true
  let ok = true
  try {
    state.value = await updateGrokMediaEligibility(id, mode.value)
  } catch {
    ok = false
    await load()
  }
  if (state.value) {
    const extra = { ...updated.extra }
    if (state.value.mode === 'auto') delete extra.grok_media_eligible
    else extra.grok_media_eligible = state.value.mode === 'enabled'
    updated.extra = extra
  }
  return ok
}
defineExpose({ save })
</script>
