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
    const wrapper = mount(EndpointDistributionChart, { props: { showAccountCost: true, endpointStats: [row] } })
    expect(wrapper.findAll('th')).toHaveLength(5)
    await wrapper.setProps({ endpointStats: [row, { ...row, endpoint: '/v1/responses', account_cost: 0 }] })
    expect(wrapper.findAll('th')).toHaveLength(6)
    expect(wrapper.findAll('tbody tr')[0].text()).toContain('—')
    expect(wrapper.findAll('tbody tr')[1].text()).toContain('$0.0000')
  })

  it('uses the selected source for the cost column without changing the billed amount', async () => {
    const wrapper = mount(EndpointDistributionChart, { props: {
      showAccountCost: true,
      endpointStats: [{ ...row, account_cost: 7 }],
      upstreamEndpointStats: [{ ...row, account_cost: 0 }],
      endpointPathStats: [row],
    } })
    const costs = () => wrapper.findAll('tbody tr:first-child td').slice(3).map(cell => cell.text())
    expect(costs()).toEqual(['$3.00', '$7.00', '$4.00'])
    await wrapper.setProps({ source: 'upstream' })
    expect(costs()).toEqual(['$3.00', '$0.0000', '$4.00'])
    await wrapper.setProps({ source: 'path' })
    expect(costs()).toEqual(['$3.00', '$4.00'])
    await wrapper.setProps({ endpointPathStats: [{ ...row, account_cost: 2 }] })
    expect(costs()).toEqual(['$3.00', '$2.00', '$4.00'])
  })

  it('requires explicit opt-in for endpoint and expanded user account costs', async () => {
    const wrapper = mount(EndpointDistributionChart, { props: { endpointStats: [{ ...row, account_cost: 7 }] } })
    await wrapper.get('tbody tr').trigger('click')
    await flushPromises()
    expect(wrapper.get('td[colspan]').attributes('colspan')).toBe('5')
    expect(wrapper.text()).not.toContain('$7.00')
    expect(wrapper.text()).not.toContain('$8.00')
    await wrapper.setProps({ showAccountCost: true })
    expect(wrapper.get('td[colspan]').attributes('colspan')).toBe('6')
    expect(wrapper.text()).toContain('$7.00')
    expect(wrapper.text()).toContain('$8.00')
  })
})
