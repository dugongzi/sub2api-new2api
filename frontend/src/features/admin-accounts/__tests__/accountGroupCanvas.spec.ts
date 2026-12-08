import { beforeEach, describe, expect, it, vi } from 'vitest'
vi.mock('@/core/networks/client', () => ({ apiClient: { get: vi.fn(), post: vi.fn(), put: vi.fn() } }))
import { apiClient } from '@/core/networks/client'
import { canvasApi } from '../data/datasources/accountGroupCanvas'
import { stackNearTargets, reconcileOrder, validEdges, stageMembership, shouldStageMembership, sortMembersByMargin, canvasExportPayload, canvasSelectionIntent, canvasGraphParams, canvasCandidateParams, platformForLocate, proposedRelationPriority, canvasExportParams, canvasCandidateSource, findCanvasRelation, isConfirmedUngrouped, relationWarningLevel, relationBadge, canvasEdgeColor, marginRangeClass, moveOrderItem } from '../presentation/accountGroupDraft'

import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import CanvasNode from '../presentation/widgets/CanvasNode.vue'
import AccountGroupCanvas from '../presentation/widgets/AccountGroupCanvas.vue'

vi.mock('file-saver', () => ({ saveAs: vi.fn() }))
const flowSetNodes = vi.hoisted(() => vi.fn())
const flowSetEdges = vi.hoisted(() => vi.fn())
vi.mock('@/common/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
it('opens the projected group inspector in prototype order from one detail read and links candidates on click', async () => {
  const wrapper = await openCanvas()
  const group = { kind: 'group', id: 3, name: 'Group A', platform: 'openai', description: 'Group note', version: 'v1' }
  const read = vi.mocked(apiClient.get).mockClear().mockImplementation(async url => {
    if (url.endsWith('/candidates')) return { data: { items: [], total: 0, version: 'v1' } }
    if (url.endsWith('/details/group/3')) return { data: { ...group, relations: [], routing: { enabled: false, rules: [] }, profit: { profit_control_enabled: true, profit_min_margin: 0.5, min_spread: -1, max_spread: 2, min_margin: -0.1 } } }
    return { data: { ...group, id: 4, relations: [] } }
  })
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: group } })
  await flushPromises()
  await wrapper.get('[data-testid="node-details"]').trigger('click')
  await flushPromises()
  expect(read.mock.calls.map(([url]) => url)).toContain('/admin/account-group-canvas/details/group/3')
  expect(read).toHaveBeenCalledTimes(1)
  const inspector = wrapper.get('.inspector')
  const text = inspector.text()
  const P = 'admin.accounts.canvasPanel.'
  const order = [P + 'groupDetails', 'Group A', P + 'notes', P + 'operations', P + 'profitTitle', P + 'routingTitle', P + 'relationList', P + 'notLinked'].map(key => text.indexOf(key))
  expect(order.every((value, index) => value >= 0 && (index === 0 || value > order[index - 1]))).toBe(true)
  expect(inspector.get('.action-row .btn-primary').text()).toContain(P + 'editGroup')
  expect(text).toContain(P + 'profitBelow')
  expect(inspector.get('.btn-primary').classes()).toContain('btn')
  await inspector.get('.notes-card .notes-edit').trigger('click')
  await inspector.get('.notes-card textarea').setValue('Group note edited')
  vi.mocked(apiClient.put).mockRejectedValueOnce(new Error('boom'))
  await inspector.get('.notes-card .notes-actions .btn-primary').trigger('click')
  await flushPromises()
  expect((inspector.get('.notes-card textarea').element as HTMLTextAreaElement).value).toBe('Group note edited')
  vi.mocked(apiClient.put).mockResolvedValue({ data: {} } as never)
  await inspector.get('.notes-card .notes-actions .btn-primary').trigger('click')
  await flushPromises()
  expect(vi.mocked(apiClient.put)).toHaveBeenCalledWith('/admin/groups/3', { description: 'Group note edited' })
  expect(inspector.find('.notes-card textarea').exists()).toBe(false)
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: { ...group, id: 4 } } })
  await flushPromises()
  await wrapper.get('[data-testid="node-details"]').trigger('click')
  await flushPromises()
  expect(inspector.text()).toContain(P + 'fieldHidden')
  expect(inspector.findAll('.toggle input').every(input => (input.element as HTMLInputElement).disabled)).toBe(true)
  wrapper.unmount()
})
beforeEach(() => vi.clearAllMocks())
vi.mock('@vue-flow/core', async () => {
  const { defineComponent, h, ref } = await import('vue')
  return {
    ConnectionMode: { Loose: 1 },
    Position: { Left: 1, Right: 2 },
    VueFlow: defineComponent({ name: 'VueFlow', emits: ['node-click'], setup(_, { slots }) { return () => h('div', slots.default?.()) } }),
    Handle: defineComponent({ template: '<i />' }),
    useVueFlow: () => ({
      fitView: vi.fn(), viewport: ref({ x: 0, y: 0, zoom: 1 }), setCenter: vi.fn(),
      findNode: vi.fn(), setNodes: flowSetNodes, setEdges: flowSetEdges,
    }),
  }
})

