import { flushPromises, mount } from '@vue/test-utils'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import InflationReport from '../presentation/widgets/InflationReport.vue'
const api = vi.hoisted(() => ({ report:vi.fn(), history:vi.fn(), adjust:vi.fn() }))
vi.mock('../data/datasources/inflation', () => api)
vi.mock('vue-i18n', () => ({useI18n:()=>({t:(key:string)=>key})}))
describe('InflationReport', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.report.mockResolvedValue([{user_id:8,email:'test@example.com',available:3,earned:4,used:1}])
    api.history.mockResolvedValue([])
    api.adjust.mockResolvedValue({})
  })
  const render = () => mount(InflationReport,{props:{id:1},global:{stubs:{BaseDialog:{template:'<section><slot /></section>'}}}})
  it('loads rows, saves reasoned manual adjustments, opens history',async()=>{
    const wrapper = render()
    await flushPromises()
    expect(wrapper.text()).toContain('test@example.com')
    await wrapper.get('input[type=checkbox]').setValue(true)
    await wrapper.get('input[type=number]').setValue(2)
    await wrapper.get('input[required][placeholder]').setValue('Support correction')
    await wrapper.findAll('form')[1]!.trigger('submit')
    await flushPromises()
    expect(api.adjust).toHaveBeenCalledWith(1,[8],'0',2,'Support correction',false)
    const link = wrapper.findAll('button').find(b=>b.text()==='test@example.com')!
    await link.trigger('click')
    await flushPromises()
    expect(api.history).toHaveBeenCalledWith(1,8,0,expect.any(AbortSignal))
  })
  it('renders errors and retries',async()=>{
    api.report.mockRejectedValueOnce(new Error('Unavailable'))
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('Unavailable')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.text()).toContain('test@example.com')
  })
})
