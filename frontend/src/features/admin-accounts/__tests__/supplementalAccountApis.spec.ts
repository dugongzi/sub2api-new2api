import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post, put } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn()
}))

vi.mock('@/core/networks/client', () => ({ apiClient: { get, post, put } }))

import {
  getOpenCodeGoUsage,
  getOpenCodeGoUsageSettings,
  refreshOpenCodeGoUsage,
  setOpenCodeGoUsageAutoRefresh,
  updateOpenCodeGoUsageSettings
} from '../data/datasources/openCodeGoUsageDatasource'
import {
  getClaudeResetCredits,
  redeemClaudeResetCredit
} from '../data/datasources/claudeResetCreditsDatasource'
import {
  accountsAPI,
  getClaudeResetCredits as getClaudeResetCreditsFromFacade,
  redeemClaudeResetCredit as redeemClaudeResetCreditFromFacade
} from '../data/datasources/adminAccountsDatasource'

const usageSettings = { enabled: true, interval_minutes: 30, debounce_minutes: 2 }
const usageState = { account_id: 7, eligible: true, auto_refresh_enabled: false }
const claudeCredits = { eligible: true, available_count: 1, credits: [], fetched_at: '2026-12-01T00:00:00Z' }
const claudeOutcome = { outcome: 'reset' as const, replayed: false }

describe('admin account supplemental API contracts', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
    put.mockReset()
  })

  it('preserves the OpenCode Go settings and account usage routes and payloads', async () => {
    get.mockResolvedValueOnce({ data: usageSettings }).mockResolvedValueOnce({ data: usageState })
    put.mockResolvedValueOnce({ data: usageSettings }).mockResolvedValueOnce({ data: usageState })
    post.mockResolvedValueOnce({ data: usageState })

    await expect(getOpenCodeGoUsageSettings()).resolves.toEqual(usageSettings)
    await expect(updateOpenCodeGoUsageSettings(usageSettings)).resolves.toEqual(usageSettings)
    await expect(getOpenCodeGoUsage(7)).resolves.toEqual(usageState)
    await expect(setOpenCodeGoUsageAutoRefresh(7, true)).resolves.toEqual(usageState)
    await expect(refreshOpenCodeGoUsage(7)).resolves.toEqual(usageState)

    expect(get).toHaveBeenNthCalledWith(1, '/admin/accounts/opencode-go-usage/settings')
    expect(put).toHaveBeenNthCalledWith(1, '/admin/accounts/opencode-go-usage/settings', usageSettings)
    expect(get).toHaveBeenNthCalledWith(2, '/admin/accounts/7/opencode-go-usage')
    expect(put).toHaveBeenNthCalledWith(2, '/admin/accounts/7/opencode-go-usage/auto-refresh', { enabled: true })
    expect(post).toHaveBeenCalledWith('/admin/accounts/7/opencode-go-usage/refresh')
  })

  it('keeps all OpenCode Go methods exposed through the compatibility facade', () => {
    expect(accountsAPI.getOpenCodeGoUsageSettings).toBe(getOpenCodeGoUsageSettings)
    expect(accountsAPI.updateOpenCodeGoUsageSettings).toBe(updateOpenCodeGoUsageSettings)
    expect(accountsAPI.getOpenCodeGoUsage).toBe(getOpenCodeGoUsage)
    expect(accountsAPI.setOpenCodeGoUsageAutoRefresh).toBe(setOpenCodeGoUsageAutoRefresh)
    expect(accountsAPI.refreshOpenCodeGoUsage).toBe(refreshOpenCodeGoUsage)
  })

  it('exposes Claude reset methods through the feature facade', () => {
    expect(getClaudeResetCreditsFromFacade).toBe(getClaudeResetCredits)
    expect(redeemClaudeResetCreditFromFacade).toBe(redeemClaudeResetCredit)
    expect(accountsAPI.getClaudeResetCredits).toBe(getClaudeResetCredits)
    expect(accountsAPI.redeemClaudeResetCredit).toBe(redeemClaudeResetCredit)
  })

  it('preserves upstream refusals for usage refresh and credit redemption', async () => {
    const refusal = { status: 409, reason: 'CLAUDE_RESET_UNRESOLVED' }
    const throttled = { status: 429, reason: 'OPENCODE_GO_USAGE_REFRESH_RATE_LIMITED' }
    post.mockRejectedValueOnce(refusal).mockRejectedValueOnce(throttled)
    await expect(redeemClaudeResetCredit(7, 'retry-key')).rejects.toBe(refusal)
    await expect(refreshOpenCodeGoUsage(7)).rejects.toBe(throttled)
    expect(post).toHaveBeenCalledTimes(2)
  })

  it('reads Claude reset credits and sends the supplied idempotency key on redemption', async () => {
    get.mockResolvedValueOnce({ data: claudeCredits })
    post.mockResolvedValueOnce({ data: claudeOutcome })

    await expect(getClaudeResetCredits(9)).resolves.toEqual(claudeCredits)
    await expect(redeemClaudeResetCredit(9, 'operator-confirmation-123')).resolves.toEqual(claudeOutcome)

    expect(get).toHaveBeenCalledWith('/admin/accounts/9/claude/reset-credits')
    expect(post).toHaveBeenCalledWith(
      '/admin/accounts/9/claude/reset-credits/redeem',
      undefined,
      { headers: { 'Idempotency-Key': 'operator-confirmation-123' } }
    )
  })
})
