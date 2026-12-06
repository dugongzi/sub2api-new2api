<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import { platformIconClass } from '@/core/utils/platformColors'
import type { GroupPlatform } from '@/types'
import type { Kind, Target } from '../../data/datasources/accountGroupCanvas'

const props = defineProps<{
  stats: { accounts: number; groups: number; links: number } | undefined
  totals: Partial<Record<Kind, number>>
  kind: Kind
  items: Target[] | undefined
  total: number
  page: number
  pageSize: number
  activeId?: number
}>()
const emit = defineEmits<{
  'update:kind': [kind: Kind]
  page: [page: number]
  locate: [item: Target]
}>()
const { t } = useI18n()
const n = (key: string, values?: Record<string, unknown>) => t(`admin.accounts.canvasNav.${key}`, values ?? {})
const fmt = (value: number) => Number(value).toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
const pages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
</script>

<template>
  <i18n-t keypath="admin.accounts.canvasNav.note" tag="p" class="note" scope="global">
    <template #op><b>{{ n('noteOp') }}</b></template>
    <template #blank><b>{{ n('noteBlank') }}</b></template>
  </i18n-t>
  <h3>{{ n('legend') }}</h3>
  <div class="legend">
    <div><Icon name="user" size="sm" />{{ n('legendAccount') }}</div>
    <div><Icon name="folder" size="sm" />{{ n('legendGroup') }}</div>
    <div><Icon name="link" size="sm" />{{ n('legendLink') }}</div>
  </div>
  <h3>{{ n('overview') }}</h3>
  <div class="stats">
    <div class="stat"><b>{{ stats?.accounts ?? '—' }}</b><span>{{ n('account') }}</span></div>
    <div class="stat"><b>{{ stats?.groups ?? '—' }}</b><span>{{ n('group') }}</span></div>
    <div class="stat"><b>{{ stats?.links ?? '—' }}</b><span>{{ n('links') }}</span></div>
  </div>
  <div class="nav-block">
    <div class="nav-tabs" role="tablist">
      <button
        v-for="k in ['account', 'group'] as const"
        :key="k"
        type="button"
        role="tab"
        class="nav-tab"
        :class="{ active: kind === k }"
        :aria-selected="kind === k"
        @click="emit('update:kind', k)"
      >
        {{ n(k) }} <b>{{ totals[k] ?? '—' }}</b>
      </button>
    </div>
    <div class="nav-list-scroll">
      <div
        v-for="item in items"
        :key="item.id"
        class="group-item"
        :class="{ 'acc-nav': kind === 'account', current: activeId === item.id }"
        role="button"
        tabindex="0"
        @click="emit('locate', item)"
        @keydown.enter.prevent="emit('locate', item)"
      >
        <div class="g-top">
          <span class="g-name">
            <PlatformIcon :platform="item.platform as GroupPlatform" :class="platformIconClass(item.platform)" size="xs" />
            <span class="nm" :title="item.name">{{ item.name }}</span>
          </span>
          <span v-if="item.rate_multiplier != null" class="g-rate">{{ fmt(item.rate_multiplier) }}x</span>
        </div>
        <div v-if="kind === 'group'" class="g-meta">{{ n('relationCount', { count: item.relation_count ?? 0 }) }}</div>
      </div>
      <div v-if="items && !items.length" class="empty">{{ n(kind === 'account' ? 'emptyAccount' : 'emptyGroup') }}</div>
    </div>
    <div class="nav-pager">
      <button type="button" :disabled="page <= 1" :aria-label="t('admin.accounts.canvas.previous')" @click="emit('page', page - 1)">‹</button>
      <span class="pg-cur">{{ page }}/{{ pages }}</span>
      <button type="button" :disabled="page >= pages" :aria-label="t('admin.accounts.canvas.next')" @click="emit('page', page + 1)">›</button>
      <span class="pg-info">{{ n('items', { count: total }) }}</span>
    </div>
  </div>
</template>

