import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import UserCreateDialog from '../presentation/widgets/UserCreateDialog.vue'

const { create, hasPermission } = vi.hoisted(() => ({ create: vi.fn(), hasPermission: vi.fn() }))
vi.mock('@/features/admin-users/data/datasources/adminUsersDatasource', () => ({ create }))
vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ isAdmin: false, hasPermission }) }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async importOriginal => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))
afterEach(() => vi.clearAllMocks())

it.each([true, false])('keeps create-user billing fields scoped to the billing permission (%s)', async allowed => {
  hasPermission.mockReturnValue(allowed)
  const wrapper = mount(UserCreateDialog, { props: { show: true }, global: { stubs: {
    BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' }, TotpStepUpDialog: true, Icon: true,
  } } })
  await wrapper.get('input[type="email"]').setValue('test@example.com')
  await wrapper.get('input[required][type="text"]').setValue('local-fixture')
  const rpm = wrapper.get('input[placeholder="admin.users.form.rpmLimitPlaceholder"]')
  expect((rpm.element as HTMLInputElement).disabled).toBe(!allowed)
  if (allowed) await rpm.setValue(15)
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(create).toHaveBeenCalledOnce()
  const [payload] = create.mock.calls[0]
  expect(payload).toMatchObject({ email: 'test@example.com', role: 'user' })
  if (allowed) {
    expect(payload).toMatchObject({ concurrency: 1, rpm_limit: 15, scheduling_tier: 1 })
  } else {
    for (const key of ['balance', 'concurrency', 'rpm_limit', 'scheduling_tier']) expect(payload).not.toHaveProperty(key)
  }
  expect(wrapper.emitted('success')).toHaveLength(1)
  wrapper.unmount()
})