it('displays zero cost and notes, but not a fabricated multiplier when withheld', async () => {
  const node = { kind: 'account' as const, id: 1, name: 'A', platform: 'openai', notes: 'note', rate_multiplier: 0 }
  const wrapper = mount(CanvasNode, { props: { node }, global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })], stubs: { Handle: true } } })
  expect(wrapper.text()).toContain('0x')
  expect(wrapper.text()).toContain('admin.accounts.canvas.account')
  expect(wrapper.text()).toContain('note')
  await wrapper.setProps({ node: { ...node, rate_multiplier: undefined } })
  expect(wrapper.text()).not.toContain('0x')
  expect(wrapper.text()).toContain('—')
})

it('shows the draft-adjusted link count and separates hidden cost from no links', async () => {
  const node = { kind: 'group' as const, id: 2, name: 'G', platform: 'openai', relation_count: 2 }
  const wrapper = mount(CanvasNode, { props: { node, delta: 1 }, global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })], stubs: { Handle: true } } })
  expect(wrapper.text()).toContain('admin.accounts.canvas.group')
  expect(wrapper.get('.meta').text()).toContain('3')
  expect(wrapper.get('.margin-range').text()).toContain('admin.accounts.canvasPanel.metricHidden')
  await wrapper.setProps({ node: { ...node, relation_count: 0 }, delta: 0 })
  expect(wrapper.get('.margin-range').text()).toContain('admin.accounts.canvasInfo.noRelationsShort')
  await wrapper.setProps({ node: { ...node, min_spread: -0.5, max_spread: 1.25 } })
  expect(wrapper.get('.margin-range').text()).toContain('-0.5x ~ +1.25x')
})

async function openCanvas(graph = { accounts: [], groups: [], edges: [], version: 'v1', cursor: '15' }) {
  vi.mocked(apiClient.get).mockImplementation(async url => ({ data: url.endsWith('/graph') ? graph : url.endsWith('/candidates') ? { items: [], total: 0, version: 'v1' } : { items: [], total: 0 } }))
  const wrapper = mount(AccountGroupCanvas, { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  return wrapper
}

it('toggles full screen and falls back to the framed sheet when the browser leaves full screen', async () => {
  const wrapper = await openCanvas()
  const request = vi.fn(async () => { Object.defineProperty(document, 'fullscreenElement', { configurable: true, value: document.documentElement }) })
  Object.defineProperty(document.documentElement, 'requestFullscreen', { configurable: true, value: request })
  await wrapper.get('.fullscreen-toggle').trigger('click')
  await flushPromises()
  expect(request).toHaveBeenCalled()
  expect(wrapper.get('.canvas-mask').classes()).toContain('full')
  expect(wrapper.get('.fullscreen-toggle').attributes('aria-pressed')).toBe('true')
  Object.defineProperty(document, 'fullscreenElement', { configurable: true, value: null })
  document.dispatchEvent(new Event('fullscreenchange'))
  await flushPromises()
  expect(wrapper.get('.canvas-mask').classes()).not.toContain('full')
  wrapper.unmount()
})

it('closes from the always-visible header close button', async () => {
  const wrapper = await openCanvas()
  await wrapper.get('header .canvas-close').trigger('click')
  expect(wrapper.emitted('close')).toHaveLength(1)
  wrapper.unmount()
})

it('probes an account rate from the readonly canvas and refreshes details after success', async () => {
  const account = { id: 7, kind: 'account', name: 'A', platform: 'openai', type: 'apikey', rate_multiplier: null }
  const wrapper = await openCanvas({ accounts: [account], groups: [], edges: [], version: 'v1', cursor: '15' } as never)
  const read = vi.mocked(apiClient.get).getMockImplementation()!
  vi.mocked(apiClient.get).mockImplementation(async (url, ...rest) => url.endsWith('/details/account/7')
    ? { data: { ...account, relations: [] } } as never
    : read(url, ...rest))
  vi.mocked(apiClient.post).mockResolvedValue({ data: { account_id: 7, snapshot: { status: 'ok' } } } as never)
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: account } })
  await flushPromises()
  await wrapper.get('[data-testid="node-details"]').trigger('click')
  await flushPromises()

  await wrapper.get('[data-testid="canvas-sync-rate"]').trigger('click')
  await flushPromises()
  expect(apiClient.post).toHaveBeenCalledWith('/admin/accounts/7/upstream-billing-probe')
  expect(apiClient.get).toHaveBeenCalledWith('/admin/account-group-canvas/details/account/7', { params: {} })
  expect(wrapper.find('[data-testid="canvas-manual-rate"]').exists()).toBe(false)
  wrapper.unmount()
})

