//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/stretchr/testify/require"
)

type fableRecoveryRepo struct {
	sessionWindowMockRepo
	calls   []ModelRateLimitSnapshot
	applied bool
	err     error
}

func (r *fableRecoveryRepo) ClearModelRateLimitIfUnchanged(_ context.Context, _ int64, expected ModelRateLimitSnapshot) (bool, error) {
	r.calls = append(r.calls, expected)
	return r.applied, r.err
}

func newFableRecoveryAccount(reason string, extra map[string]any) *Account {
	limits := map[string]any{
		anthropicFableRateLimitKey: map[string]any{
			"rate_limited_at":     "2026-11-30T00:00:00Z",
			"rate_limit_reset_at": time.Now().Add(72 * time.Hour).UTC().Format(time.RFC3339),
			"reason":              reason,
		},
	}
	for k, v := range extra {
		limits[k] = v
	}
	return &Account{ID: 42, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Extra: map[string]any{modelRateLimitsKey: limits}}
}

func fableHeaders(utilization string, rejected bool) http.Header {
	h := http.Header{}
	if rejected {
		h.Set("anthropic-ratelimit-unified-7d_oi-status", "rejected")
	}
	if utilization != "" {
		h.Set("anthropic-ratelimit-unified-7d_oi-utilization", utilization)
	}
	h.Set("anthropic-ratelimit-unified-7d_oi-reset", strconv.FormatInt(time.Now().Add(7*24*time.Hour).Unix(), 10))
	return h
}

func fableRecoverySvc(repo AccountRepository, enabled bool) *RateLimitService {
	cfg := &config.Config{}
	cfg.Gateway.AnthropicFableWindowEarlyRecovery = enabled
	return &RateLimitService{accountRepo: repo, cfg: cfg}
}

func TestFableRecovery_ClearsWithObservedSnapshot(t *testing.T) {
	ctx := context.Background()
	repo := &fableRecoveryRepo{applied: true}
	account := newFableRecoveryAccount(anthropicFableWindowReason, nil)
	require.True(t, account.isModelRateLimitedWithContext(ctx, "claude-fable-5"))

	fableRecoverySvc(repo, true).samplePassiveUsageFromHeaders(ctx, account, fableHeaders("0", false))

	require.Len(t, repo.calls, 1)
	require.Equal(t, anthropicFableRateLimitKey, repo.calls[0].Scope)
	require.Equal(t, anthropicFableWindowReason, repo.calls[0].Reason)
	require.Equal(t, "2026-11-30T00:00:00Z", repo.calls[0].RateLimitedAt)
	require.False(t, account.isModelRateLimitedWithContext(ctx, "claude-fable-5"))
}

func TestFableRecovery_DisabledByDefault(t *testing.T) {
	repo := &fableRecoveryRepo{applied: true}
	account := newFableRecoveryAccount(anthropicFableWindowReason, nil)
	fableRecoverySvc(repo, false).samplePassiveUsageFromHeaders(context.Background(), account, fableHeaders("0", false))
	(&RateLimitService{accountRepo: repo}).samplePassiveUsageFromHeaders(context.Background(), account, fableHeaders("0", false))
	require.Empty(t, repo.calls)
}

func TestFableRecovery_GuardsKeepLimit(t *testing.T) {
	cases := map[string]struct {
		reason   string
		util     string
		rejected bool
	}{
		"not a number":         {anthropicFableWindowReason, "NaN", false},
		"negative":             {anthropicFableWindowReason, "-0.1", false},
		"guard boundary":       {anthropicFableWindowReason, "0.95", false},
		"scheduling threshold": {"scheduling_threshold", "0.01", false},
		"missing utilization":  {anthropicFableWindowReason, "", false},
		"still rejected":       {anthropicFableWindowReason, "0.5", true},
		"near threshold":       {anthropicFableWindowReason, "0.98", false},
		"credits required":     {anthropicFableCreditsRequiredReason, "0", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &fableRecoveryRepo{applied: true}
			account := newFableRecoveryAccount(tc.reason, nil)
			fableRecoverySvc(repo, true).samplePassiveUsageFromHeaders(context.Background(), account, fableHeaders(tc.util, tc.rejected))
			require.Empty(t, repo.calls)
			require.True(t, account.isModelRateLimitedWithContext(context.Background(), "claude-fable-5"))
		})
	}
}

func TestFableRecovery_CASMissOrErrorKeepsLocalSnapshot(t *testing.T) {
	for _, repo := range []*fableRecoveryRepo{{applied: false}, {err: errors.New("db down")}} {
		account := newFableRecoveryAccount(anthropicFableWindowReason, nil)
		require.False(t, recoverAnthropicFableWindowLimit(context.Background(), repo, account, 0.1))
		require.Len(t, repo.calls, 1)
		require.True(t, account.isModelRateLimitedWithContext(context.Background(), "claude-fable-5"))
	}
}

