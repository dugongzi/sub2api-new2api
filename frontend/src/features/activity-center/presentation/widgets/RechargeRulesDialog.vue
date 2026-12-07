<template>
  <BaseDialog :show="true" :title="t('activityCenter.recharge.settings')" @close="close">
    <p v-if="error" role="alert" class="text-red-600">{{ error }}</p>
    <form v-if="rules" id="activity-recharge-rules" class="space-y-4" @submit.prevent="save">
      <label class="block">{{ t('activityCenter.recharge.global') }}
        <input v-model="rules.minimum" required :pattern="amountPattern" inputmode="decimal" class="input" />
      </label>
      <h3 class="font-medium">{{ t('activityCenter.recharge.campaigns') }}</h3>
      <fieldset v-for="item in rules.campaigns" :key="item.id" class="space-y-2 rounded-lg border p-3">
        <legend>{{ item.title }}</legend>
        <select class="input" :aria-label="item.title" :value="item.minimum === null ? 'inherit' : 'custom'" @change="item.minimum = ($event.target as HTMLSelectElement).value === 'inherit' ? null : rules.minimum">
          <option value="inherit">{{ t('activityCenter.recharge.inherit') }}</option>
          <option value="custom">{{ t('activityCenter.recharge.custom') }}</option>
        </select>
        <input v-if="item.minimum !== null" v-model="item.minimum" required :pattern="amountPattern" inputmode="decimal" :aria-label="t('activityCenter.recharge.custom')" class="input" />
        <p class="text-sm">{{ t('activityCenter.recharge.effective', { amount: item.minimum ?? rules.minimum }) }}</p>
      </fieldset>
    </form>
    <p v-else-if="!error">{{ t('common.loading') }}</p>
    <template #footer>
      <button class="btn btn-secondary" :disabled="saving" @click="close">{{ t('common.cancel') }}</button>
      <button class="btn btn-primary" type="submit" form="activity-recharge-rules" :disabled="!rules || saving">{{ t('common.save') }}</button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import api, { type RechargeRules } from '../../data/datasources/adminActivityCenterDatasource'

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const rules = ref<RechargeRules>()
const original = new Map<number, string | null>()
const error = ref('')
const saving = ref(false)
const amountPattern = String.raw`[0-9]{1,12}(\.[0-9]{1,8})?`
function close() { if (!saving.value) emit('close') }
onMounted(async () => {
  try {
    rules.value = await api.getRechargeRules()
    for (const item of rules.value.campaigns) original.set(item.id, item.minimum)
  } catch (e) { error.value = e instanceof Error ? e.message : t('activityCenter.recharge.loadError') }
})
async function save() {
  if (!rules.value || saving.value) return
  saving.value = true
  error.value = ''
  try {
    await api.saveRechargeRules({ ...rules.value, campaigns: rules.value.campaigns.filter(item => original.get(item.id) !== item.minimum) })
    emit('close')
  } catch (e) { error.value = e instanceof Error ? e.message : t('activityCenter.recharge.saveError') }
  finally { saving.value = false }
}
</script>
