import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import PromoCodesPage from '../presentation/pages/PromoCodesPage.vue'

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))
vi.mock('@/core/networks/client', () => ({ apiClient: { get, post } }))
vi.mock('@/api/admin', async () => ({
  adminAPI: { promo: (await import('../data/datasources/adminPromoDatasource')).default },
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showSuccess: vi.fn() }) }))
vi.mock('@/common/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('vue-i18n', async (original) => ({
  ...await original<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }),
}))

describe('promo code management', () => {
  it('loads the sorted list, creates a promotion from the form and reloads the list', async () => {
    get.mockResolvedValue({ data: { items: [], total: 0 } })
    post.mockResolvedValue({ data: { id: 7 } })
    const wrapper = mount(PromoCodesPage, { global: { stubs: {
      AppLayout: { template: '<main><slot /></main>' },
      TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /></div>' },
      BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
      Select: true, ConfirmDialog: true, Icon: true, Pagination: true, DataTable: true,
    } } })
    await flushPromises()
    expect(get).toHaveBeenCalledWith('/admin/promo-codes', expect.objectContaining({
      params: expect.objectContaining({ page: 1, sort_by: 'created_at', sort_order: 'desc' }),
    }))
    await wrapper.get('button.btn-primary').trigger('click')
    const form = wrapper.get('#create-promo-form')
    await form.get('input[type="text"]').setValue('WELCOME')
    await form.findAll('input[type="number"]')[0].setValue('12.5')
    await form.trigger('submit')
    await flushPromises()
    expect(post).toHaveBeenCalledWith('/admin/promo-codes', expect.objectContaining({ code: 'WELCOME', bonus_amount: 12.5 }))
    expect(get).toHaveBeenCalledTimes(2)
    expect(wrapper.find('#create-promo-form').exists()).toBe(false)
    wrapper.unmount()
  })
})
