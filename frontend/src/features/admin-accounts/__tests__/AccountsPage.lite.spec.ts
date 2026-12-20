import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'
import AccountInspectorDrawer from '../presentation/widgets/AccountInspectorDrawer.vue'
import AccountsPage from '../presentation/pages/AccountsPage.vue'
import AccountsTableView from '../presentation/widgets/AccountsTableView.vue'
import AccountActionMenu from '../presentation/widgets/AccountActionMenu.vue'
import AccountGroupsCell from '../presentation/widgets/AccountGroupsCell.vue'
import DataTable from '@/common/widgets/data/DataTable.vue'
import CreateDialog from '../presentation/widgets/CreateAccountWizard.vue'
import EditDialog from '../presentation/widgets/EditAccountDialog.vue'
import TestDialog from '../presentation/widgets/AdminAccountTestDialog.vue'
import StatsDialog from '../presentation/widgets/AdminAccountStatsDialog.vue'
import type { Account, Group } from '@/types'
import { safeLocalStorage } from '@/core/utils/safeStorage'
import { loadInitialAccountFilterState, saveAccountFilterState } from '../presentation/accountFilterState'
import { loadInitialAccountSortState } from '../presentation/accountSortState'

const api = vi.hoisted(() => ({ getStatusSummary: vi.fn(), list: vi.fn(), listWithEtag: vi.fn(), getById: vi.fn(), getAllWithCount: vi.fn(), showError: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: {} }))
vi.mock('../data/datasources/adminAccountQueries', async importOriginal => ({
  ...await importOriginal<typeof import('../data/datasources/adminAccountQueries')>(), ...api,
  getBatchTodayStats: async () => ({ stats: {} }),
  getUpstreamBillingProbeSettings: async () => ({ enabled: false }),
}))
vi.mock('@/features/admin-proxies/data/datasources/adminProxiesDatasource', () => ({ getAllWithCount: api.getAllWithCount }))
vi.mock('@/features/admin-groups/data/datasources/adminGroupQueries', () => ({ getAll: async () => [{ id: 4, name: 'four' }, { id: 7, name: 'seven' }] }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showError: api.showError }) }))
vi.mock('@/features/auth/presentation/stores/authStore', () => ({ useAuthStore: () => ({}) }))
vi.mock('vue-i18n', async importOriginal => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))

const row = { id: 1, name: 'row', group_ids: [4] } as Account
const detail = { ...row, name: 'full', groups: [] }
const page = (items: Account[]) => ({ items, total: items.length, pages: 1, page: 1, page_size: 20 })
function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (error: Error) => void
  const promise = new Promise<T>((yes, no) => { resolve = yes; reject = no })
  return { promise, resolve, reject }
}
const mountPage = () => shallowMount(AccountsPage, { global: { stubs: { AppLayout: { template: '<slot />' } } } })
enableAutoUnmount(afterEach)
beforeEach(() => { vi.resetAllMocks(); api.getAllWithCount.mockResolvedValue([]); localStorage.clear(); api.list.mockResolvedValue(page([row])) })
afterEach(() => { vi.useRealTimers() })

it('opens the floating canvas from the button immediately after create account', async () => {
  const view = shallowMount(AccountsPage, { global: { stubs: {
    AppLayout: { template: '<main><slot /></main>' }, AccountsTableView: false, teleport: false,
    TablePageLayout: { template: '<slot name="filters" />' }, AccountTableActions: false,
    AccountGroupCanvas: { template: '<section data-test="canvas" />' }, CanvasGroupEditors: true,
  } } })
  const create = view.findAll('button').find(button => button.text() === 'admin.accounts.createAccount')!
  const entry = create.element.nextElementSibling as HTMLButtonElement | null
  expect(entry?.textContent).toBe('⚙ admin.accounts.canvasMenu.entry')
  entry!.click()
  await flushPromises()
  expect(document.body.querySelector('[data-test="canvas"]')?.parentElement).toBe(document.body)
  expect(view.getComponent(CreateDialog).props('show')).toBe(false)
})

