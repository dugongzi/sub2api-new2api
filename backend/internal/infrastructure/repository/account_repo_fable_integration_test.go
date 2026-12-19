//go:build integration

package repository

import "github.com/DR-lin-eng/sub2api-no2api/internal/application/service"

func (s *AccountRepoSuite) TestClearModelRateLimitIfUnchanged_ComparesObservedEntry() {
	entry := map[string]any{
		"rate_limited_at":     "2026-11-30T00:00:00Z",
		"rate_limit_reset_at": "2026-12-07T00:00:00Z",
		"reason":              "anthropic_7d_oi_window_exhausted",
	}
	account := mustCreateAccount(s.T(), s.client, &service.Account{
		Name: "acc-fable-cas",
		Extra: map[string]any{"model_rate_limits": map[string]any{
			"claude-fable-5":  entry,
			"claude-opus-4-1": map[string]any{"rate_limited_at": "2026-11-30T00:00:00Z", "rate_limit_reset_at": "2026-12-01T00:00:00Z", "reason": "x"},
		}},
	})
	cacheRecorder := &schedulerCacheRecorder{}
	s.repo.schedulerCache = cacheRecorder
	expected := service.ModelRateLimitSnapshot{Scope: "claude-fable-5", Reason: "anthropic_7d_oi_window_exhausted", RateLimitedAt: "2026-11-30T00:00:00Z", RateLimitResetAt: "2026-12-07T00:00:00Z"}

	stale := expected
	stale.RateLimitedAt = "2026-11-29T00:00:00Z"
	cleared, err := s.repo.ClearModelRateLimitIfUnchanged(s.ctx, account.ID, stale)
	s.Require().NoError(err)
	s.Require().False(cleared, "a newer limit must not be removed by a stale snapshot")
	wrongReason := expected
	wrongReason.Reason = "anthropic_fable_credits_required"
	cleared, err = s.repo.ClearModelRateLimitIfUnchanged(s.ctx, account.ID, wrongReason)
	s.Require().NoError(err)
	s.Require().False(cleared)
	changedReset := expected
	changedReset.RateLimitResetAt = "2026-12-08T00:00:00Z"
	cleared, err = s.repo.ClearModelRateLimitIfUnchanged(s.ctx, account.ID, changedReset)
	s.Require().NoError(err)
	s.Require().False(cleared)
	s.Require().Empty(cacheRecorder.setAccounts)

	cleared, err = s.repo.ClearModelRateLimitIfUnchanged(s.ctx, account.ID, expected)
	s.Require().NoError(err)
	s.Require().True(cleared)
	got, err := s.repo.GetByID(s.ctx, account.ID)
	s.Require().NoError(err)
	limits := got.Extra["model_rate_limits"].(map[string]any)
	s.Require().NotContains(limits, "claude-fable-5")
	s.Require().Contains(limits, "claude-opus-4-1")
	s.Require().Len(cacheRecorder.setAccounts, 1)

	cleared, err = s.repo.ClearModelRateLimitIfUnchanged(s.ctx, account.ID, expected)
	s.Require().NoError(err)
	s.Require().False(cleared, "second clear is a no-op")
}
