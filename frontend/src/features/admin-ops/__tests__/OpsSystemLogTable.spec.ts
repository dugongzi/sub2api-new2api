import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import OpsSystemLogTable from '../presentation/widgets/OpsSystemLogTable.vue'
import LogRetentionSelect from '../presentation/widgets/LogRetentionSelect.vue'
import enLocale from '@/core/i18n/locales/en'
import zhLocale from '@/core/i18n/locales/zh'

const mockListSystemLogs = vi.fn()
const mockCleanupSystemLogs = vi.fn()
const mockGetSystemLogSinkHealth = vi.fn()
const mockGetRuntimeLogConfig = vi.fn()
const mockUpdateRuntimeLogConfig = vi.fn()
const mockResetRuntimeLogConfig = vi.fn()

vi.mock('@/features/admin-ops/data/datasources/opsLogQueries', () => ({
  listSystemLogs: (...args: any[]) => mockListSystemLogs(...args),
  getSystemLogSinkHealth: (...args: any[]) => mockGetSystemLogSinkHealth(...args),
  getRuntimeLogConfig: (...args: any[]) => mockGetRuntimeLogConfig(...args),
}))

vi.mock('@/features/admin-ops/data/datasources/opsLogActions', () => ({
  cleanupSystemLogs: (...args: any[]) => mockCleanupSystemLogs(...args),
  updateRuntimeLogConfig: (...args: any[]) => mockUpdateRuntimeLogConfig(...args),
  resetRuntimeLogConfig: (...args: any[]) => mockResetRuntimeLogConfig(...args),
}))

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    showError: vi.fn(),
    showSuccess: vi.fn(),
  }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const SelectStub = defineComponent({
  name: 'SelectControlStub',
  props: {
    modelValue: {
      type: [String, Number],
      default: '',
    },
  },
  emits: ['update:modelValue'],
  template: '<div class="select-stub" />',
})

const PaginationStub = defineComponent({
  name: 'PaginationStub',
  template: '<div class="pagination-stub" />',
})

const runtimeConfig = {
  level: 'info',
  enable_sampling: false,
  sampling_initial: 100,
  sampling_thereafter: 100,
  caller: true,
  stacktrace_level: 'error',
  retention_days: 30,
  persist_access_logs: false,
  redis_only: false,
}

const sinkHealth = {
  queue_depth: 0,
  queue_capacity: 5000,
  dropped_count: 0,
  write_failed_count: 0,
  written_count: 1,
  avg_write_delay_ms: 0,
}

