import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import MonitorFormDialog from '@/features/admin-channel-monitor/presentation/widgets/MonitorFormDialog.vue'
import {
  DEFAULT_GROK_MODEL,
    PROVIDERS,
    PROVIDER_GROK,
    PROVIDER_KIMI,
    PROVIDER_ZHIPU,
    PROVIDER_DEEPSEEK,
    PROVIDER_MINIMAX,
    PROVIDER_OPENCODE_GO,
} from '@/core/constants/channelMonitor'

const { createMonitor, listChannels, listGroups, listTemplates, listModelCandidates } = vi.hoisted(() => ({
  createMonitor: vi.fn(),
  listChannels: vi.fn(),
  listGroups: vi.fn(),
  listTemplates: vi.fn(),
  listModelCandidates: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    channelMonitor: {
      create: createMonitor,
      update: vi.fn(),
    },
    channels: {
      list: listChannels,
    },
    groups: {
      getAll: listGroups,
    },
    channelMonitorTemplate: {
      list: listTemplates,
    },
  },
}))

vi.mock('@/features/admin-groups/data/datasources/adminGroupQueries', () => ({
  getAll: listGroups,
  getMediaStudioModels: listModelCandidates,
}))

vi.mock('@/features/keys/data/datasources/keysDatasource', () => ({
  keysAPI: { list: vi.fn() },
}))

vi.mock('@/features/groups-user/data/datasources/groupsUserDatasource', () => ({
  userGroupsAPI: { getUserGroupRates: vi.fn() },
}))

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    cachedPublicSettings: null,
    showError: vi.fn(),
    showSuccess: vi.fn(),
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const BaseDialogStub = defineComponent({
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
})

const SelectStub = defineComponent({
  props: {
    modelValue: { type: [String, Number], default: '' },
    options: { type: Array, default: () => [] },
    placeholder: { type: String, default: '' },
  },
  emits: ['update:modelValue'],
  setup(_props, { emit }) {
    return {
      onChange(event: Event) {
        emit('update:modelValue', (event.target as HTMLSelectElement).value)
      },
    }
  },
  template: `
    <select
      :data-testid="'select-' + placeholder"
      :value="modelValue"
      @change="onChange"
    >
      <option value=""></option>
      <option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option>
    </select>
  `,
})

function mountDialog() {
  return mount(MonitorFormDialog, {
    props: { show: true, monitor: null },
    global: {
      stubs: {
        BaseDialog: BaseDialogStub,
        Toggle: true,
        Select: SelectStub,
        ModelTagInput: true,
        MonitorKeyPickerDialog: true,
        MonitorAdvancedRequestConfig: true,
      },
    },
  })
}

