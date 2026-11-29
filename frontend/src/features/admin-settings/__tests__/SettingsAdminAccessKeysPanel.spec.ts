import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import SettingsAdminAccessKeysPanel from '../presentation/widgets/settings-tabs/SettingsAdminAccessKeysPanel.vue'

const mocks = vi.hoisted(() => ({
  list: vi.fn(),
  create: vi.fn(),
  update: vi.fn(),
  rotate: vi.fn(),
  revoke: vi.fn(),
  deleteRecord: vi.fn(),
  groups: vi.fn(),
  stepUp: vi.fn((action: () => unknown) => action()),
}))

vi.mock('@/features/admin-settings/data/datasources/adminAccessKeysDatasource', () => ({
  list: mocks.list,
  create: mocks.create,
  update: mocks.update,
  rotate: mocks.rotate,
  revoke: mocks.revoke,
  deleteRecord: mocks.deleteRecord,
}))
vi.mock('@/features/admin-groups/data/datasources/adminGroupQueries', () => ({
  getAllIncludingInactive: mocks.groups,
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    locale: { value: 'en' },
    te: () => false,
    t: (key: string, params?: Record<string, string>) => {
      if (key === 'admin.adminAccessKeys.fullAccessPhrase') return 'ENABLE FULL ACCESS'
      if (key === 'admin.adminAccessKeys.unknownPermission') return `Unknown permission (${params?.id})`
      return key.replace('admin.adminAccessKeys.', 'adminAccessKeys.')
    },
  }),
}))
vi.mock('@/common/composables/useStepUp', () => ({ isStepUpCancelled: (error: { cancelled?: boolean }) => !!error?.cancelled }))
vi.mock('@/common/widgets/feedback/BaseDialog.vue', () => ({ default: { template: '<div><slot /><slot name="footer" /></div>' } }))

const item = {
  id: 'key-1', name: 'Existing key', description: 'Existing description', enabled: true,
  key_prefix: 'adm_sc_1', created_by: 1, created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z', last_used_at: null, last_used_ip: '',
  expires_at: '2025-01-02T03:04:56.123456Z', allowed_ips: ['192.0.2.1'], revoked_at: null,
  policy: { full_access: false, rules: [{ permissions: ['accounts.read'], group_ids: [7], all_groups: false, include_ungrouped: true, account_types: ['oauth'], platforms: ['openai'] }], global_permissions: ['dashboard.read'] },
}

const stepUp = { run: mocks.stepUp }
const wrappers: ReturnType<typeof mount>[] = []

afterEach(() => wrappers.splice(0).forEach(wrapper => wrapper.unmount()))
beforeEach(() => {
  vi.clearAllMocks()
  mocks.list.mockResolvedValue({ items: [], permissions: [
    { id: 'accounts.read', label: 'Read accounts', category: 'Accounts', scope: 'account' },
    { id: 'dashboard.read', label: 'Read dashboard', category: 'Reports', scope: 'global' },
  ] })
  mocks.groups.mockResolvedValue([{ id: 7, name: 'Example group' }])
  mocks.create.mockResolvedValue({ key: 'one-time-secret', item: { ...item, id: 'created' } })
})

function setup() {
  const wrapper = mount(SettingsAdminAccessKeysPanel, { props: { stepUp } })
  wrappers.push(wrapper)
  return wrapper
}

