import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { clearTokenMemory, setAccessToken } from '@/core/networks/tokenStore'
import AccountTestModal from '@/features/admin-accounts/presentation/widgets/AccountTestDialog.vue'

const { getAvailableModelsMock } = vi.hoisted(() => ({
  getAvailableModelsMock: vi.fn()
}))

vi.mock('@/features/admin-accounts/data/datasources/adminAccountQueries', () => ({
  getAvailableModels: getAvailableModelsMock
}))

vi.mock('@/common/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: vi.fn()
  })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

const BaseDialogStub = defineComponent({
  name: 'BaseDialog',
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>'
})

const SelectStub = defineComponent({
  name: 'SelectStub',
  props: {
    modelValue: { type: [String, Number, Boolean, null], default: '' },
    options: { type: Array, default: () => [] },
    valueKey: { type: String, default: 'value' },
    labelKey: { type: String, default: 'label' }
  },
  emits: ['update:modelValue'],
  template: `
    <select
      v-bind="$attrs"
      :value="modelValue"
      @change="$emit('update:modelValue', $event.target.value)"
    >
      <option
        v-for="option in options"
        :key="option[valueKey]"
        :value="option[valueKey]"
      >
        {{ option[labelKey] }}
      </option>
    </select>
  `
})

const TextAreaStub = defineComponent({
  name: 'TextArea',
  props: {
    modelValue: { type: String, default: '' }
  },
  emits: ['update:modelValue'],
  template: `
    <textarea
      v-bind="$attrs"
      :value="modelValue"
      @input="$emit('update:modelValue', $event.target.value)"
    />
  `
})

function buildAccount() {
  return {
    id: 1,
    name: 'OpenAI OAuth',
    platform: 'openai',
    type: 'oauth',
    status: 'active',
    credentials: {},
    extra: {},
    concurrency: 1,
    priority: 1,
    proxy_id: null,
    auto_pause_on_expired: false
  } as any
}

