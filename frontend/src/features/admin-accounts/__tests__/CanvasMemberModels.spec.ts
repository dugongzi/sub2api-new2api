import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CanvasMemberModels from '../presentation/widgets/CanvasMemberModels.vue'

const { getAvailableModelsMock } = vi.hoisted(() => ({ getAvailableModelsMock: vi.fn() }))
vi.mock('@/features/admin-accounts/data/datasources/adminAccountQueries', () => ({ getAvailableModels: getAvailableModelsMock }))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const model = (id: string) => ({ id, type: 'model', display_name: id, created_at: '' })

describe('CanvasMemberModels', () => {
  beforeEach(() => getAvailableModelsMock.mockReset())

  it('lists the account models as checkboxes and emits the ticked ones in list order', async () => {
    getAvailableModelsMock.mockResolvedValue([model('gpt-5.5'), model('gpt-4.1'), model('o3')])
    const wrapper = mount(CanvasMemberModels, { props: { accountId: 7, models: ['o3'] } })
    await flushPromises()
    expect(getAvailableModelsMock).toHaveBeenCalledWith(7)
    const boxes = wrapper.findAll('input[type="checkbox"]')
    expect(boxes).toHaveLength(3)
    expect(boxes.map(box => (box.element as HTMLInputElement).checked)).toEqual([false, false, true])
    await boxes[0].setValue(true)
    expect(wrapper.emitted('change')?.at(-1)).toEqual([['gpt-5.5', 'o3']])
    await wrapper.findAll('button.mm-link')[1].trigger('click')
    expect(wrapper.emitted('change')?.at(-1)).toEqual([[]])
  })

  it('keeps saved entries the account no longer offers visible so they are not dropped', async () => {
    getAvailableModelsMock.mockResolvedValue([model('gpt-5.5')])
    const wrapper = mount(CanvasMemberModels, { props: { accountId: 8, models: ['claude-*'] } })
    await flushPromises()
    expect(wrapper.findAll('.mm-item.extra')).toHaveLength(1)
    expect(wrapper.text()).toContain('claude-*')
  })

  it('resets a refused tick and offers no editing on a pending edge', async () => {
    getAvailableModelsMock.mockResolvedValue([model('gpt-5.5')])
    const locked = mount(CanvasMemberModels, { props: { accountId: 9, models: [], disabled: true } })
    await flushPromises()
    const box = locked.find('input[type="checkbox"]')
    expect((box.element as HTMLInputElement).disabled).toBe(true)
    const pending = mount(CanvasMemberModels, { props: { accountId: 9, models: [], pending: true } })
    await flushPromises()
    expect(pending.findAll('input[type="checkbox"]')).toHaveLength(0)
    expect(pending.text()).toContain('memberModelsPending')
  })

  it('shows a retry after a failed load', async () => {
    getAvailableModelsMock.mockRejectedValueOnce(new Error('boom')).mockResolvedValueOnce([model('o3')])
    const wrapper = mount(CanvasMemberModels, { props: { accountId: 10, models: [] } })
    await flushPromises()
    expect(wrapper.text()).toContain('memberModelsError')
    await wrapper.find('button.mm-link').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('input[type="checkbox"]')).toHaveLength(1)
  })
})
