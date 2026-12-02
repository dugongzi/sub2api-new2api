package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func singleCatalogRequest(key *service.APIKey) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/backend-api/codex/models?group_id=23", nil)
	if key != nil {
		c.Set(string(middleware2.ContextKeyAPIKey), key)
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: key.UserID, Concurrency: 1, SchedulingTier: service.RequestSchedulingTierNormal})
	}
	return c, w
}

func TestSingleGroupCodexCatalogSharesVisibility(t *testing.T) {
	parentID := int64(711)
	shadow := service.Account{ID: 712, ParentAccountID: &parentID, Platform: service.PlatformGemini, Credentials: map[string]any{"model_mapping": map[string]any{"public-alias": "gemini-target", "other-alias": "other-target"}}}
	shadow.SetUpstreamModelMetadataSnapshot(service.UpstreamModelMetadataSnapshot{Models: map[string]service.UpstreamModelMetadata{"gemini-target": {ID: "gemini-target", ContextWindow: 123456}}})
	parent := service.Account{ID: parentID, Platform: service.PlatformGemini, Credentials: map[string]any{"model_mapping": map[string]any{"foreign-alias": "foreign-target"}}}
	repo := compositeCatalogRepo{&gatewayModelsAccountRepoStub{byGroup: map[int64][]service.Account{17: {shadow}, 23: {parent}}}}
	h := Handlers{Gateway: newGatewayModelsHandlerForTest(repo), OpenAIGateway: &OpenAIGatewayHandler{}}
	for _, tc := range []struct {
		name          string
		allow, custom []string
		bound         bool
		want          []string
	}{
		{"allowlist", []string{"public-alias", "foreign-alias"}, nil, false, []string{"public-alias"}},
		{"eligible single binding", nil, []string{"public-alias", "foreign-alias"}, true, []string{"public-alias"}},
		{"no visible models", []string{"foreign-alias"}, nil, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := &service.Group{ID: 17, Status: service.StatusActive, Platform: service.PlatformGemini, ModelAllowlist: service.GroupModelAllowlist{Enabled: tc.allow != nil, Models: tc.allow}, ModelsListConfig: service.GroupModelsListConfig{Enabled: tc.custom != nil, Models: tc.custom}}
			key := &service.APIKey{UserID: 9, User: &service.User{ID: 9}, Group: g, GroupID: &g.ID}
			if tc.bound {
				key.GroupBindings = []service.APIKeyGroupBinding{{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: g.ID}, Group: g}}
			}
			plain, w := singleCatalogRequest(key)
			h.Gateway.Models(plain)
			require.Equal(t, http.StatusOK, w.Code)
			var listing gatewayModelsResponseForTest
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &listing))
			var visible []string
			for _, m := range listing.Data {
				visible = append(visible, m.ID)
			}
			require.Equal(t, tc.want, visible)
			c, w := singleCatalogRequest(key)
			h.CodexModels(c)
			require.Equal(t, http.StatusOK, w.Code)
			require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
			var manifest struct {
				Models []struct {
					Slug   string `json:"slug"`
					Window int    `json:"context_window"`
				} `json:"models"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &manifest))
			require.NotNil(t, manifest.Models)
			var slugs []string
			for _, m := range manifest.Models {
				slugs = append(slugs, m.Slug)
				require.Equal(t, 123456, m.Window)
			}
			require.Equal(t, visible, slugs)
			require.NotContains(t, w.Body.String(), "foreign-")
		})
	}
}

func TestSingleGroupCodexCatalogGuardsBeforeRead(t *testing.T) {
	g := service.Group{ID: 17, Status: service.StatusActive, Platform: service.PlatformGemini}
	other := g
	other.ID = 23
	bound := service.APIKeyGroupBinding{APIKeyGroupBinding: domain.APIKeyGroupBinding{GroupID: g.ID}, Group: &g}
	rate := 1.0
	for _, tc := range []struct {
		name   string
		change func(*service.APIKey)
	}{
		{"group mismatch", func(k *service.APIKey) { k.GroupID = &other.ID }},
		{"multi binding", func(k *service.APIKey) { k.GroupBindings = []service.APIKeyGroupBinding{bound, bound} }},
		{"mismatched binding object", func(k *service.APIKey) {
			b := bound
			b.Group = &other
			k.GroupBindings = []service.APIKeyGroupBinding{b}
		}},
		{"empty scheme", func(k *service.APIKey) { k.RoutingSchemeID = &other.ID }},
		{"over rate", func(k *service.APIKey) {
			b := bound
			b.MaxRateMultiplier = &rate
			b.EffectiveRateMultiplier = 2
			k.GroupBindings = []service.APIKeyGroupBinding{b}
		}},
		{"restricted group", func(k *service.APIKey) { k.User.RestrictPublicGroups = true }},
		{"owner mismatch", func(k *service.APIKey) { k.User.ID++ }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := &service.APIKey{GroupID: &g.ID, Group: &g, UserID: 9, User: &service.User{ID: 9}}
			tc.change(key)
			c, w := singleCatalogRequest(key)
			(&Handlers{OpenAIGateway: &OpenAIGatewayHandler{}}).CodexModels(c)
			require.Equal(t, http.StatusNotFound, w.Code)
		})
	}
	c, w := singleCatalogRequest(nil)
	(&Handlers{OpenAIGateway: &OpenAIGatewayHandler{}}).CodexModels(c)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	c, w = singleCatalogRequest(&service.APIKey{GroupID: &g.ID, Group: &g, UserID: 9, User: &service.User{ID: 9}})
	cache := &metadataPriorityCache{userErr: errors.New("admission unavailable")}
	(&Handlers{OpenAIGateway: &OpenAIGatewayHandler{concurrencyHelper: newMetadataConcurrency(cache, true)}}).CodexModels(c)
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	require.Equal(t, []string{"user:acquire"}, cache.eventSnapshot())
}
