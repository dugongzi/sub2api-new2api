import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import type { Account } from '@/types'
import CNProviderUsageCell from '../presentation/widgets/CNProviderUsageCell.vue'

const { queryQuota, queryBalance } = vi.hoisted(() => ({
  queryQuota: vi.fn(),
  queryBalance: vi.fn(),
}))

vi.mock('../data/datasources/cnProviderDatasource', () => ({
  queryCNProviderQuota: queryQuota,
  queryCNProviderBalance: queryBalance,
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const account = (overrides: Partial<Account>): Account => ({
  id: 1,
  name: 'provider',
  platform: 'kimi',
  type: 'apikey',
  credentials: { account_mode: 'coding' },
  ...overrides,
  extra: {
    [`${overrides.platform || 'kimi'}_usage_updated_at`]: new Date().toISOString(),
    [`${overrides.platform || 'kimi'}_5h_used_percent`]: 0,
    ...overrides.extra,
  },
} as Account)

const mountCell = (value: Account) => mount(CNProviderUsageCell, {
  props: { account: value },
  global: {
    stubs: {
      Icon: true,
      UsageProgressBar: {
        props: ['label', 'utilization', 'resetsAt'],
        template: '<div data-test="quota-tier">{{ label }}:{{ utilization }}:{{ resetsAt }}</div>',
      },
    },
  },
})

describe('CNProviderUsageCell', () => {
  beforeEach(() => {
    queryQuota.mockReset()
    queryBalance.mockReset()
  })

  it.each(['missing', 'invalid', 'expired'] as const)('queries a %s snapshot once across mounts', async kind => {
    const id = { missing: 101, invalid: 102, expired: 103 }[kind]
    const row = account({ id, extra: { kimi_usage_updated_at: kind === 'invalid' ? 'unknown' :
      new Date(Date.now() - 16 * 60_000).toISOString() } })
    if (kind === 'missing') row.extra = {}
    queryQuota.mockResolvedValue({ success: false, error: 'temporarily unavailable' })
    const first = mountCell(row)
    await flushPromises()
    expect(first.text()).toContain('temporarily unavailable')
    first.unmount()
    const next = mountCell(row)
    await flushPromises()
    expect(queryQuota).toHaveBeenCalledTimes(1)
    await next.get('button').trigger('click')
    expect(queryQuota).toHaveBeenCalledTimes(2)
    expect(queryBalance).not.toHaveBeenCalled()
  })

  it('resumes auto probing after five minutes and scopes the throttle to the account', async () => {
    vi.useFakeTimers()
    try {
      const row = account({ id: 104 })
      row.extra = {}
      queryQuota.mockResolvedValue({ success: true, tiers: [] })
      const wrapper = mountCell(row)
      await wrapper.setProps({ account: { ...row, id: 105 } })
      expect(queryQuota.mock.calls).toEqual([[104], [105]])
      wrapper.unmount()
      vi.advanceTimersByTime(5 * 60_000)
      mountCell(row)
      expect(queryQuota.mock.calls).toEqual([[104], [105], [104]])
    } finally {
      vi.useRealTimers()
    }
  })

  it.each(['command_code', 'cline'] as const)('skips the official %s probe on custom relays', platform => {
    const wrapper = mountCell(account({ platform, credentials: { base_url: 'https://example.test/relay' } }))
    expect(wrapper.find('button').exists()).toBe(false)
    expect(queryQuota).not.toHaveBeenCalled()
    expect(queryBalance).not.toHaveBeenCalled()
  })

  it('treats exactly fifteen minutes as fresh and older snapshots as stale', async () => {
    vi.useFakeTimers()
    try {
      const now = Date.now()
      vi.setSystemTime(now)
      const row = account({ id: 106, extra: { kimi_usage_updated_at: new Date(now - 15 * 60_000).toISOString() } })
      mountCell(row).unmount()
      expect(queryQuota).not.toHaveBeenCalled()
      vi.advanceTimersByTime(1)
      queryQuota.mockResolvedValue({ success: true, tiers: [] })
      mountCell(row)
      await flushPromises()
      expect(queryQuota.mock.calls).toEqual([[106]])
    } finally {
      vi.useRealTimers()
    }
  })

  it('uses the automatic quota response for all windows and the included balance', async () => {
    const row = account({ id: 107, platform: 'command_code' })
    row.extra = { command_code_usage_updated_at: new Date().toISOString() }
    const reset = '2026-12-03T10:00:00Z'
    queryQuota.mockResolvedValue({ success: true, tiers: [
      { window: '5h', used_percent: 0, reset_at: reset },
      { window: 'weekly', used_percent: 55 }, { window: 'monthly', used_percent: 100 },
    ], balance: { success: true, balance: 4, currency: 'USD' } })
    const wrapper = mountCell(row)
    await flushPromises()
    expect(wrapper.findAll('[data-test="quota-tier"]').map(tier => tier.text())).toEqual([
      `admin.accounts.cnProvider.window.5h:0:${reset}`,
      'admin.accounts.cnProvider.window.weekly:55:', 'admin.accounts.cnProvider.window.monthly:100:',
    ])
    expect(wrapper.text()).toContain('USD 4.00')
    expect(queryQuota.mock.calls).toEqual([[107]])
    expect(queryBalance).not.toHaveBeenCalled()
  })

  it.each([
    ['command_code', undefined, false], ['command_code', 'chat_completions', true],
    ['cline', undefined, true], ['cline', 'adaptive', false],
  ] as const)('resolves %s account API with protocol %s', (platform, api_protocol, visible) => {
    const wrapper = mountCell(account({ platform, credentials: {
      api_protocol, api_base_urls: { chat_completions: 'https://relay.example.test/v1' },
    } }))
    expect(wrapper.find('button').exists()).toBe(visible)
  })

  it.each(['command_code', 'cline'] as const)('requires an API key and HTTPS for %s', async platform => {
    const row = account({ platform, type: 'oauth' })
    const wrapper = mountCell(row)
    expect(wrapper.find('button').exists()).toBe(false)
    const host = platform === 'cline' ? 'api.cline.bot' : 'api.commandcode.ai'
    await wrapper.setProps({ account: account({ platform, credentials: { base_url: `http://${host}` } }) })
    expect(wrapper.find('button').exists()).toBe(false)
  })

  it('shows the balance label before probing and falls back to the primary snapshot for empty entries', async () => {
    const row = account({ platform: 'deepseek', credentials: { account_mode: 'payg' } })
    const wrapper = mountCell(row)
    expect(wrapper.text()).toContain('common.balance')
    await wrapper.setProps({ account: { ...row, extra: { deepseek_balances: [], deepseek_balance: 0, deepseek_balance_currency: 'USD' } } })
    queryBalance.mockRejectedValue({ message: 'balance fetch failed' })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('USD 0.00')
    expect(wrapper.get('[title="balance fetch failed"]').text()).toBe('balance fetch failed')
  })

  it('renders the persisted coding-plan snapshot without probing on mount', () => {
    const wrapper = mountCell(account({
      extra: {
        kimi_5h_used_percent: 25,
        kimi_5h_reset_at: '2026-09-16T10:00:00Z',
        kimi_weekly_used_percent: 50,
      },
    }))

    expect(wrapper.findAll('[data-test="quota-tier"]')).toHaveLength(2)
    expect(wrapper.text()).toContain('25')
    expect(wrapper.text()).toContain('50')
    expect(queryQuota).not.toHaveBeenCalled()
  })

  it('queries quota only after the administrator clicks refresh', async () => {
    queryQuota.mockResolvedValue({
      provider: 'opencode_go',
      success: true,
      credential_valid: true,
      fetched_at: 1,
      persisted: true,
      tiers: [{ window: 'monthly', used_percent: 22.2 }],
    })
    const wrapper = mountCell(account({
      platform: 'opencode_go',
      credentials: { account_mode: 'go' },
    }))

    expect(queryQuota).not.toHaveBeenCalled()
    await wrapper.get('button').trigger('click')
    await vi.waitFor(() => expect(queryQuota).toHaveBeenCalledWith(1))
    expect(wrapper.text()).toContain('22.2')
  })

  it('keeps the snapshot and low balance marker visible after a failed query', async () => {
    queryBalance.mockRejectedValueOnce(new Error('balance unavailable'))
    const wrapper = mountCell(account({ platform: 'deepseek', credentials: { account_mode: 'payg' },
      extra: { deepseek_balance: 0, deepseek_balance_low: true } }))
    expect(queryBalance).not.toHaveBeenCalled()
    await wrapper.get('button').trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('balance unavailable'))
    expect(wrapper.text()).toContain('CNY 0.00')
    expect(wrapper.text()).toContain('admin.accounts.cnProvider.balanceLow')
  })

  it('ignores a late quota response after switching accounts', async () => {
    let finish!: (value: unknown) => void
    queryQuota.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const wrapper = mountCell(account({}))
    await wrapper.get('button').trigger('click')
    await wrapper.setProps({ account: account({ id: 2, extra: { kimi_5h_used_percent: 12 } }) })
    finish({ success: true, tiers: [{ window: '5h', used_percent: 99 }] })
    await flushPromises()
    expect(wrapper.text()).toContain('12')
    expect(wrapper.text()).not.toContain('99')
  })

  it('adopts a new snapshot version even with equal usage and removes cleared bars', async () => {
    const original = account({ extra: { kimi_5h_used_percent: 19 } })
    const wrapper = mountCell(original)
    queryQuota.mockResolvedValueOnce({ success: true, tiers: [{ window: '5h', used_percent: 27 }] })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('27')
    await wrapper.setProps({ account: { ...original, extra: { ...original.extra, kimi_usage_updated_at: new Date(Date.now() + 1000).toISOString() } } })
    expect(wrapper.text()).toContain('19')
    await wrapper.setProps({ account: { ...original, extra: {} } })
    expect(wrapper.text()).not.toContain('19')
    wrapper.unmount()
  })

  it('replaces a manual result only when the quota snapshot changes', async () => {
    const original = account({ extra: { kimi_5h_used_percent: 12 } })
    const wrapper = mountCell(original)
    queryQuota.mockResolvedValueOnce({ success: true, tiers: [{ window: '5h', used_percent: 27 }] })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    await wrapper.setProps({ account: { ...original, name: 'new name' } })
    expect(wrapper.text()).toContain('27')
    await wrapper.setProps({ account: { ...original, extra: { kimi_5h_used_percent: 19 } } })
    expect(wrapper.text()).toContain('19')
  })

  it('uses the balance included in a Command Code quota result without another request', async () => {
    queryQuota.mockResolvedValueOnce({ success: true, tiers: [], balance: { success: true, balance: 45, currency: 'USD' } })
    const wrapper = mountCell(account({ platform: 'command_code' }))
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('USD 45.00')
    expect(queryBalance).not.toHaveBeenCalled()
  })

  it('uses the balance endpoint for pay-as-you-go Kimi and preserves all currencies', async () => {
    queryBalance.mockResolvedValue({
      provider: 'kimi',
      success: true,
      balance: 3.5,
      currency: 'CNY',
      balances: [{ currency: 'CNY', balance: 3.5 }, { currency: 'USD', balance: 1.25 }],
      available: true,
      fetched_at: 1,
      persisted: true,
    })
    const wrapper = mountCell(account({ credentials: { account_mode: 'payg' } }))

    await wrapper.get('button').trigger('click')
    await vi.waitFor(() => expect(queryBalance).toHaveBeenCalledWith(1))
    expect(wrapper.text()).toContain('CNY 3.50')
    expect(wrapper.text()).toContain('USD 1.25')
  })

  it('does not offer a probe for combinations without a public endpoint', () => {
    const wrapper = mountCell(account({
      platform: 'zhipu',
      credentials: { account_mode: 'payg' },
    }))

    expect(wrapper.find('button').exists()).toBe(false)
    expect(wrapper.text()).toContain('admin.accounts.cnProvider.noPublicEndpoint')
  })

  it('does not expose the fixed Moonshot balance probe for a custom Kimi relay', () => {
    const wrapper = mountCell(account({
      credentials: {
        account_mode: 'payg',
        base_url: 'https://relay.example/v1',
      },
    }))

    expect(wrapper.find('button').exists()).toBe(false)
    expect(wrapper.text()).toContain('admin.accounts.cnProvider.noPublicEndpoint')
  })
})
