<template>
  <BaseDialog
    :show="show"
    :title="editing ? t('admin.channelMonitor.editTitle') : t('admin.channelMonitor.createTitle')"
    width="wide"
    @close="$emit('close')"
  >
    <form id="channel-monitor-form" @submit.prevent="handleSubmit" class="space-y-5">
      <section v-if="form.monitor_mode === MONITOR_MODE_ACTIVE" class="space-y-2">
        <label class="input-label">{{ t('admin.accounts.ollamaCloud.monitorCheckMode') }}</label>
        <select v-model="form.check_mode" class="input">
          <option value="probe">{{ t('admin.accounts.ollamaCloud.monitorProbe') }}</option>
          <option value="quota">{{ t('admin.accounts.ollamaCloud.monitorQuota') }}</option>
          <option value="quota_probe">{{ t('admin.accounts.ollamaCloud.monitorBoth') }}</option>
        </select>
        <label v-if="form.check_mode !== 'probe'" class="block">
          {{ t('admin.accounts.ollamaCloud.monitorAccountId') }}
          <input v-model.number="form.account_id" type="number" min="1" required class="input" />
        </label>
      </section>
      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.name') }} <span class="text-red-500">*</span></label>
        <input v-model="form.name" type="text" required class="input" :placeholder="t('admin.channelMonitor.form.namePlaceholder')" @input="nameTouched = true" />
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.monitorMode') }}</label>
        <div class="grid gap-3 sm:grid-cols-2">
          <button
            v-for="opt in monitorModeOptions"
            :key="opt.value"
            type="button"
            :data-testid="`monitor-mode-${opt.value}`"
            :aria-pressed="form.monitor_mode === opt.value"
            class="rounded-lg border-2 px-3 py-2 text-left transition-colors"
            :class="monitorModeButtonClass(opt.value)"
            @click="selectMonitorMode(opt.value)"
          >
            <span class="block text-sm font-semibold">{{ opt.label }}</span>
            <span class="mt-0.5 block text-xs opacity-80">{{ opt.hint }}</span>
          </button>
        </div>
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.provider') }} <span class="text-red-500">*</span></label>
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <button
            v-for="opt in providerOptions"
            :key="opt.value"
            type="button"
            :data-testid="`monitor-provider-${opt.value}`"
            :aria-pressed="form.provider === opt.value"
            class="flex items-center justify-center gap-2 rounded-lg border-2 px-3 py-2.5 text-sm font-medium transition-colors"
            :class="providerPickerClass(opt.value, form.provider === opt.value)"
            @click="selectProvider(opt.value)"
          >
            <ProviderIcon :provider="opt.value" :size="18" />
            <span>{{ opt.label }}</span>
          </button>
        </div>
      </div>

      <div v-if="form.monitor_mode === MONITOR_MODE_PASSIVE" class="space-y-3">
        <label class="flex items-start gap-2 text-sm text-gray-600 dark:text-gray-300">
          <input v-model="form.all_models" type="checkbox" class="mt-0.5 rounded border-gray-300 text-primary-600 focus:ring-primary-500" />
          <span><span class="block font-medium">{{ t('admin.channelMonitor.form.allModels') }}</span><span class="mt-0.5 block text-xs text-gray-400">{{ t('admin.channelMonitor.form.allModelsHint') }}</span></span>
        </label>
        <div>
          <label class="input-label">{{ t('admin.channelMonitor.form.passiveTarget') }}</label>
          <div class="inline-flex rounded-md border border-gray-200 p-0.5 dark:border-dark-700">
            <button
              type="button"
              data-testid="passive-target-channel"
              class="rounded px-3 py-1.5 text-sm font-medium transition-colors"
              :class="passiveTarget === 'channel' ? 'bg-primary-500 text-white' : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'"
              @click="selectPassiveTarget('channel')"
            >
              {{ t('admin.channelMonitor.form.targetChannel') }}
            </button>
            <button
              type="button"
              data-testid="passive-target-group"
              class="rounded px-3 py-1.5 text-sm font-medium transition-colors"
              :class="passiveTarget === 'group' ? 'bg-primary-500 text-white' : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'"
              @click="selectPassiveTarget('group')"
            >
              {{ t('admin.channelMonitor.form.targetGroup') }}
            </button>
          </div>
        </div>

        <div v-if="passiveTarget === 'channel'">
          <label class="input-label">{{ t('admin.channelMonitor.form.channel') }} <span class="text-red-500">*</span></label>
          <Select
            v-model="channelSelectValue"
            :options="channelOptions"
            :placeholder="t('admin.channelMonitor.form.channelPlaceholder')"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.channelHint') }}</p>
        </div>

        <div v-else>
          <label class="input-label">{{ t('admin.channelMonitor.form.group') }} <span class="text-red-500">*</span></label>
          <Select
            v-model="groupSelectValue"
            :options="groupOptions"
            :placeholder="t('admin.channelMonitor.form.groupPlaceholder')"
          />
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.groupHint') }}</p>
        </div>
      </div>

      <div v-if="form.monitor_mode === MONITOR_MODE_ACTIVE && form.check_mode !== 'quota'" class="rounded-lg border border-blue-100 bg-blue-50/50 p-3 dark:border-blue-500/20 dark:bg-blue-500/10">
        <label class="input-label">{{ t('admin.channelMonitor.form.apiMode') }}</label>
        <div class="grid gap-3 sm:grid-cols-2">
          <button
            v-for="opt in visibleApiModeOptions"
            :key="opt.value"
            type="button"
            :aria-pressed="form.api_mode === opt.value"
            class="rounded-lg border-2 px-3 py-2 text-left transition-colors"
            :class="apiModeButtonClass(opt.value)"
            @click="form.api_mode = opt.value"
          >
            <span class="block text-sm font-semibold">{{ opt.label }}</span>
            <span class="mt-0.5 block text-xs opacity-80">{{ opt.hint }}</span>
          </button>
        </div>
      </div>

      <div v-if="form.monitor_mode === MONITOR_MODE_ACTIVE && form.check_mode !== 'quota'">
        <label class="input-label">{{ t('admin.channelMonitor.form.endpoint') }} <span class="text-red-500">*</span></label>
        <div class="flex gap-2">
          <input v-model="form.endpoint" data-testid="monitor-endpoint" type="text" required class="input flex-1" :placeholder="t('admin.channelMonitor.form.endpointPlaceholder')" />
          <button type="button" @click="useCurrentDomain" class="btn btn-secondary whitespace-nowrap">
            {{ t('admin.channelMonitor.form.useCurrentDomain') }}
          </button>
        </div>
      </div>

      <div v-if="form.check_mode !== 'quota' && form.monitor_mode === MONITOR_MODE_ACTIVE && editing && form.managed_api_key_group_id" class="flex items-center justify-between text-xs text-gray-400"><span>{{ t('admin.channelMonitor.form.managedKeyExisting') }}</span><button type="button" class="text-primary-600 hover:underline dark:text-primary-400" @click="form.managed_api_key_group_id = null">{{ t('admin.channelMonitor.form.managedKeySwitchManual') }}</button></div>
      <div v-if="form.check_mode !== 'quota' && form.monitor_mode === MONITOR_MODE_ACTIVE && !editing" class="space-y-1">
        <label class="input-label">{{ t('admin.channelMonitor.form.managedKeyGroup') }}</label>
        <Select v-model="managedAPIKeyGroupSelectValue" :options="groupOptions" :placeholder="t('admin.channelMonitor.form.groupPlaceholder')" />
        <p class="text-xs text-gray-400">{{ t('admin.channelMonitor.form.managedKeyHint') }}</p>
      </div>
      <div v-if="form.monitor_mode === MONITOR_MODE_ACTIVE && !form.managed_api_key_group_id">
        <label class="input-label">
          {{ t('admin.channelMonitor.form.apiKey') }}<span v-if="!editing || !editing.api_key_masked" class="text-red-500"> *</span>
        </label>
        <div class="flex gap-2">
          <input
            v-model="form.api_key"
            type="password"
            :required="form.monitor_mode === MONITOR_MODE_ACTIVE && !form.managed_api_key_group_id && (!editing || !editing.api_key_masked || hadManagedAPIKey)"
            class="input flex-1"
            :placeholder="editing ? t('admin.channelMonitor.form.apiKeyEditPlaceholder') : t('admin.channelMonitor.form.apiKeyPlaceholder')"
          />
          <button type="button" @click="openMyKeyPicker" class="btn btn-secondary whitespace-nowrap">
            {{ t('admin.channelMonitor.form.useMyKey') }}
          </button>
        </div>
        <p v-if="editing && editing.api_key_masked" class="mt-1 text-xs text-gray-400">{{ editing.api_key_masked }}</p>
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.primaryModel') }} <span class="text-red-500">*</span></label>
        <input v-if="manualModelEntry" v-model="primaryModelSelectValue" data-testid="monitor-primary-model" class="input" :placeholder="t('admin.channelMonitor.form.primaryModelPlaceholder')" />
        <Select v-else
          v-model="primaryModelSelectValue"
          data-testid="monitor-primary-model"
          :options="primaryModelOptions"
          :placeholder="t('admin.channelMonitor.form.primaryModelPlaceholder')"
          :disabled="modelCandidatesLoading || primaryModelOptions.length === 0"
          :loading="modelCandidatesLoading"
          searchable
        />
        <p v-if="modelCandidatesLoading" class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.modelOptionsLoading') }}</p>
        <p v-else-if="modelCandidatesError" class="mt-1 text-xs text-amber-600 dark:text-amber-400">{{ t('admin.channelMonitor.form.modelOptionsError') }}</p>
        <p v-else-if="!manualModelEntry && modelCandidates.length === 0" class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.modelOptionsEmpty') }}</p>
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.extraModels') }}</label>
        <div v-if="form.extra_models.length > 0" class="mb-2 flex flex-wrap gap-1.5">
          <span v-for="model in form.extra_models" :key="model" class="inline-flex items-center gap-1 rounded-md bg-gray-100 px-2 py-1 text-sm text-gray-700 dark:bg-dark-700 dark:text-gray-200">
            {{ model }}
            <button type="button" class="rounded px-1 text-gray-500 hover:bg-gray-200 dark:hover:bg-dark-600" :aria-label="t('admin.channelMonitor.form.removeExtraModel', { model })" @click="removeExtraModel(model)">×</button>
          </span>
        </div>
        <input v-if="manualModelEntry" class="input" :placeholder="t('admin.channelMonitor.form.extraModelsPlaceholder')" @keydown.enter.prevent="addManualExtraModel" @change="addManualExtraModel" />
        <Select v-else
          v-model="extraModelSelectValue"
          :options="extraModelOptions"
          :placeholder="t('admin.channelMonitor.form.extraModelsPlaceholder')"
          :disabled="modelCandidatesLoading || extraModelOptions.length === 0"
          :loading="modelCandidatesLoading"
          searchable
        />
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.groupName') }}</label>
        <input v-model="form.group_name" type="text" class="input" :placeholder="t('admin.channelMonitor.form.groupNamePlaceholder')" />
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.intervalSeconds') }} <span class="text-red-500">*</span></label>
        <input v-model.number="form.interval_seconds" type="number" min="15" max="3600" required class="input" />
        <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.intervalSecondsHint') }}</p>
      </div>

      <div v-if="form.monitor_mode === MONITOR_MODE_ACTIVE && form.check_mode !== 'quota'">
        <label class="input-label">{{ t('admin.channelMonitor.form.jitterSeconds') }}</label>
        <input v-model.number="form.jitter_seconds" type="number" min="0" :max="maxJitterSeconds" class="input" />
        <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.jitterSecondsHint') }}</p>
      </div>

      <div class="flex items-center justify-between">
        <label class="input-label mb-0">{{ t('admin.channelMonitor.form.enabled') }}</label>
        <Toggle v-model="form.enabled" />
      </div>

      <!-- 高级设置区：请求模板 + 自定义 headers/body -->
      <details v-if="form.monitor_mode === MONITOR_MODE_ACTIVE && form.check_mode !== 'quota'" class="rounded-lg border border-gray-200 bg-gray-50/50 p-3 dark:border-dark-700 dark:bg-dark-900/30">
        <summary class="cursor-pointer text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.channelMonitor.advanced.section') }}
        </summary>
        <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.advanced.sectionHint') }}</p>

        <div class="mt-4 space-y-4">
          <div>
            <label class="input-label">{{ t('admin.channelMonitor.templateField.label') }}</label>
            <Select
              v-model="templateSelectValue"
              :options="templateOptions"
              :placeholder="t('admin.channelMonitor.templateField.placeholder')"
            />
            <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.templateField.applyHint') }}</p>
          </div>

          <MonitorAdvancedRequestConfig
            :provider="form.provider"
            :api-mode="form.api_mode"
            :extra-headers="form.extra_headers"
            :body-override-mode="form.body_override_mode"
            :body-override="form.body_override"
            @update:extra-headers="form.extra_headers = $event"
            @update:body-override-mode="form.body_override_mode = $event"
            @update:body-override="form.body_override = $event"
          />

          <div class="flex items-center justify-between">
            <div>
              <label class="input-label mb-0">{{ t('admin.channelMonitor.advanced.streamEnabled') }}</label>
              <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.advanced.streamEnabledHint') }}</p>
            </div>
            <Toggle v-model="form.stream_enabled" />
          </div>
        </div>
      </details>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button @click="$emit('close')" type="button" class="btn btn-secondary">
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="channel-monitor-form"
          :disabled="submitting"
          class="btn btn-primary"
        >
          {{ submitting
            ? t('common.submitting')
            : editing ? t('common.update') : t('common.create') }}
        </button>
      </div>
    </template>
  </BaseDialog>

  <MonitorKeyPickerDialog
    :show="showKeyPicker"
    :loading="myKeysLoading"
    :keys="myActiveKeys"
    :provider="form.provider"
    :user-group-rates="userGroupRates"
    @close="showKeyPicker = false"
    @pick="pickMyKey"
  />
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getChannelMonitorRefreshIntervalSeconds } from '@/core/services/featureFlags'
import { useAppStore } from '@/core/stores/appStore'
import { extractApiErrorMessage } from '@/core/utils/apiError'
import { adminAPI } from '@/api/admin'
import { getAll as getAllAdminGroups, getMediaStudioModels } from '@/features/admin-groups/data/datasources/adminGroupQueries'
import { keysAPI } from '@/features/keys/data/datasources/keysDatasource'
import { userGroupsAPI } from '@/features/groups-user/data/datasources/groupsUserDatasource'
import type {
  BodyOverrideMode,
  ChannelMonitor,
  CreateParams,
  APIMode,
  MonitorMode,
  Provider,
  UpdateParams,
} from '@/features/admin-channel-monitor/data/datasources/adminChannelMonitorDatasource'
import type { ChannelMonitorTemplate } from '@/features/admin-channel-monitor/data/datasources/adminChannelMonitorTemplateDatasource'
import type { Channel } from '@/features/admin-channels/data/datasources/adminChannelsDatasource'
import type { AdminGroup, ApiKey } from '@/types'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import Toggle from '@/common/widgets/forms/Toggle.vue'
import Select from '@/common/widgets/forms/Select.vue'
import MonitorKeyPickerDialog from '@/features/admin-channel-monitor/presentation/widgets/MonitorKeyPickerDialog.vue'
import MonitorAdvancedRequestConfig from '@/features/admin-channel-monitor/presentation/widgets/MonitorAdvancedRequestConfig.vue'
import ProviderIcon from '@/features/channel-monitor-user/presentation/widgets/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/features/channel-monitor-user/presentation/composables/useChannelMonitorFormat'
import {
  PROVIDER_OPENAI,
  PROVIDER_ANTHROPIC,
  PROVIDER_GEMINI,
    PROVIDER_GROK,
    PROVIDER_KIMI,
    PROVIDER_ZHIPU,
  PROVIDER_DEEPSEEK,
  PROVIDER_MINIMAX,
  PROVIDER_OPENCODE_GO,
  PROVIDER_OLLAMA_CLOUD,
  API_MODE_NATIVE,
  API_MODE_CHAT_COMPLETIONS,
  API_MODE_RESPONSES,
  DEFAULT_GROK_MODEL,
  MONITOR_MODE_ACTIVE,
  MONITOR_MODE_PASSIVE,
} from '@/core/constants/channelMonitor'

