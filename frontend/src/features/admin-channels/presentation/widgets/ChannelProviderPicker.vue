<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import { platformTextClass } from '@/core/utils/platformColors'
import { groupPlatformLabel } from '@/features/admin-groups/groupsLocale'
import { channelPlatformOrder } from '../channelFormCodec'

const props = defineProps<{ options: string[]; configured: string[]; current?: string }>()
const emit = defineEmits<{ select: [platform: string] }>()
const { t } = useI18n()
const query = ref('')
const category = ref('all')
const categories = computed(() => [
  { id: 'all', label: t('admin.channels.wizard.all') },
  { id: 'vendors', label: t('admin.channels.wizard.vendors') },
  { id: 'platforms', label: t('admin.channels.wizard.platforms') }
])
const vendors = new Set(['anthropic', 'openai', 'gemini', 'grok', 'kimi', 'zhipu', 'deepseek', 'minimax', 'typesafe'])
const choices = computed(() => {
  const search = query.value.trim().toLowerCase()
  return props.options.flatMap(platform => {
    if (category.value !== 'all' && vendors.has(platform) !== (category.value === 'vendors')) return []
    const icon = channelPlatformOrder.find(item => item === platform)
    const label = icon ? groupPlatformLabel(t, icon) : platform
    if (!`${platform} ${label}`.toLowerCase().includes(search)) return []
    return [{ platform, label, icon }]
  })
})
</script>

<template>
  <section class="space-y-4 py-2">
    <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.channels.wizard.chooseHint') }}</p>
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex rounded-lg bg-gray-100 p-1 dark:bg-dark-900">
        <button v-for="tab in categories" :key="tab.id" type="button" :aria-pressed="category === tab.id"
          class="rounded-md px-3 py-1.5 text-sm" :class="category === tab.id ? 'bg-white shadow-sm dark:bg-dark-700' : 'text-gray-500'"
          @click="category = tab.id">{{ tab.label }}</button>
      </div>
      <input v-model="query" type="search" class="input sm:max-w-xs" :aria-label="t('admin.channels.wizard.search')"
        :placeholder="t('admin.channels.wizard.search')" />
    </div>
    <div class="grid grid-cols-2 gap-3 lg:grid-cols-3">
      <button v-for="option in choices" :key="option.platform" type="button"
        :data-testid="`channel-provider-${option.platform}`" :aria-pressed="current === option.platform"
        :disabled="configured.includes(option.platform) && option.platform !== current"
        class="flex min-w-0 items-center gap-3 rounded-xl border p-4 text-left text-sm font-medium enabled:hover:border-primary-500 disabled:opacity-50 dark:border-dark-600"
        :class="{ 'ring-2 ring-primary-500': current === option.platform }" @click="emit('select', option.platform)">
        <PlatformIcon :platform="option.icon" size="md" :class="platformTextClass(option.platform)" />
        <span class="truncate">{{ option.label }}</span>
      </button>
    </div>
    <p v-if="!choices.length" role="status" class="py-8 text-center text-sm text-gray-500">{{ t('admin.channels.wizard.noMatches') }}</p>
  </section>
</template>
