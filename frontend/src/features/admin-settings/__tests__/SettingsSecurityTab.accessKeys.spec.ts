import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  list: vi.fn(),
  groups: vi.fn(),
  activeTab: 'security',
  isAdmin: true,
  stepUp: { run: vi.fn(async (action: () => Promise<unknown>) => action()) },
}))

vi.mock('@/core/i18n', () => ({ getLocale: () => 'en' }))
vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ isAdmin: mocks.isAdmin }) }))
vi.mock('@/features/admin-settings/presentation/composables/settingsPageContext', () => ({
  useSettingsPageContext: () => ({ activeTab: mocks.activeTab, settingsStepUp: mocks.stepUp }),
}))
vi.mock('@/features/admin-settings/data/datasources/adminAccessKeysDatasource', () => ({
  list: mocks.list,
  create: vi.fn(), update: vi.fn(), rotate: vi.fn(), revoke: vi.fn(), deleteRecord: vi.fn(),
}))
vi.mock('@/features/admin-groups/data/datasources/adminGroupQueries', () => ({ getAllIncludingInactive: mocks.groups }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ locale: { value: 'en' }, te: () => false, t: (key: string) => key }),
}))
vi.mock('@/common/composables/useStepUp', () => ({ isStepUpCancelled: () => false }))

import SettingsSecurityTab from '../presentation/widgets/settings-tabs/SettingsSecurityTab.vue'

function setup() {
  return mount(SettingsSecurityTab, {
    global: {
      stubs: {
        SettingsSecurityApiKeysPanel: true,
        SettingsSecurityAccessPanel: true,
        SettingsSecurityIdentityProvidersPanel: true,
        SettingsOAuth2ProviderPanel: true,
        BaseDialog: true,
      },
    },
  })
}

describe('安全设置 F6 密钥入口', () => {
  beforeEach(() => {
    mocks.activeTab = 'security'
    mocks.isAdmin = true
    mocks.list.mockReset().mockResolvedValue({ items: [], permissions: [] })
    mocks.groups.mockReset().mockResolvedValue([])
  })

  it('在管理员安全页签加载 F6，同时保留单数旧版密钥卡片', async () => {
    const wrapper = setup()
    await flushPromises()

    expect(mocks.list).toHaveBeenCalledOnce()
    expect(wrapper.findComponent({ name: 'SettingsSecurityApiKeysPanel' }).exists()).toBe(true)
    expect(wrapper.text()).toContain('admin.adminAccessKeys.title')
  })

  it.each([
    ['non-admin', false, 'security'],
    ['non-security tab', true, 'general'],
  ])('在 %s 时不加载 F6 请求', async (_case, isAdmin, tab) => {
    mocks.isAdmin = isAdmin
    mocks.activeTab = tab
    const wrapper = setup()
    await flushPromises()

    expect(mocks.list).not.toHaveBeenCalled()
    expect(wrapper.findComponent({ name: 'SettingsSecurityApiKeysPanel' }).exists()).toBe(isAdmin)
  })
})