<style scoped>
h3 { margin: 0 0 10px; font-size: 12px; font-weight: 700; color: var(--muted); letter-spacing: .04em; text-transform: uppercase; }
.note { margin: 0 0 16px; padding: 10px 11px; border: 1px solid var(--teal-line); border-radius: 9px; background: var(--soft); color: var(--teal-ink); font-size: 11.5px; line-height: 1.65; }
.note b { font-weight: 700; }
.legend { display: grid; gap: 7px; margin-bottom: 18px; font-size: 11.5px; color: var(--ink-4); }
.legend div { display: flex; align-items: center; }
.legend :deep(svg) { color: var(--muted); }
.stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; margin-bottom: 18px; }
.stat { padding: 8px 4px; border: 1px solid var(--line); border-radius: 8px; background: var(--surface); text-align: center; }
.stat b { display: block; font-size: 16px; line-height: 1.2; color: var(--ink); }
.stat span { color: var(--muted); font-size: 10px; }
.nav-block { flex: 1; min-height: 0; display: flex; flex-direction: column; }
.nav-tabs { display: flex; gap: 4px; margin-bottom: 10px; border-bottom: 1px solid var(--line); }
.nav-tab { flex: 1; height: 32px; border: 0; border-bottom: 2px solid transparent; background: transparent; color: var(--muted); font: inherit; font-size: 12px; font-weight: 600; cursor: pointer; white-space: nowrap; display: inline-flex; align-items: center; justify-content: center; gap: 6px; }
.nav-tab.active { border-bottom-color: var(--c-account); color: var(--teal); }
.nav-tab b { font-size: 10px; padding: 1px 6px; border-radius: 999px; background: var(--subtle); color: var(--muted); font-variant-numeric: tabular-nums; }
.nav-tab.active b { background: var(--soft); color: var(--c-account); }
.nav-list-scroll { flex: 1; min-height: 80px; overflow-y: auto; overscroll-behavior: contain; padding: 2px 6px 4px 2px; display: grid; align-content: start; gap: 11px; }
.nav-list-scroll::-webkit-scrollbar { width: 6px; }
.nav-list-scroll::-webkit-scrollbar-thumb { background: var(--line-3); border-radius: 6px; }
.group-item { min-width: 0; padding: 12px; border: 1px solid var(--line); border-radius: 9px; background: var(--surface); cursor: pointer; }
.group-item:hover, .group-item.current { border-color: var(--violet-line-2); background: var(--violet-bg); }
.group-item.acc-nav:hover, .group-item.acc-nav.current { border-color: var(--c-account); background: var(--soft); }
.g-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-size: 12px; font-weight: 650; }
.g-name { display: inline-flex; align-items: center; gap: 6px; min-width: 0; flex: 1; }
.g-name :deep(svg) { flex: 0 0 auto; }
.nm { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; flex: 1; }
.g-rate { color: var(--c-group); font-variant-numeric: tabular-nums; flex: 0 0 auto; }
.g-meta { margin-top: 7px; color: var(--faint); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.empty { color: var(--muted); }
.nav-pager { display: flex; align-items: center; justify-content: center; gap: 6px; margin-top: 9px; font-size: 11px; color: var(--muted); flex: 0 0 auto; }
.nav-pager button { height: 26px; min-width: 26px; padding: 0 7px; border: 1px solid var(--line); border-radius: 6px; background: var(--surface); color: var(--ink-4); font: inherit; font-size: 11px; cursor: pointer; }
.nav-pager button:hover:not(:disabled) { border-color: var(--c-account); color: var(--c-account); }
.nav-pager button:disabled { opacity: .4; cursor: not-allowed; }
.pg-cur { display: inline-flex; align-items: center; justify-content: center; min-width: 52px; height: 26px; padding: 0 7px; border: 1px solid var(--c-account); border-radius: 6px; background: var(--soft); color: var(--teal); font-weight: 700; font-variant-numeric: tabular-nums; }
.pg-info { margin-left: 2px; font-variant-numeric: tabular-nums; }
</style>
