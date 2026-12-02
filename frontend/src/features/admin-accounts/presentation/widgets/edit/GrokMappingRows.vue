<template>
  <div class="mb-3 grid grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)_2rem] items-center gap-2">
    <span class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.grokMapping.requestColumn') }}</span>
    <span class="col-span-2 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.grokMapping.targetColumn') }}</span>
    <div v-for="(row, index) in rows" :key="rowKey(row)" class="contents" data-testid="grok-model-mapping-row">
      <input v-model="row.from" class="input min-w-0" :placeholder="t('admin.accounts.requestModel')"
        :aria-label="t('admin.accounts.grokMapping.requestRow', { index: index + 1 })" />
      <input v-model="row.to" class="input min-w-0" :placeholder="t('admin.accounts.actualModel')"
        :aria-label="t('admin.accounts.grokMapping.targetRow', { index: index + 1 })" />
      <button type="button" class="rounded p-2 text-gray-500 hover:text-red-600 dark:text-gray-400"
        :aria-label="t('admin.accounts.grokMapping.removeRow', { index: index + 1 })" @click="$emit('remove', index)">
        <Icon name="trash" size="sm" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import type { ModelMapping } from '../../accountFormPolicy'

defineProps<{ rows: ModelMapping[]; rowKey: (row: ModelMapping) => string }>()
defineEmits<{ remove: [index: number] }>()
const { t } = useI18n()
</script>
