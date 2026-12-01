import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { AdminUser } from '@/types'
import UserAllowedGroupsDialog from './UserAllowedGroupsDialog.vue'

const mocks = vi.hoisted(() => ({ getAll: vi.fn(), update: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/features/admin-groups/data/datasources/adminGroupQueries', () => ({ getAll: mocks.getAll }))
vi.mock('@/features/admin-users/data/datasources/adminUsersDatasource', () => ({ update: mocks.update }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showSuccess: mocks.showSuccess }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())

const response = {
  items: [
    { id: 2, name: 'Public A', platform: 'openai', is_exclusive: false, subscription_type: 'standard', status: 'active', rate_multiplier: 1 },
    { id: 3, name: 'Public B', platform: 'openai', is_exclusive: false, subscription_type: 'standard', status: 'active', rate_multiplier: 1 },
    { id: 7, name: 'Exclusive', platform: 'openai', is_exclusive: true, subscription_type: 'standard', status: 'active', rate_multiplier: 1 },
    { id: 9, name: 'Inactive Public', platform: 'openai', is_exclusive: false, subscription_type: 'standard', status: 'inactive', rate_multiplier: 1 },
    { id: 11, name: 'Subscription Public', platform: 'openai', is_exclusive: false, subscription_type: 'subscription', status: 'active', rate_multiplier: 1 },
  ],
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.spyOn(console, 'error').mockImplementation(() => {})
  mocks.getAll.mockResolvedValue(response.items)
  mocks.update.mockResolvedValue(undefined)
})

async function openDialog(user: Partial<AdminUser> = {}) {
  const wrapper = mount(UserAllowedGroupsDialog, {
    props: {
      show: false,
      user: { id: 1, email: 'user@example.com', allowed_groups: [7], group_rates: {}, ...user } as AdminUser,
    },
    global: {
      stubs: {
        BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
        PlatformIcon: true,
      },
    },
  })
  await wrapper.setProps({ show: true })
  await flushPromises()
  return wrapper
}

describe('UserAllowedGroupsDialog public-group restriction', () => {
  it('persists the selected public groups when restriction is enabled', async () => {
    const wrapper = await openDialog()
    await wrapper.get('[data-testid="restrict-public-groups-toggle"]').setValue(true)
    await wrapper.get('[data-testid="public-group-2"]').setValue(false)
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()

    expect(mocks.update).toHaveBeenCalledWith(1, {
      allowed_groups: [3, 7],
      restrict_public_groups: true,
      group_rates: undefined,
    })
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('saves public groups as unrestricted and keeps exclusive grants', async () => {
    const wrapper = await openDialog({ restrict_public_groups: true, allowed_groups: [2, 7] })
    await wrapper.get('[data-testid="restrict-public-groups-toggle"]').setValue(false)
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()

    expect(mocks.update).toHaveBeenCalledWith(1, {
      allowed_groups: [7],
      restrict_public_groups: false,
      group_rates: undefined,
    })
  })

  it('keeps an empty grant list when the restriction is enabled', async () => {
    const wrapper = await openDialog({ restrict_public_groups: true, allowed_groups: [] })
    expect(mocks.getAll).toHaveBeenCalledWith()
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()
    expect(mocks.update).toHaveBeenCalledWith(1, {
      allowed_groups: [], restrict_public_groups: true, group_rates: undefined,
    })
  })

  it('keeps existing inactive and unlisted group IDs when saving visible group changes', async () => {
    const wrapper = await openDialog({
      restrict_public_groups: true,
      allowed_groups: [2, 7, 9, 404, 11],
    })
    await wrapper.get('[data-testid="public-group-2"]').setValue(false)
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()

    expect(mocks.update).toHaveBeenCalledWith(1, {
      allowed_groups: [7, 9, 404, 11],
      restrict_public_groups: true,
      group_rates: undefined,
    })
  })

  it('allows enabling the restriction when there are no active standard public groups', async () => {
    mocks.getAll.mockResolvedValue([response.items.find((group) => group.id === 7)!])
    const wrapper = await openDialog({ restrict_public_groups: false, allowed_groups: [7, 404] })

    const toggle = wrapper.get('[data-testid="restrict-public-groups-toggle"]')
    expect((toggle.element as HTMLInputElement).checked).toBe(false)

    await toggle.setValue(true)
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()

    expect(mocks.update).toHaveBeenCalledWith(1, {
      allowed_groups: [7, 404],
      restrict_public_groups: true,
      group_rates: undefined,
    })
  })

  it('allows disabling an existing restriction when there are no active standard public groups', async () => {
    mocks.getAll.mockResolvedValue([response.items.find((group) => group.id === 7)!])
    const wrapper = await openDialog({ restrict_public_groups: true, allowed_groups: [7, 404] })

    const toggle = wrapper.get('[data-testid="restrict-public-groups-toggle"]')
    expect((toggle.element as HTMLInputElement).checked).toBe(true)

    await toggle.setValue(false)
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()

    expect(mocks.update).toHaveBeenCalledWith(1, {
      allowed_groups: [7, 404],
      restrict_public_groups: false,
      group_rates: undefined,
    })
  })
})