describe('proxy counts in account dialogs', () => {
  it('keeps a newer successful refresh when the initial request finishes late', async () => {
    const initial = deferred<unknown>()
    const fresh = [{ id: 1, account_count: 0 }, { id: 2, account_count: 7 }]
    api.getAllWithCount.mockReturnValueOnce(initial.promise).mockResolvedValueOnce(fresh)
    const view = mountPage()
    view.getComponent(AccountsTableView).props('context').showCreate.value = true
    await flushPromises()
    initial.resolve([])
    await flushPromises()
    expect(view.getComponent(EditDialog).props('proxies')).toEqual(fresh)
    const create = view.getComponent(CreateDialog)
    expect(create.props('proxies')).toEqual(fresh)

    const afterCreate = [{ id: 1, account_count: 1 }]
    api.getAllWithCount.mockResolvedValueOnce(afterCreate)
    create.vm.$emit('created')
    await flushPromises()
    expect(create.props('proxies')).toEqual(afterCreate)
  })

  it('applies an older success when a later refresh fails', async () => {
    const initial = deferred<unknown>()
    api.getAllWithCount.mockReturnValueOnce(initial.promise).mockRejectedValueOnce(new Error('offline'))
    const view = mountPage()
    view.getComponent(AccountsTableView).props('context').showCreate.value = true
    await flushPromises()
    const counts = [{ id: 1, account_count: 0 }]
    initial.resolve(counts)
    await flushPromises()
    expect(view.getComponent(CreateDialog).props('proxies')).toEqual(counts)
  })
})

