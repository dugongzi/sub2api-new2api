import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const {
  createAccountMock,
  probeUpstreamBillingMock,
  importCodexSessionMock,
  createOpenAICodexPATMock,
} = vi.hoisted(() => ({
  createAccountMock: vi.fn(),
  probeUpstreamBillingMock: vi.fn(),
  importCodexSessionMock: vi.fn(),
  createOpenAICodexPATMock: vi.fn(),
}))

vi.mock('@/features/admin-accounts/data/datasources/antigravityDatasource', () => ({
  refreshAntigravityToken: vi.fn().mockResolvedValue({ access_token: 'test-access-token' }),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {},
    settings: {},
    tlsFingerprintProfiles: {},
  },
}))

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    showError: vi.fn(),
    showSuccess: vi.fn(),
    showWarning: vi.fn(),
  }),
}))

vi.mock('@/features/auth/presentation/stores/authStore', () => ({
  useAuthStore: () => ({ isSimpleMode: true }),
}))

vi.mock('@/features/admin-accounts/data/datasources/adminAccountActions', () => ({
  checkMixedChannelRisk: vi.fn().mockResolvedValue({ has_risk: false }),
  createAccount: createAccountMock,
  createOpenAICodexPAT: createOpenAICodexPATMock,
  importCodexSession: importCodexSessionMock,
  probeUpstreamBilling: probeUpstreamBillingMock,
}))

vi.mock('@/features/admin-settings/data/datasources/adminSettingsQueries', () => ({
  getSettings: vi.fn().mockResolvedValue({}),
  getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false, providers: [] }),
}))

vi.mock('@/features/admin-settings/data/datasources/tlsFingerprintProfileDatasource', () => ({
  list: vi.fn().mockResolvedValue([]),
}))

