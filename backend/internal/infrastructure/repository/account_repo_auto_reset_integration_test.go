//go:build integration

package repository

import "github.com/DR-lin-eng/sub2api-no2api/internal/application/service"

func (s *AccountRepoSuite) TestAutoResetCursorAndLegacyFlags() {
	var ids []int64
	for i, flag := range []any{true, false, " 1 ", 2, true} {
		a := &service.Account{
			Name: "auto-reset", Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
			Status: service.StatusActive, Schedulable: i != 4, Credentials: map[string]any{},
			Extra: map[string]any{service.OpenAIAutoResetCreditEnabledExtraKey: flag},
		}
		s.Require().NoError(s.repo.Create(s.ctx, a))
		ids = append(ids, a.ID)
	}
	after := ids[0] - 1
	for _, id := range []int64{ids[0], ids[2], ids[3]} {
		page, err := s.repo.ListOpenAIAutoResetCandidates(s.ctx, after, 1)
		s.Require().NoError(err)
		s.Require().Len(page, 1)
		s.Require().Equal(id, page[0].ID)
		s.Require().True(service.ResolveOpenAIAutoResetCreditConfig(&page[0]).Enabled)
		s.Require().Nil(page[0].Credentials)
		after = id
	}
	page, err := s.repo.ListOpenAIAutoResetCandidates(s.ctx, after, 1)
	s.Require().NoError(err)
	s.Require().Empty(page)
}
