<template>
  <div class="space-y-2" data-testid="opencode-protocol-rules">
    <div class="flex items-start justify-between gap-3">
      <div>
        <label class="input-label mb-0">{{ t('admin.accounts.opencode.protocolRules') }}</label>
        <p class="input-hint">{{ t('admin.accounts.opencode.protocolRulesHint') }}</p>
      </div>
      <button type="button" class="btn btn-secondary btn-sm shrink-0 whitespace-nowrap" data-testid="opencode-protocol-restore" @click="restoreDefaults">
        {{ t('admin.accounts.opencode.restoreProtocolRules') }}
      </button>
    </div>

    <div
      v-for="(row, index) in rows"
      :key="getRowKey(row)"
      class="grid grid-cols-[minmax(0,1fr)_2.25rem] gap-2 sm:grid-cols-[minmax(0,1fr)_12rem_2.25rem]"
    >
      <input
        v-model="row.pattern"
        type="text"
        class="input col-start-1 row-start-1 min-w-0 font-mono"
        :placeholder="t('admin.accounts.opencode.protocolPatternPlaceholder')"
        :data-testid="`opencode-protocol-pattern-${index}`"
      />
      <select
        :value="row.protocol"
        class="input col-start-1 row-start-2 sm:col-start-2 sm:row-start-1"
        :data-testid="`opencode-protocol-value-${index}`"
        @change="setPrimaryProtocol(row, ($event.target as HTMLSelectElement).value as CNNativeAPIProtocol)"
      >
        <option v-for="option in protocolOptions" :key="option.value" :value="option.value">
          {{ t(`admin.accounts.cnProvider.${option.labelKey}`) }}
        </option>
      </select>
      <div class="col-span-2 flex flex-wrap gap-1.5 sm:col-span-2 sm:col-start-1" :data-testid="`opencode-protocol-set-${index}`">
        <button
          v-for="option in protocolOptions.filter(item => item.value !== row.protocol)"
          :key="option.value"
          type="button"
          class="rounded-full border px-2 py-0.5 text-xs transition-colors"
          :class="hasExtraProtocol(row, option.value)
            ? 'border-primary-300 bg-primary-50 text-primary-700 dark:border-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
            : 'border-gray-200 text-gray-500 hover:border-gray-300 dark:border-dark-600 dark:text-gray-400 dark:hover:border-dark-500'"
          :aria-label="t(`admin.accounts.cnProvider.${option.labelKey}`)"
          :aria-pressed="hasExtraProtocol(row, option.value)"
          :data-testid="`opencode-protocol-extra-${index}-${option.value}`"
          @click="toggleExtraProtocol(row, option.value)"
        >
          {{ t(`admin.accounts.cnProvider.${option.labelKey}`) }}
        </button>
      </div>
      <button
        type="button"
        class="col-start-2 row-start-1 inline-flex h-9 w-9 items-center justify-center self-center text-red-600 hover:text-red-700 sm:col-start-3"
        :aria-label="t('admin.accounts.opencode.removeProtocolRule')"
        @click="removeRow(index)"
      >
        <Icon name="trash" size="sm" />
      </button>
    </div>

    <p class="input-hint font-mono" data-testid="opencode-protocol-fallback">{{ t(platform === 'command_code' ? 'admin.accounts.opencodeGo.protocolRules.catalogFallback' : 'admin.accounts.opencode.protocolFallback') }}</p>
    <button type="button" class="btn btn-secondary btn-sm" data-testid="opencode-protocol-add" @click="addRow">
      <Icon name="plus" size="sm" class="mr-1" />
      {{ t('admin.accounts.opencode.addProtocolRule') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import { createStableObjectKeyResolver } from '@/core/utils/stableObjectKey'
import type { CNNativeAPIProtocol, OpenCodeAccountMode } from '@/core/constants/account'
import {
  defaultOpenCodeProtocolRules,
  type OpenCodeProtocolRule,
} from '../openCodeProtocolRules'

// The backend routes OpenCode and Command Code accounts by model. Both expose all three native protocols.
const props = withDefaults(defineProps<{
  rows: OpenCodeProtocolRule[]
  platform?: 'opencode_go' | 'command_code'
  plan?: OpenCodeAccountMode | 'payg'
}>(), { platform: 'opencode_go', plan: 'go' })

const emit = defineEmits<{
  'update:rows': [rows: OpenCodeProtocolRule[]]
}>()

const { t } = useI18n()
const getRowKey = createStableObjectKeyResolver<OpenCodeProtocolRule>('opencode-protocol-rule')
const protocolOptions: Array<{ value: CNNativeAPIProtocol; labelKey: string }> = [
  { value: 'chat_completions', labelKey: 'chatCompletions' },
  { value: 'responses', labelKey: 'responses' },
  { value: 'anthropic', labelKey: 'anthropic' },
]

const addRow = () => {
  emit('update:rows', [...props.rows, { pattern: '', protocol: 'chat_completions' }])
}

const removeRow = (index: number) => {
  emit('update:rows', props.rows.filter((_, rowIndex) => rowIndex !== index))
}

const hasExtraProtocol = (row: OpenCodeProtocolRule, protocol: CNNativeAPIProtocol) =>
  row.extraProtocols?.includes(protocol) ?? false

const setExtraProtocols = (row: OpenCodeProtocolRule, protocols: CNNativeAPIProtocol[]) => {
  if (protocols.length > 0) row.extraProtocols = protocols
  else delete row.extraProtocols
}

const toggleExtraProtocol = (row: OpenCodeProtocolRule, protocol: CNNativeAPIProtocol) => {
  const extras = row.extraProtocols ?? []
  setExtraProtocols(
    row,
    extras.includes(protocol)
      ? extras.filter(item => item !== protocol)
      : protocolOptions.map(option => option.value).filter(value => value === protocol || extras.includes(value)),
  )
}

const setPrimaryProtocol = (row: OpenCodeProtocolRule, protocol: CNNativeAPIProtocol) => {
  const previous = row.protocol
  if (protocol === previous) return

  const extras = row.extraProtocols ?? []
  row.protocol = protocol
  if (!extras.includes(protocol)) return

  const nextSet = new Set<CNNativeAPIProtocol>([...extras.filter(item => item !== protocol), previous])
  setExtraProtocols(row, protocolOptions.map(option => option.value).filter(value => nextSet.has(value)))
}

const restoreDefaults = () => {
  const defaults: OpenCodeProtocolRule[] = props.platform === 'command_code'
    ? [
        { pattern: 'claude-*', protocol: 'anthropic' },
        { pattern: 'gpt-*', protocol: 'responses', extraProtocols: ['chat_completions'] },
      ]
    : defaultOpenCodeProtocolRules(props.plan === 'zen' ? 'zen' : 'go')
  emit('update:rows', defaults)
}
</script>
