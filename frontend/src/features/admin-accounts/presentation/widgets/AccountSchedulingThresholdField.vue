<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ mode: 'create' | 'edit' }>()
const enabled = defineModel<boolean>('enabled', { required: true })
const percent = defineModel<number | string>('percent', { required: true })
const { t } = useI18n()
</script>

<template>
  <div class="border-t border-gray-200 pt-4 dark:border-dark-600"
    :data-testid="mode === 'create' ? 'create-account-scheduling-threshold' : 'account-scheduling-threshold-section'">
    <label class="flex items-center justify-between gap-3">
      <span class="input-label mb-0">{{ t('admin.accounts.accountSchedulingThresholdOverride') }}</span>
      <input v-model="enabled" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600"
        :data-testid="mode === 'create' ? 'create-account-scheduling-threshold-enabled' : 'account-scheduling-threshold-override-enabled'" />
    </label>
    <p class="input-hint">{{ t('admin.accounts.accountSchedulingThresholdOverrideHint') }}</p>
    <label v-if="enabled" class="mt-3 block">
      <span class="input-label">{{ t('admin.accounts.accountSchedulingThresholdOverrideValue') }}</span>
      <input v-model.number="percent" type="number" min="1" max="100" class="input"
        :data-testid="mode === 'create' ? 'create-account-scheduling-threshold-value' : 'account-scheduling-threshold-override-value'" />
      <span class="input-hint">{{ t('admin.accounts.accountSchedulingThresholdOverrideDisabledHint') }}</span>
    </label>
  </div>
</template>
