<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/common/widgets/forms/Select.vue'

const props = defineProps<{
  modelValue?: number
  placeholder?: string
  label: string
  allowForever?: boolean
  disabled?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: number] }>()
const { t } = useI18n()
const presets = [1, 3, 7, 14, 30, 60, 90, 180, 365]
const custom = ref(false)
const options = computed(() => [
  ...(props.allowForever ? [{ value: 0, label: t('admin.ops.systemLogs.retentionForever') }] : []),
  ...presets.map(days => ({ value: days, label: t('admin.ops.systemLogs.retentionDaysOption', { days }) })),
  { value: 'custom', label: t('admin.ops.systemLogs.retentionDaysCustom') }
])
const selection = computed(() => {
  if (custom.value) return 'custom'
  const days = props.modelValue
  if (days === undefined || presets.includes(days) || (props.allowForever && days === 0)) return days
  return 'custom'
})

function select(value: string | number | boolean | null | undefined) {
  custom.value = value === 'custom'
  if (typeof value === 'number') emit('update:modelValue', value)
}
</script>

<template>
  <div class="space-y-2">
    <Select :model-value="selection" :options="options" :placeholder="placeholder" :aria-label="label" :disabled="disabled" @update:model-value="select" />
    <input
      v-if="selection === 'custom'"
      :value="modelValue"
      :disabled="disabled"
      type="number"
      min="1"
      max="3650"
      step="1"
      class="input"
      :aria-label="`${label}: ${t('admin.ops.systemLogs.retentionDaysCustom')}`"
      @input="emit('update:modelValue', ($event.target as HTMLInputElement).valueAsNumber)"
    />
  </div>
</template>