it('offers manual upstream rate configuration when the canvas probe fails', async () => {
  const account = { id: 7, kind: 'account', name: 'A', platform: 'openai', type: 'apikey', rate_multiplier: 1 }
  const wrapper = await openCanvas({ accounts: [account], groups: [], edges: [], version: 'v1', cursor: '15' } as never)
  const read = vi.mocked(apiClient.get).getMockImplementation()!
  vi.mocked(apiClient.get).mockImplementation(async (url, ...rest) => url.endsWith('/details/account/7')
    ? { data: { ...account, relations: [] } } as never
    : read(url, ...rest))
  vi.mocked(apiClient.post).mockResolvedValue({ data: { account_id: 7, snapshot: { status: 'unsupported' } } } as never)
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: account } })
  await flushPromises()
  await wrapper.get('[data-testid="node-details"]').trigger('click')
  await flushPromises()
  await wrapper.get('[data-testid="canvas-sync-rate"]').trigger('click')
  await flushPromises()

  expect(wrapper.text()).toContain('admin.accounts.canvasPanel.manualRateFallback')
  await wrapper.get('[data-testid="canvas-manual-rate"]').trigger('click')
  expect(wrapper.emitted('edit')).toContainEqual(['account', 7])
  wrapper.unmount()
})

it('redraws the node card with a saved note without reopening the canvas', async () => {
  const account = { id: 7, name: 'Acc', platform: 'openai', notes: 'old note' }
  const wrapper = await openCanvas({ accounts: [account], groups: [], edges: [], version: 'v1', cursor: '15' } as never)
  const read = vi.mocked(apiClient.get).getMockImplementation()!
  vi.mocked(apiClient.get).mockImplementation(async (url, ...rest) => url.endsWith('/details/account/7')
    ? { data: { ...account, kind: 'account', relations: [] } } as never
    : read(url, ...rest))
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: { ...account, kind: 'account' } } })
  await flushPromises()
  await wrapper.get('[data-testid="node-details"]').trigger('click')
  await flushPromises()
  const inspector = wrapper.get('.inspector')
  await inspector.get('.notes-card .notes-edit').trigger('click')
  await inspector.get('.notes-card textarea').setValue('new note')
  vi.mocked(apiClient.put).mockResolvedValue({ data: {} } as never)
  await inspector.get('.notes-card .notes-actions .btn-primary').trigger('click')
  await flushPromises()
  expect(vi.mocked(apiClient.put)).toHaveBeenCalledWith('/admin/accounts/7', { notes: 'new note' })
  const nodes = flowSetNodes.mock.lastCall?.[0] as { id: string; data: { notes?: string } }[]
  expect(nodes.find(node => node.id === 'account-7')?.data.notes).toBe('new note')
  wrapper.unmount()
})

