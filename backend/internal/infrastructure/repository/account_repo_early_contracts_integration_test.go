//go:build integration

package repository

import "github.com/DR-lin-eng/sub2api-no2api/internal/application/service"

func (s *AccountRepoSuite) TestBulkUpdate_VideoReadClearPreservesSiblings() {
	a := mustCreateAccount(s.T(), s.client, &service.Account{Name: "video-clear", Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth, Extra: map[string]any{"codex_video_read_bridge_enabled": true, "openai": map[string]any{"codex_video_read_bridge": true, "keep": "ok"}}})
	for _, override := range []any{false, true, nil} {
		_, err := s.repo.BulkUpdate(s.ctx, []int64{a.ID}, service.AccountBulkUpdate{Extra: map[string]any{"codex_video_read_bridge": override, "codex_video_read_bridge_enabled": nil}})
		s.Require().NoError(err)
		got, err := s.repo.GetByID(s.ctx, a.ID)
		s.Require().NoError(err)
		s.Require().Equal(map[string]any{"keep": "ok"}, got.Extra["openai"])
		s.Require().NotContains(got.Extra, "codex_video_read_bridge_enabled")
		if override == nil {
			s.Require().NotContains(got.Extra, "codex_video_read_bridge")
			s.Require().Nil(got.CodexVideoReadBridgeOverride())
		} else {
			s.Require().Equal(override, *got.CodexVideoReadBridgeOverride())
		}
	}
}

func (s *AccountRepoSuite) TestOpenAIAutoResetScanAndRuntimePreservation() {
	a := mustCreateAccount(s.T(), s.client, &service.Account{
		Name: "auto-reset-enabled", Platform: "openai", Type: "oauth", Status: "active", Schedulable: true,
		Extra: map[string]any{service.OpenAIAutoResetCreditEnabledExtraKey: true},
	})
	stale, err := s.repo.GetByID(s.ctx, a.ID)
	s.Require().NoError(err)
	candidates, err := s.repo.ListOpenAIAutoResetCandidates(s.ctx, a.ID-1, 1)
	s.Require().NoError(err)
	s.Require().Len(candidates, 1)
	s.Require().Equal(a.ID, candidates[0].ID)
	state := map[string]any{"status": "resetting", "attempt_cycle_hash": "cycle", "attempt_credit_hash": "credit"}
	s.Require().NoError(s.repo.UpdateExtra(s.ctx, a.ID, map[string]any{service.OpenAIAutoResetCreditStateExtraKey: state}))
	stale.Name = "stale edit"
	s.Require().NoError(s.repo.Update(s.ctx, stale))
	got, err := s.repo.GetByID(s.ctx, a.ID)
	s.Require().NoError(err)
	s.Require().Equal(state, got.Extra[service.OpenAIAutoResetCreditStateExtraKey])
}
