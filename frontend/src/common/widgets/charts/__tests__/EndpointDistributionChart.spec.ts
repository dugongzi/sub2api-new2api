import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import EndpointDistributionChart from '../EndpointDistributionChart.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('vue-chartjs', () => ({ Doughnut: { template: '<div />' } }))
vi.mock('@/features/admin-dashboard/data/datasources/adminDashboardDatasource', () => ({
  getUserBreakdown: async () => ({ users: [{ user_id: 1, email: 'user@example.test', requests: 2, total_tokens: 5, actual_cost: 3, account_cost: 8, cost: 4 }] }),
}))

const row = { endpoint: '/v1/messages', requests: 2, total_tokens: 5, actual_cost: 3, cost: 4 }

describe('endpoint account cost', () => {
  it('distinguishes an absent cost from zero when endpoint responses differ', async () => {
    const wrapper = mount(EndpointDistributionChart, { props: { endpointStats: [row] } })
    expect(wrapper.findAll('th')).toHaveLength(5)
    await wrapper.setProps({ endpointStats: [row, { ...row, endpoint: '/v1/responses', account_cost: 0 }] })
    expect(wrapper.findAll('th')).toHaveLength(6)
    expect(wrapper.findAll('tbody tr')[0].text()).toContain('—')
    expect(wrapper.findAll('tbody tr')[1].text()).toContain('$0.0000')
  })

  it('applies the visibility flag to endpoint costs and the expanded users', async () => {
    const wrapper = mount(EndpointDistributionChart, { props: { endpointStats: [{ ...row, account_cost: 7 }] } })
    await wrapper.get('tbody tr').trigger('click')
    await flushPromises()
    expect(wrapper.get('td[colspan]').attributes('colspan')).toBe('6')
    expect(wrapper.text()).toContain('$7.00')
    expect(wrapper.text()).toContain('$8.00')
    await wrapper.setProps({ showAccountCost: false })
    expect(wrapper.get('td[colspan]').attributes('colspan')).toBe('5')
    expect(wrapper.text()).not.toContain('$7.00')
    expect(wrapper.text()).not.toContain('$8.00')
  })
})
