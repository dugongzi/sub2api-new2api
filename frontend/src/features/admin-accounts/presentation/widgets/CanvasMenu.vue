<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import { GROUP_PLATFORM_OPTIONS } from '@/core/constants/platforms'
import type { Kind } from '../../data/datasources/accountGroupCanvas'

defineProps<{ platform: string; exportDisabled?: boolean }>()
const emit = defineEmits<{
  'update:platform': [value: string]
  platformChange: []
  search: []
  create: [kind: Kind]
  layout: []
  fit: []
  reset: []
  export: []
  close: []
}>()
const { t } = useI18n()
const text = (key: string) => t(`admin.accounts.canvas.${key}`)
const viewText = (key: string) => t(`admin.accounts.canvasView.${key}`)
</script>

<template>
  <div class="popover menu">
    <button @click="emit('search')">
      <Icon name="search" size="sm" /> {{ text('search') }}
      <kbd>Ctrl K</kbd>
    </button>
    <label>
      {{ t('admin.accounts.platform') }}
      <select
        :value="platform"
        @change="emit('update:platform', ($event.target as HTMLSelectElement).value); emit('platformChange')"
      >
        <option value="">{{ t('common.all') }}</option>
        <option v-for="p in GROUP_PLATFORM_OPTIONS" :key="p.value" :value="p.value">{{ p.label }}</option>
      </select>
    </label>
    <button @click="emit('create', 'account')">＋ {{ t('admin.accounts.createAccount') }}</button>
    <button @click="emit('create', 'group')">＋ {{ t('admin.groups.createGroup') }}</button>
    <button @click="emit('layout')">{{ viewText('layout') }}</button>
    <button @click="emit('fit')">{{ text('fit') }}</button>
    <button @click="emit('reset')">{{ viewText('reset') }}</button>
    <button :disabled="exportDisabled" @click="emit('export')">{{ text('exportJson') }}</button>
    <button @click="emit('close')">{{ t('common.close') }}</button>
  </div>
</template>
