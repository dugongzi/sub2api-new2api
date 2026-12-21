import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import type { ModelPlazaGroup, PlazaHealthSnapshot } from '../data/datasources/modelPlazaDatasource'
import PlazaQuickConnectDrawer from '../presentation/widgets/PlazaQuickConnectDrawer.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({}) }))
vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ isAuthenticated: true }) }))

it('offers only accessible healthy pay-as-you-go groups when switching', async () => {
  const allGroups = [1, 2, 3].map(id => ({
    id,
    name: `offer-${id}`,
    platform: 'openai',
    rate_multiplier: 1,
    subscription_type: id === 2 ? 'subscription' : 'standard',
    models: [{ name: 'test-model' }]
  })) as ModelPlazaGroup[]
  const health = {
    groups: Object.fromEntries(allGroups.map(({ id }) => [
      id, { models: { 'test-model': { status: id === 1 ? 'degraded' : 'healthy', p50_ttft_ms: 1 } } }
    ]))
  } as PlazaHealthSnapshot
  const wrapper = mount(PlazaQuickConnectDrawer, {
    props: { show: true, group: allGroups[0], allGroups, health },
    global: { stubs: { teleport: true, RouterLink: true, Icon: true, PlazaHealthBadge: true } }
  })
  const alert = wrapper.get('[data-testid="plaza-quick-connect-health-alert"]')
  expect(alert.text()).not.toContain('offer-2')
  expect(alert.text()).toContain('offer-3')
  await alert.get('button').trigger('click')
  expect(wrapper.emitted('switchGroup')?.[0]).toEqual([allGroups[2], allGroups[2].models[0]])
  wrapper.unmount()
})