const props = defineProps<{
  show: boolean
  monitor: ChannelMonitor | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const { providerPickerClass } = useChannelMonitorFormat()

// System-configured default interval for new monitors. Falls back to the static
// constant when public settings haven't loaded yet or store the legacy 0 value.
const systemDefaultInterval = computed(getChannelMonitorRefreshIntervalSeconds)

// editing is true when we have an existing monitor
const editing = computed<ChannelMonitor | null>(() => props.monitor)

const submitting = ref(false)

// API key picker
const showKeyPicker = ref(false)
const myKeysLoading = ref(false)
const myActiveKeys = ref<ApiKey[]>([])
const userGroupRates = ref<Record<number, number>>({})

interface MonitorForm {
 check_mode: 'probe' | 'quota' | 'quota_probe'
 account_id: number | null
  name: string
  monitor_mode: MonitorMode
  channel_id: number | null
  group_id: number | null
  managed_api_key_group_id: number | null
  all_models: boolean
  provider: Provider
  api_mode: APIMode
  endpoint: string
  api_key: string
  primary_model: string
  extra_models: string[]
  group_name: string
  interval_seconds: number
  jitter_seconds: number
  enabled: boolean
  // 高级设置快照
  template_id: number | null
  extra_headers: Record<string, string>
  body_override_mode: BodyOverrideMode
  body_override: Record<string, unknown> | null
  stream_enabled: boolean
}

const nameTouched = ref(false)
const hadManagedAPIKey = ref(false)

const form = reactive<MonitorForm>({
  check_mode: 'probe', account_id: null,
  name: '',
  monitor_mode: MONITOR_MODE_ACTIVE,
  channel_id: null,
  group_id: null,
  managed_api_key_group_id: null,
  all_models: false,
  provider: PROVIDER_ANTHROPIC,
  api_mode: API_MODE_NATIVE,
  endpoint: '',
  api_key: '',
  primary_model: '',
  extra_models: [],
  group_name: '',
  interval_seconds: systemDefaultInterval.value,
  jitter_seconds: 0,
  enabled: true,
  template_id: null,
  extra_headers: {},
  body_override_mode: 'off',
  body_override: null,
  stream_enabled: false,
})

// jitter 上限与后端校验一致：interval - jitter 不得低于最小检测间隔 15 秒。
const maxJitterSeconds = computed<number>(() => Math.max(0, (form.interval_seconds || 0) - 15))

const channelsCache = ref<Channel[]>([])
const groupsCache = ref<AdminGroup[]>([])
const passiveTarget = ref<'channel' | 'group'>('channel')
const modelCandidates = ref<string[]>([])
const modelCandidatesLoading = ref(false)
const modelCandidatesError = ref(false)
let modelCandidatesRequestID = 0

const manualModelEntry = computed(() => form.check_mode !== 'quota' && form.monitor_mode === MONITOR_MODE_ACTIVE && !form.managed_api_key_group_id)
const primaryModelOptions = computed(() => modelCandidates.value.map(model => ({ value: model, label: model })))

const extraModelOptions = computed(() => modelCandidates.value
  .filter(model => model.toLowerCase() !== form.primary_model.trim().toLowerCase())
  .filter(model => !form.extra_models.some(selected => selected.toLowerCase() === model.toLowerCase()))
  .map(model => ({ value: model, label: model })))

const primaryModelSelectValue = computed<string | null>({
  get: () => form.primary_model || null,
  set: value => {
    form.primary_model = typeof value === 'string' ? value : ''
    form.extra_models = form.extra_models.filter(model => model.toLowerCase() !== form.primary_model.toLowerCase())
  },
})

const extraModelSelectValue = computed<string | null>({
  get: () => null,
  set: value => {
    if (typeof value !== 'string' || !value || form.extra_models.some(model => model.toLowerCase() === value.toLowerCase())) return
    form.extra_models = [...form.extra_models, value]
  },
})

function removeExtraModel(model: string) {
  form.extra_models = form.extra_models.filter(selected => selected !== model)
}

function addManualExtraModel(event: Event) {
  const input = event.target as HTMLInputElement
  const model = input.value.trim()
  if (model.toLowerCase() !== form.primary_model.trim().toLowerCase()) extraModelSelectValue.value = model
  input.value = ''
}

async function loadModelCandidates() {
  const requestID = ++modelCandidatesRequestID
  const provider = form.provider
  modelCandidatesLoading.value = true
  modelCandidatesError.value = false

  let groupIDs: number[]
  if (form.monitor_mode === MONITOR_MODE_ACTIVE) {
    groupIDs = form.managed_api_key_group_id == null ? [] : [form.managed_api_key_group_id]
  } else if (passiveTarget.value === 'group') {
    groupIDs = form.group_id == null ? [] : [form.group_id]
  } else {
    const channel = channelsCache.value.find(item => item.id === form.channel_id)
    const channelGroupIDs = channel?.group_ids ?? []
    groupIDs = channelGroupIDs.filter(id => groupsCache.value.some(group => group.id === id && group.platform === provider && group.status === 'active'))
  }

  if (groupIDs.length === 0) {
    modelCandidates.value = []
    modelCandidatesLoading.value = false
    return
  }

  try {
    const lists = await Promise.all(groupIDs.map(id => getMediaStudioModels(id, provider)))
    if (requestID !== modelCandidatesRequestID || !props.show || provider !== form.provider) return
    modelCandidates.value = [...new Set(lists.flat().map(model => model.trim()).filter(Boolean))].sort((a, b) => a.localeCompare(b))
    if (!modelCandidates.value.includes(form.primary_model)) form.primary_model = ''
    form.extra_models = form.extra_models.filter(model => modelCandidates.value.includes(model))
  } catch {
    if (requestID !== modelCandidatesRequestID || !props.show) return
    modelCandidates.value = []
    modelCandidatesError.value = true
  } finally {
    if (requestID === modelCandidatesRequestID) modelCandidatesLoading.value = false
  }
}

const channelOptions = computed(() => channelsCache.value.map(channel => ({
  value: String(channel.id),
  label: channel.name,
})))

const channelSelectValue = computed<string>({
  get: () => form.channel_id == null ? '' : String(form.channel_id),
  set: (value: string) => {
    const id = Number(value)
    form.channel_id = Number.isSafeInteger(id) && id > 0 ? id : null
    const selected = channelOptions.value.find(option => Number(option.value) === form.channel_id)
    if (selected && form.monitor_mode === MONITOR_MODE_PASSIVE) applySuggestedName(passiveMonitorName(selected.label))
    if (form.monitor_mode === MONITOR_MODE_PASSIVE && passiveTarget.value === 'channel') void loadModelCandidates()
  },
})

const groupOptions = computed(() => groupsCache.value
  .filter(group => group.platform === form.provider && group.status === 'active')
  .map(group => ({
    value: String(group.id),
    label: group.name,
  })))

const managedAPIKeyGroupSelectValue = computed<string>({
  get: () => form.managed_api_key_group_id == null ? '' : String(form.managed_api_key_group_id),
  set: (value: string) => {
    const id = Number(value)
    form.managed_api_key_group_id = Number.isSafeInteger(id) && id > 0 ? id : null
    if (form.managed_api_key_group_id != null) {
      form.api_key = ''
      const group = groupOptions.value.find(option => Number(option.value) === form.managed_api_key_group_id)
      if (group) applySuggestedName(group.label)
    }
    void loadModelCandidates()
  },
})

const groupSelectValue = computed<string>({
  get: () => form.group_id == null ? '' : String(form.group_id),
  set: (value: string) => {
    const id = Number(value)
    form.group_id = Number.isSafeInteger(id) && id > 0 ? id : null
    const selected = groupOptions.value.find(option => Number(option.value) === form.group_id)
    if (selected) applySuggestedName(form.monitor_mode === MONITOR_MODE_PASSIVE ? passiveMonitorName(selected.label) : selected.label)
    if (form.monitor_mode === MONITOR_MODE_PASSIVE && passiveTarget.value === 'group') void loadModelCandidates()
  },
})

function passiveMonitorName(name: string): string {
  const withoutPrefix = name.replace(/^(?:\[被动\]\s*)+/u, '').trim()
  return `[被动]${withoutPrefix}`
}

function applySuggestedName(name: string) {
  if (!nameTouched.value) form.name = name.slice(0, 100)
}

function selectMonitorMode(mode: MonitorMode) {
  const previousMode = form.monitor_mode
  form.monitor_mode = mode
 if (mode === MONITOR_MODE_PASSIVE) form.check_mode='probe'
  if (previousMode !== mode) form.all_models = mode === MONITOR_MODE_PASSIVE
  const group = groupOptions.value.find(option => Number(option.value) === form.group_id)
  const activeGroup = groupOptions.value.find(option => Number(option.value) === form.managed_api_key_group_id)
  const channel = channelOptions.value.find(option => Number(option.value) === form.channel_id)
  if (mode === MONITOR_MODE_PASSIVE) {
    if (passiveTarget.value === 'group' && group) applySuggestedName(passiveMonitorName(group.label))
    else if (channel) applySuggestedName(passiveMonitorName(channel.label))
  } else if (activeGroup || group) applySuggestedName((activeGroup || group)!.label)
}

function selectPassiveTarget(target: 'channel' | 'group') {
  passiveTarget.value = target
  if (target === 'channel') form.group_id = null
  else form.channel_id = null
  void loadModelCandidates()
}

async function loadChannels() {
  if (channelsCache.value.length > 0) return
  try {
    const response = await adminAPI.channels.list(1, 1000)
    channelsCache.value = response.items || []
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('admin.channelMonitor.form.channelLoadError')))
  }
}