func TestFableRecovery_KeepsOtherScopesAndCopiesOnWrite(t *testing.T) {
	other := map[string]any{"rate_limited_at": "2026-11-30T00:00:00Z", "rate_limit_reset_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339), "reason": "x"}
	account := newFableRecoveryAccount(anthropicFableWindowReason, map[string]any{"claude-opus-4-1": other})
	shared := account.Extra[modelRateLimitsKey].(map[string]any)
	repo := &fableRecoveryRepo{applied: true}
	require.True(t, recoverAnthropicFableWindowLimit(context.Background(), repo, account, 0.1))
	require.Contains(t, shared, anthropicFableRateLimitKey, "shared snapshot map must not be mutated")
	limits := account.Extra[modelRateLimitsKey].(map[string]any)
	require.NotContains(t, limits, anthropicFableRateLimitKey)
	require.Contains(t, limits, "claude-opus-4-1")
}

func TestFableRecovery_ActiveWindowRequiresExplicitFreshUtilization(t *testing.T) {
	for _, value := range []string{"", ",\"utilization\":null", ",\"utilization\":95", ",\"utilization\":0"} {
		repo := &fableRecoveryRepo{applied: true}
		account := newFableRecoveryAccount(anthropicFableWindowReason, nil)
		svc := &AccountUsageService{cfg: fableRecoverySvc(repo, true).cfg, accountRepo: repo}
		body := `{"seven_day_overage_included":{"resets_at":"` + time.Now().Add(time.Hour).UTC().Format(time.RFC3339) + `"` + value + `}}`
		var response ClaudeUsageResponse
		require.NoError(t, json.Unmarshal([]byte(body), &response))
		restricted := adminaccess.WithPrincipal(t.Context(), &adminaccess.Principal{})
		svc.recoverFreshFableWindow(restricted, account, &response)
		require.Empty(t, repo.calls)
		svc.recoverFreshFableWindow(t.Context(), account, &response)
		require.Equal(t, value == ",\"utilization\":0", len(repo.calls) == 1)
	}
}

func (r *fableRecoveryRepo) ClearModelRateLimits(context.Context, int64) error {
	panic("a successful 5h request cannot clear other model limits")
}

func TestFableRecovery_Allowed5hKeepsModelRestrictions(t *testing.T) {
	repo := &fableRecoveryRepo{applied: true}
	account := newFableRecoveryAccount(anthropicFableCreditsRequiredReason, nil)
	until := time.Now().Add(time.Hour)
	account.RateLimitResetAt = &until
	headers := fableHeaders("0.2", false)
	headers.Set("anthropic-ratelimit-unified-5h-status", "allowed")
	fableRecoverySvc(repo, true).UpdateSessionWindow(t.Context(), account, headers)
	require.Empty(t, repo.calls)
	require.Equal(t, []int64{account.ID}, repo.clearRateLimitIDs)
	require.True(t, account.isModelRateLimitedWithContext(t.Context(), "claude-fable-5"))
}

type fableUsageFetcher struct {
	ClaudeUsageFetcher
	response *ClaudeUsageResponse
	calls    int
}

func (f *fableUsageFetcher) FetchUsageWithOptions(context.Context, *ClaudeUsageFetchOptions) (*ClaudeUsageResponse, error) {
	f.calls++
	return f.response, nil
}

func TestFableRecovery_ActiveQueryDoesNotReuseCachedSignal(t *testing.T) {
	repo := &fableRecoveryRepo{applied: true}
	account := newFableRecoveryAccount(anthropicFableWindowReason, nil)
	account.Credentials = map[string]any{"access_token": "test"}
	var response ClaudeUsageResponse
	body := `{"seven_day_overage_included":{"resets_at":"` + time.Now().Add(time.Hour).UTC().Format(time.RFC3339) + `","utilization":0}}`
	require.NoError(t, json.Unmarshal([]byte(body), &response))
	fetcher := &fableUsageFetcher{response: &response}
	svc := &AccountUsageService{cfg: fableRecoverySvc(repo, true).cfg, accountRepo: repo, cache: NewUsageCache(), usageFetcher: fetcher}
	svc.cache.windowStatsCache.Store(account.ID, &windowStatsCache{stats: &WindowStats{}, timestamp: time.Now()})
	_, err := svc.getUsageForAccount(t.Context(), account, false)
	require.NoError(t, err)
	require.Len(t, repo.calls, 1)
	require.False(t, account.isModelRateLimitedWithContext(t.Context(), "claude-fable-5"))

	// Simulate a newer 429 while the low-utilization response is still cached.
	setAccountModelRateLimitSnapshot(account, anthropicFableRateLimitKey, time.Now().Add(time.Hour), anthropicFableWindowReason, time.Now())
	_, err = svc.getUsageForAccount(t.Context(), account, false)
	require.NoError(t, err)
	require.Equal(t, 1, fetcher.calls)
	require.Len(t, repo.calls, 1)
	require.True(t, account.isModelRateLimitedWithContext(t.Context(), "claude-fable-5"))
}

func TestFableRecovery_SurpassedThresholdBlocksEarlyRecovery(t *testing.T) {
	for _, flag := range []string{"true", "1.0"} {
		repo := &fableRecoveryRepo{applied: true}
		account := newFableRecoveryAccount(anthropicFableWindowReason, nil)
		headers := fableHeaders("0.1", false)
		headers.Set("anthropic-ratelimit-unified-7d_oi-surpassed-threshold", flag)
		fableRecoverySvc(repo, true).UpdateSessionWindow(t.Context(), account, headers)
		require.Empty(t, repo.calls)
	}
}
