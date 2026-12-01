import { defineComponent } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ProxiesPage from '@/features/admin-proxies/presentation/pages/ProxiesPage.vue'

const { list, update, getAllWithCount, getAutoAssignmentSettings, showError, showSuccess } = vi.hoisted(() => ({
  list: vi.fn(), update: vi.fn(), getAllWithCount: vi.fn(), getAutoAssignmentSettings: vi.fn(),
  showError: vi.fn(), showSuccess: vi.fn()
}))
vi.mock('@/features/admin-proxies/data/datasources/adminProxiesDatasource', () => ({
  proxiesAPI: { list, update, getAllWithCount, getAutoAssignmentSettings },
  default: { importData: vi.fn() }
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showError, showSuccess }) }))
vi.mock('@/common/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('@/common/composables/useSwipeSelect', () => ({ useSwipeSelect: vi.fn() }))
vi.mock('@/common/composables/usePersistedPageSize', () => ({ getPersistedPageSize: () => 20 }))
vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const proxy = {
  id: 9, name: 'proxy', protocol: 'http', host: 'proxy.example', port: 8080,
  username: 'old-user', status: 'active'
}
const AppLayoutStub = defineComponent({ template: '<div><slot /></div>' })
const TablePageLayoutStub = defineComponent({ template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' })
const ProxyTableStub = defineComponent({
  props: { context: { type: Object, required: true } },
  template: '<div><button v-if="context.proxies.value.length" data-test="edit" @click="context.handleEdit(context.proxies.value[0])">common.edit</button></div>'
})
const PaginationStub = defineComponent({
  props: { page: { type: Number, required: true } }, emits: ['update:page'],
  template: '<button data-test="page" @click="$emit(\'update:page\', 2)">{{ page }}</button>'
})
const SelectStub = defineComponent({
  props: ['modelValue', 'options', 'placeholder'], emits: ['update:modelValue', 'change'],
  template: `<select :data-filter="placeholder" :value="modelValue" @change="$emit('update:modelValue', $event.target.value); $emit('change', $event.target.value)"><option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option></select>`
})
const BaseDialogStub = defineComponent({
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>'
})
function mountPage() {
  return mount(ProxiesPage, { global: { stubs: {
    AppLayout: AppLayoutStub, TablePageLayout: TablePageLayoutStub, ProxyTable: ProxyTableStub,
    ProxyPageDialogs: true, ProxyAutoAssignmentDialog: true, CreateProxyDialog: true,
    Pagination: PaginationStub, Select: SelectStub, BaseDialog: BaseDialogStub, Icon: true
  } } })
}
let wrapper: ReturnType<typeof mountPage>
beforeEach(() => {
  vi.clearAllMocks()
  list.mockResolvedValue({ items: [proxy], total: 1, pages: 1 })
  getAllWithCount.mockResolvedValue([])
  getAutoAssignmentSettings.mockResolvedValue({ enabled: false, health_check_enabled: false, health_check_interval_minutes: 15, failure_threshold: 3 })
  update.mockResolvedValue({})
})
afterEach(() => wrapper?.unmount())
async function openEdit() {
  wrapper = mountPage()
  await flushPromises()
  await wrapper.get('[data-test="edit"]').trigger('click')
  await flushPromises()
}
async function submitEdit() {
  await wrapper.get('#edit-proxy-form').trigger('submit')
  await flushPromises()
  expect(update).toHaveBeenCalledTimes(1)
  return update.mock.calls[0][1] as Record<string, unknown>
}

describe('proxy credential updates', () => {
  it('sends an explicit empty username when cleared', async () => {
    await openEdit()
    const username = wrapper.findAll<HTMLInputElement>('#edit-proxy-form input').find((input) => input.element.value === 'old-user')
    expect(username).toBeDefined()
    await username!.setValue('')
    const payload = await submitEdit()
    expect(payload.username).toBe('')
    expect(payload).not.toHaveProperty('password')
  })

  it('sends an explicit empty password when the user clears the field', async () => {
    await openEdit()
    await wrapper.get('#edit-proxy-form input[type="password"]').setValue('')
    expect((await submitEdit()).password).toBe('')
  })

  it('omits an untouched password when saving other settings', async () => {
    await openEdit()
    const payload = await submitEdit()
    expect(payload.username).toBe('old-user')
    expect(payload).not.toHaveProperty('password')
  })

  it('trims a replacement password before sending it', async () => {
    await openEdit()
    await wrapper.get('#edit-proxy-form input[type="password"]').setValue(' new-password ')
    expect((await submitEdit()).password).toBe('new-password')
  })
})