async function loadGroups() {
  if (groupsCache.value.length > 0) return
  try {
    groupsCache.value = await getAllAdminGroups()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('admin.channelMonitor.form.groupLoadError')))
  }
}

async function loadPassiveTargets() {
  await Promise.all([loadChannels(), loadGroups()])
  await loadModelCandidates()
}

let suppressFormWatchers = false

// 可用模板列表（进入 dialog 时一次性拉取 cache；按 provider / api mode 过滤）。
const templatesCache = ref<ChannelMonitorTemplate[]>([])
const templatesLoading = ref(false)

const templateOptions = computed(() => {
  const items = templatesCache.value.filter((t) => {
    if (t.provider !== form.provider) return false
    if (form.provider !== PROVIDER_OPENAI) return true
    return normalizeAPIMode(t.api_mode) === form.api_mode
  })
  return [
    { value: '', label: t('admin.channelMonitor.templateField.none') },
    ...items.map((t) => ({ value: String(t.id), label: templateOptionLabel(t) })),
  ]
})

async function loadTemplates() {
  if (templatesCache.value.length > 0) return
  templatesLoading.value = true
  try {
    const { items } = await adminAPI.channelMonitorTemplate.list()
    templatesCache.value = items
  } catch (err: unknown) {
    // 模板拉取失败不阻塞监控表单，用户可以不选模板
    console.warn('load monitor templates failed', err)
  } finally {
    templatesLoading.value = false
  }
}

