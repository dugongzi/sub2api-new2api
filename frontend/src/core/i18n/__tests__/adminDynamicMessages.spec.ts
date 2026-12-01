import { describe, expect, it } from 'vitest'
import { getLocaleScopesForRoute, i18n, loadLocaleMessages } from '@/core/i18n'

// ensureGrokOAuthAccount limits the eligibility response to these seven
// GrokMediaGenerationEligibility reasons. The selector adds three mode labels.
const eligibilityKeys = [
  'title', 'hint', 'current', 'eligible', 'ineligible', 'loading', 'loadFailed',
  'autoHint', 'forceEnableWarning', 'auto', 'enabled', 'disabled',
  'reasons.eligible', 'reasons.billing_inconclusive', 'reasons.billing_forbidden',
  'reasons.billing_free_tier', 'reasons.billing_unobserved',
  'reasons.override_enabled', 'reasons.override_disabled',
].map((key) => `admin.accounts.grokMediaEligibility.${key}`)

// Both the target-model action and its fallback come from these policy options.
const actionKeys = ['pass', 'filter', 'block', 'force_priority'].map(
  (action) => `admin.settings.openaiFastPolicy.summaryAction.${action}`,
)

describe.each(['en', 'zh'] as const)('admin dynamic messages in %s', (locale) => {
  it.each([
    { path: '/admin/accounts', keys: eligibilityKeys },
    { path: '/admin/settings', keys: actionKeys },
  ])('resolves all reviewed keys on $path', async ({ path, keys }) => {
    const scopes = getLocaleScopesForRoute(path)
    expect(scopes).toContain('admin')
    await loadLocaleMessages(locale, scopes)
    for (const key of keys) {
      expect(i18n.global.te(key, locale), `${locale} ${path} ${key}`).toBe(true)
      const text = i18n.global.t(key, {}, { locale })
      expect(text.trim()).not.toBe('')
      expect(text).not.toBe(key)
    }
  })
})
