import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import AuditLogPage from '../presentation/pages/AuditLogPage.vue'

const list = vi.hoisted(() => vi.fn().mockResolvedValue({ items: [], total: 0 }))
vi.mock('@/api/admin', () => ({ adminAPI: { audit: { list } } }))
vi.mock('@/features/profile/data/datasources/totpDatasource', () => ({ getStatus: vi.fn() }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('vue-i18n', async importOriginal => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))

it('filters audit records by the MCP OAuth credential method', async () => {
  const wrapper = mount(AuditLogPage, { global: { stubs: {
    AppLayout: { template: '<div><slot /></div>' },
    TablePageLayout: { template: '<div><slot name="filters" /></div>' },
    BaseDialog: true, ConfirmDialog: true, Pagination: true, DataTable: true, Select: true,
  } } })
  try {
    await flushPromises()
    const method = wrapper.findAllComponents({ name: 'Select' }).find(select =>
      select.props('options').some((option: { value: string }) => option.value === 'mcp_oauth'))!
    method.vm.$emit('update:modelValue', 'mcp_oauth')
    await wrapper.findAll('button').find(button => button.text() === 'common.search')!.trigger('click')
    expect(list).toHaveBeenLastCalledWith(expect.objectContaining({ auth_method: 'mcp_oauth', page: 1 }))
  } finally {
    wrapper.unmount()
  }
})
