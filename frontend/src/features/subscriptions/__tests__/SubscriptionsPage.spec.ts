import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import SubscriptionsPage from '../presentation/pages/SubscriptionsPage.vue'
import subscriptions from '../data/datasources/subscriptionsDatasource'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/core/networks/client', () => ({ apiClient: { get } }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({}) }))
vi.mock('vue-router', () => ({ useRouter: () => ({}) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/common/widgets/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))

describe('user subscriptions', () => {
  it.each([
    ['/subscriptions/active', subscriptions.getActiveSubscriptions],
    ['/subscriptions/progress', subscriptions.getSubscriptionsProgress],
    ['/subscriptions/summary', subscriptions.getSubscriptionSummary],
    ['/subscriptions/42/progress', () => subscriptions.getSubscriptionProgress(42)],
  ] as const)('reads the existing %s contract', async (path, fetch) => {
    const data = { sample: path }
    get.mockResolvedValueOnce({ data })
    expect(await fetch()).toBe(data)
    expect(get).toHaveBeenLastCalledWith(path)
  })

  it('loads the current user plans and renders quota windows and uncapped plans', async () => {
    get.mockResolvedValueOnce({ data: [
      { id: 1, group_id: 8, status: 'active', daily_usage_usd: 2, weekly_usage_usd: 3, monthly_usage_usd: 4,
        group: { name: 'Limited', platform: 'openai', daily_limit_usd: 10, weekly_limit_usd: 20, monthly_limit_usd: 30 } },
      { id: 2, group_id: 9, status: 'expired', group: { name: 'Uncapped', platform: 'anthropic' } },
    ] })
    const wrapper = mount(SubscriptionsPage, { global: { stubs: { Icon: true } } })
    await flushPromises()
    expect(get).toHaveBeenLastCalledWith('/subscriptions')
    const text = wrapper.text()
    for (const value of ['Limited', 'Uncapped', '$2.00 / $10.00', '$3.00 / $20.00', '$4.00 / $30.00', 'userSubscriptions.unlimited']) {
      expect(text).toContain(value)
    }
    wrapper.unmount()
  })
})
