<template>
  <p v-if="progress && Number(progress.minimum) > 0" class="text-sm text-gray-600 dark:text-dark-300">
    {{ t(progress.eligible ? 'activityCenter.recharge.unlocked' : 'activityCenter.recharge.locked', { ...progress }) }}
  </p>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { UserActivityCampaign } from '@/types'

defineProps<{ progress?: UserActivityCampaign['recharge'] }>()
const { t } = useI18n()
</script>