describe('channel monitor Grok provider', () => {
  beforeEach(() => {
    createMonitor.mockReset().mockResolvedValue({})
    listChannels.mockReset().mockResolvedValue({ items: [{ id: 7, name: 'Primary channel', group_ids: [12] }] })
    listGroups.mockReset().mockResolvedValue([{ id: 12, name: 'Anthropic group', platform: 'anthropic', status: 'active' }])
    listTemplates.mockReset().mockResolvedValue({ items: [] })
    listModelCandidates.mockReset().mockResolvedValue(['claude-sonnet-4-6', 'gpt-5.4', DEFAULT_GROK_MODEL, 'grok-custom'])
  })

  it('offers Grok in the responsive provider grid and prefills its official defaults', async () => {
    const wrapper = mountDialog()
    await flushPromises()

    expect(PROVIDERS).toContain(PROVIDER_GROK)
    // Provider grid mirrors the full backend oneof list (migration 239 CHECK):
    // openai/anthropic/gemini/grok/antigravity/kimi/zhipu/deepseek/minimax/
    // opencode_go/ollama_cloud.
    const providerButtons = wrapper.findAll('[data-testid^="monitor-provider-"]')
      expect(providerButtons).toHaveLength(10)
    expect(providerButtons[0].element.parentElement?.className).toContain('grid-cols-2')
      expect(providerButtons[0].element.parentElement?.className).toContain('sm:grid-cols-4')
      for (const provider of [PROVIDER_KIMI, PROVIDER_ZHIPU, PROVIDER_DEEPSEEK, PROVIDER_MINIMAX, PROVIDER_OPENCODE_GO]) {
        expect(PROVIDERS).toContain(provider)
        expect(wrapper.get(`[data-testid="monitor-provider-${provider}"]`).exists()).toBe(true)
      }

    const grokButton = wrapper.get('[data-testid="monitor-provider-grok"]')
    expect(grokButton.find('svg').exists()).toBe(true)
    expect(grokButton.text()).toContain('monitorCommon.providers.grok')
    await grokButton.trigger('click')
    expect(grokButton.classes().join(' ')).toContain('zinc')

    const endpoint = wrapper.get('[data-testid="monitor-endpoint"]')
    const model = wrapper.get('[data-testid="monitor-primary-model"]')
    expect((endpoint.element as HTMLInputElement).value).toBe(window.location.origin)
    expect((model.element as HTMLSelectElement).value).toBe(DEFAULT_GROK_MODEL)

    await wrapper.get('[data-testid="monitor-provider-anthropic"]').trigger('click')
    expect((endpoint.element as HTMLInputElement).value).toBe(window.location.origin)
    expect((model.element as HTMLSelectElement).value).toBe('')

    await grokButton.trigger('click')
    await endpoint.setValue('https://gateway.example.com')
    await model.setValue('grok-custom')
    await wrapper.get('[data-testid="monitor-provider-openai"]').trigger('click')
    expect((endpoint.element as HTMLInputElement).value).toBe('https://gateway.example.com')
    expect((model.element as HTMLInputElement).value).toBe('grok-custom')
  })

  it('auto-creates a managed group key on create without requesting a manual key', async () => {
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('[data-testid="select-admin.channelMonitor.form.groupPlaceholder"]').setValue('12')
    await flushPromises()
    expect(listModelCandidates).toHaveBeenCalledWith(12, 'anthropic')
    await wrapper.get('[data-testid="monitor-primary-model"]').setValue('claude-sonnet-4-6')
    await wrapper.get('[data-testid="select-admin.channelMonitor.form.extraModelsPlaceholder"]').setValue('gpt-5.4')
    expect(wrapper.find('input[data-testid="monitor-primary-model"]').exists()).toBe(false)
    expect((wrapper.get('[placeholder="admin.channelMonitor.form.namePlaceholder"]').element as HTMLInputElement).value).toBe('Anthropic group')
    expect(wrapper.find('input[type="password"]').exists()).toBe(false)

    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(createMonitor).toHaveBeenCalledWith(expect.objectContaining({
      name: 'Anthropic group',
      managed_api_key_group_id: 12,
      endpoint: window.location.origin,
      primary_model: 'claude-sonnet-4-6',
      extra_models: ['gpt-5.4'],
    }))
    expect(createMonitor.mock.calls[0][0]).not.toHaveProperty('api_key')
  })

  it('only offers the two configured DeepSeek models for an OpenAI-compatible channel', async () => {
    listGroups.mockResolvedValue([{ id: 12, name: 'DeepSeek group', platform: 'openai', status: 'active' }])
    listModelCandidates.mockResolvedValue(['deepseek-chat', 'deepseek-reasoner'])
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('[data-testid="monitor-provider-openai"]').trigger('click')
    await wrapper.get('[data-testid="monitor-mode-passive"]').trigger('click')
    await flushPromises()
    expect(listModelCandidates).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="select-admin.channelMonitor.form.channelPlaceholder"]').setValue('7')
    await flushPromises()
    expect(listModelCandidates).toHaveBeenCalledWith(12, 'openai')
    expect(wrapper.get('[data-testid="monitor-primary-model"]').findAll('option').map(option => option.text())).toEqual(['', 'deepseek-chat', 'deepseek-reasoner'])
  })

  it('defaults to the current site and suggests a passive target name', async () => {
    const wrapper = mountDialog()
    await flushPromises()

    expect((wrapper.get('[data-testid="monitor-endpoint"]').element as HTMLInputElement).value).toBe(window.location.origin)
    await wrapper.get('[data-testid="monitor-mode-passive"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="passive-target-group"]').trigger('click')
    await wrapper.get('[data-testid="select-admin.channelMonitor.form.groupPlaceholder"]').setValue('12')
    expect((wrapper.get('[placeholder="admin.channelMonitor.form.namePlaceholder"]').element as HTMLInputElement).value).toBe('[被动]Anthropic group')

    await wrapper.get('[data-testid="monitor-mode-active"]').trigger('click')
    expect(wrapper.findAll('button').some(button => button.text().includes('admin.channelMonitor.form.apiModeNative'))).toBe(true)
    expect(wrapper.findAll('button').some(button => button.text().includes('admin.channelMonitor.form.apiModeResponses'))).toBe(true)
  })

  it('prefills only empty Grok fields and preserves existing provider values', async () => {
    const wrapper = mountDialog()
    await flushPromises()

    const endpoint = wrapper.get('[data-testid="monitor-endpoint"]')
    const model = wrapper.get('[data-testid="monitor-primary-model"]')
    const grokButton = wrapper.get('[data-testid="monitor-provider-grok"]')
    const anthropicButton = wrapper.get('[data-testid="monitor-provider-anthropic"]')

    await endpoint.setValue('https://gateway.example.com')
    await grokButton.trigger('click')
    expect((endpoint.element as HTMLInputElement).value).toBe('https://gateway.example.com')
    expect((model.element as HTMLSelectElement).value).toBe(DEFAULT_GROK_MODEL)

    await anthropicButton.trigger('click')
    expect((endpoint.element as HTMLInputElement).value).toBe('https://gateway.example.com')
    expect((model.element as HTMLSelectElement).value).toBe('')

    await endpoint.setValue('')
    await grokButton.trigger('click')
    await flushPromises()
    await model.setValue('grok-custom')
    expect((endpoint.element as HTMLInputElement).value).toBe(window.location.origin)
    expect((model.element as HTMLSelectElement).value).toBe('grok-custom')
  })

  it('submits passive monitors without probe credentials', async () => {
    const wrapper = mountDialog()
    await flushPromises()

    await wrapper.get('[data-testid="monitor-mode-passive"]').trigger('click')
    await flushPromises()

    expect(listChannels).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="monitor-endpoint"]').exists()).toBe(false)
    expect(wrapper.find('input[type="password"]').exists()).toBe(false)

    await wrapper.get('[placeholder="admin.channelMonitor.form.namePlaceholder"]').setValue('Passive request monitor')
    await wrapper.get('[data-testid="select-admin.channelMonitor.form.channelPlaceholder"]').setValue('7')
    await flushPromises()
    await wrapper.get('[data-testid="monitor-primary-model"]').setValue('gpt-5.4')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createMonitor).toHaveBeenCalledWith(expect.objectContaining({
      name: 'Passive request monitor',
      monitor_mode: 'passive',
      channel_id: 7,
      primary_model: 'gpt-5.4',
      jitter_seconds: 0,
    }))
    const payload = createMonitor.mock.calls[0][0]
    expect(payload).not.toHaveProperty('endpoint')
    expect(payload).not.toHaveProperty('api_key')
  })

  it('submits a group-targeted passive monitor without selecting a channel', async () => {
    listChannels.mockResolvedValue({ items: [] })
    const wrapper = mountDialog()
    await flushPromises()

    await wrapper.get('[data-testid="monitor-mode-passive"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="passive-target-group"]').trigger('click')
    await wrapper.get('[data-testid="select-admin.channelMonitor.form.groupPlaceholder"]').setValue('12')
    await flushPromises()

    await wrapper.get('[placeholder="admin.channelMonitor.form.namePlaceholder"]').setValue('Group request monitor')
    await wrapper.get('[data-testid="monitor-primary-model"]').setValue('claude-sonnet-4-6')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createMonitor).toHaveBeenCalledWith(expect.objectContaining({
      name: 'Group request monitor',
      monitor_mode: 'passive',
      channel_id: null,
      group_id: 12,
      primary_model: 'claude-sonnet-4-6',
    }))
  })
})