// 模板下拉绑定：value 是 string（Select 组件约束），需要与 number | null 互转。
const templateSelectValue = computed<string>({
  get: () => (form.template_id == null ? '' : String(form.template_id)),
  set: (raw: string) => {
    if (raw === '') {
      form.template_id = null
      return
    }
    const id = Number(raw)
    if (!Number.isFinite(id)) return
    form.template_id = id
    // 应用模板 = 拷贝快照
    const tpl = templatesCache.value.find((t) => t.id === id)
    if (tpl) {
      suppressFormWatchers = true
      form.api_mode = normalizeAPIMode(tpl.api_mode)
      form.template_id = id
      form.extra_headers = { ...(tpl.extra_headers || {}) }
      form.body_override_mode = tpl.body_override_mode
      form.body_override = tpl.body_override ? { ...tpl.body_override } : null
      suppressFormWatchers = false
    }
  },
})

const apiModeOptions = computed<{ value: APIMode; label: string; hint: string }[]>(() => [
  { value: API_MODE_NATIVE, label: t('admin.channelMonitor.form.apiModeNative'), hint: t('admin.channelMonitor.form.apiModeNativeHint') },
  {
    value: API_MODE_CHAT_COMPLETIONS,
    label: t('admin.channelMonitor.form.apiModeChatCompletions'),
    hint: t('admin.channelMonitor.form.apiModeChatCompletionsHint'),
  },
  {
    value: API_MODE_RESPONSES,
    label: t('admin.channelMonitor.form.apiModeResponses'),
    hint: t('admin.channelMonitor.form.apiModeResponsesHint'),
  },
])
const visibleApiModeOptions = computed(() => form.provider === PROVIDER_OPENAI ? apiModeOptions.value.filter(option => option.value !== API_MODE_NATIVE) : apiModeOptions.value)

