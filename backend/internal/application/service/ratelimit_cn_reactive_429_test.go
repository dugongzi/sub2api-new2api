//go:build unit

package service

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newCNCodingAccount(id int64, platform string, extra map[string]any) *Account {
	return &Account{
		ID:          id,
		Platform:    platform,
		Type:        AccountTypeAPIKey,
		Credentials: map[string]any{"account_mode": AccountModeCoding},
		Extra:       extra,
	}
}

func TestCNProviderFrequencyLimitDetection(t *testing.T) {
	require.True(t, cnProviderResponseIndicatesFrequencyLimit([]byte(`{"error":{"message":"您的账户已达到速率限制，请您控制请求频率"}}`)))
	require.True(t, cnProviderResponseIndicatesFrequencyLimit([]byte(`{"error":{"message":"Rate limit exceeded, too many requests"}}`)))
	// 含额度类文案时不降级，避免把真实耗尽当限频。
	require.False(t, cnProviderResponseIndicatesFrequencyLimit([]byte(`{"error":{"message":"速率限制，额度已用尽"}}`)))
	require.False(t, cnProviderResponseIndicatesFrequencyLimit([]byte(`{"error":{"message":"quota exceeded"}}`)))
	require.False(t, cnProviderResponseIndicatesFrequencyLimit(nil))
}

func TestCNProviderQuotaSnapshotNearExhausted(t *testing.T) {
	require.True(t, cnProviderQuotaSnapshotNearExhausted(nil, cnFrequencyLimitQuotaGuardPercent))
	require.True(t, cnProviderQuotaSnapshotNearExhausted(newCNCodingAccount(1, PlatformKimi, nil), cnFrequencyLimitQuotaGuardPercent))

	low := newCNCodingAccount(2, PlatformKimi, map[string]any{
		cnExtraKey(PlatformKimi, cnExtraSuffix5hUsed): float64(10),
	})
	require.False(t, cnProviderQuotaSnapshotNearExhausted(low, cnFrequencyLimitQuotaGuardPercent))

	near := newCNCodingAccount(3, PlatformKimi, map[string]any{
		cnExtraKey(PlatformKimi, cnExtraSuffixWeeklyUsed): float64(90),
	})
	require.True(t, cnProviderQuotaSnapshotNearExhausted(near, cnFrequencyLimitQuotaGuardPercent))
}

func TestApplyCNProviderReactive429BalanceLowUsesTempUnschedulable(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := newCNCodingAccount(11, PlatformZhipu, map[string]any{})

	handled := svc.applyCNProviderReactive429(context.Background(), account, http.Header{}, []byte(`{"error":{"message":"余额不足"}}`))

	require.True(t, handled)
	require.Equal(t, 1, repo.tempCalls)
	require.Contains(t, repo.lastTempReason, cnBalanceLowReasonPrefix)
	require.Equal(t, 1, repo.updateExtraCalls)
	require.Zero(t, repo.rateLimitedCalls)
}

func TestApplyCNProviderReactive429FrequencyKeepsShortCooldown(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := newCNCodingAccount(12, PlatformKimi, map[string]any{
		cnExtraKey(PlatformKimi, cnExtraSuffix5hUsed): float64(10),
	})

	handled := svc.applyCNProviderReactive429(context.Background(), account, http.Header{}, []byte(`{"error":{"message":"您的账户已达到速率限制"}}`))

	require.False(t, handled, "frequency-limit 429 must fall through to the short fallback cooldown")
	require.Zero(t, repo.rateLimitedCalls)
	require.Zero(t, repo.tempCalls)
}

