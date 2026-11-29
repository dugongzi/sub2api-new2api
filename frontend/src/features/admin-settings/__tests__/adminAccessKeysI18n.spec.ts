import { defineComponent, h } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { i18n, loadLocaleMessages } from '@/core/i18n'
import { useAdminAccessKeyPermissions } from '../presentation/composables/useAdminAccessKeyPermissions'

const PermissionProbe = defineComponent({
  setup() {
    const { permissionLabel, permissionCategory } = useAdminAccessKeyPermissions()
    const known = { id: 'accounts.read', label: '', category: '', scope: 'account' as const }
    const unknown = { id: 'future.permission', label: '', category: '', scope: 'account' as const }
    return () => h('div', [
      h('p', permissionLabel(known)),
      h('p', permissionCategory(known)),
      h('p', permissionLabel(unknown)),
      h('p', permissionCategory(unknown)),
    ])
  },
})

afterEach(() => {
  i18n.global.locale.value = 'en'
})

describe('管理员访问密钥国际化', () => {
  it('加载真实中英文语言包并本地化权限、未知权限及全权确认词', async () => {
    await loadLocaleMessages('en', ['admin'])
    i18n.global.locale.value = 'en'
    const english = mount(PermissionProbe, { global: { plugins: [i18n] } })
    await flushPromises()

    expect(english.text()).toContain('Read accounts (redacted)')
    expect(english.text()).toContain('Unknown permission (future.permission)')
    expect(english.text()).toContain('Accounts')
    expect(i18n.global.t('admin.adminAccessKeys.title')).toBe('Admin access keys')
    expect(i18n.global.t('admin.adminAccessKeys.fullAccessPhrase')).toBe('ENABLE FULL ACCESS')
    english.unmount()

    await loadLocaleMessages('zh', ['admin'])
    i18n.global.locale.value = 'zh'
    const chinese = mount(PermissionProbe, { global: { plugins: [i18n] } })
    await flushPromises()

    expect(chinese.text()).toContain('查看账户（脱敏）')
    expect(chinese.text()).toContain('未知权限（future.permission）')
    expect(chinese.text()).toContain('账户')
    expect(i18n.global.t('admin.adminAccessKeys.title')).toBe('管理员访问密钥')
    expect(i18n.global.t('admin.adminAccessKeys.fullAccessPhrase')).toBe('开启全权访问')
    chinese.unmount()
  })
})
