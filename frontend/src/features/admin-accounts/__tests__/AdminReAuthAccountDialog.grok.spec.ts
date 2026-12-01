import { mount, flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Account } from '@/types'
import Dialog from '../presentation/widgets/AdminReAuthAccountDialog.vue'

const { refresh, apply } = vi.hoisted(() => ({ refresh: vi.fn(), apply: vi.fn() }))
vi.mock('../data/datasources/grokDatasource', () => ({ refreshGrokToken: refresh }))
vi.mock('../data/datasources/adminAccountActions', () => ({ applyOAuthCredentials: apply }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError: vi.fn() }) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key })
}))

const account = { id: 3, platform: 'grok', type: 'oauth', proxy_id: 7, name: 'Grok', credentials: {} } as Account
const mountDialog = () => mount(Dialog, { props: { account, show: true }, global: { stubs: {
  BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
  OAuthAuthorizationFlow: { name: 'OAuthAuthorizationFlow', props: ['initialInputMethod', 'showRefreshTokenOption'], emits: ['validate-refresh-token'], template: '<div />' },
  Icon: true, Select: true
} } })

describe('Grok account reauthorization', () => {
  beforeEach(() => { vi.resetAllMocks() })
  it('updates the existing account after validating one refresh token with its proxy', async () => {
    refresh.mockResolvedValue({ access_token: 'mock-access', refresh_token: 'mock-rotated' })
    apply.mockResolvedValue(account)
    const wrapper = mountDialog()
    const flow = wrapper.getComponent({ name: 'OAuthAuthorizationFlow' })
    expect(flow.props()).toMatchObject({ initialInputMethod: 'refresh_token', showRefreshTokenOption: true })
    flow.vm.$emit('validate-refresh-token', '  mock-refresh  ')
    await flushPromises()
    expect(refresh).toHaveBeenCalledWith('mock-refresh', 7)
    expect(apply).toHaveBeenCalledWith(3, { type: 'oauth', credentials: { access_token: 'mock-access', refresh_token: 'mock-rotated' }, extra: {} })
    expect(wrapper.emitted('reauthorized')).toEqual([[account]])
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
})