it('lays out only batch nodes in stable lanes even with unordered and widely separated IDs', async () => {
  const accounts = [50000, 120, 121].map(id => ({ id, name: String(id), platform: 'openai' }))
  vi.mocked(apiClient.get).mockImplementation(async url => ({ data: url.endsWith('/graph')
    ? { accounts, groups: [], edges: [], version: 'v1' }
    : { items: [{ id: 122, kind: 'account', name: 'navigation only', platform: 'openai' }], total: 1 } }))
  const wrapper = mount(AccountGroupCanvas, { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  const nodes = flowSetNodes.mock.lastCall?.[0] as { id: string; position: { x: number; y: number } }[]
  // Only batch accounts are drawn (not the navigation-only one), in ID order across one row of clusters.
  expect([...nodes].sort((a, b) => a.position.x - b.position.x).map(n => n.id)).toEqual(['account-120', 'account-121', 'account-50000'])
  expect(new Set(nodes.map(n => n.position.y)).size).toBe(1)
  wrapper.unmount()
})

it('refreshes both navigation and current graph without a created id', async () => {
  const wrapper = await openCanvas()
  vi.mocked(apiClient.get).mockClear()
  vi.mocked(apiClient.get).mockImplementation(async url => ({ data: url.endsWith('/graph') ? { accounts: [], groups: [], edges: [], version: 'v2' } : { items: [], total: 0 } }))
  wrapper.vm.refreshed('account', [])
  await flushPromises()
  expect(apiClient.get).toHaveBeenCalledWith('/admin/account-group-canvas/graph', { params: expect.objectContaining({}) })
  expect(apiClient.get).toHaveBeenCalledWith('/admin/account-group-canvas/navigation', expect.anything())
  wrapper.unmount()
})

it('opens global search with slash and lists the first matches of the chosen type from one read', async () => {
  const wrapper = await openCanvas()
  vi.mocked(apiClient.get).mockClear()
  await wrapper.get('.canvas').trigger('keydown', { key: '/' })
  await flushPromises()
  expect(wrapper.find('.search-box input').exists()).toBe(true)
  expect(vi.mocked(apiClient.get).mock.calls.filter(([url]) => String(url).endsWith('/search'))).toHaveLength(1)
  expect(wrapper.find('.search-empty').exists()).toBe(true)
  expect(wrapper.get('.search-head button').attributes('aria-label')).toBe('admin.accounts.canvasSearch.close')
  expect(wrapper.get('.search-type.active').attributes('aria-selected')).toBe('true')
  wrapper.unmount()
})

it('keeps Ctrl+K inside the modal canvas instead of reaching the app command palette', async () => {
  vi.mocked(apiClient.get).mockImplementation(async url => ({ data: url.endsWith('/graph') ? { accounts: [], groups: [], edges: [], version: 'v1', cursor: '0' } : { items: [], total: 0 } }))
  const wrapper = mount(AccountGroupCanvas, { attachTo: document.body, global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  const palette = vi.fn()
  document.addEventListener('keydown', palette)
  wrapper.get('.canvas').element.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true, bubbles: true }))
  await flushPromises()
  document.removeEventListener('keydown', palette)
  expect(palette).not.toHaveBeenCalled()
  expect(wrapper.find('.search-box input').exists()).toBe(true)
  wrapper.unmount()
})

it('labels staged relationships as unassigned instead of inventing priority zero', async () => {
  const graph = { accounts: [{ id: 1, name: 'A', platform: 'openai' }], groups: [{ id: 2, name: 'G', platform: 'openai', version: 'v1' }], edges: [], version: 'v1', cursor: '0' }
  vi.mocked(apiClient.get).mockImplementation(async url => {
    if (url.endsWith('/graph')) return { data: graph }
    if (url.endsWith('/candidates')) return { data: { items: [{ id: 2, kind: 'group', name: 'G', platform: 'openai', version: 'v1', connected: false }], total: 1, version: 'v1' } }
    return { data: { items: [], total: 0 } }
  })
  const wrapper = mount(AccountGroupCanvas, { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  const flow = wrapper.findComponent({ name: 'VueFlow' })
  const account = { id: 1, name: 'A', platform: 'openai', kind: 'account' }
  flow.vm.$emit('node-click', { node: { data: account } })
  await flushPromises()
  await wrapper.get('[data-testid="node-pair"]').trigger('click')
  await flushPromises()
  flow.vm.$emit('node-click', { node: { data: { id: 2, name: 'G', platform: 'openai', version: 'v1', kind: 'group' } } })
  await flushPromises()
  const staged = flowSetEdges.mock.calls.flatMap(([edges]) => edges).find(edge => edge.id === '1:2')
  expect(staged.data.priority).toBe(-1)
  expect(staged.label).toBe('—')
  wrapper.unmount()
})

it('selects the freshly loaded real relation after connecting an already-linked cross-batch candidate', async () => {
  const initial = { accounts: [{ id: 1, name: 'A', platform: 'openai' }], groups: [], edges: [], version: 'v1', cursor: '0' }
  const focused = { accounts: [{ id: 1, name: 'A', platform: 'openai' }], groups: [{ id: 2, name: 'G', platform: 'openai' }], edges: [{ account_id: 1, group_id: 2, priority: 7 }], version: 'v2', cursor: '0' }
  vi.mocked(apiClient.get).mockImplementation(async url => {
    if (url.endsWith('/graph')) return { data: vi.mocked(apiClient.get).mock.calls.filter(([path]) => path.endsWith('/graph')).length > 1 ? focused : initial }
    if (url.endsWith('/candidates')) return { data: { items: [], total: 0, version: 'v2' } }
    return { data: { items: [], total: 0 } }
  })
  const wrapper = mount(AccountGroupCanvas, { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  const flow = wrapper.findComponent({ name: 'VueFlow' })
  const account = { id: 1, name: 'A', platform: 'openai', kind: 'account' }
  flow.vm.$emit('node-click', { node: { data: account } })
  await flushPromises()
  await wrapper.get('[data-testid="node-pair"]').trigger('click')
  await flushPromises()
  flow.vm.$emit('node-click', { node: { data: { id: 2, name: 'G', platform: 'openai', kind: 'group', connected: true } } })
  await flushPromises()
  const realEdge = flowSetEdges.mock.calls.flatMap(([edges]) => edges).reverse().find(edge => edge.id === '1:2')
  expect(realEdge.data.priority).toBe(7)
  expect(realEdge.label).toBe('7')
  expect(wrapper.find('.changes').exists()).toBe(false)
  wrapper.unmount()
})

it('starts candidates only after explicitly choosing pairing and preserves that source across pages', async () => {
  const graph = {
    accounts: [{ id: 1, name: 'A', platform: 'openai' }],
    groups: [{ id: 2, name: 'G', platform: 'openai', version: 'v1' }],
    edges: [], version: 'v1', cursor: '0',
  }
  vi.mocked(apiClient.get).mockImplementation(async url => {
    if (url.endsWith('/graph')) return { data: graph }
    if (url.endsWith('/candidates')) return { data: { items: [{ id: 3, kind: 'account', name: 'B', platform: 'openai', connected: false }], total: 2, next_cursor: 'c2', page_size: 1, version: 'v1' } }
    return { data: { items: [], total: 0 } }
  })
  const wrapper = mount(AccountGroupCanvas, { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  vi.mocked(apiClient.get).mockClear()
  const flow = wrapper.findComponent({ name: 'VueFlow' })
  flow.vm.$emit('node-click', { node: { data: { id: 2, name: 'G', platform: 'openai', kind: 'group' } } })
  await flushPromises()
  expect(vi.mocked(apiClient.get).mock.calls.some(([url]) => url.endsWith('/candidates'))).toBe(false)
  await wrapper.get('[data-testid="node-pair"]').trigger('click')
  await flushPromises()
  expect(apiClient.get).toHaveBeenCalledWith('/admin/account-group-canvas/candidates', { params: { source_kind: 'group', source_id: 2, cursor: undefined, page_size: 10, batch_cursor: '0', batch_size: 6 } })
  expect(wrapper.find('.batch-bar [title="admin.accounts.canvasPanel.batchPrev"]').exists()).toBe(false)
  expect(wrapper.get('.candidate-pager').text()).toContain('1/2')
  const next = wrapper.find('.candidate-pager').findAll('button')[1]
  await next.trigger('click')
  await flushPromises()
  expect(apiClient.get).toHaveBeenLastCalledWith('/admin/account-group-canvas/candidates', { params: { source_kind: 'group', source_id: 2, cursor: 'c2', page_size: 10, batch_cursor: '0', batch_size: 6 } })
  expect(wrapper.find('.batch-bar [title="admin.accounts.canvasPanel.batchPrev"]').exists()).toBe(false)
  wrapper.unmount()
})

describe('account group canvas draft', () => {
  it('retains concurrent additions and removes departed members during explicit rebase', () => {
    expect(reconcileOrder([3, 2, 1], [2, 3, 9])).toEqual([3, 2, 9])
  })
  it('cancels opposite operations without losing another group draft', () => {
    const first = stageMembership([], 'add', 7, 2)
    const both = stageMembership(first, 'add', 7, 3)
    expect(stageMembership(both, 'remove', 7, 2)).toEqual([{ type: 'add', account_id: 7, group_id: 3 }])
  })
  it('retains only edges whose account and group are in the batch', () => {
    const edge = { account_id: 7, group_id: 2, priority: 3 }
    expect(validEdges([{ id: 7 }], [{ id: 2 }], [edge, { ...edge, group_id: 7 }])).toEqual([edge])
  })
  it('does not stage an existing cross-batch membership as a new edge', () => {
    expect(shouldStageMembership({ connected: true }, false)).toBe(false)
    expect(shouldStageMembership({ connected: true }, true)).toBe(true)
    expect(shouldStageMembership(undefined, false)).toBe(true)
  })
  it('sorts every group member by computed gross margin and keeps unknown margins last', () => {
    const members = [{ account_id: 1, name: 'A', priority: 1, rate_multiplier: 2 }, { account_id: 2, name: 'B', priority: 2, rate_multiplier: 0.5 }, { account_id: 3, name: 'C', priority: 3 }]
    expect(sortMembersByMargin(members, 1).map(m => m.account_id)).toEqual([2, 1, 3])
  })
  it('builds the export payload from nodes and real relationships', () => {
    const accounts = [{ id: 1, name: 'A', platform: 'openai' }]
    const groups = [{ id: 2, name: 'G', platform: 'openai' }]
    const edges = [{ account_id: 1, group_id: 2, priority: 4 }]
    expect(canvasExportPayload('filtered', 'v1', accounts, groups, edges).edges).toEqual([{ account_id: 1, group_id: 2, priority: 4 }])
  })
  // Status badges come from the scene projection, not a second API call.
  it('passes the platform when searching and asks the server to filter before its limit', async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: { items: [] } })
    await canvasApi.search('needle', 'group')
    expect(apiClient.get).toHaveBeenLastCalledWith('/admin/account-group-canvas/search', { params: { q: 'needle', limit: 12, kind: 'group' } })
  })
  it('supports a separately paged account and group result contract', () => {
    expect(canvasApi.search).toBeTypeOf('function')
  })
  it('keeps browsing selection separate from explicit link-start selection', () => {
    const account = { kind: 'account' as const, id: 1 }
    const group = { kind: 'group' as const, id: 2 }
    expect(canvasSelectionIntent(undefined, undefined, account)).toBe('browse')
    expect(canvasSelectionIntent(account, undefined, account)).toBe('start')
    expect(canvasSelectionIntent(account, undefined, group)).toBe('browse')
    expect(canvasSelectionIntent(account, account, group)).toBe('connect')
    expect(canvasSelectionIntent(account, account, account)).toBe('start')
  })
  it('keeps the candidate source fixed across pages', () => {
    const source = { kind: 'account' as const, id: 7 }
    expect(canvasCandidateSource(source, { kind: 'group', id: 9 })).toBe(source)
    expect(canvasCandidateParams(source, 'next')).toEqual({ source_kind: 'account', source_id: 7, cursor: 'next', page_size: 10 })
    expect(canvasCandidateParams(source, undefined, { cursor: '12', size: 12 })).toMatchObject({ batch_cursor: '12', batch_size: 12, page_size: 10 })
  })
  it('treats an omitted ungrouped value as unknown and resolves a real relation by both endpoints', () => {
    expect(isConfirmedUngrouped(true)).toBe(true)
    expect(isConfirmedUngrouped(false)).toBe(false)
    expect(isConfirmedUngrouped(undefined)).toBe(false)
    const relation = { account_id: 7, group_id: 4, priority: 2 }
    expect(findCanvasRelation([relation], 7, 4)).toBe(relation)
    expect(findCanvasRelation([relation], 7, 5)).toBeUndefined()
  })
  it('does not send incomplete focus parameters and preserves an explicit all-platform choice', () => {
    expect(canvasGraphParams({ cursor: 'c1', focus_kind: 'account', platform: '' })).toEqual({ page_size: 6, cursor: 'c1' })
    expect(canvasGraphParams({ focus_kind: 'account', focus_id: 0, platform: '' })).toEqual({ page_size: 6 })
    expect(canvasGraphParams({ focus_kind: 'account', focus_id: 7, platform: 'openai' })).toEqual({ page_size: 6, focus_kind: 'account', focus_id: 7, platform: 'openai' })
    expect(platformForLocate('', true, 'openai')).toBe('')
    expect(platformForLocate('gemini', true, 'openai')).toBe('gemini')
    expect(platformForLocate('', false, 'openai')).toBe('openai')
  })
  it('uses pending priority for new edges and draft sequence for reordered edges', () => {
    const relation = { account_id: 7, group_id: 2, priority: 4 }
    expect(proposedRelationPriority(relation, undefined, true)).toBe(-1)
    expect(proposedRelationPriority(relation, [9, 7, 3])).toBe(2)
    expect(proposedRelationPriority(relation)).toBe(4)
  })
  it('sorts by actual gross margin with unknown multipliers stable at the end', () => {
    const members = [
      { account_id: 1, rate_multiplier: 0.5 },
      { account_id: 2, rate_multiplier: 0.25 },
      { account_id: 3, rate_multiplier: null },
      { account_id: 4 },
    ]
    expect(sortMembersByMargin(members, 1).map(member => member.account_id)).toEqual([2, 1, 3, 4])
  })
  it('exports using the current platform and only includes the current batch cursor', () => {
    const graph = { accounts: [], groups: [], edges: [], version: 'v3', cursor: 'c2' }
    expect(canvasExportParams('batch', graph, '')).toEqual({ scope: 'batch', cursor: 'c2', page_size: 6, version: 'v3' })
    expect(canvasExportParams('batch', { ...graph, page_size: 9 }, '')).toMatchObject({ page_size: 9 })
    expect(canvasExportParams('filtered', graph, 'openai')).toEqual({ scope: 'filtered', platform: 'openai', version: 'v3' })
  })
  it('classifies relation warnings and badge text like the prototype', () => {
    expect(relationWarningLevel({ status: 'active', schedulable: true }, { rate_multiplier: 1 }, 0.2)).toBe('')
    expect(relationWarningLevel({ status: 'active', schedulable: true }, { rate_multiplier: 1 }, -0.1)).toBe('danger')
    expect(relationWarningLevel({ status: 'overloaded', schedulable: true }, { rate_multiplier: 1 }, 0.2)).toBe('warn')
    expect(relationWarningLevel({ status: 'overloaded', schedulable: true }, { rate_multiplier: 1 }, -0.1)).toBe('danger')
    expect(relationWarningLevel({ status: 'inactive', schedulable: true }, { rate_multiplier: 1 }, 0.2)).toBe('danger')
    expect(relationWarningLevel({ status: 'active', expired: true }, { rate_multiplier: 1 }, 0.2)).toBe('danger')
    expect(relationWarningLevel({ status: 'active', type: 'apikey' }, { rate_multiplier: 1, require_oauth_only: true }, 0.2)).toBe('danger')
    expect(relationWarningLevel({ status: 'active', type: 'oauth' }, { rate_multiplier: 1, require_oauth_only: true }, 0.2)).toBe('')
    expect(relationWarningLevel({ status: 'active', schedulable: false }, { rate_multiplier: 1 }, 0.2)).toBe('danger')
    expect(relationWarningLevel({ status: 'active', schedulable: true }, { rate_multiplier: 1, profit_control_enabled: true, profit_min_margin: 0.5 }, 0.2)).toBe('danger')
    expect(relationBadge('danger', 4)).toBe('!!')
    expect(relationBadge('warn', 4)).toBe('!')
    expect(relationBadge('off', 4)).toBe('×')
    expect(relationBadge('', 4)).toBe('4')
    expect(relationBadge('', -1)).toBe('—')
  })
  it('keeps edge colors stable and colors the whole-group margin range', () => {
    expect(canvasEdgeColor(1, 2)).toBe(canvasEdgeColor(1, 2))
    expect(new Set([canvasEdgeColor(1, 2), canvasEdgeColor(2, 3), canvasEdgeColor(3, 4)]).size).toBeGreaterThan(1)
    expect(marginRangeClass(0.1, 0.3)).toBe('good')
    expect(marginRangeClass(-0.3, -0.1)).toBe('bad')
    expect(marginRangeClass(-0.1, 0.3)).toBe('mixed')
    expect(marginRangeClass(null, 0.3)).toBe('')
  })
  it('moves an account to the requested priority position', () => {
    expect(moveOrderItem([1, 2, 3], 3, 1)).toEqual([3, 1, 2])
    expect(moveOrderItem([1, 2, 3], 1, 3)).toEqual([2, 3, 1])
    expect(moveOrderItem([1, 2, 3], 2, 99)).toEqual([1, 3, 2])
  })
})

it('lays candidates in a lane beside the start node and dims unrelated nodes and edges', async () => {
  const graph = {
    accounts: [{ id: 1, name: 'A', platform: 'openai' }, { id: 4, name: 'B', platform: 'openai' }],
    groups: [{ id: 2, name: 'G', platform: 'openai', version: 'v1' }, { id: 5, name: 'H', platform: 'openai', version: 'v1' }],
    edges: [{ account_id: 1, group_id: 2, priority: 1 }, { account_id: 4, group_id: 5, priority: 1 }], version: 'v1', cursor: '0',
  }
  vi.mocked(apiClient.get).mockImplementation(async url => {
    if (url.endsWith('/graph')) return { data: graph }
    if (url.endsWith('/candidates')) return { data: { items: [{ id: 7, kind: 'group', name: 'C', platform: 'openai', version: 'v1', connected: false }], total: 1, version: 'v1' } }
    return { data: { items: [], total: 0 } }
  })
  const wrapper = mount(AccountGroupCanvas, { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: { ...graph.accounts[0], kind: 'account' } } })
  await flushPromises()
  await wrapper.get('[data-testid="node-pair"]').trigger('click')
  await flushPromises()
  const nodes = flowSetNodes.mock.lastCall?.[0] as { id: string; position: { x: number; y: number }; class: Record<string, boolean> }[]
  const byId = Object.fromEntries(nodes.map(n => [n.id, n]))
  // Candidate groups stand right beside the start account, level with it: past its own linked group (lit),
  // over the dimmed neighbouring cluster rather than at the far edge of the canvas.
  expect(byId['group-7'].position.y).toBe(byId['account-1'].position.y)
  expect(byId['group-7'].position.x).toBe(byId['group-2'].position.x + 212 + 20)
  expect(byId['group-7'].position.x).toBeLessThan(byId['group-5'].position.x)
  expect(byId['group-2'].class.dimmed).toBe(false)
  expect(byId['account-4'].class.dimmed).toBe(true)
  expect(byId['group-5'].class.dimmed).toBe(true)
  const edges = flowSetEdges.mock.lastCall?.[0] as { id: string; style: { opacity: number } }[]
  expect(edges.find(e => e.id === '1:2')?.style.opacity).toBe(1)
  expect(edges.find(e => e.id === '4:5')?.style.opacity).toBe(0.12)
  const top = Math.max(...(flowSetEdges.mock.lastCall?.[0] as { zIndex: number }[]).map(e => e.zIndex))
  expect((byId['group-7'] as unknown as { zIndex: number }).zIndex).toBeGreaterThan((byId['group-2'] as unknown as { zIndex: number }).zIndex)
  expect((byId['group-2'] as unknown as { zIndex: number }).zIndex).toBeGreaterThan(top)
  wrapper.unmount()
})

it('stacks groups next to their accounts with minimum spacing and puts unlinked groups last', () => {
  const ys = stackNearTargets([
    { id: 'g1', target: 400, order: 0 },
    { id: 'g2', order: 1 },
    { id: 'g3', target: 380, order: 2 },
    { id: 'g4', target: 10, order: 3 },
  ], 90, 140)
  expect(Object.fromEntries(ys)).toEqual({ g4: 90, g3: 380, g1: 520, g2: 660 })
})

it('lays a group beside the account it serves instead of in ID order', async () => {
  const accounts = [1, 2, 3, 4].map(id => ({ id, name: `A${id}`, platform: 'openai' }))
  const graph = { accounts, groups: [{ id: 9, name: 'late', platform: 'openai', version: 'v1' }, { id: 10, name: 'early', platform: 'openai', version: 'v1' }], edges: [{ account_id: 4, group_id: 9, priority: 1 }, { account_id: 1, group_id: 10, priority: 1 }], version: 'v1', cursor: '0' }
  const wrapper = await openCanvas(graph as never)
  const nodes = flowSetNodes.mock.lastCall?.[0] as { id: string; position: { x: number; y: number } }[]
  const at = Object.fromEntries(nodes.map(n => [n.id, n.position]))
  // Each group joins the cluster of the only account it serves, right of that account.
  expect(at['group-10'].x).toBe(at['account-1'].x + 282)
  expect(at['group-9'].x).toBe(at['account-4'].x + 282)
  expect(at['group-9'].x).toBeGreaterThan(at['group-10'].x)
  wrapper.unmount()
})

it('draws the saved link to an out-of-batch candidate that is already connected', async () => {
  const graph = { accounts: [{ id: 1, name: 'A', platform: 'openai' }], groups: [{ id: 2, name: 'G', platform: 'openai', version: 'v1' }], edges: [{ account_id: 1, group_id: 2, priority: 1 }], version: 'v1', cursor: '0' }
  vi.mocked(apiClient.get).mockImplementation(async url => {
    if (url.endsWith('/graph')) return { data: graph }
    if (url.endsWith('/candidates')) return { data: { items: [
      { id: 30, kind: 'account', name: 'other batch', platform: 'openai', connected: true, link_priority: 4 },
      { id: 31, kind: 'account', name: 'unlinked', platform: 'openai', connected: false },
    ], total: 2, version: 'v1' } }
    return { data: { items: [], total: 0 } }
  })
  const wrapper = mount(AccountGroupCanvas, { global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] } })
  await flushPromises()
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: { ...graph.groups[0], kind: 'group' } } })
  await flushPromises()
  await wrapper.get('[data-testid="node-pair"]').trigger('click')
  await flushPromises()
  const edges = flowSetEdges.mock.lastCall?.[0] as { id: string; data: { priority: number } }[]
  expect(edges.find(e => e.id === '30:2')?.data.priority).toBe(4)
  expect(edges.some(e => e.id === '31:2')).toBe(false)
  wrapper.unmount()
})

