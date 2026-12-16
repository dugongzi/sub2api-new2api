package service

import (
	"context"
	"strings"
	"time"
)

// DiagnoseModelAvailabilityForPlatform reports whether the requested model
// is configured to be served by any persistently eligible OpenAI-compatible
// account in the group for the given platform (e.g. PlatformOpenAI,
// PlatformGrok). The platform scopes the candidate pool so distinct
// OpenAI-compatible platforms do not cross-contaminate diagnosis results.
// The query bypasses scheduler snapshots and ignores transient runtime state.
//
// Safe to call on the error path: returns {true,true} on any internal
// failure or when the inputs preclude meaningful diagnosis (empty model,
// nil service), so callers stay on the 503 fallback branch.
func (s *OpenAIGatewayService) DiagnoseModelAvailabilityForPlatform(
	ctx context.Context,
	groupID *int64,
	requestedModel string,
	platform string,
) ModelAvailabilityDiagnosis {
	if s == nil {
		return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	}
	requestedModel = strings.TrimSpace(requestedModel)
	if requestedModel == "" {
		return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	}
	if s.accountRepo == nil {
		return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	}
	ctx = s.withOpenAIRoutingModelContext(ctx, groupID, requestedModel, false)
	routedModel := openAIRequestModelForSupport(ctx, requestedModel)

	poolActive := openAICompositePoolActive(ctx)
	platforms := []string{normalizeOpenAICompatiblePlatform(platform)}
	cachePlatform := platforms[0]
	if poolActive {
		platforms = activeCompositePoolPlatformsForDiagnosis(ctx)
		if len(platforms) == 0 {
			return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
		}
		cachePlatform = "pool:" + strings.Join(platforms, ",")
	}
	platform = normalizeOpenAICompatiblePlatform(platform)
	queryGroupID := groupID
	includeGrouped := false
	if s.cfg.UsesSharedSimpleModePool() {
		queryGroupID = nil
		includeGrouped = true
	}
	key := modelAvailabilityDiagnosisCacheKey{platform: cachePlatform, model: requestedModel + "\x00" + routedModel, noGroup: queryGroupID == nil, grouped: includeGrouped, contextKey: modelAvailabilityDiagnosisContextKey(ctx)}
	if queryGroupID != nil {
		key.groupID = *queryGroupID
	}
	return s.modelAvailabilityDiagnosisCache.getOrLoad(key, func() (ModelAvailabilityDiagnosis, bool) {
		accounts, err := s.accountRepo.ListModelAvailabilityCandidates(
			ctx,
			queryGroupID,
			platforms,
			includeGrouped,
		)
		if err != nil {
			// Conservative fallback so the caller keeps returning 503; we do not
			// want a transient lookup failure to flip into 404 model_not_found.
			return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}, false
		}

		diag := ModelAvailabilityDiagnosis{}
		var earliestRecovery time.Duration
		hasUncooledCandidate := false
		matchingModelAccounts := 0
		rateLimitedMatchingAccounts := 0
		now := time.Now()
		for i := range accounts {
			diag.HasAccountsInPool = true
			if isRetiredOpenAISubscriptionModel(&accounts[i], resolveOpenAIAccountUpstreamModelForRequest(&accounts[i], routedModel, false)) {
				diag.HasRetiredSubscriptionModel = true
			}
			// Mirrors the per-candidate filter used during account selection,
			// including the routed channel model used for empty-map OAuth accounts.
			supported := accounts[i].IsModelSupportedForRequest(requestedModel, routedModel)
			if poolActive {
				supported = openAISchedulingModelSupported(ctx, &accounts[i], requestedModel, false)
			}
			if supported {
				diag.HasModelSupport = true
				matchingModelAccounts++
				if remaining := accountCooldownRemaining(ctx, &accounts[i], routedModel); remaining > 0 {
					if earliestRecovery == 0 || remaining < earliestRecovery {
						earliestRecovery = remaining
					}
				} else {
					hasUncooledCandidate = true
				}
				if accounts[i].RateLimitResetAt != nil && now.Before(*accounts[i].RateLimitResetAt) {
					rateLimitedMatchingAccounts++
					if diag.RateLimitResetAt == nil || accounts[i].RateLimitResetAt.Before(*diag.RateLimitResetAt) {
						resetAt := *accounts[i].RateLimitResetAt
						diag.RateLimitResetAt = &resetAt
					}
				}
			}
		}
		if matchingModelAccounts > 0 && matchingModelAccounts == rateLimitedMatchingAccounts {
			diag.AllModelSupportingAccountsRateLimited = true
		}
		if !hasUncooledCandidate {
			diag.RetryAfterSeconds = ceilRetryAfterSeconds(earliestRecovery, DownstreamRetryAfterMaxSeconds(s.cfg))
		}
		return diag, true
	})
}
