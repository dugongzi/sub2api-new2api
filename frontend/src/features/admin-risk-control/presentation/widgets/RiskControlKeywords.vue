<template>
  <div class="mb-2 flex items-center justify-between">
    <label for="blocked-keywords" class="input-label mb-0">{{ t('admin.riskControl.blockedKeywords') }}</label>
    <span data-testid="blocked-keyword-count" class="rounded-md bg-gray-100 px-2 py-1 text-xs text-gray-500 dark:bg-dark-700 dark:text-gray-300">
      {{ t('admin.riskControl.blockedKeywordCount', { count }) }}
    </span>
  </div>
  <textarea
    id="blocked-keywords"
    v-model="text"
    data-testid="blocked-keywords-textarea"
    class="input min-h-52 resize-y font-mono text-sm"
    :placeholder="t('admin.riskControl.blockedKeywordsPlaceholder')"
    :disabled="disabled"
    @blur="refresh"
  ></textarea>
  <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
    {{ t('admin.riskControl.blockedKeywordsLimit', { max: BLOCKED_KEYWORD_MAX }) }}
  </p>
</template>

<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { BLOCKED_KEYWORD_MAX } from '../composables/riskControlValidation'
import { parseBlockedKeywords } from '../composables/riskControlFormResolvers'

defineProps<{ disabled: boolean }>()
const text = defineModel<string>({ required: true })
const { t } = useI18n()
const count = ref(parseBlockedKeywords(text.value).length)
let timer: ReturnType<typeof setTimeout> | undefined
function refresh() {
  clearTimeout(timer)
  count.value = parseBlockedKeywords(text.value).length
}
watch(text, () => {
  clearTimeout(timer)
  timer = setTimeout(refresh, 250)
})
onUnmounted(() => clearTimeout(timer))
</script>