describe('compact account rows', () => {
  it('renders groups in row order and keeps loaded rows mounted during refresh', async () => {
    const first = deferred<ReturnType<typeof page>>()
    const refresh = deferred<ReturnType<typeof page>>()
    api.list.mockReturnValueOnce(first.promise).mockReturnValueOnce(refresh.promise)
    const view = shallowMount(AccountsPage, { global: { stubs: {
      AppLayout: { template: '<slot />' }, AccountsTableView: false,
      TablePageLayout: { template: '<slot name="table" />' },
      DataTable: { props: ['data', 'loading'], template: '<div><slot v-for="row in data" name="cell-groups" :row="row" /></div>' },
    } } })
    await view.vm.$nextTick()
    const table = view.getComponent(DataTable)
    expect(table.props('loading')).toBe(true)
    first.resolve(page([{ ...row, group_ids: [7, 999, 4] }]))
    await flushPromises()
    const cell = view.getComponent(AccountGroupsCell)
    expect(cell.props('groups')?.map(group => group.name)).toEqual(['seven', 'four'])
    const reloading = view.getComponent(AccountsTableView).props('context').handleManualRefresh()
    await view.vm.$nextTick()
    expect(table.props('loading')).toBe(false)
    expect(view.get('[aria-busy="true"]').attributes('inert')).toBeDefined()
    expect(view.getComponent(AccountGroupsCell).vm).toBe(cell.vm)
    refresh.resolve(page([]))
    await reloading
  })

  it.each(['edit', 'test', 'stats'] as const)('gets the full account before opening %s', async action => {
    const request = deferred<Account>()
    api.getById.mockReturnValue(request.promise)
    const view = mountPage()
    await flushPromises()
    const dialog = view.getComponent({ edit: EditDialog, test: TestDialog, stats: StatsDialog }[action])
    const open = () => action === 'edit' ? view.getComponent(AccountsTableView).props('context').handleEdit(row)
      : view.getComponent(AccountActionMenu).vm.$emit(action, row)
    open(); open()
    expect(api.getById.mock.calls).toEqual([[1]])
    expect(dialog.props('show')).toBe(false)
    request.resolve(detail)
    await flushPromises()
    expect(dialog.props('show')).toBe(true)
    expect(dialog.props('account')).toEqual(detail)
  })

  it.each(['resolve', 'reject'] as const)('discards an old detail %s after a new selection', async end => {
    const first = deferred<Account>()
    api.getById.mockReturnValueOnce(first.promise).mockResolvedValueOnce({ ...detail, id: 2 })
    const view = mountPage()
    await flushPromises()
    const menu = view.getComponent(AccountActionMenu)
    menu.vm.$emit('test', row)
    menu.vm.$emit('stats', { ...row, id: 2 })
    await flushPromises()
    if (end === 'resolve') first.resolve(detail)
    else first.reject(new Error('old response'))
    await flushPromises()
    expect(view.getComponent(TestDialog).props('show')).toBe(false)
    expect(view.getComponent(StatsDialog).props('account')?.id).toBe(2)
    expect(api.showError).not.toHaveBeenCalled()
  })

  it('reports a current detail failure and allows retry', async () => {
    api.getById.mockRejectedValueOnce(new Error('detail unavailable')).mockResolvedValueOnce(detail)
    const view = mountPage()
    await flushPromises()
    const menu = view.getComponent(AccountActionMenu)
    menu.vm.$emit('test', row)
    await flushPromises()
    expect(api.showError).toHaveBeenCalledWith('detail unavailable')
    expect(view.getComponent(TestDialog).props('show')).toBe(false)
    menu.vm.$emit('test', row)
    await flushPromises()
    expect(view.getComponent(TestDialog).props('account')).toEqual(detail)
  })

  it('keeps lite on initial, manual and conditional lists and ignores a superseded ETag result', async () => {
    vi.useFakeTimers()
    localStorage.setItem('account-auto-refresh', JSON.stringify({ enabled: true, interval_seconds: 5 }))
    const old = deferred<unknown>()
    api.listWithEtag.mockReturnValueOnce(old.promise).mockResolvedValue({ notModified: true, etag: 'next' })
    const view = mountPage()
    await flushPromises()
    const table = view.getComponent(AccountsTableView).props('context')
    await vi.advanceTimersByTimeAsync(6000)
    expect(api.listWithEtag.mock.calls[0][2]).toMatchObject({ lite: '1' })
    api.list.mockResolvedValue(page([{ ...row, name: 'new manual list' }]))
    await table.handleManualRefresh()
    old.resolve({ data: page([{ ...row, name: 'stale', updated_at: 'old' }]), etag: 'obsolete' })
    await flushPromises()
    expect(table.accounts.value[0].name).toBe('new manual list')
    expect(api.list.mock.calls.map(call => call[2].lite)).toEqual(['1', '1'])
    await vi.advanceTimersByTimeAsync(7000)
    expect(api.listWithEtag.mock.calls.at(-1)?.[3]).toEqual({ etag: null })
  })
})