describe('安全设置中的 F6 管理员密钥', () => {
  it('创建时默认不给权限，并仅在成功后展示一次性密钥', async () => {
    const wrapper = setup()
    await flushPromises()
    await wrapper.get('[data-test="create"]').trigger('click')
    await wrapper.get('[data-test="name"]').setValue('Automation')
    await wrapper.get('[data-test="save"]').trigger('click')
    await flushPromises()

    expect(mocks.create).toHaveBeenCalledWith(expect.objectContaining({
      name: 'Automation',
      policy: { rules: [{ permissions: [], group_ids: [], all_groups: false, include_ungrouped: false, account_types: [], platforms: [] }], global_permissions: [] },
    }))
    expect(mocks.stepUp).toHaveBeenCalledOnce()
    expect(wrapper.text()).toContain('one-time-secret')
    await wrapper.get('[data-test="dismiss-secret"]').trigger('click')
    expect(wrapper.text()).not.toContain('one-time-secret')
  })

  it('编辑仅改名称时保留原策略和高精度有效期', async () => {
    mocks.list.mockResolvedValueOnce({ items: [item], permissions: [] })
    mocks.update.mockResolvedValueOnce(item)
    const wrapper = setup()
    await flushPromises()
    await wrapper.findAll('button').find(button => button.attributes('data-test') === undefined && button.text().includes('editPermissions'))!.trigger('click')
    await wrapper.get('[data-test="name"]').setValue('Renamed')
    await wrapper.get('[data-test="save"]').trigger('click')
    await flushPromises()

    expect(mocks.update).toHaveBeenCalledWith('key-1', expect.objectContaining({
      name: 'Renamed',
      expires_at: item.expires_at,
      allowed_ips: item.allowed_ips,
      policy: item.policy,
    }))
  })

  it('只有输入本地化确认短语后才允许授予全权', async () => {
    const wrapper = setup()
    await flushPromises()
    await wrapper.get('[data-test="create"]').trigger('click')
    await wrapper.get('[data-test="name"]').setValue('Full access')
    await wrapper.get('[data-test="full-access"]').setValue(true)

    const confirm = wrapper.get('[data-test="full-access-confirm"]')
    expect((confirm.element as HTMLButtonElement).disabled).toBe(true)
    await wrapper.get('[data-test="full-access-phrase"]').setValue('wrong phrase')
    expect((confirm.element as HTMLButtonElement).disabled).toBe(true)
    await wrapper.get('[data-test="full-access-phrase"]').setValue('ENABLE FULL ACCESS')
    expect((confirm.element as HTMLButtonElement).disabled).toBe(false)
    await confirm.trigger('click')
    await wrapper.get('[data-test="save"]').trigger('click')
    await flushPromises()

    expect(mocks.create).toHaveBeenCalledWith(expect.objectContaining({
      confirm_full_access: true,
      policy: expect.objectContaining({ full_access: true }),
    }))
  })

  it('step-up 取消后不执行创建，也不显示操作失败提示', async () => {
    const wrapper = setup()
    await flushPromises()
    await wrapper.get('[data-test="create"]').trigger('click')
    await wrapper.get('[data-test="name"]').setValue('Cancelled')
    mocks.stepUp.mockRejectedValueOnce({ cancelled: true })
    await wrapper.get('[data-test="save"]').trigger('click')
    await flushPromises()

    expect(mocks.stepUp).toHaveBeenCalledOnce()
    expect(mocks.create).not.toHaveBeenCalled()
    expect(wrapper.text()).not.toContain('adminAccessKeys.operationFailed')
    expect((wrapper.get('[data-test="save"]').element as HTMLButtonElement).disabled).toBe(false)
  })

  it('在权限保护的 step-up 中更新启停状态', async () => {
    mocks.list.mockResolvedValueOnce({ items: [item], permissions: [] })
    mocks.update.mockResolvedValueOnce({ ...item, enabled: false })
    const wrapper = setup()
    await flushPromises()
    const disable = wrapper.findAll('button').find(button => button.text().includes('adminAccessKeys.disable'))!
    await disable.trigger('click')
    await flushPromises()

    expect(mocks.stepUp).toHaveBeenCalledOnce()
    expect(mocks.update).toHaveBeenCalledWith('key-1', expect.objectContaining({ enabled: false, policy: item.policy }))
  })

  it('在确认并通过 step-up 后轮换、撤销和移除已撤销记录', async () => {
    mocks.list.mockResolvedValueOnce({ items: [item], permissions: [] })
    mocks.rotate.mockResolvedValueOnce({ key: 'rotated-secret', item })
    mocks.revoke.mockResolvedValueOnce({ message: 'revoked' })
    mocks.deleteRecord.mockResolvedValueOnce({ message: 'removed' })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const wrapper = setup()
    await flushPromises()

    const clickByKey = async (key: string) => {
      await wrapper.findAll('button').find(button => button.text().includes(key))!.trigger('click')
      await flushPromises()
    }
    await clickByKey('adminAccessKeys.rotate')
    expect(mocks.rotate).toHaveBeenCalledWith('key-1')
    expect(wrapper.text()).toContain('rotated-secret')
    await clickByKey('adminAccessKeys.revoke')
    expect(mocks.revoke).toHaveBeenCalledWith('key-1')
    await clickByKey('adminAccessKeys.deleteRecord')
    expect(mocks.deleteRecord).toHaveBeenCalledWith('key-1')
    expect(mocks.stepUp).toHaveBeenCalledTimes(3)
    expect(wrapper.text()).not.toContain('Existing key')
  })
})
