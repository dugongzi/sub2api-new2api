import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import type { UserSubscription } from '@/types'
import SubscriptionQuotaBars from '@/common/widgets/data/SubscriptionQuotaBars.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('uses public subscription labels in tables before admin locales load', () => {
  const subscription = {
    group: { daily_limit_usd: 10, weekly_limit_usd: 20, monthly_limit_usd: 30 },
    daily_window_start: '2020-01-01T00:00:00Z',
    daily_usage_usd: 0, weekly_usage_usd: 0, monthly_usage_usd: 0
  } as UserSubscription
  const wrapper = mount(SubscriptionQuotaBars, { props: { subscription, variant: 'table' } })
  for (const key of ['daily', 'weekly', 'monthly', 'windowNotActive']) {
    expect(wrapper.text()).toContain(`userSubscriptions.${key}`)
  }
  expect(wrapper.text()).not.toContain('admin.subscriptions')
  wrapper.unmount()
})
