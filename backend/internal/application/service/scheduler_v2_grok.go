package service

import (
	"context"
	"sync"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
)

const grokSchedulerTeamKey = "grok_scheduler_team_fingerprint"

func (a *Account) grokSchedulerSubscriptionTier() string {
	if tier := xai.SubscriptionTierFromJWT(a.GetCredential("access_token")); tier != "" {
		return tier
	}
	return a.GetCredential("subscription_tier")
}

// ProjectGrokSchedulerMetadata enriches the detached scheduling maps. The full
// account remains the source of truth at the selected-account recheck.
func ProjectGrokSchedulerMetadata(source *Account, credentials, extra map[string]any) (map[string]any, map[string]any) {
	if credentials == nil {
		credentials = make(map[string]any)
	}
	if extra == nil {
		extra = make(map[string]any)
	}
	if tier := source.grokSchedulerSubscriptionTier(); tier != "" {
		credentials["subscription_tier"] = tier
	}
	delete(credentials, "api_key")
	delete(credentials, "plan_type")
	if isExplicitGrokFreeOAuthAccount(source) {
		credentials["plan_type"] = "free"
	}
	if fp := grokTeamFingerprint(accountGrokTeamID(source)); fp != "" {
		extra[grokSchedulerTeamKey] = fp
	}
	if q, _ := grokQuotaSnapshotFromExtra(source.Extra); q != nil {
		// Only typed counters and validated timestamps cross the metadata boundary.
		window := func(w *xai.QuotaWindow) *xai.QuotaWindow {
			if w == nil {
				return nil
			}
			return &xai.QuotaWindow{Limit: w.Limit, Remaining: w.Remaining, ResetUnix: w.ResetUnix, ResetAt: schedulerGrokTime(w.ResetAt)}
		}
		extra[grokQuotaSnapshotExtraKey] = &xai.QuotaSnapshot{Requests: window(q.Requests), Tokens: window(q.Tokens), RetryAfterSeconds: q.RetryAfterSeconds, UpdatedAt: schedulerGrokTime(q.UpdatedAt)}
	}
	if _, ok := source.Extra[grokBillingExtraKey]; ok {
		safe := make(map[string]any)
		if b, _ := grokBillingSnapshotFromExtra(source.Extra); b != nil {
			safe["status_code"], safe["weekly_status_code"], safe["monthly_status_code"] = b.StatusCode, b.WeeklyStatusCode, b.MonthlyStatusCode
			if b.UsagePercent != nil {
				safe["usage_percent"] = *b.UsagePercent
			}
			if b.UsedPercent != nil {
				safe["used_percent"] = *b.UsedPercent
			}
			if b.MonthlyLimitCents != nil {
				safe["monthly_limit_cents"] = *b.MonthlyLimitCents
			}
			safe["period_end"] = schedulerGrokTime(b.PeriodEnd)
			safe["billing_period_end"] = schedulerGrokTime(b.BillingPeriodEnd)
		}
		extra[grokBillingExtraKey] = safe
	}
	// The full account may carry paid-entitlement evidence in its token or billing
	// probe. Cache the media decision if the compact facts alone would change it.
	projected := &Account{Platform: source.Platform, Type: source.Type, Credentials: credentials, Extra: extra}
	eligible, _ := source.GrokMediaGenerationEligibility()
	if compact, _ := projected.GrokMediaGenerationEligibility(); compact != eligible {
		extra[GrokMediaEligibleExtraKey] = eligible
	}
	return credentials, extra
}

func schedulerGrokTime(raw string) string {
	if t := parseSchedulingResetAt(raw); t != nil {
		return t.UTC().Format(time.RFC3339Nano)
	}
	return ""
}

// The V2 scanner runs batch predicates before counting eligible candidates.
// Setting lookup is lazy and shared across pages. The free gate coalesces
// missing usage observations in the background, as on the normal list path.
func withSchedulerV2GrokFilter(ctx context.Context, model string, rl *RateLimitService, freeFilter func(context.Context, []Account) []Account) context.Context {
	thresholds := sync.OnceValue(func() map[string]int {
		if rl == nil || rl.settingService == nil || rl.accountRepo == nil {
			return nil
		}
		return rl.settingService.GetAccountSchedulingThresholds(ctx)
	})
	return withSchedulerCandidateBatchPredicate(ctx, func(page []*Account) []bool {
		matches := make([]bool, len(page))
		if len(page) == 0 {
			return matches
		}
		values := make([]Account, 0, len(page))
		now := time.Now()
		limits := thresholds()
		for _, a := range page {
			if a == nil {
				continue
			}
			if limits != nil && EvaluateAccountSchedulingThreshold(a, limits, now).ShouldPause {
				continue
			}
			if fp := a.GetExtraString(grokSchedulerTeamKey); fp != "" && model != "" {
				key := grokTeamModelRateLimitKey(fp, canonicalOpenAIAccountSchedulingModel(a, model))
				globalGrokTeamModelRateLimits.mu.Lock()
				block := globalGrokTeamModelRateLimits.items[key]
				globalGrokTeamModelRateLimits.mu.Unlock()
				if block.Until.After(now) {
					continue
				}
			}
			values = append(values, *a)
		}
		kept := freeFilter(ctx, values)
		// Filtering preserves input order.
		for i, a := range page {
			if len(kept) > 0 && a != nil && kept[0].ID == a.ID {
				matches[i] = true
				kept = kept[1:]
			}
		}
		return matches
	})
}
