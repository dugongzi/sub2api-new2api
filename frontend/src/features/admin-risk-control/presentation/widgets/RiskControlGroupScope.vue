<template>
  <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
    <div>
      <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.riskControl.groupScope') }}</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.riskControl.groupScopeHint') }}</p>
    </div>
    <div class="inline-flex rounded-lg bg-gray-100 p-1 dark:bg-dark-700">
      <button
        type="button"
        class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
        :class="allGroups ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-800 dark:text-white' : 'text-gray-500 dark:text-gray-400'"
        @click="allGroups = true"
      >
        {{ t('admin.riskControl.allGroups') }}
      </button>
      <button
        type="button"
        class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
        :class="!allGroups ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-800 dark:text-white' : 'text-gray-500 dark:text-gray-400'"
        @click="allGroups = false"
      >
        {{ t('admin.riskControl.selectedGroups') }}
      </button>
    </div>
  </div>

  <div v-if="!allGroups" class="space-y-4">
    <div class="relative">
      <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
      <input v-model.trim="groupSearch" type="search" class="input pl-9" :placeholder="t('admin.riskControl.searchGroups')" />
    </div>
    <div class="flex flex-wrap items-center gap-3 text-sm">
      <span data-testid="selected-groups-counter">{{ t('admin.riskControl.groupSelectedCount', { selected: selected.size, total: groups.length }) }}</span>
      <button type="button" class="btn btn-secondary" data-testid="groups-select-filtered" :disabled="!filteredGroups.length" @click="selectFiltered">
        {{ t('admin.riskControl.selectFilteredGroups') }}
      </button>
      <button type="button" class="btn btn-secondary" :disabled="!selected.size" @click="groupIds = []">
        {{ t('admin.riskControl.clearSelectedGroups') }}
      </button>
      <label class="inline-flex items-center gap-2">
        <input v-model="selectedOnly" type="checkbox" />
        {{ t('admin.riskControl.showOnlySelectedGroups') }}
      </label>
    </div>
    <div class="grid max-h-[420px] grid-cols-1 gap-3 overflow-y-auto pr-1 md:grid-cols-2 xl:grid-cols-3">
      <button
        v-for="group in filteredGroups"
        :key="group.id"
        type="button"
        class="flex min-h-20 items-center justify-between rounded-lg border p-4 text-left transition-colors"
        :class="selected.has(group.id) ? 'border-primary-300 bg-primary-50 dark:border-primary-700 dark:bg-primary-900/20' : 'border-gray-100 hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-700/60'"
        :aria-pressed="selected.has(group.id)"
        @click="toggleGroup(group.id)"
      >
        <span class="min-w-0">
          <span class="block truncate text-sm font-semibold text-gray-900 dark:text-white">{{ group.name }}</span>
          <span class="mt-1 inline-flex rounded-md bg-gray-100 px-2 py-0.5 text-xs text-gray-500 dark:bg-dark-700 dark:text-gray-400">{{ group.platform }}</span>
        </span>
        <span
          class="flex h-5 w-5 flex-shrink-0 items-center justify-center rounded-full border"
          :class="selected.has(group.id) ? 'border-primary-500 bg-primary-500 text-white' : 'border-gray-300 text-transparent dark:border-dark-500'"
        >
          <Icon name="check" size="xs" :stroke-width="2" />
        </span>
      </button>
      <p v-if="filteredGroups.length === 0" class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.riskControl.noGroups') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import type { AdminGroup } from '@/types'

const props = defineProps<{ groups: AdminGroup[] }>()
const allGroups = defineModel<boolean>('allGroups', { required: true })
const groupIds = defineModel<number[]>('groupIds', { required: true })
const { t } = useI18n()
const groupSearch = ref('')
const selectedOnly = ref(false)
const selected = computed(() => new Set(groupIds.value))
const filteredGroups = computed(() => {
  const keyword = groupSearch.value.toLowerCase()
  return props.groups.filter(group =>
    (!selectedOnly.value || selected.value.has(group.id)) &&
    (group.name.toLowerCase().includes(keyword) || String(group.platform).toLowerCase().includes(keyword))
  )
})

function selectFiltered() {
  groupIds.value = [...new Set([...groupIds.value, ...filteredGroups.value.map(group => group.id)])]
}

function toggleGroup(id: number) {
  groupIds.value = selected.value.has(id) ? groupIds.value.filter(value => value !== id) : [...groupIds.value, id]
}
</script>
