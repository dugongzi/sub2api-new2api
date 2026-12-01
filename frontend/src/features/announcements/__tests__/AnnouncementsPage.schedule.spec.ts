import { flushPromises, shallowMount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import AnnouncementsPage from '../presentation/pages/AnnouncementsPage.vue'

vi.mock('vue-i18n', async (original) => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({}) }))
vi.mock('@/features/admin-groups/data/datasources/adminGroupQueries', () => ({ getAll: async () => [] }))
vi.mock('@/api/admin', () => ({ adminAPI: { announcements: { list: async () => ({ items: [], total: 0, pages: 1, page: 1, page_size: 20 }) } } }))

it('limits both schedule inputs to the last minute of year 9999', async () => {
  const wrapper = shallowMount(AnnouncementsPage, { global: { stubs: {
    AppLayout: { template: '<div><slot /></div>' },
    TablePageLayout: { template: '<div><slot name="filters" /></div>' },
    BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
  } } })
  await flushPromises()
  await wrapper.get('button.btn-primary').trigger('click')
  const dates = wrapper.findAll<HTMLInputElement>('input[type="datetime-local"]')
  expect(dates).toHaveLength(2)
  for (const date of dates) {
    await date.setValue('9999-12-31T23:59')
    expect(date.element.validity.rangeOverflow).toBe(false)
    await date.setValue('10000-01-01T00:00')
    expect(date.element.validity.rangeOverflow).toBe(true)
  }
  wrapper.unmount()
})
