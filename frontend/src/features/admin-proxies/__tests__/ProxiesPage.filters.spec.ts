import { defineComponent } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ProxiesPage from '@/features/admin-proxies/presentation/pages/ProxiesPage.vue'

const { list, testProxy, checkProxyQuality, getAllWithCount, getAutoAssignmentSettings, showError } = vi.hoisted(() => ({
  list: vi.fn(), testProxy: vi.fn(), checkProxyQuality: vi.fn(), getAllWithCount: vi.fn(), getAutoAssignmentSettings: vi.fn(), showError: vi.fn()
}))
vi.mock('@/features/admin-proxies/data/datasources/adminProxiesDatasource', () => ({
  proxiesAPI: { list, testProxy, checkProxyQuality, getAllWithCount, getAutoAssignmentSettings },
  default: { importData: vi.fn() }
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
vi.mock('@/common/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('@/common/composables/useSwipeSelect', () => ({ useSwipeSelect: vi.fn() }))
vi.mock('@/common/composables/usePersistedPageSize', () => ({ getPersistedPageSize: () => 20 }))
vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const proxy = { id: 1, name: 'matching-proxy', protocol: 'http', host: 'proxy.example', port: 8080, status: 'active' }
const AppLayoutStub = defineComponent({ template: '<div><slot /></div>' })
const TablePageLayoutStub = defineComponent({ template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' })
const ProxyTableStub = defineComponent({ props: { context: { type: Object, required: true } }, template: '<div />' })
const PaginationStub = defineComponent({
  props: { page: { type: Number, required: true } }, emits: ['update:page'],
  template: '<button data-test="page" @click="$emit(\'update:page\', 2)">{{ page }}</button>'
})
const SelectStub = defineComponent({
  props: ['modelValue', 'options', 'placeholder'], emits: ['update:modelValue', 'change'],
  template: `<select :data-filter="placeholder" :value="modelValue" @change="$emit('update:modelValue', $event.target.value); $emit('change', $event.target.value)"><option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option></select>`
})
function mountPage() {
  return mount(ProxiesPage, { global: { stubs: {
    AppLayout: AppLayoutStub, TablePageLayout: TablePageLayoutStub, ProxyTable: ProxyTableStub,
    ProxyPageDialogs: true, ProxyAutoAssignmentDialog: true, CreateProxyDialog: true,
    Pagination: PaginationStub, Select: SelectStub, Icon: true
  } } })
}
let wrapper: ReturnType<typeof mountPage>
beforeEach(() => {
  vi.clearAllMocks()
  list.mockResolvedValue({ items: [{ ...proxy }], total: 100, pages: 5 })
  getAllWithCount.mockResolvedValue([])
  getAutoAssignmentSettings.mockResolvedValue({ enabled: false, health_check_enabled: false, health_check_interval_minutes: 15, failure_threshold: 3 })
})
afterEach(() => wrapper?.unmount())

describe('proxy list filter pagination', () => {
  it.each([
    ['protocol', 'admin.proxies.allProtocols', 'socks5', ''],
    ['protocol', 'admin.proxies.allProtocols', '', 'http'],
    ['status', 'admin.proxies.allStatus', 'expired', ''],
    ['status', 'admin.proxies.allStatus', '', 'active']
  ])('returns to page one when changing %s filter to "%s"', async (field, placeholder, value, initial) => {
    wrapper = mountPage()
    await flushPromises()
    const filter = wrapper.get(`select[data-filter="${placeholder}"]`)
    if (initial) {
      await filter.setValue(initial)
      await flushPromises()
    }
    await wrapper.get('[data-test="page"]').trigger('click')
    await flushPromises()
    expect(list.mock.lastCall?.[0]).toBe(2)
    const [, pageSize, previousFilters] = list.mock.lastCall!

    list.mockImplementation(async (page) => ({
      items: page === 1 ? [proxy] : [],
      total: 1,
      pages: 1
    }))
    await filter.setValue(value)
    await flushPromises()

    expect(list).toHaveBeenLastCalledWith(
      1, pageSize, { ...previousFilters, [field]: value || undefined },
      { signal: expect.any(AbortSignal) }
    )
    expect(wrapper.get('[data-test="page"]').text()).toBe('1')
  })

  it('preserves the current page when refreshing without changing filters', async () => {
    wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-test="page"]').trigger('click')
    await flushPromises()
    await wrapper.get('button[title="common.refresh"]').trigger('click')
    await flushPromises()

    expect(list.mock.lastCall?.[0]).toBe(2)
    expect(wrapper.get('[data-test="page"]').text()).toBe('2')
  })

  it('resets to page one and passes trimmed search query when searching by IP', async () => {
    vi.useFakeTimers()
    try {
      wrapper = mountPage()
      await flushPromises()
      await wrapper.get('[data-test="page"]').trigger('click')
      await flushPromises()
      expect(list.mock.lastCall?.[0]).toBe(2)

      list.mockResolvedValueOnce({
        items: [{ id: 10, name: 'ip-matched-proxy' }],
        total: 1,
        pages: 1
      })

      const searchInput = wrapper.get('input[placeholder="admin.proxies.searchProxies"]')
      await searchInput.setValue('  192.168.1.10  ')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()

      expect(list).toHaveBeenLastCalledWith(
        1,
        expect.any(Number),
        expect.objectContaining({ search: '192.168.1.10' }),
        { signal: expect.any(AbortSignal) }
      )
      expect(wrapper.get('[data-test="page"]').text()).toBe('1')
      expect(wrapper.getComponent(ProxyTableStub).props('context').proxies.value[0].name).toBe('ip-matched-proxy')

      await searchInput.setValue('   ')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()

      expect(list).toHaveBeenLastCalledWith(
        1,
        expect.any(Number),
        expect.objectContaining({ search: undefined }),
        { signal: expect.any(AbortSignal) }
      )
    } finally {
      vi.useRealTimers()
    }
  })
})

it('passes quality target display names and the unknown-target fallback to the report', async () => {
  wrapper = mountPage()
  await flushPromises()
  const { qualityTargetLabel } = wrapper.getComponent({ name: 'ProxyPageDialogs' }).props('context')
  expect(['kimi', 'zhipu', 'deepseek', 'minimax', 'other'].map(qualityTargetLabel))
    .toEqual(['Kimi', 'Zhipu GLM', 'DeepSeek', 'MiniMax', 'other'])
})

it('replaces the exit IP, location and check time after connectivity and quality checks', async () => {
  wrapper = mountPage()
  await flushPromises()
  const table = wrapper.getComponent(ProxyTableStub).props('context')
  const row = table.proxies.value[0]
  expect(row.latency_checked_at).toBeUndefined()
  testProxy.mockResolvedValue({ success: true, ip_address: '192.0.2.1' })
  await table.handleTestConnection(row)
  expect(row.ip_address).toBe('192.0.2.1')
  expect(Date.parse(row.latency_checked_at)).toBeGreaterThan(0)

  checkProxyQuality.mockResolvedValueOnce({ items: [{ target: 'base_connectivity', status: 'pass' }],
    exit_ip: '2001:db8::1', region: 'California', city: 'Oakland', base_latency_ms: 2 })
  await table.handleQualityCheck(row)
  expect(row).toMatchObject({ ip_address: '2001:db8::1', region: 'California', city: 'Oakland', latency_ms: 2 })
  checkProxyQuality.mockResolvedValueOnce({ items: [{ target: 'base_connectivity', status: 'fail' }] })
  await wrapper.get('button[title="admin.proxies.moreActions"]').trigger('click')
  const quality = Array.from(document.body.querySelectorAll('button')).find(button =>
    button.textContent?.includes('admin.proxies.batchQualityCheck'))
  expect(quality).toBeDefined()
  quality!.click()
  await flushPromises()
  expect(row.latency_status).toBe('failed')
  expect(row.ip_address).toBeUndefined()
  expect(row.city).toBeUndefined()
})
