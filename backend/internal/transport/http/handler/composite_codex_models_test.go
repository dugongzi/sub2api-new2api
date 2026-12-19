package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type compositeCatalogRepo struct{ *gatewayModelsAccountRepoStub }

func (r compositeCatalogRepo) ListModelAvailabilityCandidates(ctx context.Context, groupID *int64, _ []string, _ bool) ([]service.Account, error) {
	return r.ListSchedulableByGroupID(ctx, *groupID)
}

func TestCompositeCodexModelsScopedToAuthenticatedKey(t *testing.T) {
	groups := []service.Group{{ID: 1}, {ID: 2}, {ID: 3, IsExclusive: true}, {ID: 4}}
	for i := range groups {
		groups[i].Platform = service.PlatformComposite
		groups[i].Status = service.StatusActive
	}
	groups[0].ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"route-a", "over-rate"}}
	groups[1].ModelsListConfig = service.GroupModelsListConfig{Enabled: true, Models: []string{"route-b"}}
	repo := compositeCatalogRepo{&gatewayModelsAccountRepoStub{byGroup: map[int64][]service.Account{}}}
	for i, slug := range []string{"route-a", "route-b", "private-route", "over-rate"} {
		repo.byGroup[groups[i].ID] = []service.Account{{ID: int64(i + 1), Platform: service.PlatformAnthropic, Credentials: map[string]any{"model_mapping": map[string]any{slug: slug, "unlisted": "unlisted"}}}}
	}
	maxRate := 1.0
	bindings := []service.APIKeyGroupBinding{
		{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: 1}, Group: &groups[0]},
		{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: 2}, Group: &groups[1]},
		{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: 3}, Group: &groups[2]},
		{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: 4, MaxRateMultiplier: &maxRate}, Group: &groups[3], EffectiveRateMultiplier: 2},
	}
	schemeID := int64(42)
	handlers := Handlers{Gateway: newGatewayModelsHandlerForTest(repo), OpenAIGateway: &OpenAIGatewayHandler{}}
	for _, tc := range []struct {
		name     string
		groupID  *int64
		bindings []service.APIKeyGroupBinding
		schemeID *int64
		want     []string
	}{
		{name: "legacy key", groupID: &groups[0].ID, want: []string{"route-a"}},
		{name: "legacy group ID mismatch", groupID: &groups[1].ID},
		{name: "eligible bindings", groupID: &groups[0].ID, bindings: bindings, want: []string{"route-a", "route-b"}},
		{name: "no eligible bindings", groupID: &groups[0].ID, bindings: bindings[2:]},
		{name: "scheme without bindings", groupID: &groups[0].ID, schemeID: &schemeID},
		{name: "missing binding group", groupID: &groups[0].ID, bindings: []service.APIKeyGroupBinding{{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: 2}}}},
		{name: "mismatched binding alongside valid binding", groupID: &groups[0].ID, bindings: []service.APIKeyGroupBinding{
			{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: 1}, Group: &groups[3]}, bindings[1],
		}, want: []string{"route-b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/backend-api/codex/models?group_id=3", nil)
			c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
				GroupID: tc.groupID, Group: &groups[0], GroupBindings: tc.bindings,
				RoutingSchemeID: tc.schemeID, User: &service.User{ID: 7},
			})
			handlers.CodexModels(c)
			platform, resolved := service.ResolvedTargetPlatformFromContext(c.Request.Context())
			require.True(t, resolved)
			require.Equal(t, service.PlatformOpenAI, platform)
			require.Equal(t, http.StatusOK, w.Code)
			require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
			var manifest struct {
				Models []struct {
					Slug string `json:"slug"`
				} `json:"models"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &manifest))
			require.NotNil(t, manifest.Models)
			var got []string
			for _, m := range manifest.Models {
				got = append(got, m.Slug)
			}
			require.Equal(t, tc.want, got)
		})
	}
}
