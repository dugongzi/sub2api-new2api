import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useCanvasChanges } from '../presentation/composables/useCanvasChanges'
import { canvasApi } from '../data/datasources/accountGroupCanvas'
vi.mock('../data/datasources/accountGroupCanvas', () => ({ canvasApi: { save: vi.fn(), members: vi.fn() } }))
const state = () => useCanvasChanges(key => key)
beforeEach(() => vi.resetAllMocks())
describe('canvas transactions', () => {
  it('retains the frozen draft on conflict and requires explicit reconciliation', async () => {
    const draft = state()
    draft.stage('add', 9, 4, 'v1')
    draft.orders.value[4] = [9, 8]
    vi.mocked(canvasApi.save).mockRejectedValueOnce({ status: 409 })
    await expect(draft.save()).rejects.toEqual({ status: 409 })
    expect(draft.operations.value).toHaveLength(2)
    expect(await draft.save()).toBe(false)
    draft.accept(4, [8, 9, 7], 'v2')
    await draft.save()
    expect(canvasApi.save).toHaveBeenLastCalledWith({ 4: 'v2' }, [{ type: 'reorder', group_id: 4, account_ids: [9, 8, 7] }])
    expect(draft.operations.value).toHaveLength(0)
  })
  it('rejects partial and mixed-version member pages', async () => {
    const draft = state()
    const first = { items: [{ account_id: 1, name: 'A', priority: 1 }], version: 'v1', total: 2 }
    vi.mocked(canvasApi.members).mockResolvedValueOnce(first)
    await expect(draft.readMembers(4)).rejects.toThrow('incomplete')
    vi.mocked(canvasApi.members).mockResolvedValueOnce({ ...first, next_cursor: 'p2' }).mockResolvedValueOnce({ ...first, version: 'v2' })
    await expect(draft.readMembers(4)).rejects.toThrow('incomplete')
    expect(canvasApi.members).toHaveBeenLastCalledWith(4, 'p2')
  })
  it('freezes changes during save and blocks blind retry after a lost response', async () => {
    const draft = state()
    draft.stage('remove', 1, 2, 'v1')
    vi.mocked(canvasApi.save).mockRejectedValueOnce({ status: 0 })
    const pending = draft.save()
    draft.stage('add', 3, 2, 'v1')
    expect(await draft.save()).toBe(false)
    await expect(pending).rejects.toEqual({ status: 0 })
    expect(draft.conflicts.value).toEqual([2])
    expect(draft.operations.value).toHaveLength(1)
  })
})
