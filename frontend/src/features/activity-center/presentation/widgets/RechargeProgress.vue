<template>
  <p v-if="progress && Number(progress.minimum) > 0" class="text-sm text-gray-600 dark:text-dark-300">
    {{ t(progress.eligible ? 'activityCenter.recharge.unlocked' : 'activityCenter.recharge.locked', { ...progress }) }}
  </p>
  <p v-if="progress?.inflation" class="text-sm font-medium text-primary-700 dark:text-primary-300">{{ t('activityCenter.quota.progress', { ...progress.inflation }) }}</p>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { UserActivityCampaign } from '@/types'

defineProps<{ progress?: UserActivityCampaign['recharge'] }>()
const { t } = useI18n()
</script>
