import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'
import AccountsPage from '../presentation/pages/AccountsPage.vue'
import AccountsTableView from '../presentation/widgets/AccountsTableView.vue'
import AccountActionMenu from '../presentation/widgets/AccountActionMenu.vue'
import AccountGroupsCell from '../presentation/widgets/AccountGroupsCell.vue'
import DataTable from '@/common/widgets/data/DataTable.vue'
import EditDialog from '../presentation/widgets/EditAccountDialog.vue'
import TestDialog from '../presentation/widgets/AdminAccountTestDialog.vue'
import StatsDialog from '../presentation/widgets/AdminAccountStatsDialog.vue'
import type { Account } from '@/types'

const api = vi.hoisted(() => ({ list: vi.fn(), listWithEtag: vi.fn(), getById: vi.fn(), showError: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: {} }))
vi.mock('../data/datasources/adminAccountQueries', async importOriginal => ({
  ...await importOriginal<typeof import('../data/datasources/adminAccountQueries')>(), ...api,
  getBatchTodayStats: async () => ({ stats: {} }),
  getUpstreamBillingProbeSettings: async () => ({ enabled: false }),
}))
vi.mock('@/features/admin-proxies/data/datasources/adminProxiesDatasource', () => ({ getAll: async () => [] }))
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
beforeEach(() => { vi.resetAllMocks(); localStorage.clear(); api.list.mockResolvedValue(page([row])) })
afterEach(() => { vi.useRealTimers() })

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