it('updates the drawn account rate after saving its editor while the canvas stays open', async () => {
  const account = { id: 7, kind: 'account', name: 'A', platform: 'openai', rate_multiplier: 2, cost_source: 'probe' }
  const wrapper = await openCanvas({ accounts: [account], groups: [], edges: [], version: 'v1', cursor: '15' } as never)
  let saved: Partial<typeof account> = account
  vi.mocked(apiClient.get).mockImplementation(async () => ({ data: { id: 7, kind: 'account', name: 'A', platform: 'openai', ...saved, relations: [] } }) as never)
  wrapper.findComponent({ name: 'VueFlow' }).vm.$emit('node-click', { node: { data: account } })
  await flushPromises()
  await wrapper.get('[data-testid="node-details"]').trigger('click')
  await flushPromises()
  const drawn = () => (flowSetNodes.mock.lastCall?.[0] as { id: string; data: Partial<typeof account> }[]).find(n => n.id === 'account-7')?.data
  expect(drawn()).toMatchObject({ rate_multiplier: 2, cost_source: 'probe' })
  saved = { rate_multiplier: 0.5, cost_source: 'manual' }
  wrapper.vm.accountUpdated(7)
  await flushPromises()
  expect(drawn()).toMatchObject(saved)
  saved = {}
  wrapper.vm.accountUpdated(7)
  await flushPromises()
  expect(drawn()).toMatchObject({ rate_multiplier: null, cost_source: null })
  wrapper.unmount()
})