vi.mock('@/features/admin-accounts/data/datasources/adminAccountQueries', () => ({
  getAntigravityDefaultModelMapping: vi.fn().mockResolvedValue([]),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

import CreateAccountModal from '@/features/admin-accounts/presentation/widgets/CreateAccountWizard.vue'

const BaseDialogStub = defineComponent({
  name: 'BaseDialog',
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
})

const OAuthAuthorizationFlowStub = defineComponent({
  name: 'OAuthAuthorizationFlow',
  props: {
    showManualOption: Boolean,
    showCodexSessionImportOption: Boolean,
    showAgentIdentityOption: Boolean,
    showCodexPatOption: Boolean,
    initialInputMethod: String,
  },
  data: () => ({ inputMethod: 'manual' }),
  emits: ['import-codex-session', 'import-codex-pat', 'validate-refresh-token'],
  template: `
    <div>
      <button data-testid="import-codex-session" @click="$emit('import-codex-session', 'session-json')">session</button>
      <button data-testid="import-codex-pat" @click="$emit('import-codex-pat', 'pat-token')">pat</button>
    </div>
  `,
})

function mountModal() {
  return mount(CreateAccountModal, {
    props: { show: true, proxies: [], groups: [] },
    global: {
      stubs: {
        BaseDialog: BaseDialogStub,
        OAuthAuthorizationFlow: OAuthAuthorizationFlowStub,
        ConfirmDialog: true,
        Select: {
          props: ['modelValue', 'options'],
          emits: ['update:modelValue'],
          template: `
            <select
              v-bind="$attrs"
              :value="modelValue"
              @change="$emit('update:modelValue', $event.target.value)"
            >
              <option v-for="option in options" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          `,
        },
        Icon: true,
        PlatformIcon: true,
        ProxySelector: true,
        ProxyAdBanner: true,
        GroupSelector: true,
        ModelWhitelistSelector: true,
        QuotaLimitCard: true,
      },
    },
  })
}

async function selectButtonByText(wrapper: ReturnType<typeof mountModal>, text: string) {
  const button = wrapper.findAll('button').find((candidate) => candidate.text().includes(text))
  expect(button).toBeDefined()
  await button?.trigger('click')
}

async function submitApiKeyAccount(
  platform: 'openai' | 'anthropic',
  enableLongContextBilling = false,
  disableUpstreamBillingProbe = false,
  autoDisableOnInsufficientBalance = false,
  requestIdHeader?: string
) {
  const wrapper = mountModal()
  if (platform === 'anthropic') await selectButtonByText(wrapper, 'Anthropic')
  await selectButtonByText(wrapper, platform === 'openai' ? 'OpenAI' : 'admin.accounts.claudeConsole')
  if (platform === 'openai') {
    await selectButtonByText(wrapper, 'API Key')
  }
  await wrapper.get('form#create-account-form input[type="text"]').setValue(`${platform} account`)
  await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
  if (enableLongContextBilling) {
    await wrapper.get('[data-testid="openai-long-context-billing-toggle"]').trigger('click')
  }
  if (disableUpstreamBillingProbe) {
    await wrapper.get('[data-testid="upstream-billing-auto-probe"]').trigger('click')
  }
  if (autoDisableOnInsufficientBalance) {
    await wrapper.get('[data-testid="auto-disable-on-insufficient-balance"]').trigger('click')
  }
  if (requestIdHeader !== undefined) {
    await wrapper.get('[data-testid="upstream-request-id-header"]').setValue(requestIdHeader)
  }
  await wrapper.get('form#create-account-form').trigger('submit.prevent')
  await flushPromises()
  return wrapper
}

async function openCodexImportStep(toggleClicks = 0, requestIdHeader?: string) {
  const wrapper = mountModal()
  await selectButtonByText(wrapper, 'OpenAI')
  if (requestIdHeader !== undefined) {
    await wrapper.get('[data-testid="upstream-request-id-header"]').setValue(requestIdHeader)
  }
  for (let click = 0; click < toggleClicks; click += 1) {
    await wrapper.get('[data-testid="openai-long-context-billing-toggle"]').trigger('click')
  }
  await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex import')
  await wrapper.get('form#create-account-form').trigger('submit.prevent')
  return wrapper
}

describe('CreateAccountModal creation options', () => {
  it('chooses a provider before editing, keeps the same draft and isolates other providers', async () => {
    const wrapper = mountModal()
    expect(wrapper.find('form').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid^="account-platform-"]')).toHaveLength(15)
    await wrapper.get('[data-testid="account-platform-openai"]').trigger('click')
    const name = '[data-tour="account-form-name"]'
    await wrapper.get(name).setValue('draft')
    await wrapper.get('[data-tour="account-tab-scheduling"]').trigger('click')
    expect(wrapper.get('[data-tour="account-tab-scheduling"]').attributes('aria-pressed')).toBe('true')
    await wrapper.get('[data-tour="account-change-provider"]').trigger('click')
    await selectButtonByText(wrapper, 'admin.accounts.providerSetup.back')
    expect((wrapper.get(name).element as HTMLInputElement).value).toBe('draft')
    await wrapper.get('[data-tour="account-change-provider"]').trigger('click')
    await wrapper.get('[data-testid="account-platform-ollama_cloud"]').trigger('click')
    expect((wrapper.get(name).element as HTMLInputElement).value).toBe('')
    expect(wrapper.find('[data-tour="account-tab-openai"]').exists()).toBe(false)
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    expect(wrapper.find('form').exists()).toBe(false)
    wrapper.unmount()
  })

  it('persists an explicit disabled Codex compression override', async () => {
    const wrapper = mountModal()
    await selectButtonByText(wrapper, 'OpenAI')
    const toggle = wrapper.get<HTMLInputElement>('[data-testid="codex-request-compression"]')
    expect(toggle.element.checked).toBe(true)
    await toggle.setValue(false)
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex compression')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.codex_request_compression_enabled).toBe(false)
    wrapper.unmount()
  })

  beforeEach(() => {
    createAccountMock.mockReset().mockResolvedValue({ id: 43, platform: 'gemini', type: 'apikey' })
    probeUpstreamBillingMock.mockReset().mockResolvedValue({})
  })

  describe('account scheduling threshold override', () => {
    const toggleSelector = '[data-testid="create-account-scheduling-threshold"]'
    const enabledSelector = '[data-testid="create-account-scheduling-threshold-enabled"]'
    const valueSelector = '[data-testid="create-account-scheduling-threshold-value"]'

    it('is hidden for OAuth-based creation, which never writes the threshold', async () => {
      const wrapper = mountModal()
      await selectButtonByText(wrapper, 'OpenAI')
      expect(wrapper.find(toggleSelector).exists()).toBe(false)

      await selectButtonByText(wrapper, 'API Key')
      expect(wrapper.find(toggleSelector).exists()).toBe(true)
    })

    it('writes the threshold into credentials for API key accounts', async () => {
      const wrapper = mountModal()
      await selectButtonByText(wrapper, 'OpenAI')
      await selectButtonByText(wrapper, 'API Key')
      await wrapper.get(enabledSelector).setValue(true)
      await wrapper.get(valueSelector).setValue(80)
      await wrapper.get('form#create-account-form input[type="text"]').setValue('threshold account')
      await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await flushPromises()

      expect(createAccountMock).toHaveBeenCalledTimes(1)
      expect(createAccountMock.mock.calls[0]?.[0]?.credentials?.account_scheduling_threshold).toBe(80)
    })

    it('does not carry the previous value over to the next created account', async () => {
      const wrapper = mountModal()
      await selectButtonByText(wrapper, 'OpenAI')
      await selectButtonByText(wrapper, 'API Key')
      await wrapper.get(enabledSelector).setValue(true)
      await wrapper.get(valueSelector).setValue(80)

      await wrapper.setProps({ show: false })
      await wrapper.setProps({ show: true })
      await selectButtonByText(wrapper, 'OpenAI')
      await selectButtonByText(wrapper, 'API Key')

      expect((wrapper.get(enabledSelector).element as HTMLInputElement).checked).toBe(false)
      await wrapper.get(enabledSelector).setValue(true)
      expect((wrapper.get(valueSelector).element as HTMLInputElement).value).toBe('100')
    })
  })

  it('preserves Antigravity account options for every refresh token imported', async () => {
    const wrapper = mountModal()
    await selectButtonByText(wrapper, 'Antigravity')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Antigravity import')
    for (const option of ['mixedScheduling', 'allowOverages']) {
      const label = wrapper.findAll('label').find(label => label.text() === `admin.accounts.${option}`)
      if (!label) throw new Error(`Missing ${option} checkbox`)
      await label.get('input').setValue(true)
    }
    await wrapper.get('[data-testid="upstream-request-id-header"]').setValue('x-trace-id')
    await wrapper.get('#create-account-form').trigger('submit.prevent')
    await flushPromises()
    wrapper.getComponent(OAuthAuthorizationFlowStub).vm.$emit('validate-refresh-token', 'test-one\ntest-two')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(2)
    for (const [payload] of createAccountMock.mock.calls) {
      expect(payload.extra).toEqual({
        mixed_scheduling: true,
        allow_overages: true,
        upstream_request_id_header: 'x-trace-id',
      })
    }
    wrapper.unmount()
  })


  it('only offers the switch for a custom base URL and sends the enabled TTL', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-gemini"]').trigger('click')
    await selectButtonByText(wrapper, 'admin.accounts.gemini.accountType.apiKeyTitle')
    expect(wrapper.find('[data-testid="explicit-cache-upstream-section"]').exists()).toBe(false)

    const baseUrlInput = wrapper
      .findAll('form#create-account-form input[type="text"]')
      .find((input) => (input.element as HTMLInputElement).value === 'https://generativelanguage.googleapis.com')
    expect(baseUrlInput).toBeDefined()
    await baseUrlInput!.setValue('https://upstream.example.com')
    expect(wrapper.find('[data-testid="explicit-cache-upstream-section"]').exists()).toBe(true)

    await wrapper.get('[data-testid="explicit-cache-upstream-toggle"]').trigger('click')
    await wrapper.get('[data-testid="explicit-cache-upstream-max-ttl"]').setValue('1800')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('gemini upstream gateway')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-upstream')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      base_url: 'https://upstream.example.com',
      explicit_cache_upstream: true,
      explicit_cache_upstream_max_ttl_seconds: 1800,
    })
  })
})

