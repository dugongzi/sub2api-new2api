<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { OllamaCloudAccountSettings } from '../ollamaCloudCredentials'
const settings = defineModel<OllamaCloudAccountSettings>({ required: true })
const { t } = useI18n()
</script>
<template>
 <section class="space-y-3" data-testid="ollama-cloud-account-fields">
  <label class="input-label">{{ t('admin.accounts.ollamaCloud.accountMode.title') }}</label>
  <select v-model="settings.mode" class="input">
   <option value="ollama_legacy">{{ t('admin.accounts.ollamaCloud.accountMode.legacy') }}</option>
   <option value="ollama_credits">{{ t('admin.accounts.ollamaCloud.accountMode.credits') }}</option>
  </select>
  <label v-if="settings.mode === 'ollama_credits'" class="block">
   {{ t('admin.accounts.ollamaCloud.accountMode.monthlyCreditUsd') }}
   <input v-model="settings.monthlyCreditUsd" type="number" min="0" step="any" class="input" data-testid="ollama-monthly-credit-usd" />
  </label>
  <label class="block">{{ t('admin.accounts.ollamaCloud.apiProtocol') }}
   <select v-model="settings.protocol" class="input">
    <option value="adaptive">Adaptive</option><option value="chat_completions">Chat Completions</option><option value="responses">Responses</option><option value="anthropic">Messages</option>
   </select>
  </label>
  <template v-if="settings.protocol === 'adaptive'">
   <label v-for="protocol in (['chat_completions','responses','anthropic'] as const)" :key="protocol" class="block">
    {{ protocol }} {{ t('admin.accounts.baseUrl') }}
    <input v-model="settings.baseURLs[protocol]" type="url" class="input" />
   </label>
  </template>
 </section>
</template>
