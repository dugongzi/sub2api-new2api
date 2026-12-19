import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { apiClient } from '@/core/networks/client'
import SettingsPage from '@/features/admin-settings/presentation/pages/SettingsPage.vue'
import type { UpdateSettingsRequest } from '@/features/admin-settings/data/dtos/systemSettingsDtos'

vi.mock('vue-router', async importOriginal => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => ({ query: {} }),
  useRouter: () => ({ replace: vi.fn() }),
}))

const payment = { payment_enabled: false, payment_balance_recharge_multiplier: 1.5 }
let saved: UpdateSettingsRequest
const reads = vi.fn()
const writes = vi.fn()

beforeEach(() => {
  reads.mockClear()
  writes.mockClear()
  saved = { ...payment, backend_mode_enabled: false }
  vi.spyOn(apiClient, 'get').mockImplementation(async url => {
    if (url === '/admin/settings') {
      reads()
      return { data: { ...saved } }
    }
    return { data: [] }
  })
  vi.spyOn(apiClient, 'put').mockImplementation(async (url, payload) => {
    if (url === '/admin/settings') {
      writes(payload)
      saved = { ...saved, ...payload }
      return { data: { ...saved } }
    }
    return { data: {} }
  })
})
afterEach(() => vi.restoreAllMocks())

async function openPage() {
  const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })
  const wrapper = mount(SettingsPage, {
    shallow: true,
    global: {
      plugins: [createPinia(), i18n],
      stubs: { AppLayout: { template: '<main><slot /></main>' }, SettingsSectionLayout: { template: "<div><slot /><slot name='footer' /></div>" }, SettingsGeneralTab: false, SettingsSiteBillingMode: false },
    },
  })
  await flushPromises()
  return {
    wrapper, i18n,
    checked: () => wrapper.get<HTMLInputElement>('input[name="site-billing-mode"]:checked').element.value,
    choose: (mode: string) => wrapper.get(`input[value="${mode}"]`).setValue(true),
    save: async () => {
      await wrapper.get('form').trigger('submit')
      await flushPromises()
    },
  }
}

describe('general settings site billing mode', () => {
  it.each([
    ['recharge_only', false, false],
    ['subscription_only', true, true],
    ['recharge_and_subscription', true, false],
  ] as const)('saves and reloads %s through the settings form', async (mode, subscription, balanceDisabled) => {
    if (mode === 'recharge_and_subscription') saved.payment_balance_disabled = true
    const page = await openPage()
    expect(page.checked()).toBe(mode === 'recharge_and_subscription' ? 'subscription_only' : 'recharge_and_subscription')
    expect(page.wrapper.findAll('input[name="site-billing-mode"]')).toHaveLength(3)
    await page.choose(mode)
    await page.save()
    expect(writes).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({
      subscription_enabled: subscription, payment_balance_disabled: balanceDisabled, ...payment,
    }))
    page.wrapper.unmount()
    const readCount = reads.mock.calls.length
    const reopened = await openPage()
    expect(reads.mock.calls.length).toBeGreaterThan(readCount)
    expect(reopened.checked()).toBe(mode)
    reopened.wrapper.unmount()
  })

  it('preserves a legacy both-off configuration on normal save and applies an explicit re-selection', async () => {
    Object.assign(saved, { subscription_enabled: false, payment_balance_disabled: true })
    const page = await openPage()
    expect(page.checked()).toBe('recharge_only')
    expect(page.wrapper.get('#billing-mode-hint').text()).toContain('Both purchase options are currently disabled')
    await page.save()
    expect(writes).toHaveBeenLastCalledWith(expect.objectContaining({ subscription_enabled: false, payment_balance_disabled: true }))
    await page.wrapper.get('input[value="recharge_only"]').trigger('click')
    await page.save()
    expect(writes).toHaveBeenLastCalledWith(expect.objectContaining({ subscription_enabled: false, payment_balance_disabled: false }))
    page.wrapper.unmount()
  })

  it.each([
    {
      locale: 'en', title: 'Site billing mode', label: 'Purchase options', defaultText: 'The default is Recharge & subscription',
      options: ['Recharge & subscription', 'Recharge only', 'Subscription only'],
      hints: ['both balance top-ups and subscription plans', 'Existing subscriptions and subscription redeem codes', 'other balance credits still work'],
    },
    {
      locale: 'zh', title: '站点计费模式', label: '购买方式', defaultText: '默认提供「充值和订阅」',
      options: ['充值和订阅', '仅充值', '仅订阅'],
      hints: ['余额充值和订阅套餐', '已有订阅照常计费，订阅兑换码仍可使用', '兑换码、返利等余额入账仍可使用'],
    },
  ])('shows the default and associates the group with both help texts in $locale', async copy => {
    const page = await openPage()
    page.i18n.global.locale.value = copy.locale
    await nextTick()
    const group = page.wrapper.get('fieldset')
    expect(group.element.closest('section')?.querySelector('h3')?.textContent).toBe(copy.title)
    expect(group.get('legend').text()).toBe(copy.label)
    expect(group.attributes('aria-describedby')?.split(/\s+/)).toEqual(['billing-mode-description', 'billing-mode-hint'])
    const description = page.wrapper.get('#billing-mode-description')
    const hint = group.get('#billing-mode-hint')
    expect(description.isVisible()).toBe(true)
    expect(hint.attributes('aria-live')).toBe('polite')
    const radios = group.findAll<HTMLInputElement>('input[type="radio"]')
    expect(radios.map(radio => radio.element.labels?.[0]?.textContent?.trim())).toEqual(copy.options)
    expect(radios[0].element.checked).toBe(true)
    for (const [index, radio] of radios.entries()) {
      await radio.setValue(true)
      expect(description.text()).toContain(copy.defaultText)
      expect(hint.text()).toContain(copy.hints[index])
    }
    page.wrapper.unmount()
  })
})
