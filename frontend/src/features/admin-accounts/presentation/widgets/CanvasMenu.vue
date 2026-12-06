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
const m = (key: string, values?: Record<string, unknown>) => t(`admin.accounts.canvasMenu.${key}`, values ?? {})
</script>

<template>
  <div class="menu-pop" role="menu">
    <button type="button" class="menu-item" role="menuitem" @click="emit('search')">
      <Icon name="search" size="sm" />{{ m('search') }}<kbd>Ctrl K</kbd>
    </button>
    <div class="menu-sep" />
    <label class="menu-field">{{ m('platform') }}
      <select
        class="tool"
        :value="platform"
        :aria-label="m('platform')"
        @change="emit('update:platform', ($event.target as HTMLSelectElement).value); emit('platformChange')"
      >
        <option v-for="p in GROUP_PLATFORM_OPTIONS" :key="p.value" :value="p.value">{{ m('platformOption', { name: p.label }) }}</option>
        <option value="">{{ m('allPlatforms') }}</option>
      </select>
    </label>
    <div class="menu-sep" />
    <button type="button" class="menu-item" role="menuitem" @click="emit('create', 'account')"><Icon name="plus" size="sm" />{{ m('addAccount') }}</button>
    <button type="button" class="menu-item" role="menuitem" @click="emit('create', 'group')"><Icon name="folder" size="sm" />{{ m('addGroup') }}</button>
    <button type="button" class="menu-item" role="menuitem" @click="emit('layout')"><Icon name="grid" size="sm" />{{ m('layout') }}</button>
    <button type="button" class="menu-item" role="menuitem" @click="emit('fit')"><Icon name="fit" size="sm" />{{ m('fit') }}</button>
    <div class="menu-sep" />
    <button type="button" class="menu-item" role="menuitem" @click="emit('reset')"><Icon name="x" size="sm" />{{ m('clearSearch') }}</button>
    <button type="button" class="menu-item" role="menuitem" :disabled="exportDisabled" @click="emit('export')"><Icon name="download" size="sm" />{{ m('export') }}</button>
    <button type="button" class="menu-item" role="menuitem" @click="emit('close')"><Icon name="x" size="sm" />{{ m('close') }}</button>
  </div>
</template>

<style scoped>
.menu-pop { position: absolute; right: 0; top: 38px; z-index: 40; width: 230px; padding: 6px; border: 1px solid var(--line); border-radius: 10px; background: var(--surface); box-shadow: 0 16px 38px color-mix(in srgb, var(--shadow) 14%, transparent); }
.menu-item { display: flex; align-items: center; gap: 8px; width: 100%; min-height: 34px; padding: 0 10px; border: 0; border-radius: 7px; background: transparent; color: var(--ink-2); font: inherit; font-size: 12px; text-align: left; cursor: pointer; }
.menu-item:hover:enabled { background: var(--subtle); color: var(--ink); }
.menu-item:disabled { opacity: .4; cursor: not-allowed; }
.menu-item :deep(svg) { color: var(--muted); }
.menu-item kbd { margin-left: auto; padding: 1px 5px; border: 1px solid var(--line); border-radius: 4px; background: var(--subtle); color: var(--faint); font-size: 10px; font-family: inherit; }
.menu-sep { height: 1px; margin: 5px 4px; background: var(--line); }
.menu-field { display: block; padding: 7px 10px; font-size: 11px; color: var(--muted); }
.tool { width: 100%; height: 32px; margin-top: 5px; padding: 0 8px; border: 1px solid var(--line); border-radius: 7px; background: var(--surface); color: var(--ink-4); font: inherit; font-size: 12px; }
</style>
