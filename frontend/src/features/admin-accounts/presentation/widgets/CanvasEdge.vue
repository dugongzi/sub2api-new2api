<script setup lang="ts">
import { computed } from 'vue'
import { BaseEdge, getBezierPath, type EdgeProps } from '@vue-flow/core'

const props = defineProps<EdgeProps>()
const path = computed(() => getBezierPath({
  sourceX: props.sourceX,
  sourceY: props.sourceY,
  targetX: props.targetX,
  targetY: props.targetY,
  sourcePosition: props.sourcePosition,
  targetPosition: props.targetPosition,
}))
const data = computed(() => (props.data ?? {}) as { label?: string; title?: string; color?: string; level?: string })
const badgeBackground = computed(() => data.value.level === 'danger' ? '#fef2f2' : data.value.level === 'warn' ? '#fffbeb' : '#fff')
const badgeText = computed(() => props.selected ? '#fff' : data.value.color)
</script>

<template>
  <BaseEdge :path="path[0]" :style="style" :marker-end="markerEnd" />
  <g v-if="data.label" :transform="`translate(${path[1]}, ${path[2]})`" class="canvas-edge-badge">
    <title>{{ data.title }}</title>
    <rect x="-15" y="-10" width="30" height="20" rx="10" :fill="selected ? data.color : badgeBackground" :stroke="data.color" stroke-width="1.4" />
    <text x="0" y="1" text-anchor="middle" dominant-baseline="middle" :fill="badgeText" font-size="10" font-weight="700">{{ data.label }}</text>
  </g>
</template>
