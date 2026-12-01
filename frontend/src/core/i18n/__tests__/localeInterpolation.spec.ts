import { describe, expect, it } from 'vitest'
import { getLocaleScopesForRoute, i18n, loadLocaleMessages } from '@/core/i18n'

const cases = [
  ['/admin/accounts', 'admin.accounts.testPrompt', 'prompt'],
  ['/admin/accounts', 'admin.accounts.sendingTestMessage', 'prompt'],
  ['/admin/accounts', 'admin.accounts.imagePreviewAlt', 'index'],
  ['/admin/accounts', 'admin.accounts.errorPrefix', 'message'],
  ['/admin/accounts', 'admin.accounts.testHttpError', 'status'],
  ['/admin/proxies', 'admin.proxies.accountsTitle', 'name'],
  ['/admin/channels/monitor', 'admin.channelMonitor.columns.latency', 'unit'],
  ['/monitor', 'channelStatus.columns.latency', 'unit'],
  ['/monitor', 'channelStatus.detailColumns.latestLatency', 'unit'],
  ['/monitor', 'channelStatus.detailColumns.avgLatency7d', 'unit'],
] as const

describe('runtime copy retains values supplied by the page', () => {
  it.each(['en', 'zh'] as const)('renders named arguments in %s without falling back', async (locale) => {
    for (const [route, key, param] of cases) {
      await loadLocaleMessages(locale, getLocaleScopesForRoute(route))
      expect(i18n.global.te(key, locale), `${locale} ${key}`).toBe(true)
      const value = `sample-${param}`
      expect(i18n.global.t(key, { [param]: value }, { locale }), key).toContain(value)
    }
  })
})
