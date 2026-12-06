<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import { platformIconClass } from '@/core/utils/platformColors'
import type { GroupPlatform } from '@/types'
import type { Kind, Target } from '../../data/datasources/accountGroupCanvas'

const props = defineProps<{
  term: string
  kind: Kind
  hits: Target[]
  index: number
  state?: 'loading' | 'error'
}>()
const emit = defineEmits<{
  'update:term': [value: string]
  'update:kind': [value: Kind]
  choose: [hit?: Target]
  step: [delta: number]
  hover: [index: number]
  close: []
}>()
const { t } = useI18n()
const s = (key: string, values?: Record<string, unknown>) => t(`admin.accounts.canvasSearch.${key}`, values ?? {})
const fmt = (value: number) => Number(value).toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
const input = ref<HTMLInputElement>()

nextTick(() => {
  input.value?.focus()
  input.value?.select()
})

function step(delta: number) {
  emit('step', delta)
  const rows = input.value?.closest('.search-box')?.querySelectorAll('.search-result')
  rows?.[props.index]?.scrollIntoView({ block: 'nearest' })
}
function chooseKind(value: Kind) {
  emit('update:kind', value)
  input.value?.focus()
}
function sub(hit: Target) {
  const rate = hit.rate_multiplier == null ? '—' : `${fmt(hit.rate_multiplier)}x`
  return hit.kind === 'account' ? s('accountSub', { rate }) : s('groupSub', { rate, count: hit.relation_count ?? 0 })
}
</script>

<template>
  <div class="search-overlay" @click.self="emit('close')">
    <div class="search-box" role="dialog" aria-modal="true" :aria-label="s('title')">
      <div class="search-head">
        <Icon name="search" size="sm" />
        <input
          ref="input"
          :value="term"
          :placeholder="s('placeholder')"
          autocomplete="off"
          spellcheck="false"
          @input="emit('update:term', ($event.target as HTMLInputElement).value)"
          @keydown.down.prevent="step(1)"
          @keydown.up.prevent="step(-1)"
          @keydown.enter.prevent="emit('choose', hits[index])"
        />
        <button type="button" class="tool icon" :aria-label="s('close')" @click="emit('close')">×</button>
      </div>
      <div class="search-types" role="tablist" :aria-label="s('types')">
        <button
          v-for="k in ['account', 'group'] as const"
          :key="k"
          type="button"
          role="tab"
          class="search-type"
          :class="{ active: kind === k }"
          :aria-selected="kind === k"
          @click="chooseKind(k)"
        >
          {{ s(k) }}
        </button>
      </div>
      <div class="search-results">
        <button
          v-for="(hit, i) in hits"
          :key="`${hit.kind}-${hit.id}`"
          type="button"
          class="search-result"
          :class="{ active: index === i }"
          @mouseenter="emit('hover', i)"
          @click="emit('choose', hit)"
        >
          <PlatformIcon :platform="hit.platform as GroupPlatform" :class="platformIconClass(hit.platform)" />
          <span class="sr-main"><b>{{ hit.name }}</b><small>{{ sub(hit) }}</small></span>
          <span class="sr-platform">{{ hit.platform }}</span>
        </button>
        <div v-if="!hits.length && state === 'loading'" class="search-empty" role="status">{{ t('common.loading') }}</div>
        <div v-else-if="!hits.length && state !== 'error'" class="search-empty">{{ s('empty') }}</div>
      </div>
      <div class="search-foot">{{ s('foot') }}</div>
    </div>
  </div>
</template>

<style scoped>
.search-overlay { position: fixed; inset: 0; z-index: 80; display: grid; align-items: start; justify-items: center; padding-top: 11vh; background: rgba(15, 23, 42, .42); backdrop-filter: blur(2px); }
.search-box { width: min(560px, 92vw); overflow: hidden; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); box-shadow: 0 24px 60px color-mix(in srgb, var(--shadow) 24%, transparent); }
.search-head { display: flex; align-items: center; gap: 10px; padding: 12px 14px; border-bottom: 1px solid var(--line); color: var(--muted); }
.search-head input { flex: 1; min-width: 0; height: 30px; border: 0; outline: 0; background: transparent; font: inherit; font-size: 14px; color: var(--ink); }
.search-head input::placeholder { color: var(--faint); }
.tool { height: 32px; padding: 0 10px; border: 1px solid var(--line); border-radius: 7px; background: var(--surface); color: var(--ink-4); font-size: 12px; white-space: nowrap; cursor: pointer; }
.tool:hover { background: var(--subtle); color: var(--ink); }
.tool.icon { width: 32px; padding: 0; font-size: 18px; line-height: 1; }
.search-types { display: flex; gap: 6px; padding: 10px 14px 6px; }
.search-type { height: 28px; padding: 0 14px; border: 1px solid var(--line); border-radius: 999px; background: var(--surface); color: var(--muted-2); font: inherit; font-size: 12px; cursor: pointer; }
.search-type.active { border-color: var(--c-account); background: var(--soft); color: var(--teal); font-weight: 700; }
.search-results { max-height: 340px; overflow: auto; padding: 6px 8px 10px; }
.search-result { display: flex; align-items: center; gap: 10px; width: 100%; padding: 9px 10px; border: 0; border-radius: 8px; background: transparent; font: inherit; text-align: left; cursor: pointer; }
.search-result:hover, .search-result.active { background: var(--soft); }
.sr-main { display: grid; gap: 2px; flex: 1; min-width: 0; }
.sr-main b { font-size: 13px; color: var(--ink); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sr-main small { font-size: 11px; color: var(--muted-2); }
.sr-platform { font-size: 10px; padding: 2px 6px; border-radius: 999px; background: var(--subtle); color: var(--muted-2); }
.search-empty { padding: 26px 10px; text-align: center; color: var(--faint); font-size: 12px; }
.search-foot { padding: 9px 14px; border-top: 1px solid var(--line); color: var(--faint); font-size: 11px; text-align: center; }
</style>
