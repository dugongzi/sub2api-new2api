import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import PlatformUsageBreakdown from '../presentation/widgets/PlatformUsageBreakdown.vue'
import PlatformCostCell from '../presentation/widgets/PlatformCostCell.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('shows provider names, an unregistered ID and the unattributed costs', () => {
  const platforms = ['grok', 'kimi', 'zhipu', 'deepseek', 'minimax', 'future']
  const wrapper = mount(PlatformUsageBreakdown, { props: {
    today: 7, total: 14, byPlatform: platforms.map(platform => ({ platform, today_actual_cost: 1, total_actual_cost: 2 })),
  }, global: { stubs: { Icon: true } } })
  expect(wrapper.findAll('span.capitalize').map(label => label.text())).toEqual([
    'Grok', 'Kimi', 'Zhipu GLM', 'DeepSeek', 'MiniMax', 'future', 'admin.users.platformOther',
  ])
  expect(wrapper.findAll('span.font-mono').at(-1)?.text()).toContain('$1.0000 / $2.0000')
})

it('distinguishes missing platform costs from zero expenditure', async () => {
  const wrapper = mount(PlatformCostCell)
  expect(wrapper.text()).toBe('—')
  await wrapper.setProps({ usage: { platform: 'openai', today_actual_cost: 0, total_actual_cost: 1.5 } })
  expect(wrapper.text()).toContain('$0.0000')
  expect(wrapper.text()).toContain('$1.5000')
})
