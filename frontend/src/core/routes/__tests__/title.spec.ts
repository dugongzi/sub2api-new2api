import { describe, expect, it } from 'vitest'
import { i18n, loadLocaleMessages } from '@/core/i18n'
import { resolveRouteMetaKeys, resolveDocumentTitle, resolveRouteDocumentTitle } from '@/core/routes/title'

describe('resolveDocumentTitle', () => {
  it('路由存在标题时，使用“路由标题 - 站点名”格式', () => {
    expect(resolveDocumentTitle('Usage Records', 'My Site')).toBe('Usage Records - My Site')
  })

  it('路由无标题时，回退到站点名', () => {
    expect(resolveDocumentTitle(undefined, 'My Site')).toBe('My Site')
  })

  it('站点名为空时，回退默认站点名', () => {
    expect(resolveDocumentTitle('Dashboard', '')).toBe('Dashboard - Sub2API')
    expect(resolveDocumentTitle(undefined, '   ')).toBe('Sub2API')
  })

  it('站点名变更时仅影响后续路由标题计算', () => {
    const before = resolveDocumentTitle('Admin Dashboard', 'Alpha')
    const after = resolveDocumentTitle('Admin Dashboard', 'Beta')

    expect(before).toBe('Admin Dashboard - Alpha')
    expect(after).toBe('Admin Dashboard - Beta')
  })
})

describe('resolveRouteDocumentTitle', () => {
  it('自定义页面菜单加载后，使用菜单名称作为标题', () => {
    const route = {
      name: 'CustomPage',
      params: { id: 'scheduler' },
      meta: {
        title: 'Custom Page'
      }
    }

    expect(resolveRouteDocumentTitle(route, 'EzouAPI')).toBe('Custom Page - EzouAPI')
    expect(resolveRouteDocumentTitle(route, 'EzouAPI', [
      {
        id: 'scheduler',
        label: '账号调度器',
        icon_svg: '',
        url: 'https://example.com',
        visibility: 'admin',
        sort_order: 0
      }
    ])).toBe('账号调度器 - EzouAPI')
  })
})

describe('purchase route billing mode', () => {
  it.each([
    ['en', 'recharge_only', 'Recharge', 'Recharge your account balance'],
    ['zh', 'subscription_only', '订阅', '购买订阅套餐'],
    ['en', 'recharge_and_subscription', 'Recharge / Subscription', 'Recharge balance or purchase subscription via the embedded page'],
  ] as const)('resolves the %s title and header description for %s', async (locale, billingMode, title, description) => {
    const route = { name: 'PurchaseSubscription', params: {}, meta: { titleKey: 'nav.buySubscription', descriptionKey: 'purchase.description' } }
    await loadLocaleMessages(locale, ['base', 'user'])
    const previous = i18n.global.locale.value
    try {
      i18n.global.locale.value = locale
      expect(resolveRouteDocumentTitle(route, 'Site', [], { billingMode })).toBe(`${title} - Site`)
      expect(i18n.global.t(resolveRouteMetaKeys(route, { billingMode }).descriptionKey!)).toBe(description)
    } finally {
      i18n.global.locale.value = previous
    }
  })
})
