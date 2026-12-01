import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'

const {
  updateAccountMock,
  getEligibilityMock,
  updateEligibilityMock,
  showErrorMock,
  authIsSimpleMode
} = vi.hoisted(() => ({
  updateAccountMock: vi.fn(),
  getEligibilityMock: vi.fn(),
  updateEligibilityMock: vi.fn(),
  showErrorMock: vi.fn(),
  authIsSimpleMode: { value: true }
}))

vi.mock('@/api/admin', () => ({ adminAPI: {} }))
vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    showError: showErrorMock,
    showSuccess: vi.fn(),
    showInfo: vi.fn()
  })
}))

vi.mock('@/features/auth/presentation/stores/authStore', () => ({
  useAuthStore: () => ({
    get isSimpleMode() {
      return authIsSimpleMode.value
    }
  })
}))

vi.mock('@/features/admin-accounts/data/datasources/adminAccountActions', () => ({
  checkMixedChannelRisk: vi.fn(),
  syncUpstreamModels: vi.fn().mockResolvedValue({ models: [] }),
  testCPAConnection: vi.fn(),
  updateAccount: updateAccountMock
}))

vi.mock('@/features/admin-settings/data/datasources/adminSettingsQueries', () => ({
  getSettings: vi.fn().mockResolvedValue({}),
  getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false, providers: [] })
}))

vi.mock('@/features/admin-settings/data/datasources/tlsFingerprintProfileDatasource', () => ({
  list: vi.fn().mockResolvedValue([])
}))

vi.mock('@/features/admin-accounts/data/datasources/adminAccountQueries', () => ({
  getAntigravityDefaultModelMapping: vi.fn()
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

vi.mock('@/features/admin-accounts/data/datasources/grokMediaEligibilityDatasource', () => ({
  getGrokMediaEligibility: getEligibilityMock,
  updateGrokMediaEligibility: updateEligibilityMock
}))

import EditAccountModal from '../presentation/widgets/EditAccountDialog.vue'

const BaseDialogStub = defineComponent({
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>'
})

const account = (platform = 'grok', type = 'oauth', extra: Record<string, unknown> = {}) => ({
  id: 12, name: 'Grok', notes: '', platform, type,
  credentials: { expires_at: '2027-01-01T00:00:00Z', token_type: 'Bearer' },
  credentials_status: { has_access_token: true, has_refresh_token: true }, extra,
  proxy_id: null, concurrency: 1, priority: 1, rate_multiplier: 1, status: 'active',
  group_ids: [], expires_at: null, auto_pause_on_expired: false
})

function mountModal(value = account()) {
  return mount(EditAccountModal, {
    props: { show: true, account: value as any, proxies: [], groups: [] },
    global: { stubs: {
      GrokModelDiagnosticsPanel: true, BaseDialog: BaseDialogStub, Select: true, Icon: true, ProxySelector: true,
      GroupSelector: true, ModelWhitelistSelector: true
    } }
  })
}

describe('EditAccountModal Grok media eligibility', () => {
  beforeEach(() => {
    authIsSimpleMode.value = true
    updateAccountMock.mockReset()
    getEligibilityMock.mockReset()
    updateEligibilityMock.mockReset()
    showErrorMock.mockReset()
    updateAccountMock.mockResolvedValue(account())
    getEligibilityMock.mockResolvedValue({ account_id: 12, mode: 'auto', eligible: false, reason: 'billing_inconclusive' })
    updateEligibilityMock.mockImplementation(async (_id: number, mode: string) => ({
      account_id: 12, mode, eligible: mode === 'enabled', reason: mode === 'enabled' ? 'override_enabled' : 'override_disabled'
    }))
  })

  it('shows only for Grok OAuth and fills the current decision', async () => {
    const wrapper = mountModal()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="grok-media-eligibility-status"]').exists()).toBe(true))
    expect(getEligibilityMock).toHaveBeenCalledWith(12)
    expect(wrapper.find('[data-testid="grok-media-eligibility-card"]').exists()).toBe(true)
    expect(wrapper.get<HTMLSelectElement>('[data-testid="grok-media-eligibility-mode"]').element.value).toBe('auto')
    expect(wrapper.get('[data-testid="grok-media-eligibility-status"]').text()).toContain('billing_inconclusive')
    expect(mountModal(account('grok', 'apikey')).find('[data-testid="grok-media-eligibility-card"]').exists()).toBe(false)
    expect(mountModal(account('openai', 'oauth')).find('[data-testid="grok-media-eligibility-card"]').exists()).toBe(false)
  })

  it('updates the dedicated endpoint only when the mode changes', async () => {
    const wrapper = mountModal()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="grok-media-eligibility-status"]').exists()).toBe(true))
    await wrapper.get('[data-testid="grok-media-eligibility-mode"]').setValue('enabled')
    await wrapper.get('form#edit-account-form').trigger('submit.prevent')
    await vi.waitFor(() => expect(updateEligibilityMock).toHaveBeenCalledWith(12, 'enabled'))
  })

  it('keeps an unchanged mode out of the dedicated endpoint', async () => {
    const wrapper = mountModal()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="grok-media-eligibility-status"]').exists()).toBe(true))
    await wrapper.get('form').trigger('submit.prevent')
    await vi.waitFor(() => expect(wrapper.emitted('updated')).toHaveLength(1))
    expect(updateEligibilityMock).not.toHaveBeenCalled()
  })

  it('reports partial-save errors when the dedicated endpoint fails', async () => {
    updateEligibilityMock.mockRejectedValueOnce(new Error('eligibility failed'))
    const wrapper = mountModal()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="grok-media-eligibility-status"]').exists()).toBe(true))
    await wrapper.get('[data-testid="grok-media-eligibility-mode"]').setValue('disabled')
    await wrapper.get('form#edit-account-form').trigger('submit.prevent')
    await vi.waitFor(() => expect(showErrorMock).toHaveBeenCalledWith('admin.accounts.grokMediaEligibility.partialSave'))
    expect(getEligibilityMock).toHaveBeenCalledTimes(2)
  })
})
