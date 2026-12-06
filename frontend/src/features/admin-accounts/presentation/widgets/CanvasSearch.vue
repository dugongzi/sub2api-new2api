<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import { platformLabel } from '@/core/utils/platformColors'
import type { GroupPlatform } from '@/types'
import type { Kind, Target } from '../../data/datasources/accountGroupCanvas'

const props = defineProps<{
  term: string
  kind: Kind
  hits: Target[]
  index: number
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
const text = (key: string) => t(`admin.accounts.canvas.${key}`)
const input = ref<HTMLInputElement>()

nextTick(() => input.value?.focus())

function step(delta: number) {
  emit('step', delta)
  const rows = input.value?.closest('.search-box')?.querySelectorAll('.search-result')
  rows?.[props.index]?.scrollIntoView({ block: 'nearest' })
}
</script>

<template>
  <div class="search-mask" @click.self="emit('close')">
    <section class="search-box">
      <div class="search-head">
        <input
          ref="input"
          :value="term"
          :placeholder="text('search')"
          :aria-label="text('search')"
          @input="emit('update:term', ($event.target as HTMLInputElement).value)"
          @keydown.down.prevent="step(1)"
          @keydown.up.prevent="step(-1)"
          @keydown.enter.prevent="emit('choose', hits[index])"
        />
        <button @click="emit('close')">×</button>
      </div>
      <div class="controls">
        <button
          v-for="k in ['account', 'group'] as const"
          :key="k"
          :aria-pressed="kind === k"
          @click="emit('update:kind', k)"
        >
          {{ text(k) }}
        </button>
      </div>
      <button
        v-for="(hit, i) in hits"
        :key="`${hit.kind}-${hit.id}`"
        class="row search-result"
        :class="{ current: index === i }"
        @mouseenter="emit('hover', i)"
        @click="emit('choose', hit)"
      >
        <PlatformIcon :platform="hit.platform as GroupPlatform" />
        <span><b>{{ hit.name }}</b><small>{{ text(hit.kind) }} #{{ hit.id }}</small></span>
        <small>{{ platformLabel(hit.platform) }}</small>
      </button>
      <p v-if="!hits.length" class="no-results">{{ text('searchEmpty') }}</p>
      <p class="search-foot">{{ text('searchHint') }}</p>
    </section>
  </div>
</template>
