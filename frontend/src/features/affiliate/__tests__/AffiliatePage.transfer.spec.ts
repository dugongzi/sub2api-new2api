import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import AffiliatePage from '../presentation/pages/AffiliatePage.vue'
import { apiClient } from '@/core/networks/client'

const { refreshUser, showSuccess, showError } = vi.hoisted(() => ({
  refreshUser: vi.fn().mockResolvedValue(undefined), showSuccess: vi.fn(), showError: vi.fn(),
}))
vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ refreshUser }) }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showSuccess, showError }) }))
vi.mock('vue-i18n', async importOriginal => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))

const originalAdapter = apiClient.defaults.adapter
afterEach(() => { apiClient.defaults.adapter = originalAdapter })

it('submits once through the affiliate datasource and reloads the quota and current balance', async () => {
  const calls: string[] = []
  let finish!: () => void
  const pending = new Promise<void>(resolve => { finish = resolve })
  let quota = 6
  apiClient.defaults.adapter = async config => {
    const route = `${config.method} ${config.url}`
    calls.push(route)
    let data
    if (route === 'get /user/aff') {
      data = { aff_code: 'LOCAL', aff_count: 0, aff_quota: quota, aff_frozen_quota: 0, aff_history_quota: 6,
        effective_rebate_rate_percent: 10, invitees: [] }
    } else if (route === 'post /user/aff/transfer') {
      await pending
      quota = 0
      data = { transferred_quota: 6, balance: 10 }
    } else { throw new Error(`Unexpected request: ${route}`) }
    return { config, status: 200, statusText: 'OK', headers: {}, data: { code: 0, message: 'ok', data } }
  }
  const wrapper = mount(AffiliatePage, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, Icon: true } } })
  try {
    await flushPromises()
    const button = wrapper.findAll('button').find(b => b.text() === 'affiliate.transfer.button')!
    await button.trigger('click')
    await button.trigger('click')
    expect(button.attributes('disabled')).toBeDefined()
    finish()
    await flushPromises()
    expect(calls).toEqual(['get /user/aff', 'post /user/aff/transfer', 'get /user/aff'])
    expect(refreshUser).toHaveBeenCalledOnce()
    expect(showSuccess).toHaveBeenCalledOnce()
    expect(showError).not.toHaveBeenCalled()
    expect(button.attributes('disabled')).toBeDefined()
  } finally { finish(); wrapper.unmount() }
})
