import { ref } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useCreateAccountOAuthActions } from '../useCreateAccountOAuthActions'
import { getCapabilities as getGrokCapabilities } from '../../../data/datasources/grokDatasource'
import { createAccount } from '../../../data/datasources/adminAccountActions'
import type { useGrokOAuth } from '../useGrokOAuth'

vi.mock('../../../data/datasources/grokDatasource', () => ({
  getCapabilities: vi.fn(),
  createFromSSO: vi.fn()
}))

vi.mock('../../../data/datasources/adminAccountActions', () => ({
  createAccount: vi.fn(),
  createOpenAICodexPAT: vi.fn(),
  importCodexSession: vi.fn()
}))

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key) })
}))

const { showError, showSuccess, showWarning } = vi.hoisted(() => ({
  showError: vi.fn(),
  showSuccess: vi.fn(),
  showWarning: vi.fn()
}))

const createGrokOAuthStub = () => ({
  loading: ref(false),
  error: ref(''),
  sessionId: ref(''),
  oauthState: ref(''),
  authorizePassword: vi.fn(),
  buildCredentials: vi.fn((tokenInfo: { access_token: string; refresh_token?: string }) => ({
    type: 'oauth',
    credentials: { access_token: tokenInfo.access_token, refresh_token: tokenInfo.refresh_token }
  })),
  buildExtraInfo: vi.fn(() => ({})),
  resetState: vi.fn()
})

type GrokStub = ReturnType<typeof createGrokOAuthStub>

const buildContext = (grokOAuth: GrokStub) => ({
  addMethod: ref('oauth'),
  allowedModels: ref<string[]>([]),
  antigravityModelMappings: ref([]),
  antigravityOAuth: {},
  antigravityProjectId: ref(''),
  apiKeyBaseUrl: ref(''),
  applyGrokOAuthUpstreamConfig: vi.fn(),
  applyOpenAIEndpointCapabilities: vi.fn(),
  applyTempUnschedConfig: vi.fn(() => true),
  autoPauseOnExpired: ref(false),
  baseRpm: ref(0),
  buildAntigravityExtra: vi.fn(() => ({})),
  buildOpenAICodexImportExtra: vi.fn(() => ({})),
  buildOpenAICompactModelMapping: vi.fn(() => undefined),
  buildOpenAIExtra: vi.fn(() => ({})),
  cacheTTLOverrideEnabled: ref(false),
  cacheTTLOverrideTarget: ref(''),
  customBaseUrl: ref(''),
  customBaseUrlEnabled: ref(false),
  doCreateAccount: vi.fn().mockResolvedValue(undefined),
  editDailyResetHour: ref(0),
  editDailyResetMode: ref(''),
  editQuotaDailyLimit: ref(0),
  editQuotaLimit: ref(0),
  editQuotaWeeklyLimit: ref(0),
  editResetTimezone: ref(''),
  editWeeklyResetDay: ref(0),
  editWeeklyResetHour: ref(0),
  editWeeklyResetMode: ref(''),
  form: { platform: 'grok', proxy_id: 7, name: 'batch', notes: '' },
  geminiOAuth: {},
  geminiOAuthType: ref(''),
  geminiSelectedTier: ref(''),
  grokOAuth: grokOAuth as unknown as ReturnType<typeof useGrokOAuth>,
  handleClose: vi.fn(),
  interceptWarmupRequests: ref(false),
  isOpenAIModelRestrictionDisabled: ref(false),
  maxSessions: ref(0),
  modelMappings: ref([]),
  modelRestrictionMode: ref('all'),
  notifications: { showError, showSuccess, showWarning },
  oauth: { resetState: vi.fn() },
  oauthFlowRef: ref(null),
  onCreated: vi.fn(),
  openaiOAuth: { resetState: vi.fn() },
  rpmLimitEnabled: ref(false),
  rpmStickyBuffer: ref(0),
  rpmStrategy: ref(''),
  sessionIdMaskingEnabled: ref(false),
  sessionIdleTimeout: ref(0),
  sessionLimitEnabled: ref(false),
  step: ref(2),
  t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key),
  tempUnschedEnabled: ref(false),
  tempUnschedRules: ref([]),
  tlsFingerprintEnabled: ref(false),
  tlsFingerprintProfileId: ref(0),
  userMsgQueueMode: ref(''),
  validateGrokOAuthUpstreamConfig: vi.fn(() => true),
  windowCostEnabled: ref(false),
  windowCostLimit: ref(0),
  windowCostStickyReserve: ref(0),
  withAntigravityConfirmFlag: vi.fn((payload: unknown) => payload),
  writeQuotaNotifyToExtra: vi.fn()
})