const monitorModeOptions = computed<{ value: MonitorMode; label: string; hint: string }[]>(() => [
  {
    value: MONITOR_MODE_ACTIVE,
    label: t('admin.channelMonitor.form.monitorModeActive'),
    hint: t('admin.channelMonitor.form.monitorModeActiveHint'),
  },
  {
    value: MONITOR_MODE_PASSIVE,
    label: t('admin.channelMonitor.form.monitorModePassive'),
    hint: t('admin.channelMonitor.form.monitorModePassiveHint'),
  },
])

function monitorModeButtonClass(mode: MonitorMode): string {
  return form.monitor_mode === mode
    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-500/15 dark:text-primary-300'
    : 'border-gray-200 bg-white text-gray-600 hover:border-primary-300 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-400'
}

function normalizeAPIMode(mode: APIMode | undefined | null): APIMode {
  return mode === API_MODE_RESPONSES ? API_MODE_RESPONSES : mode === API_MODE_NATIVE ? API_MODE_NATIVE : API_MODE_CHAT_COMPLETIONS
}

function apiModeButtonClass(mode: APIMode): string {
  const active = form.api_mode === mode
  if (active) {
    return 'border-primary-500 bg-white text-primary-700 shadow-sm dark:border-primary-400 dark:bg-primary-500/15 dark:text-primary-300'
  }
  return 'border-blue-100 bg-white/70 text-gray-600 hover:border-primary-300 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-400'
}