describe('account list query changes', () => {
  const startPolling = () => {
    vi.useFakeTimers()
    localStorage.setItem('account-auto-refresh', JSON.stringify({ enabled: true, interval_seconds: 5 }))
  }
  const twoPages = { ...page([row]), total: 21, pages: 2 }

  it('keeps the filter and header sort preferences usable when browser storage is unavailable', () => {
    vi.stubGlobal('localStorage', undefined)
    try {
      safeLocalStorage.clear()
      expect(loadInitialAccountFilterState()).toEqual({ platform: '', status: '' })
      expect(loadInitialAccountSortState()).toEqual({ sort_by: 'name', sort_order: 'asc' })
      saveAccountFilterState({ platform: 'openai', status: 'active' })
      safeLocalStorage.setItem('account-table-sort', JSON.stringify({ key: 'priority', order: 'desc' }))
      expect(loadInitialAccountFilterState()).toEqual({ platform: 'openai', status: 'active' })
      expect(loadInitialAccountSortState()).toEqual({ sort_by: 'priority', sort_order: 'desc' })
    } finally {
      safeLocalStorage.clear()
      vi.unstubAllGlobals()
    }
  })

  it('restores saved filters and sort on the first fetch and saves a header sort from page two', async () => {
    localStorage.setItem('account-filter-values', JSON.stringify({ platform: 'openai', status: 'active', group: '7' }))
    localStorage.setItem('account-table-sort', JSON.stringify({ key: 'priority', order: 'desc' }))
    api.list.mockResolvedValue({ ...twoPages, items: [] })
    const view = shallowMount(AccountsPage, { global: { stubs: {
      AppLayout: { template: '<slot />' }, AccountsTableView: false, DataTable: false,
      TablePageLayout: { template: '<slot name="table" />' },
    } } })
    await flushPromises()
    expect(api.list.mock.calls[0][2]).toMatchObject({ platform: 'openai', status: 'active', group: '', sort_by: 'priority', sort_order: 'desc' })
    const table = view.getComponent(AccountsTableView).props('context')
    table.handlePageChange(2)
    await flushPromises()
    await view.get('th[aria-sort="descending"]').trigger('click')
    await flushPromises()
    expect(api.list.mock.lastCall?.slice(0, 3)).toEqual([1, 20, expect.objectContaining({ sort_by: 'priority', sort_order: 'asc' })])
    expect(JSON.parse(localStorage.getItem('account-table-sort')!)).toEqual({ key: 'priority', order: 'asc' })
  })

  it('invalidates a conditional page-two request started inside the filter debounce window', async () => {
    startPolling()
    api.list.mockResolvedValue(twoPages)
    const old = deferred<unknown>()
    api.listWithEtag.mockReturnValueOnce(old.promise).mockResolvedValue({ notModified: true, etag: null })
    const view = mountPage()
    await flushPromises()
    const table = view.getComponent(AccountsTableView).props('context')
    table.handlePageChange(2)
    await vi.advanceTimersByTimeAsync(5900)
    table.selectPage()
    Object.assign(table.params, { platform: 'openai', status: 'active', group: 'ungrouped', privacy_mode: '__unset__', search: 'row' })
    table.debouncedReload()
    expect(table.selIds.value).toEqual([])
    expect(JSON.parse(localStorage.getItem('account-filter-values')!)).toEqual({ platform: 'openai', status: 'active' })
    await vi.advanceTimersByTimeAsync(300)
    expect(api.listWithEtag.mock.calls[0][0]).toBe(2)
    expect(api.list.mock.lastCall?.slice(0, 3)).toEqual([1, 20, expect.objectContaining({ group: 'ungrouped', privacy_mode: '__unset__', search: 'row' })])
    old.resolve({ data: page([{ ...row, id: 99 }]), etag: 'old-page' })
    await flushPromises()
    expect(table.accounts.value.map(account => account.id)).toEqual([1])
    expect(table.pagination.total).toBe(21)
    await vi.advanceTimersByTimeAsync(6000)
    expect(api.listWithEtag.mock.lastCall).toEqual([1, 20, expect.anything(), { etag: null }])
  })

  it.each([
    ['ungrouped', { group_ids: [], extra: { privacy_mode: ' ' } }, { groups: [{ id: 4 } as Group], group_ids: undefined }],
    ['unset privacy', { group_ids: [], extra: {} }, { group_ids: [], extra: { privacy_mode: 'training_off' } }],
  ] satisfies Array<[string, Partial<Account>, Partial<Account>]>)('keeps matching edits and discards old rows after a last-page %s removal', async (_, matching, outside) => {
    startPolling()
    const lastPage = { ...twoPages, items: [{ ...row, ...matching }] }
    api.list.mockResolvedValue(lastPage)
    const old = deferred<unknown>()
    api.listWithEtag.mockReturnValueOnce(old.promise).mockResolvedValue({ notModified: true, etag: null })
    const view = mountPage()
    await flushPromises()
    const table = view.getComponent(AccountsTableView).props('context')
    Object.assign(table.params, { group: 'ungrouped', privacy_mode: '__unset__' })
    table.handlePageChange(2)
    await flushPromises()
    const editor = view.getComponent(EditDialog)
    editor.vm.$emit('updated', { ...row, ...matching, name: 'edited' })
    expect(table.accounts.value[0].name).toBe('edited')
    table.selectPage()
    await vi.advanceTimersByTimeAsync(21000)
    expect(api.listWithEtag.mock.calls[0][0]).toBe(2)
    editor.vm.$emit('updated', { ...row, ...outside })
    expect(table.pagination).toMatchObject({ page: 1, total: 20, pages: 1 })
    expect(table.selIds.value).toEqual([])
    expect(table.hasPendingListSync.value).toBe(true)
    old.resolve({ data: lastPage, etag: 'old-edit' })
    await flushPromises()
    expect(table.accounts.value).toEqual([])
    expect(table.pagination.total).toBe(20)
  })

  it('reuses the page validator on 304 and drops it after a 200 without ETag or a page-size change', async () => {
    startPolling()
    api.listWithEtag.mockResolvedValueOnce({ data: twoPages, etag: 'v1' })
      .mockResolvedValueOnce({ notModified: true, etag: null })
      .mockResolvedValueOnce({ data: page([]), etag: null })
      .mockResolvedValue({ data: twoPages, etag: 'v2' })
    const view = mountPage()
    await flushPromises()
    const table = view.getComponent(AccountsTableView).props('context')
    await vi.advanceTimersByTimeAsync(12000)
    expect(table.pagination.total).toBe(21)
    await vi.advanceTimersByTimeAsync(12000)
    table.handlePageSizeChange(50)
    await vi.advanceTimersByTimeAsync(6000)
    expect(api.listWithEtag.mock.calls.map(([p, size, , options]) => [p, size, options.etag])).toEqual([
      [1, 20, null], [1, 20, 'v1'], [1, 20, 'v1'], [1, 20, null], [1, 50, null],
    ])
  })
})