const tokenInfo = (email: string) => ({ access_token: `access-${email}`, token_type: 'bearer', email })

const createAccountMock = vi.mocked(createAccount)
const getGrokCapabilitiesMock = vi.mocked(getGrokCapabilities)

describe('Grok password batch account creation', () => {
  let grokOAuth: GrokStub

  beforeEach(() => {
    vi.clearAllMocks()
    grokOAuth = createGrokOAuthStub()
    createAccountMock.mockResolvedValue(undefined)
    getGrokCapabilitiesMock.mockResolvedValue({ password_auth_enabled: true })
  })

  it('reports only persisted IDs and keeps only failed input on partial success', async () => {
    const ctx = buildContext(grokOAuth)
    ctx.oauthFlowRef.value = { emailPassword: '' }
    createAccountMock.mockResolvedValueOnce({ id: 413 })
    grokOAuth.authorizePassword.mockResolvedValueOnce(tokenInfo('same@example.com')).mockResolvedValueOnce(null)
    await useCreateAccountOAuthActions(ctx).handleGrokAuthorizePassword('first----p1\nsecond----p2')
    expect(ctx.onCreated).toHaveBeenCalledWith([413])
    expect(ctx.oauthFlowRef.value.emailPassword).toBe('second----p2')
    expect(createAccountMock).toHaveBeenCalledTimes(1)
  })

  it('creates one account per line with numbered names', async () => {
    grokOAuth.authorizePassword
      .mockResolvedValueOnce(tokenInfo('a@example.com'))
      .mockResolvedValueOnce(tokenInfo('b@example.com'))
    const actions = useCreateAccountOAuthActions(buildContext(grokOAuth))

    await actions.handleGrokAuthorizePassword('a@example.com----p1\nb@example.com----p2')

    expect(grokOAuth.authorizePassword).toHaveBeenCalledTimes(2)
    expect(grokOAuth.authorizePassword).toHaveBeenNthCalledWith(1, 'a@example.com----p1', 7)
    expect(grokOAuth.authorizePassword).toHaveBeenNthCalledWith(2, 'b@example.com----p2', 7)
    expect(createAccountMock).toHaveBeenCalledTimes(2)
    expect(createAccountMock).toHaveBeenNthCalledWith(1, expect.objectContaining({ name: 'batch #1' }))
    expect(createAccountMock).toHaveBeenNthCalledWith(2, expect.objectContaining({ name: 'batch #2' }))
    expect(showSuccess).toHaveBeenCalled()
    expect(grokOAuth.loading.value).toBe(false)
  })

  it('preserves password whitespace when submitting a batch row', async () => {
    grokOAuth.authorizePassword.mockResolvedValueOnce(tokenInfo('a@example.com'))
    const actions = useCreateAccountOAuthActions(buildContext(grokOAuth))

    await actions.handleGrokAuthorizePassword('a@example.com----  p1  ')

    expect(grokOAuth.authorizePassword).toHaveBeenCalledWith('a@example.com----  p1  ', 7)
    expect(createAccountMock).toHaveBeenCalledTimes(1)
  })

  it('reports an error when no valid batch rows are provided', async () => {
    const actions = useCreateAccountOAuthActions(buildContext(grokOAuth))

    await actions.handleGrokAuthorizePassword('\n  \nno-separator-line\n----password')

    expect(grokOAuth.authorizePassword).not.toHaveBeenCalled()
    expect(createAccountMock).not.toHaveBeenCalled()
    expect(grokOAuth.error.value).toBe('admin.accounts.oauth.grok.pleaseEnterPassword')
    expect(showError).toHaveBeenCalledWith('admin.accounts.oauth.grok.pleaseEnterPassword')
  })

  it('skips blank lines and rows without the ---- separator', async () => {
    grokOAuth.authorizePassword.mockResolvedValueOnce(tokenInfo('a@example.com'))
    const actions = useCreateAccountOAuthActions(buildContext(grokOAuth))

    await actions.handleGrokAuthorizePassword('\n  \na@example.com----p1\nno-separator-line')

    expect(grokOAuth.authorizePassword).toHaveBeenCalledTimes(1)
    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'batch' }))
  })

  it('continues with later rows when one authorization fails', async () => {
    grokOAuth.authorizePassword
      .mockResolvedValueOnce(null)
      .mockResolvedValueOnce(tokenInfo('b@example.com'))
    grokOAuth.error.value = ''
    const actions = useCreateAccountOAuthActions(buildContext(grokOAuth))

    await actions.handleGrokAuthorizePassword('a@example.com----bad\nb@example.com----ok')

    expect(grokOAuth.authorizePassword).toHaveBeenCalledTimes(2)
    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(showWarning).toHaveBeenCalled()
    expect(showSuccess).not.toHaveBeenCalled()
    expect(grokOAuth.error.value).not.toBe('')
  })

  it('continues when account creation throws for one row', async () => {
    grokOAuth.authorizePassword
      .mockResolvedValueOnce(tokenInfo('a@example.com'))
      .mockResolvedValueOnce(tokenInfo('b@example.com'))
    createAccountMock.mockRejectedValueOnce({ message: 'duplicate name' })
    const actions = useCreateAccountOAuthActions(buildContext(grokOAuth))

    await actions.handleGrokAuthorizePassword('a@example.com----p1\nb@example.com----p2')

    expect(grokOAuth.authorizePassword).toHaveBeenCalledTimes(2)
    expect(createAccountMock).toHaveBeenCalledTimes(2)
    expect(showWarning).toHaveBeenCalled()
    expect(grokOAuth.error.value).toContain('#1')
    expect(grokOAuth.loading.value).toBe(false)
  })

  it('shows the batch failure toast when every row fails', async () => {
    grokOAuth.authorizePassword.mockResolvedValue(null)
    const actions = useCreateAccountOAuthActions(buildContext(grokOAuth))

    await actions.handleGrokAuthorizePassword('a@example.com----p1\nb@example.com----p2')

    expect(createAccountMock).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalled()
    expect(showWarning).not.toHaveBeenCalled()
    expect(showSuccess).not.toHaveBeenCalled()
  })
})

describe('Grok password capability gating', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getGrokCapabilitiesMock.mockResolvedValue({ password_auth_enabled: true })
  })

  it('disables password authorization when the backend capability is off', async () => {
    getGrokCapabilitiesMock.mockResolvedValueOnce({ password_auth_enabled: false })
    const actions = useCreateAccountOAuthActions(buildContext(createGrokOAuthStub()))

    await actions.loadGrokPasswordCapability()

    expect(actions.grokPasswordAuthEnabled.value).toBe(false)
  })

  it('enables password authorization when the backend capability is on', async () => {
    getGrokCapabilitiesMock.mockResolvedValueOnce({ password_auth_enabled: true })
    const actions = useCreateAccountOAuthActions(buildContext(createGrokOAuthStub()))

    await actions.loadGrokPasswordCapability()

    expect(actions.grokPasswordAuthEnabled.value).toBe(true)
  })

  it('disables password authorization when the capability lookup fails', async () => {
    getGrokCapabilitiesMock.mockRejectedValueOnce(new Error('network down'))
    const actions = useCreateAccountOAuthActions(buildContext(createGrokOAuthStub()))

    await actions.loadGrokPasswordCapability()

    expect(actions.grokPasswordAuthEnabled.value).toBe(false)
  })
})