function templateOptionLabel(tpl: ChannelMonitorTemplate): string {
  const mode = normalizeAPIMode(tpl.api_mode)
  const labelKey = mode === API_MODE_RESPONSES ? 'admin.channelMonitor.form.apiModeResponses' : mode === API_MODE_NATIVE ? 'admin.channelMonitor.form.apiModeNative' : 'admin.channelMonitor.form.apiModeChatCompletions'
  return `${tpl.name} · ${t(labelKey)}`
}

function clearRequestSnapshot() {
  form.template_id = null
  form.extra_headers = {}
  form.body_override_mode = 'off'
  form.body_override = null
  // 流式开关与 api_mode 强相关（Gemini native 走不同路径），随请求快照一并重置。
  form.stream_enabled = false
}

interface ProviderOption {
  value: Provider
  label: string
}

const providerOptions = computed<ProviderOption[]>(() => [
  { value: PROVIDER_ANTHROPIC, label: t('monitorCommon.providers.anthropic') },
  { value: PROVIDER_OPENAI, label: t('monitorCommon.providers.openai') },
  { value: PROVIDER_GEMINI, label: t('monitorCommon.providers.gemini') },
    { value: PROVIDER_GROK, label: t('monitorCommon.providers.grok') },
    { value: PROVIDER_KIMI, label: t('monitorCommon.providers.kimi') },
    { value: PROVIDER_ZHIPU, label: t('monitorCommon.providers.zhipu') },
  { value: PROVIDER_DEEPSEEK, label: t('monitorCommon.providers.deepseek') },
  { value: PROVIDER_MINIMAX, label: t('monitorCommon.providers.minimax') },
  { value: PROVIDER_OPENCODE_GO, label: t('monitorCommon.providers.opencode_go') },
  { value: PROVIDER_OLLAMA_CLOUD, label: t('monitorCommon.providers.ollama_cloud') },
])

