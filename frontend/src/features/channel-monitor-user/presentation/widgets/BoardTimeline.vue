<template>
  <span ref="strip"><slot v-if="visible" /></span>
</template>

<script lang="ts">
// Keep the fixed-height strip in layout. Only its expensive bucket nodes
// enter and leave the DOM, with one observer for the whole board.
const listeners = new WeakMap<Element, (visible: boolean) => void>()
let observer: IntersectionObserver | undefined
let observed = 0
</script>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

const strip = ref<HTMLElement>()
const visible = ref(typeof IntersectionObserver === 'undefined')
onMounted(() => {
  if (!strip.value || typeof IntersectionObserver === 'undefined') return
  observer ??= new IntersectionObserver(entries => {
    for (const entry of entries) listeners.get(entry.target)?.(entry.isIntersecting)
  }, { rootMargin: '480px 0px' })
  listeners.set(strip.value, value => { visible.value = value })
  observer.observe(strip.value)
  observed++
})
onBeforeUnmount(() => {
  if (!strip.value || !listeners.delete(strip.value)) return
  observer?.unobserve(strip.value)
  if (--observed === 0) {
    observer?.disconnect()
    observer = undefined
  }
})
</script>