describe('CreateAccountModal OpenAI long-context billing', () => {
  beforeEach(() => {
    createAccountMock.mockReset().mockResolvedValue({ id: 42, platform: 'openai', type: 'apikey' })
    probeUpstreamBillingMock.mockReset().mockResolvedValue({})
    importCodexSessionMock.mockReset().mockResolvedValue({
      created: 1,
      updated: 0,
      skipped: 0,
      failed: 0,
      errors: [],
      warnings: [],
    })
    createOpenAICodexPATMock.mockReset().mockResolvedValue({})
  })

  it('sends false explicitly for normal OpenAI account creation by default', async () => {
    await submitApiKeyAccount('openai')

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(false)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty('upstream_request_id_header')
  })

  it('selects a Kimi coding endpoint preset and submits the matching mode and protocol', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-kimi"]').trigger('click')
    await wrapper.get('[data-testid="cn-api-protocol"]').setValue('chat_completions')
    const preset = wrapper.findAll('[data-testid="cn-base-url-preset"]')
      .find((button) => button.text().includes('Kimi For Coding'))
    expect(preset).toBeDefined()
    await preset!.trigger('click')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Kimi coding')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'coding',
      api_protocol: 'chat_completions',
      base_url: 'https://api.kimi.com/coding/v1',
    })
  })

  it('persists a configured upstream request ID response header', async () => {
    await submitApiKeyAccount('openai', false, false, false, 'X-Oneapi-Request-Id')

    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.upstream_request_id_header).toBe('X-Oneapi-Request-Id')
  })

    it('shows namespace flattening only for OpenAI OAuth accounts', async () => {
    const wrapper = mountModal()
    await selectButtonByText(wrapper, 'OpenAI')
    expect(wrapper.find('[data-testid="create-openai-flatten-namespaces-toggle"]').exists()).toBe(true)

    await selectButtonByText(wrapper, 'API Key')
      expect(wrapper.find('[data-testid="create-openai-flatten-namespaces-toggle"]').exists()).toBe(false)
    })

    it('stores Codex prewarm continuation for OpenAI OAuth imports only', async () => {
      const wrapper = mountModal()
      await selectButtonByText(wrapper, 'OpenAI')
      const toggle = wrapper.get('[data-testid="create-codex-prewarm-continuation"]')
      expect(toggle.attributes('aria-checked')).toBe('false')
      await toggle.trigger('click')
      await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex prewarm')
      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
      await flushPromises()

      expect(importCodexSessionMock).toHaveBeenCalledTimes(1)
      expect(
        importCodexSessionMock.mock.calls[0]?.[0]?.extra?.codex_prewarm_continuation_enabled
      ).toBe(true)

      const apiKeyWrapper = mountModal()
      await selectButtonByText(apiKeyWrapper, 'OpenAI')
      await selectButtonByText(apiKeyWrapper, 'API Key')
      expect(
        apiKeyWrapper.find('[data-testid="create-codex-prewarm-continuation"]').exists()
      ).toBe(false)
    })

    it('keeps Codex fingerprint convergence off by default and stores explicit session mode', async () => {
      const wrapper = mountModal()
      await selectButtonByText(wrapper, 'OpenAI')
      const select = wrapper.get('[data-testid="create-codex-fingerprint-mode-select"]')
      expect((select.element as HTMLSelectElement).value).toBe('off')

      await select.setValue('session')
      await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex fingerprint')
      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
      await flushPromises()

      expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.codex_fingerprint_mode).toBe('session')

      const apiKeyWrapper = mountModal()
      await selectButtonByText(apiKeyWrapper, 'OpenAI')
      await selectButtonByText(apiKeyWrapper, 'API Key')
      expect(apiKeyWrapper.find('[data-testid="create-codex-fingerprint-mode-select"]').exists()).toBe(false)
    })

  it('opts a new OpenAI API key into native Seedance only when selected', async () => {
    const wrapper = mountModal()
    await selectButtonByText(wrapper, 'OpenAI')
    await selectButtonByText(wrapper, 'API Key')
    await wrapper.get('[data-testid="openai-endpoint-capability-seedance"]').setValue(true)
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Ark Seedance')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('ark-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]?.credentials?.openai_capabilities).toContain('seedance')

    const legacy = await submitApiKeyAccount('openai')
    expect(createAccountMock.mock.calls[1]?.[0]?.credentials).not.toHaveProperty('openai_capabilities')
    legacy.unmount()
  })

  it('enables upstream billing probes by default for new OpenAI API key accounts', async () => {
    await submitApiKeyAccount('openai')

    expect(createAccountMock.mock.calls[0]?.[0]?.upstream_billing_probe_enabled).toBe(true)
  })

  it('waits for the initial upstream billing probe before refreshing the account list', async () => {
    let resolveProbe: (() => void) | undefined
    probeUpstreamBillingMock.mockImplementationOnce(
      () => new Promise<void>((resolve) => {
        resolveProbe = resolve
      })
    )

    const wrapper = await submitApiKeyAccount('openai')

    expect(probeUpstreamBillingMock).toHaveBeenCalledWith(42)
    expect(wrapper.emitted('created')).toBeUndefined()

    resolveProbe?.()
    await flushPromises()

    expect(wrapper.emitted('created')).toHaveLength(1)
  })

  it('sends an explicit disabled state when the create toggle is turned off', async () => {
    await submitApiKeyAccount('openai', false, true)

    expect(createAccountMock.mock.calls[0]?.[0]?.upstream_billing_probe_enabled).toBe(false)
    expect(probeUpstreamBillingMock).not.toHaveBeenCalled()
  })

  it('keeps insufficient-balance auto-disable off by default', async () => {
    await submitApiKeyAccount('openai')

    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.auto_disable_on_upstream_insufficient_balance).toBeUndefined()
  })

  it('stores the account-level insufficient-balance auto-disable switch', async () => {
    await submitApiKeyAccount('openai', false, false, true)

    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.auto_disable_on_upstream_insufficient_balance).toBe(true)
  })

  it('exposes Agent Identity in the OpenAI authorization methods', async () => {
    const wrapper = mountModal()
    await selectButtonByText(wrapper, 'OpenAI')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('OpenAI account')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')

    const flow = wrapper.getComponent(OAuthAuthorizationFlowStub)
    expect(flow.props('showManualOption')).toBe(true)
    expect(flow.props('showCodexSessionImportOption')).toBe(true)
    expect(flow.props('showAgentIdentityOption')).toBe(true)
    expect(flow.props('showCodexPatOption')).toBe(true)
    expect(flow.props('initialInputMethod')).toBe('manual')
  })

  it.each([
    ['camelCase', { authMode: 'agentIdentity', agentIdentity: { agentRuntimeId: 'runtime' } }],
    ['nested identity without auth_mode', { agent_identity: { agent_runtime_id: 'runtime' } }],
  ])('accepts backend-compatible %s Agent Identity imports', async (_name, content) => {
    const wrapper = await openCodexImportStep()
    const flow = wrapper.getComponent(OAuthAuthorizationFlowStub)
    flow.vm.inputMethod = 'agent_identity'

    flow.vm.$emit('import-codex-session', JSON.stringify(content))
    await flushPromises()

    expect(importCodexSessionMock).toHaveBeenCalledTimes(1)
  })

  it('sends true explicitly when OpenAI long-context billing is enabled', async () => {
    await submitApiKeyAccount('openai', true)

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(true)
  })

  it.each([false, true])('submits the OpenAI Images URL to base64 switch enabled=%s', async (enabled) => {
    const wrapper = mountModal()
    const selector = '[data-testid="openai-images-url-to-b64-json-toggle"]'
    await selectButtonByText(wrapper, 'OpenAI')
    expect(wrapper.find(selector).exists()).toBe(false)
    await selectButtonByText(wrapper, 'API Key')
    const toggle = wrapper.get(selector)
    expect(toggle.attributes('aria-checked')).toBe('false')
    if (enabled) await toggle.trigger('click')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Images account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const { extra } = createAccountMock.mock.calls[0][0]
    if (enabled) expect(extra).toHaveProperty('images_url_to_b64_json', true)
    else expect(extra).not.toHaveProperty('images_url_to_b64_json')
  })

  it('stores the forced Images API switch for OpenAI API key accounts', async () => {
    const wrapper = mountModal()
    await selectButtonByText(wrapper, 'OpenAI')
    await selectButtonByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('OpenAI image account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')

    await wrapper.get('[data-testid="openai-force-image-api"]').trigger('click')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_force_image_api).toBe(true)
  })

  it('keeps OpenAI-only settings out of Anthropic accounts while enabling supported probes', async () => {
    await submitApiKeyAccount('anthropic')

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBeUndefined()
    expect(createAccountMock.mock.calls[0]?.[0]?.upstream_billing_probe_enabled).toBe(true)
  })

  it.each([
    ['kimi', 'https://api.moonshot.cn/v1'],
    ['zhipu', 'https://open.bigmodel.cn/api/paas/v4'],
    ['deepseek', 'https://api.deepseek.com'],
    ['minimax', 'https://api.minimaxi.com/v1'],
  ] as const)('creates first-class %s API-key accounts with the provider default', async (platform, baseURL) => {
    const wrapper = mountModal()
    await wrapper.get(`[data-testid="account-platform-${platform}"]`).trigger('click')
    await flushPromises()
    const baseURLInput = wrapper
      .findAll('form#create-account-form input[type="text"]')
      .find((input) => (input.element as HTMLInputElement).value === baseURL)
    expect(baseURLInput?.attributes('placeholder')).toBe(baseURL)
    expect(wrapper.get('form#create-account-form input[type="password"]').attributes('placeholder')).toBe(
      platform === 'kimi' || platform === 'deepseek' ? 'sk-...' : 'API Key'
    )
    expect(wrapper.text()).toContain('admin.accounts.cnProvider.baseUrlHint')
    expect(wrapper.text()).toContain('admin.accounts.cnProvider.apiKeyHint')
    await wrapper.get('form#create-account-form input[type="text"]').setValue(`${platform} account`)
    await wrapper.get('form#create-account-form input[type="password"]').setValue('provider-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({
      platform,
      type: 'apikey',
      credentials: {
        api_key: 'provider-key',
        base_url: baseURL,
        account_mode: 'payg',
        api_protocol: 'chat_completions',
      },
    })
  })

  it('stores CN coding-plan and adaptive protocol selections', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-kimi"]').trigger('click')
    await wrapper.get('[data-testid="cn-account-mode"]').setValue('coding')
    await wrapper.get('[data-testid="cn-api-protocol"]').setValue('adaptive')
    expect(wrapper.findAll('input[type="text"]').some(input =>
      (input.element as HTMLInputElement).value === 'https://api.kimi.com/coding/v1'
    )).toBe(true)

    await wrapper.get('form#create-account-form input[type="text"]').setValue('Kimi coding')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('provider-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'coding',
      api_protocol: 'adaptive',
      base_url: 'https://api.kimi.com/coding/v1',
      api_base_urls: {
        chat_completions: 'https://api.kimi.com/coding/v1',
        anthropic: 'https://api.kimi.com/coding',
        responses: 'https://api.kimi.com/coding/v1',
      },
    })
  })

  it('preserves custom adaptive endpoints while changing CN account mode', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-kimi"]').trigger('click')
    await wrapper.get('[data-testid="cn-api-protocol"]').setValue('adaptive')
    await wrapper.get('[data-testid="cn-adaptive-base-url-anthropic"]').setValue('https://relay.example/anthropic')
    await wrapper.get('[data-testid="cn-account-mode"]').setValue('coding')

    expect((wrapper.get('[data-testid="cn-adaptive-base-url-chat-completions"]').element as HTMLInputElement).value)
      .toBe('https://api.kimi.com/coding/v1')
    expect((wrapper.get('[data-testid="cn-adaptive-base-url-anthropic"]').element as HTMLInputElement).value)
      .toBe('https://relay.example/anthropic')
  })

  it('shows the Cline catalog only while Cline is selected', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-cline"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="model-routed-provider-models"]').text()).toContain('cline-pass/glm-5.3')
    await wrapper.get('[data-tour="account-change-provider"]').trigger('click')
    await wrapper.get('[data-testid="account-platform-opencode_go"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="model-routed-provider-setup"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('saves per-model protocol rules from the Command Code creation form', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-command_code"]').trigger('click')
    await flushPromises()
    expect(wrapper.get<HTMLInputElement>('[data-testid="opencode-protocol-pattern-0"]').element.value).toBe('claude-*')
    await wrapper.get('[data-testid="opencode-protocol-pattern-0"]').setValue('claude-private-*')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Command Code')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({ platform: 'command_code', credentials: {
      protocol_rules: [
        { pattern: 'claude-private-*', protocol: 'anthropic' },
        { pattern: 'gpt-*', protocol: 'responses', protocols: ['responses', 'chat_completions'] },
        { pattern: 'anthropic/claude-*', protocol: 'anthropic' },
        { pattern: 'openai/gpt-*', protocol: 'responses', protocols: ['responses', 'chat_completions'] },
      ],
    } })
    wrapper.unmount()
  })

  it('creates OpenCode Go and Zen accounts with adaptive protocol defaults', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-opencode_go"]').trigger('click')
    await flushPromises()
    expect((wrapper.get('[data-testid="cn-adaptive-base-url-chat-completions"]').element as HTMLInputElement).value)
      .toBe('https://opencode.ai/zen/go/v1')

    await wrapper.get('[data-testid="opencode-account-mode"]').setValue('zen')
    expect((wrapper.get('[data-testid="cn-adaptive-base-url-chat-completions"]').element as HTMLInputElement).value)
      .toBe('https://opencode.ai/zen/v1')
    await wrapper.get('[data-testid="opencode-protocol-extra-0-chat_completions"]').trigger('click')
    expect((wrapper.get('[data-testid="opencode-protocol-pattern-3"]').element as HTMLInputElement).value)
      .toBe('claude-*')

    await wrapper.get('form#create-account-form input[type="text"]').setValue('OpenCode Zen')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('provider-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({
      platform: 'opencode_go',
      type: 'apikey',
      credentials: {
        account_mode: 'zen',
        api_protocol: 'adaptive',
        base_url: 'https://opencode.ai/zen/v1',
        api_base_urls: {
          chat_completions: 'https://opencode.ai/zen/v1',
          anthropic: 'https://opencode.ai/zen',
          responses: 'https://opencode.ai/zen/v1',
        },
        protocol_rules: expect.arrayContaining([
          { pattern: 'claude-*', protocol: 'anthropic' },
          { pattern: 'gpt-*', protocol: 'responses' },
          { pattern: 'grok-*', protocol: 'responses', protocols: ['responses', 'chat_completions'] },
        ]),
      },
    })
  })

  it('stores Zhipu team Coding Plan identifiers', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-testid="account-platform-zhipu"]').trigger('click')
    await wrapper.get('[data-testid="cn-account-mode"]').setValue('coding')
    await wrapper.get('[data-testid="zhipu-organization"]').setValue('org-123')
    await wrapper.get('[data-testid="zhipu-project"]').setValue('project-456')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Zhipu team')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('provider-key')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'coding',
      zhipu_organization: 'org-123',
      zhipu_project: 'project-456',
    })
  })

  it.each([
    ['session', importCodexSessionMock],
    ['pat', createOpenAICodexPATMock],
  ] as const)('merges the trimmed request-id header into the Codex %s request', async (kind, request) => {
    const wrapper = await openCodexImportStep(1, '  X-Upstream-Request-Id  ')
    await wrapper.get(`[data-testid="import-codex-${kind}"]`).trigger('click')
    await flushPromises()
    expect(request.mock.calls[0]?.[0]?.extra).toMatchObject({
      upstream_request_id_header: 'X-Upstream-Request-Id',
      openai_long_context_billing_enabled: true,
    })
  })

  it('leaves Codex session import billing ownership to the backend', async () => {
    const wrapper = await openCodexImportStep(0, '   ')
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()

    expect(importCodexSessionMock).toHaveBeenCalledTimes(1)
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBeUndefined()
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra ?? {}).not.toHaveProperty('upstream_request_id_header')
  })

  it('leaves Codex PAT import billing ownership to the backend', async () => {
    const wrapper = await openCodexImportStep(0, '   ')
    await wrapper.get('[data-testid="import-codex-pat"]').trigger('click')
    await flushPromises()

    expect(createOpenAICodexPATMock).toHaveBeenCalledTimes(1)
    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBeUndefined()
    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra ?? {}).not.toHaveProperty('upstream_request_id_header')
  })

  it('sends explicit true for Codex session import after the toggle is enabled', async () => {
    const wrapper = await openCodexImportStep(1)
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()

    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(true)
  })

  it('sends explicit false for Codex session import after the toggle is changed back', async () => {
    const wrapper = await openCodexImportStep(2)
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()

    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(false)
  })

  it('sends explicit true for Codex PAT import after the toggle is enabled', async () => {
    const wrapper = await openCodexImportStep(1)
    await wrapper.get('[data-testid="import-codex-pat"]').trigger('click')
    await flushPromises()

    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(true)
  })

  it('sends explicit false for Codex PAT import after the toggle is changed back', async () => {
    const wrapper = await openCodexImportStep(2)
    await wrapper.get('[data-testid="import-codex-pat"]').trigger('click')
    await flushPromises()

    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(false)
  })
  it('can create a passthrough account with model filtering enabled', async () => {
    const wrapper = mountModal()
    await selectButtonByText(wrapper, 'OpenAI')
    await selectButtonByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('filtered passthrough')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('synthetic-key')
    await wrapper.get('[data-testid="create-openai-passthrough-toggle"]').trigger('click')
    await wrapper.get('[data-testid="create-openai-passthrough-model-filter"]').setValue(true)
    wrapper.getComponent({ name: 'ModelWhitelistSelector' }).vm.$emit('update:modelValue', ['qwen3.8-max'])
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    const payload = createAccountMock.mock.calls[0]?.[0]
    expect(payload.extra.openai_passthrough).toBe(true)
    expect(payload.extra.openai_passthrough_model_filter).toBe(true)
    expect(payload.credentials.model_mapping).toEqual({ 'qwen3.8-max': 'qwen3.8-max' })
    wrapper.unmount()
  })

})