function selectProvider(provider: Provider) {
  if (form.provider === provider) return
  const previousProvider = form.provider
  const clearGrokModel =
    previousProvider === PROVIDER_GROK && form.primary_model === DEFAULT_GROK_MODEL
  form.provider = provider
  if (provider === PROVIDER_GROK) {
    if (!form.endpoint.trim()) form.endpoint = window.location.origin
    if (!form.primary_model.trim()) form.primary_model = DEFAULT_GROK_MODEL
    form.api_mode = API_MODE_NATIVE
    return
  }
  if (clearGrokModel) form.primary_model = ''
  form.api_mode = provider === PROVIDER_OPENAI ? API_MODE_CHAT_COMPLETIONS : API_MODE_NATIVE
}

// Clear api_key whenever provider changes to avoid cross-provider key mismatch.
// Editing mode loads api_key='' via loadFromMonitor and only sets it on user
// typing, so clearing on provider change is always a safe no-op until the user
// picks a new key.
// 同时清空 template_id（模板有 provider 归属，跨平台不通用）。
watch(() => form.provider, () => {
  if (suppressFormWatchers) return
  form.api_key = ''
  if (form.provider === PROVIDER_OPENAI && form.api_mode === API_MODE_NATIVE) form.api_mode = API_MODE_CHAT_COMPLETIONS
  else if (form.provider !== PROVIDER_OPENAI && form.api_mode !== API_MODE_NATIVE && !apiModeOptions.value.some(option => option.value === form.api_mode)) form.api_mode = API_MODE_NATIVE
  clearRequestSnapshot()
  if (form.group_id != null && !groupOptions.value.some(option => Number(option.value) === form.group_id)) {
    form.group_id = null
  }
  if (form.managed_api_key_group_id != null && !groupOptions.value.some(option => Number(option.value) === form.managed_api_key_group_id)) form.managed_api_key_group_id = null
  void loadModelCandidates()
}, { flush: 'sync' })

watch(() => form.api_mode, () => {
  if (suppressFormWatchers) return
  if (form.provider === PROVIDER_OPENAI) {
    clearRequestSnapshot()
  }
}, { flush: 'sync' })

watch(() => form.monitor_mode, (mode) => {
  if (!props.show) return
  if (mode === MONITOR_MODE_PASSIVE) void loadPassiveTargets()
  else {
    void loadTemplates()
    void loadModelCandidates()
  }
})

function resetForm() {
  modelCandidatesRequestID++
  modelCandidates.value = []
  modelCandidatesLoading.value = false
  modelCandidatesError.value = false
  suppressFormWatchers = true
  nameTouched.value = false
  hadManagedAPIKey.value = false
  form.check_mode = 'probe'
 form.account_id=null
  form.name = ''
  form.monitor_mode = MONITOR_MODE_ACTIVE
  form.channel_id = null
  form.group_id = null
  form.managed_api_key_group_id = null
  form.all_models = false
  passiveTarget.value = 'channel'
  form.provider = PROVIDER_ANTHROPIC
  form.api_mode = API_MODE_NATIVE
  form.endpoint = window.location.origin
  form.api_key = ''
  form.primary_model = ''
  form.extra_models = []
  form.group_name = ''
  form.interval_seconds = systemDefaultInterval.value
  form.jitter_seconds = 0
  form.enabled = true
  form.template_id = null
  form.extra_headers = {}
  form.body_override_mode = 'off'
  form.body_override = null
  form.stream_enabled = false
  suppressFormWatchers = false
}

function loadFromMonitor(m: ChannelMonitor) {
  suppressFormWatchers = true
  nameTouched.value = true
  form.name = m.name
  form.monitor_mode = m.monitor_mode || MONITOR_MODE_ACTIVE
  form.channel_id = m.channel_id ?? null
  form.group_id = m.group_id ?? null
  form.managed_api_key_group_id = m.managed_api_key_group_id ?? null
  hadManagedAPIKey.value = form.managed_api_key_group_id != null
  form.all_models = m.all_models ?? false
  passiveTarget.value = m.group_id != null ? 'group' : 'channel'
  form.check_mode=m.check_mode || 'probe'
 form.account_id=m.account_id ?? null
  form.provider = m.provider
  form.api_mode = normalizeAPIMode(m.api_mode)
  form.endpoint = m.endpoint
  form.api_key = ''
  form.primary_model = m.primary_model
  form.extra_models = [...(m.extra_models || [])]
  form.group_name = m.group_name || ''
  form.interval_seconds = m.interval_seconds || systemDefaultInterval.value
  form.jitter_seconds = m.jitter_seconds || 0
  form.enabled = m.enabled
  form.template_id = m.template_id ?? null
  form.extra_headers = { ...(m.extra_headers || {}) }
  form.body_override_mode = m.body_override_mode || 'off'
  form.body_override = m.body_override ? { ...m.body_override } : null
  form.stream_enabled = m.stream_enabled ?? false
  suppressFormWatchers = false
}

