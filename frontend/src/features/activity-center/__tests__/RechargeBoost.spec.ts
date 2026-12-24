import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { describe, it, expect, vi } from 'vitest'
import RechargeBoost from '../presentation/widgets/RechargeBoost.vue'
import type { UserActivityCampaign } from '@/types'
vi.mock('../data/datasources/activityCenterDatasource', () => ({default:{list:vi.fn()}}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key:string, data?:unknown) => key + JSON.stringify(data || {}) }) }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ cachedPublicSettings: {} }) }))
const campaign = (available = 2) => ({
  type:'inflate', config_json:JSON.stringify({inflate:{min_value:'1',max_value:'1000',min_inflate_pct:'1',max_inflate_pct:'5',priority:1,quota:{step:'100',grant:1,codes:true,online:true,bonus_cap:'3'}}}),
  recharge:{eligible:true,inflation:{available,remaining:'50'}}
} as UserActivityCampaign)
describe('RechargeBoost', () => {
  it('shows capped preview and emits opt out', async () => {
    setActivePinia(createPinia())
    const wrapper = mount(RechargeBoost, {props:{campaign:campaign(),online:true,amount:100,base:120,modelValue:true}})
    await flushPromises()
    expect(wrapper.text()).toContain('"low":121,"high":123')
    await wrapper.get('input').setValue(false)
    expect(wrapper.emitted('update:modelValue')).toEqual([[false]])
  })
  it('normalizes online principal before comparing recharge boundaries', () => {
    const item = campaign()
    const config = JSON.parse(item.config_json)
    config.inflate.min_value = '100.01'
    config.inflate.max_value = '100.01'
    item.config_json = JSON.stringify(config)
    const wrapper = mount(RechargeBoost, {props:{campaign:item,online:true,amount:120.02-20.01,base:120.02,modelValue:true}})
    expect(wrapper.find('input').exists()).toBe(true)
    expect(wrapper.text()).toContain('"low":121.0201,"high":123.02')
  })
  it('never offers to spend unavailable boosts', () => {
    const wrapper = mount(RechargeBoost,{props:{campaign:campaign(0),online:true,amount:100}})
    expect(wrapper.find('input').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('quota.preview')
  })
})
