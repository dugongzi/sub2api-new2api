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
const data = computed(() => (props.data ?? {}) as { label?: string; title?: string; color?: string; level?: string; active?: boolean })
// Selection is the canvas's own state; vue-flow's internal `selected` does not follow it.
const selected = computed(() => !!data.value.active)
const warned = computed(() => data.value.level === 'danger' || data.value.level === 'warn')
const badgeFill = computed(() => data.value.level === 'off' ? '#fff' : warned.value ? (data.value.level === 'danger' ? '#fef2f2' : '#fffbeb') : selected.value ? data.value.color : '#fff')
const badgeStroke = computed(() => data.value.level === 'off' ? '#cbd5e1' : data.value.color)
const badgeText = computed(() => data.value.level === 'off' ? '#94a3b8' : !warned.value && selected.value ? '#fff' : data.value.color)
</script>

<template>
  <g class="canvas-edge" :class="{ hoverable: data.level !== 'danger' && !selected, active: selected }" :style="{ opacity: style?.opacity }">
    <title v-if="data.title">{{ data.title }}</title>
    <BaseEdge :path="path[0]" :style="{ ...style, opacity: undefined, strokeWidth: `calc(${style?.strokeWidth ?? 2}px * var(--lod-k, 1))` }" :marker-end="markerEnd" :interaction-width="16" />
    <g v-if="data.label" :transform="`translate(${path[1]}, ${path[2]})`">
      <g class="canvas-edge-badge">
        <rect x="-15" y="-10" width="30" height="20" rx="10" :fill="badgeFill" :stroke="badgeStroke" stroke-width="1.4" />
        <text x="0" y="1" text-anchor="middle" dominant-baseline="middle" :fill="badgeText" font-size="10" font-weight="700">{{ data.label }}</text>
      </g>
    </g>
  </g>
</template>

<style scoped>
/* Prototype `.edge-group:hover .edge-line`: thicken on hover; selected and danger edges keep their own width. */
.canvas-edge :deep(.vue-flow__edge-path) { transition: stroke-width .12s; }
.canvas-edge.hoverable:hover :deep(.vue-flow__edge-path) { stroke-width: calc(2.8px * var(--lod-k, 1)) !important; }
/* Compact level of detail: priority badges are unreadable clutter; only the selected edge keeps its badge, scaled up. */
:global(.lod-compact) .canvas-edge:not(.active) .canvas-edge-badge { display: none; }
:global(.lod-compact) .canvas-edge.active .canvas-edge-badge { transform: scale(var(--lod-k)); transform-box: fill-box; transform-origin: center; }
</style>