describe('AccountTestModal', () => {
  const originalFetch = global.fetch

  beforeEach(() => {
    getAvailableModelsMock.mockReset()
    getAvailableModelsMock.mockResolvedValue([
      { id: 'gpt-5.4', display_name: 'GPT-5.4' }
    ])
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      body: {
        getReader: () => ({
          read: vi.fn().mockResolvedValue({ done: true, value: undefined })
        })
      }
    } as any)
    localStorage.clear()
    setAccessToken('test-token')
  })

  afterEach(() => {
    global.fetch = originalFetch
    clearTokenMemory()
    localStorage.clear()
  })

  it.each([
    ['tts', { type: 'audio', audio_url: 'data:audio/mpeg;base64,SUQz' }, 'audio'],
    ['video', { type: 'video', video_url: 'https://media.example.test/result.mp4' }, 'video'],
    ['video', { type: 'video', video_url: 'http://media.example.test/result.mp4' }, null],
    ['tts', { type: 'audio', audio_url: 'data:text/plain;base64,AAAA' }, null],
    ['image', { type: 'content', text: 'text-only fallback' }, null]
  ] as const)('handles %s results from the admin stream (%j)', async (mode, event, player) => {
    getAvailableModelsMock.mockResolvedValue(['grok-imagine-image', 'grok-imagine-video'].map(id => ({ id, display_name: id })))
    const wrapper = mount(AccountTestModal, {
      props: { show: true, account: { ...buildAccount(), platform: 'grok', type: 'apikey' } },
      global: { stubs: { BaseDialog: BaseDialogStub, Select: SelectStub, TextArea: TextAreaStub, Icon: true } }
    })
    await flushPromises()
    await wrapper.get('[data-testid="grok-mode"]').setValue(mode)
    await wrapper.get('textarea').setValue('probe')
    vi.mocked(fetch).mockImplementation(async (url, options) => {
      const headers = new Headers(options?.headers)
      if (headers.get('Authorization') !== 'Bearer test-token' || headers.get('X-Admin-UI-Request') !== '1') {
        return new Response(null, { status: 403 })
      }
      expect(new URL(String(url), location.origin).pathname).toBe('/api/v1/admin/accounts/1/test')
      return new Response(`data: ${JSON.stringify(event)}\n\ndata: {"type":"test_complete","success":true}\n\n`, {
        headers: { 'Content-Type': 'text/event-stream' }
      })
    })
    await wrapper.findAll('button').find(button => button.text().includes('admin.accounts.startTest'))!.trigger('click')
    await flushPromises()
    if (player) expect(wrapper.get(player).attributes('controls')).toBeDefined()
    else {
      expect(wrapper.find('audio, video, img').exists()).toBe(false)
      expect(wrapper.text()).toContain('admin.accounts.grok.missingMedia')
    }
    wrapper.unmount()
  })

  it.each(['gif', 'svg'])('submits 2.6 %s test options and offers the returned file for download', async (format) => {
    getAvailableModelsMock.mockResolvedValue([{ id: 'gpt-image-2.6-flare', display_name: 'Flare 2.6' }])
    const wrapper = mount(AccountTestModal, { props: { show: true, account: buildAccount() }, global: { stubs: { BaseDialog: BaseDialogStub, Select: SelectStub, TextArea: TextAreaStub, Icon: true } } })
    await flushPromises()
    ;(wrapper.vm as any).selectedModelId = 'gpt-image-2.6-flare'
    await flushPromises()
    await wrapper.get('[data-testid="image-output-format"]').setValue(format)
    if (format === 'gif') await wrapper.get('[data-testid="image-frame-count"]').setValue(4)
    await (wrapper.vm as any).startTest()
    const payload = JSON.parse((global.fetch as any).mock.calls[0][1].body)
    expect(payload).toMatchObject({ model_id: 'gpt-image-2.6-flare', output_format: format })
    if (format === 'gif') expect(payload).toMatchObject({ frame_count: 4, frame_duration_ms: 200 })
    ;(wrapper.vm as any).handleEvent({ type: 'image', image_url: `data:image/${format === 'svg' ? 'svg+xml' : 'gif'};base64,AAAA`, mime_type: `image/${format === 'svg' ? 'svg+xml' : 'gif'}` })
    await flushPromises()
    expect(wrapper.get('a[download]').attributes('download')).toBe(`image-test-1.${format}`)
    wrapper.unmount()
  })

  it('posts compact mode for OpenAI compact probe', async () => {
    const wrapper = mount(AccountTestModal, {
      props: {
        show: true,
        account: buildAccount()
      },
      global: {
        stubs: {
          BaseDialog: BaseDialogStub,
          Select: SelectStub,
          TextArea: TextAreaStub,
          Icon: true
        }
      }
    })

    await flushPromises()
    ;(wrapper.vm as any).selectedModelId = 'gpt-5.4'
    ;(wrapper.vm as any).testMode = 'compact'
    await (wrapper.vm as any).startTest()
    await flushPromises()

    expect(global.fetch).toHaveBeenCalledTimes(1)
    const [, options] = (global.fetch as any).mock.calls[0]
    expect(JSON.parse(options.body)).toMatchObject({
      model_id: 'gpt-5.4',
      prompt: '',
      mode: 'compact'
    })
  })

  it('posts a custom prompt for an explicit OpenAI Responses probe', async () => {
    const wrapper = mount(AccountTestModal, {
      props: {
        show: true,
        account: { ...buildAccount(), type: 'apikey' }
      },
      global: {
        stubs: {
          BaseDialog: BaseDialogStub,
          Select: SelectStub,
          TextArea: TextAreaStub,
          Icon: true
        }
      }
    })

    await flushPromises()
    ;(wrapper.vm as any).selectedModelId = 'gpt-5.4'
    ;(wrapper.vm as any).testMode = 'responses'
    ;(wrapper.vm as any).testPrompt = 'custom responses prompt'
    await (wrapper.vm as any).startTest()
    await flushPromises()

    expect(global.fetch).toHaveBeenCalledTimes(1)
    const [, options] = (global.fetch as any).mock.calls[0]
    expect(JSON.parse(options.body)).toMatchObject({
      model_id: 'gpt-5.4',
      prompt: 'custom responses prompt',
      mode: 'responses'
    })
  })

  it('renders Chat Completions path status from test SSE', async () => {
    const encoder = new TextEncoder()
    const chunks = [
      encoder.encode('data: {"type":"status","text":"已通过 /v1/chat/completions 验证"}\n\n'),
      encoder.encode('data: {"type":"test_complete","success":true}\n\n')
    ]
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      body: {
        getReader: () => ({
          read: vi.fn().mockImplementation(() => Promise.resolve(
            chunks.length > 0
              ? { done: false, value: chunks.shift() }
              : { done: true, value: undefined }
          ))
        })
      }
    } as any)

    const wrapper = mount(AccountTestModal, {
      props: {
        show: true,
        account: buildAccount()
      },
      global: {
        stubs: {
          BaseDialog: BaseDialogStub,
          Select: SelectStub,
          TextArea: TextAreaStub,
          Icon: true
        }
      }
    })

    await flushPromises()
    ;(wrapper.vm as any).selectedModelId = 'gpt-5.4'
    await (wrapper.vm as any).startTest()
    await flushPromises()

    expect(wrapper.text()).toContain('已通过 /v1/chat/completions 验证')
  })
})
