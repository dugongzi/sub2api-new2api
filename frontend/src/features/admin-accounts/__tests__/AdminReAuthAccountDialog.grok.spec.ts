import { mount, flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Account } from '@/types'
import OAuthAuthorizationFlow from '../presentation/widgets/OAuthAuthorizationFlow.vue'
import Dialog from '../presentation/widgets/AdminReAuthAccountDialog.vue'

const { refresh, validateSso, apply } = vi.hoisted(() => ({
  refresh: vi.fn(),
  validateSso: vi.fn(),
  apply: vi.fn()
}))
vi.mock('../data/datasources/grokDatasource', () => ({
  refreshGrokToken: refresh,
  validateSSOToken: validateSso
}))
vi.mock('../data/datasources/adminAccountActions', () => ({ applyOAuthCredentials: apply }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError: vi.fn() }) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key })
}))

const account = { id: 3, platform: 'grok', type: 'oauth', proxy_id: 7, name: 'Grok', credentials: {} } as Account
const mountDialog = () => mount(Dialog, { props: { account, show: true }, global: { stubs: {
  BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
  OAuthAuthorizationFlow: {
    name: 'OAuthAuthorizationFlow',
    props: ['initialInputMethod', 'showRefreshTokenOption', 'showSsoOption'],
    emits: ['validate-refresh-token', 'import-sso'],
    template: '<div />'
  },
  Icon: true, Select: true
} } })

describe('Grok account reauthorization', () => {
  beforeEach(() => { vi.resetAllMocks() })
  it('keeps each Grok callback intact in the manual input', async () => {
    const wrapper = mount(OAuthAuthorizationFlow, {
      props: { addMethod: 'oauth', platform: 'grok', showCookieOption: false },
      global: { stubs: { Icon: true } }
    })
    for (const callback of ['http://localhost/callback?code=one&state=issued', 'http://localhost/callback?code=two']) {
      await wrapper.get('textarea').setValue(callback)
      expect(wrapper.vm.authCode).toBe(callback)
      expect(wrapper.vm.oauthState).toBe('')
    }
    wrapper.unmount()
  })
  it('updates the existing account after validating one refresh token with its proxy', async () => {
    refresh.mockResolvedValue({ access_token: 'mock-access', refresh_token: 'mock-rotated' })
    apply.mockResolvedValue(account)
    const withRefreshToken = { ...account, credentials: { refresh_token: 'existing-rt' } } as Account
    const wrapper = mount(Dialog, { props: { account: withRefreshToken, show: true }, global: { stubs: {
      BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
      OAuthAuthorizationFlow: {
        name: 'OAuthAuthorizationFlow',
        props: ['initialInputMethod', 'showRefreshTokenOption', 'showSsoOption'],
        emits: ['validate-refresh-token', 'import-sso'],
        template: '<div />'
      },
      Icon: true, Select: true
    } } })
    const flow = wrapper.getComponent({ name: 'OAuthAuthorizationFlow' })
    expect(flow.props()).toMatchObject({ initialInputMethod: 'refresh_token', showRefreshTokenOption: true })
    flow.vm.$emit('validate-refresh-token', '  mock-refresh  ')
    await flushPromises()
    expect(refresh).toHaveBeenCalledWith('mock-refresh', 7)
    expect(apply).toHaveBeenCalledWith(3, { type: 'oauth', credentials: { access_token: 'mock-access', refresh_token: 'mock-rotated' }, extra: {} })
    expect(wrapper.emitted('reauthorized')).toEqual([[account]])
  })
  it.each([null, {}, { access_token: '   ' }])('keeps the account untouched on an incomplete result', async result => {
    refresh.mockResolvedValue(result)
    const wrapper = mountDialog()
    wrapper.getComponent({ name: 'OAuthAuthorizationFlow' }).vm.$emit('validate-refresh-token', 'synthetic')
    await flushPromises()
    expect(apply).not.toHaveBeenCalled()
    expect(wrapper.emitted('reauthorized')).toBeUndefined()
  })
  it('discards the previous account result when the dialog switches accounts', async () => {
    let resolve!: (value: object) => void
    refresh.mockImplementation(() => new Promise(done => { resolve = done }))
    const wrapper = mountDialog()
    wrapper.getComponent({ name: 'OAuthAuthorizationFlow' }).vm.$emit('validate-refresh-token', 'mock-refresh')
    await wrapper.setProps({ account: { ...account, id: 11 } })
    resolve({ access_token: 'mock-access' })
    await flushPromises()
    expect(apply).not.toHaveBeenCalled()
  })
  it('re-authorizes one account from a single SSO cookie and updates it', async () => {
    validateSso.mockResolvedValue({
      access_token: 'sso-access',
      token_type: 'bearer',
      email: 'user@example.com',
      subscription_tier: 'pro'
    })
    apply.mockResolvedValue(account)
    const wrapper = mountDialog()
    const flow = wrapper.getComponent({ name: 'OAuthAuthorizationFlow' })
    expect(flow.props('showSsoOption')).toBe(true)
    flow.vm.$emit('import-sso', '  sso-cookie  ')
    await flushPromises()
    expect(validateSso).toHaveBeenCalledWith('sso-cookie', 7)
    expect(apply).toHaveBeenCalledWith(
      3,
      {
        type: 'oauth',
        credentials: {
          access_token: 'sso-access',
          token_type: 'bearer',
          email: 'user@example.com',
          subscription_tier: 'pro'
        },
        extra: { email: 'user@example.com', subscription_tier: 'pro' }
      }
    )
    expect(wrapper.emitted('reauthorized')).toEqual([[account]])
  })
  it('keeps the account untouched when the SSO cookie fails to validate', async () => {
    validateSso.mockResolvedValue(null)
    const wrapper = mountDialog()
    wrapper.getComponent({ name: 'OAuthAuthorizationFlow' }).vm.$emit('import-sso', 'sso-cookie')
    await flushPromises()
    expect(apply).not.toHaveBeenCalled()
    expect(wrapper.emitted('reauthorized')).toBeUndefined()
  })
  it('discards a stale SSO result when the dialog switches accounts', async () => {
    let resolve!: (value: object) => void
    validateSso.mockImplementation(() => new Promise(done => { resolve = done }))
    const wrapper = mountDialog()
    wrapper.getComponent({ name: 'OAuthAuthorizationFlow' }).vm.$emit('import-sso', 'sso-cookie')
    await wrapper.setProps({ account: { ...account, id: 11 } })
    resolve({ access_token: 'sso-access' })
    await flushPromises()
    expect(apply).not.toHaveBeenCalled()
  })
})