func TestApplyCNProviderReactive429WindowExhaustedUsesEarliestReset(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	nearReset := now.Add(2 * time.Hour)
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := newCNCodingAccount(13, PlatformKimi, map[string]any{
		cnExtraKey(PlatformKimi, cnExtraSuffix5hUsed):      float64(100),
		cnExtraKey(PlatformKimi, cnExtraSuffix5hReset):     nearReset.Format(time.RFC3339),
		cnExtraKey(PlatformKimi, cnExtraSuffixWeeklyUsed):  float64(100),
		cnExtraKey(PlatformKimi, cnExtraSuffixWeeklyReset): now.Add(7 * 24 * time.Hour).Format(time.RFC3339),
	})

	handled := svc.applyCNProviderReactive429(context.Background(), account, http.Header{},
		[]byte(`{"error":{"message":"You've reached your weekly (7-day) usage limit."}}`))

	require.True(t, handled)
	require.Equal(t, 1, repo.rateLimitedCalls)
	require.Equal(t, nearReset, repo.lastRateLimitedResetAt, "must cool down to the nearer window reset")
}

func TestApplyCNProviderReactive429OpenCodeGoUsesSnapshot(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	reset := now.Add(90 * time.Minute)
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := &Account{
		ID:       14,
		Platform: PlatformOpenCodeGo,
		Type:     AccountTypeAPIKey,
		Extra: map[string]any{
			cnExtraKey(PlatformOpenCodeGo, cnExtraSuffix5hReset): reset.Format(time.RFC3339),
		},
	}

	handled := svc.applyCNProviderReactive429(context.Background(), account, http.Header{}, []byte(`{"error":{"message":"rate limited"}}`))

	require.True(t, handled)
	require.Equal(t, 1, repo.rateLimitedCalls)
	require.Equal(t, reset, repo.lastRateLimitedResetAt)
}

func TestCodingPlanQuota403RecognizesDeepseek(t *testing.T) {
	account := newCNCodingAccount(15, PlatformDeepseek, nil)
	require.True(t, isCodingPlanQuotaExhausted403(account, []byte(`{"error":{"type":"access_terminated_error"}}`), ""))
}

func TestCNProvider403HTMLPageDoesNotDisableAccount(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := newCNCodingAccount(16, PlatformZhipu, nil)

	disabled := svc.handle403(context.Background(), account, "", []byte(`<html><body><h1>403 Forbidden</h1></body></html>`))

	require.False(t, disabled)
	require.Zero(t, repo.setErrorCalls, "proxy/CDN HTML 403 must not permanently disable the account")
}

func TestCNProvider403StructuredBodyStillDisables(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := newCNCodingAccount(17, PlatformZhipu, nil)

	disabled := svc.handle403(context.Background(), account, "", []byte(`{"error":{"message":"policy rejected this request"}}`))

	require.True(t, disabled)
	require.Equal(t, 1, repo.setErrorCalls)
}

func TestOpenCodeGo429SnapshotCooldown(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	reset := now.Add(time.Hour)
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := &Account{
		ID:       18,
		Platform: PlatformOpenCodeGo,
		Type:     AccountTypeAPIKey,
		Extra: map[string]any{
			cnExtraKey(PlatformOpenCodeGo, cnExtraSuffix5hReset): reset.Format(time.RFC3339),
		},
	}

	svc.handle429(context.Background(), account, http.Header{}, []byte(`{"error":{"message":"rate limited"}}`), "")

	require.Equal(t, 1, repo.rateLimitedCalls)
	require.Equal(t, reset, repo.lastRateLimitedResetAt)
}

func TestZhipuOverload1305UsesShortCooldown(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := newCNCodingAccount(14, PlatformZhipu, map[string]any{
		cnExtraKey(PlatformZhipu, cnExtraSuffix5hUsed):  float64(4),
		cnExtraKey(PlatformZhipu, cnExtraSuffix5hReset): time.Now().Add(4 * time.Hour).Format(time.RFC3339),
	})
	svc.HandleUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, []byte(`{"error":{"code":"1305","message":"该模型当前访问量过大，请您稍后再试"}}`))
	require.Equal(t, 1, repo.rateLimitedCalls)
	require.Zero(t, repo.setErrorCalls)
	require.WithinDuration(t, time.Now().Add(defaultRateLimit429CooldownSeconds*time.Second), repo.lastRateLimitedResetAt, 3*time.Second)
}