// Re-sync form whenever the dialog is opened or the target monitor changes.
// 同时拉取模板列表（cache 过的话一次性返回）。
watch(
  () => [props.show, props.monitor] as const,
  ([show, m]) => {
    if (!show) return
    if (m) loadFromMonitor(m)
    else resetForm()
    void loadGroups()
    if ((m?.monitor_mode || MONITOR_MODE_ACTIVE) === MONITOR_MODE_PASSIVE) void loadPassiveTargets()
    else {
      void loadTemplates()
      void loadModelCandidates()
    }
  },
  { immediate: true },
)

function useCurrentDomain() {
  form.endpoint = window.location.origin
}

async function openMyKeyPicker() {
  showKeyPicker.value = true
  if (myActiveKeys.value.length > 0) return
  myKeysLoading.value = true
  try {
    const [res, rates] = await Promise.all([
      keysAPI.list(1, 100, { status: 'active' }),
      userGroupsAPI.getUserGroupRates(),
    ])
    const items = res.items || []
    const now = Date.now()
    myActiveKeys.value = items.filter(k => {
      if (k.status !== 'active') return false
      if (!k.expires_at) return true
      return new Date(k.expires_at).getTime() > now
    })
    userGroupRates.value = rates
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('admin.channelMonitor.form.noActiveKey')))
  } finally {
    myKeysLoading.value = false
  }
}

function pickMyKey(k: ApiKey) {
  form.api_key = k.key
  showKeyPicker.value = false
}

function buildPayload(): CreateParams {
  const payload: CreateParams = {
    check_mode: form.check_mode, account_id: form.account_id,
    name: form.name.trim(),
    provider: form.provider,
    monitor_mode: form.monitor_mode,
    channel_id: form.monitor_mode === MONITOR_MODE_PASSIVE && passiveTarget.value === 'channel' ? form.channel_id : null,
    group_id: form.monitor_mode === MONITOR_MODE_PASSIVE && passiveTarget.value === 'group' ? form.group_id : null,
    all_models: form.monitor_mode === MONITOR_MODE_PASSIVE && form.all_models,
    api_mode: form.api_mode,
    primary_model: form.primary_model.trim() || (form.check_mode === 'quota' ? 'quota' : ''),
    extra_models: form.extra_models,
    group_name: form.group_name.trim(),
    enabled: form.enabled,
    interval_seconds: form.interval_seconds,
    jitter_seconds: form.monitor_mode === MONITOR_MODE_ACTIVE ? form.jitter_seconds || 0 : 0,
  }
  if (form.monitor_mode === MONITOR_MODE_ACTIVE) {
    payload.endpoint = form.endpoint.trim()
    if (!editing.value) payload.managed_api_key_group_id = form.managed_api_key_group_id ?? undefined
    if (!form.managed_api_key_group_id) payload.api_key = form.api_key.trim()
    payload.template_id = form.template_id
    payload.extra_headers = form.extra_headers
    payload.body_override_mode = form.body_override_mode
    payload.body_override = form.body_override
    payload.stream_enabled = form.stream_enabled
  }
  return payload
}

async function handleSubmit() {
  if (submitting.value) return
  if (!form.name.trim()) {
    appStore.showError(t('admin.channelMonitor.nameRequired'))
    return
  }
  const quotaOnly = form.check_mode === 'quota'
  if (!quotaOnly && !form.primary_model.trim()) {
    appStore.showError(t('admin.channelMonitor.primaryModelRequired'))
    return
  }
  if (!quotaOnly && form.monitor_mode === MONITOR_MODE_ACTIVE && !form.managed_api_key_group_id && !form.api_key.trim() && (!editing.value || hadManagedAPIKey.value)) {
    appStore.showError(t('admin.channelMonitor.form.apiKeyRequired'))
    return
  }
  if (form.monitor_mode === MONITOR_MODE_PASSIVE &&
      (passiveTarget.value === 'channel' ? form.channel_id == null : form.group_id == null)) {
    appStore.showError(t('admin.channelMonitor.targetRequired'))
    return
  }

  submitting.value = true
  try {
    const target = editing.value
    if (target) {
      const { api_key, managed_api_key_group_id: _managedKeyGroupID, ...rest } = buildPayload()
      const req: UpdateParams = { ...rest }
      // Only send api_key if user typed a new value
      if (api_key) req.api_key = api_key
      // template_id=null 用 clear_template=true 明确告诉后端清空（pointer 语义）
      if (form.account_id == null) req.clear_account = true
      if (form.template_id == null) {
        req.clear_template = true
        delete req.template_id
      }
      if (form.monitor_mode === MONITOR_MODE_ACTIVE) {
        req.clear_channel = true
        req.clear_group = true
        delete req.channel_id
        delete req.group_id
      } else if (passiveTarget.value === 'channel') {
        req.clear_group = true
        delete req.group_id
      } else {
        req.clear_channel = true
        delete req.channel_id
      }
      await adminAPI.channelMonitor.update(target.id, req)
      appStore.showSuccess(t('admin.channelMonitor.updateSuccess'))
    } else {
      await adminAPI.channelMonitor.create(buildPayload())
      appStore.showSuccess(t('admin.channelMonitor.createSuccess'))
    }
    emit('saved')
    emit('close')
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    submitting.value = false
  }
}
</script>
