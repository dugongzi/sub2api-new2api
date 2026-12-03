<script setup lang="ts">
const enabled = defineModel<boolean>({ required: true })
defineProps<{ label: string; hint: string; inputTestId?: string }>()
</script>

<template>
  <div>
    <label class="flex items-center gap-2 cursor-pointer">
      <input v-model="enabled" type="checkbox" :data-testid="inputTestId"
             class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500" />
      <span class="input-label mb-0">{{ label }}</span>
    </label>
    <p class="mt-1 ml-6 text-xs text-gray-400">{{ hint }}</p>
  </div>
</template>