describe('OpsSystemLogTable host support', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    mockListSystemLogs.mockResolvedValue({
      items: [
        {
          id: 1,
          created_at: '2026-07-14T00:10:01Z',
          host: 'api-node-1',
          level: 'warn',
          component: 'app',
          message: 'request failed',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
    })
    mockCleanupSystemLogs.mockResolvedValue({ deleted: 1 })
    mockGetSystemLogSinkHealth.mockResolvedValue(sinkHealth)
    mockGetRuntimeLogConfig.mockResolvedValue(runtimeConfig)
    mockUpdateRuntimeLogConfig.mockResolvedValue(runtimeConfig)
    mockResetRuntimeLogConfig.mockResolvedValue(runtimeConfig)
  })

  it('renders the host and sends it with list and cleanup filters', async () => {
    const wrapper = mount(OpsSystemLogTable, {
      global: {
        stubs: {
          Select: SelectStub,
          Pagination: PaginationStub,
        },
      },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('api-node-1')
    expect(wrapper.text()).toContain('admin.ops.systemLogs.redisOnly')

    const hostLabel = wrapper.findAll('label').find((label) => label.text().includes('admin.ops.systemLogs.host'))
    expect(hostLabel).toBeDefined()
    await hostLabel!.find('input').setValue(' api-node-2 ')

    const searchButton = wrapper.findAll('button').find((button) => button.text() === 'admin.ops.systemLogs.search')
    expect(searchButton).toBeDefined()
    await searchButton!.trigger('click')
    await flushPromises()

    expect(mockListSystemLogs).toHaveBeenLastCalledWith(expect.objectContaining({ host: 'api-node-2' }))

    const cleanupButton = wrapper.findAll('button').find((button) => button.text() === 'admin.ops.systemLogs.cleanCurrentFilters')
    expect(cleanupButton).toBeDefined()
    await cleanupButton!.trigger('click')
    await flushPromises()

    expect(mockCleanupSystemLogs).toHaveBeenCalledWith(expect.objectContaining({ host: 'api-node-2' }))
    expect(mockCleanupSystemLogs).toHaveBeenCalledWith(expect.objectContaining({ clear_all: false }))
  })


  it('selects and saves the runtime log retention window', async () => {
    const wrapper = mount(OpsSystemLogTable, {
      global: { stubs: { Select: SelectStub, Pagination: PaginationStub } },
    })
    await flushPromises()

    const field = wrapper.findComponent(LogRetentionSelect)
    const request = wrapper.findAllComponents(LogRetentionSelect).find(select => select.props('allowForever'))!
    expect(request.props('modelValue')).toBeUndefined()
    expect(request.props('placeholder')).toBe('admin.ops.systemLogs.inheritRequestRetention')
    expect(field.props('modelValue')).toBe(30)
    expect(field.props('disabled')).toBe(false)
    field.vm.$emit('update:modelValue', 7)
    await wrapper.findAll('button').find(button => button.text() === 'admin.ops.systemLogs.saveAndApply')!.trigger('click')
    await flushPromises()

    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledWith(expect.objectContaining({ retention_days: 7 }))
    expect(mockUpdateRuntimeLogConfig.mock.calls[0][0].request_retention_days).toBeUndefined()
    wrapper.unmount()
  })

  it('loads, saves and resets access log persistence', async () => {
    mockGetRuntimeLogConfig.mockResolvedValueOnce({ ...runtimeConfig, persist_access_logs: true })
    const wrapper = mount(OpsSystemLogTable, { global: { stubs: { Select: SelectStub, Pagination: PaginationStub } } })
    await flushPromises()
    const checkbox = wrapper.get<HTMLInputElement>('[data-testid="persist-access-logs"]')
    expect(checkbox.element.checked).toBe(true)
    await checkbox.setValue(false)
    await wrapper.findAll('button').find(button => button.text() === 'admin.ops.systemLogs.saveAndApply')!.trigger('click')
    await flushPromises()
    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledWith(expect.objectContaining({ persist_access_logs: false, redis_only: false }))
    await checkbox.setValue(true)
    vi.spyOn(window, 'confirm').mockReturnValueOnce(true)
    await wrapper.findAll('button').find(button => button.text() === 'admin.ops.systemLogs.resetDefaults')!.trigger('click')
    await flushPromises()
    expect(checkbox.element.checked).toBe(false)
    wrapper.unmount()
  })

  it.each([0, 7, 3650])('saves request retention %i independently of operation logs', async days => {
    const wrapper = mount(OpsSystemLogTable, { global: { stubs: { Select: SelectStub, Pagination: PaginationStub } } })
    await flushPromises()
    const field = wrapper.findAllComponents(LogRetentionSelect).find(select => select.props('allowForever'))!
    field.vm.$emit('update:modelValue', days)
    await wrapper.findAll('button').find(button => button.text() === 'admin.ops.systemLogs.saveAndApply')!.trigger('click')
    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledWith(expect.objectContaining({ retention_days: 30, request_retention_days: days }))
    wrapper.unmount()
  })

  it('blocks writes after loading failed', async () => {
    mockGetRuntimeLogConfig.mockRejectedValueOnce(new Error('unavailable'))
    const wrapper = mount(OpsSystemLogTable, { global: { stubs: { Select: SelectStub, Pagination: PaginationStub } } })
    await flushPromises()
    const save = wrapper.findAll('button').find(button => button.text() === 'admin.ops.systemLogs.saveAndApply')!
    expect(save.attributes('disabled')).toBeDefined()
    await save.trigger('click')
    expect(mockUpdateRuntimeLogConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it.each([NaN, 0, 1.5, 3651])('blocks invalid operation log retention %s', async days => {
    const wrapper = mount(OpsSystemLogTable, { global: { stubs: { Select: SelectStub, Pagination: PaginationStub } } })
    await flushPromises()
    wrapper.getComponent(LogRetentionSelect).vm.$emit('update:modelValue', days)
    await wrapper.findAll('button').find(button => button.text() === 'admin.ops.systemLogs.saveAndApply')!.trigger('click')
    expect(mockUpdateRuntimeLogConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows clear-all action without explicit filters and sends an explicit safety flag', async () => {
    const wrapper = mount(OpsSystemLogTable, {
      global: {
        stubs: {
          Select: SelectStub,
          Pagination: PaginationStub,
        },
      },
    })
    await flushPromises()

    const cleanupButton = wrapper.findAll('button').find(
      (button) => button.text() === 'admin.ops.systemLogs.cleanAll'
    )
    expect(cleanupButton).toBeDefined()
    await cleanupButton!.trigger('click')
    await flushPromises()

    expect(window.confirm).toHaveBeenCalledWith('admin.ops.systemLogs.cleanupAllConfirm')
    expect(mockCleanupSystemLogs).toHaveBeenCalledWith(expect.objectContaining({ clear_all: true }))
  })

  it.each([
    ['zh', zhLocale],
    ['en', enLocale],
  ])('defines the system log translations for %s', (_name, locale) => {
    expect(locale.admin.ops.systemLogs.host).toBe('Host')
    expect(locale.admin.ops.systemLogs.redisOnly).toBeTruthy()
    expect(locale.admin.ops.systemLogs.redisOnlyHint).toBeTruthy()
    expect(locale.admin.ops.systemLogs.cleanAll).toBeTruthy()
    expect(locale.admin.ops.systemLogs.cleanupAllConfirm).toBeTruthy()
    expect(locale.admin.ops.systemLogs.retentionDaysOption).toBeTruthy()
    expect(locale.admin.ops.systemLogs.retentionDaysCustom).toBeTruthy()
    expect(locale.admin.ops.systemLogs.retentionForever).toBeTruthy()
  })
})