it('hydrates only the last inspected lite row and reloads KPI filters without the selected status', async () => {
  const pending = deferred<Account>()
  api.getById.mockReturnValueOnce(pending.promise).mockResolvedValueOnce({ ...detail, id: 2 })
  api.getStatusSummary.mockResolvedValue({ total: 12, active: 10 })
  const view = mountPage()
  await flushPromises()
  const context = view.getComponent(AccountsTableView).props('context')
  expect(context.statusSummary.value?.total).toBe(12)
  context.inspectAccount(row)
  context.inspectAccount({ ...row, id: 2 })
  await flushPromises()
  pending.resolve(detail)
  await flushPromises()
  expect(view.getComponent(AccountInspectorDrawer).props('account')?.id).toBe(2)
  view.getComponent(AccountInspectorDrawer).vm.$emit('close')
  context.params.search = '  alice  '
  context.selectAccountStatus('error')
  await context.handleManualRefresh()
  await flushPromises()
  expect(context.params.status).toBe('error')
  expect(api.getStatusSummary).toHaveBeenLastCalledWith({ search: 'alice' })
})

it('keeps custom views, density and server-backed flags across remounts', async () => {
  const view = mountPage()
  await flushPromises()
  const context = view.getComponent(AccountsTableView).props('context')
  context.applyViewPreset('quota')
  context.setRowDensity('compact')
  await flushPromises()
  expect(context.params.include_hourly_usage).toBe('1')
  expect(context.activeViewPreset.value).toBe('quota')
  context.toggleColumn('priority')
  expect(context.activeViewPreset.value).toBe('custom')
  view.unmount()
  const restored = mountPage().getComponent(AccountsTableView).props('context')
  expect(restored.rowDensity.value).toBe('compact')
  expect(restored.isColumnVisible('priority')).toBe(true)
  restored.resetColumnPreferences()
  expect(restored.rowDensity.value).toBe('standard')
  expect(restored.params.include_hourly_usage).toBe('0')
})
