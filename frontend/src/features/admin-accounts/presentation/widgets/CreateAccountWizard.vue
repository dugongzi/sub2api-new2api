<template>
  <BaseDialog :show="show" :title="t('admin.accounts.createAccount')" width="wide"
    @close="close">

      <div v-if="selected && !picking" class="mb-4 min-w-0">
        <button v-if="editor?.step === 1" type="button" :disabled="editor.submitting" data-tour="account-change-provider"
          class="inline-flex items-center gap-1.5 rounded-full border border-gray-200 px-3 py-1.5 text-sm font-medium hover:border-primary-400 dark:border-dark-600"
          @click="picking = true">
          <PlatformIcon :platform="selected" size="sm" />{{ selectedLabel }}
          <span class="hidden sm:inline">{{ t('admin.accounts.providerSetup.change') }}</span>
          <span class="sr-only sm:hidden">{{ t('admin.accounts.providerSetup.change') }}</span><Icon name="chevronDown" size="xs" />
        </button>
        <span v-else class="text-sm text-gray-500">{{ selectedLabel }}</span>
      </div>
    <section v-if="picking">
      <p class="mb-4 text-sm text-gray-500">{{ t('admin.accounts.providerSetup.chooseHint') }}</p>
      <div class="grid grid-cols-2 gap-3 sm:grid-cols-3" data-tour="account-form-platform">
        <button v-for="option in accountPlatformOptions" :key="option.value" type="button"
          :data-testid="`account-platform-${option.value}`" :aria-pressed="selected === option.value"
          class="flex min-w-0 items-center gap-2 rounded-xl border px-3 py-4 text-sm font-medium hover:border-primary-400 dark:border-dark-600"
          :class="selected === option.value ? option.activeClass : ''" @click="choose(option.value)">
          <PlatformIcon :platform="option.value" size="sm" />
          <span class="truncate">{{ option.label }}</span>
        </button>
      </div>
    </section>
    <div v-if="show && selected" v-show="!picking" :inert="picking">
      <CreateAccountDialog ref="editor" :key="selected" :show="show" :platform="selected" :groups="groups" :proxies="proxies"
        @created="emit('created', $event)" @close="emit('close')" />
    </div>
    <template #footer>
      <button v-if="picking" type="button" class="btn btn-secondary" @click="close">
        {{ selected ? t('admin.accounts.providerSetup.back') : t('common.cancel') }}
      </button>
      <CreateAccountDialogFooter v-else-if="editor" :context="editor.footer" />
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import Icon from '@/common/widgets/icons/Icon.vue'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import type { AccountPlatform, AdminGroup, Proxy } from '@/types'
import CreateAccountDialog from './CreateAccountDialog.vue'
import CreateAccountDialogFooter from './create/CreateAccountDialogFooter.vue'

const props = defineProps<{ show: boolean; proxies: Proxy[]; groups: AdminGroup[] }>()
const emit = defineEmits<{ close: []; created: [ids: number[]] }>()
const { t } = useI18n()
const selected = ref<AccountPlatform | null>(null)
const picking = ref(true)
const editor = ref<InstanceType<typeof CreateAccountDialog> | null>(null)

watch(() => props.show, show => {
  if (!show) {
    selected.value = null
    picking.value = true
  }
})

const accountPlatformOptions: Array<{ value: AccountPlatform; label: string; activeClass: string }> = [
  { value: 'anthropic', label: 'Anthropic', activeClass: 'text-orange-600 dark:text-orange-400' },
  { value: 'openai', label: 'OpenAI', activeClass: 'text-emerald-600 dark:text-emerald-400' },
  { value: 'gemini', label: 'Gemini', activeClass: 'text-blue-600 dark:text-blue-400' },
  { value: 'antigravity', label: 'Antigravity', activeClass: 'text-purple-600 dark:text-purple-400' },
  { value: 'grok', label: 'Grok', activeClass: 'text-zinc-900 dark:text-zinc-100' },
  { value: 'kimi', label: 'Kimi', activeClass: 'text-pink-700 dark:text-pink-300' },
  { value: 'zhipu', label: 'Zhipu GLM', activeClass: 'text-indigo-700 dark:text-indigo-300' },
  { value: 'deepseek', label: 'DeepSeek', activeClass: 'text-cyan-700 dark:text-cyan-300' },
  { value: 'minimax', label: 'MiniMax', activeClass: 'text-rose-700 dark:text-rose-300' },
  { value: 'opencode_go', label: 'OpenCode', activeClass: 'text-amber-700 dark:text-amber-300' },
  { value: 'typesafe', label: 'TypeSafe / Jev', activeClass: 'text-sky-700 dark:text-sky-300' },
  { value: 'command_code', label: 'Command Code', activeClass: 'text-slate-700 dark:text-slate-300' },
  { value: 'ollama_cloud', label: 'Ollama Cloud', activeClass: 'text-stone-700 dark:text-stone-300' },
  { value: 'cline', label: 'Cline', activeClass: 'text-violet-700 dark:text-violet-300' },
  { value: 'multimodal', label: 'Multimodal', activeClass: 'text-fuchsia-600 dark:text-fuchsia-400' },
]

const selectedLabel = computed(() => accountPlatformOptions.find(option => option.value === selected.value)?.label)

function choose(platform: AccountPlatform) {
  selected.value = platform
  picking.value = false
  nextTick(() => document.getElementById('create-account-name')?.focus({ preventScroll: true }))
}

function close() {
  if (picking.value && selected.value) choose(selected.value)
  else if (editor.value) editor.value.close()
  else emit('close')
}
</script>
