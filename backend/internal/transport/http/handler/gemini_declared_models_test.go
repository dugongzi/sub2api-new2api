package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/gemini"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type declaredMetadataRepo struct {
	service.AccountRepository
	calls int
}

func (r *declaredMetadataRepo) ListSchedulableByGroupIDAndPlatforms(context.Context, int64, []string) ([]service.Account, error) {
	r.calls++
	return []service.Account{
		{ID: 1, Platform: service.PlatformGemini, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture-a", "model_mapping": map[string]any{"gemini-alpha": "gemini-3.8-flash"}}},
		{ID: 2, Platform: service.PlatformGemini, Type: service.AccountTypeServiceAccount, Credentials: map[string]any{"model_mapping": map[string]any{"gemini-beta*": "gemini-3.8-flash"}}},
	}, nil
}
func TestGeminiNativeDeclaredMetadataAvoidsUpstreamAndFiltersAllowlist(t *testing.T) {
	repo := &declaredMetadataRepo{}
	svc := service.NewGeminiMessagesCompatService(repo, nil, nil, nil, nil, nil, nil, nil, nil)
	handler := &GatewayHandler{geminiCompatService: svc}
	groupID := int64(42)
	for _, model := range []string{"", "gemini-beta-variant", "gemini-missing"} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/v1beta/models/"+model, nil)
		c.Params = gin.Params{{Key: "model", Value: model}}
		group := &service.Group{ID: groupID, Platform: service.PlatformGemini}
		if model == "" {
			group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"gemini-alpha"}}
		}
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{GroupID: &groupID, Group: group})
		if model == "" {
			handler.GeminiV1BetaListModels(c)
			require.JSONEq(t, `{"models":[{"name":"models/gemini-alpha","supportedGenerationMethods":["generateContent","streamGenerateContent"]}]}`, rec.Body.String())
		} else {
			handler.GeminiV1BetaGetModel(c)
		}
		if model == "gemini-missing" {
			require.Equal(t, http.StatusNotFound, rec.Code)
		} else {
			require.Equal(t, http.StatusOK, rec.Code)
		}
	}
	// ListModels 与两个 GetModel 各查一次账号；Antigravity 声明查询复用
	// PrepareGeminiModelsMetadata 写入上下文的快照，不额外打 repository。
	require.Equal(t, 3, repo.calls)
}

type geminiMixedSourceRepo struct {
	service.AccountRepository
	accounts []service.Account
}

func (r *geminiMixedSourceRepo) ListSchedulableByGroupIDAndPlatforms(context.Context, int64, []string) ([]service.Account, error) {
	return r.accounts, nil
}

type geminiMixedSourceUpstream struct {
	service.HTTPUpstream
	calls     int
	byAccount map[int64]string
}

func (u *geminiMixedSourceUpstream) Do(_ *http.Request, _ string, id int64, _ int) (*http.Response, error) {
	u.calls++
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(u.byAccount[id]))}, nil
}
func TestGeminiNativeModelsMixedMappingsUseUnrestrictedSource(t *testing.T) {
	// The first upstream also offers a tier that its local mapping omits.
	mapped := service.Account{
		ID: 1, Platform: service.PlatformGemini, Type: service.AccountTypeAPIKey, Priority: 1,
		Credentials: map[string]any{"api_key": "a", "model_mapping": map[string]any{"gemini-4-carbon": "gemini-4-carbon"}},
	}
	unmapped := service.Account{
		ID: 2, Platform: service.PlatformGemini, Type: service.AccountTypeAPIKey, Priority: 2,
		Credentials: map[string]any{"api_key": "b"},
	}
	for _, tc := range []struct {
		name     string
		accounts []service.Account
		calls    int
	}{
		{"mapped only", []service.Account{mapped}, 0},
		{"mixed", []service.Account{mapped, unmapped}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &geminiMixedSourceRepo{accounts: tc.accounts}
			upstream := &geminiMixedSourceUpstream{}
			handler := &GatewayHandler{geminiCompatService: service.NewGeminiMessagesCompatService(repo, nil, nil, nil, nil, nil, upstream, nil, &config.Config{})}
			upstream.byAccount = map[int64]string{
				1: `{"models":[{"name":"models/gemini-4-carbon"},{"name":"models/gemini-4-carbon-high"}]}`,
				2: `{"models":[{"name":"models/gemini-4-carbon"}]}`,
			}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/v1beta/models?pageSize=1000", nil)
			id := int64(47)
			c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{GroupID: &id, Group: &service.Group{ID: id, Platform: service.PlatformGemini}})
			handler.GeminiV1BetaListModels(c)
			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, tc.calls, upstream.calls)
			var got gemini.ModelsListResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
			require.Len(t, got.Models, 1)
			require.Equal(t, "models/gemini-4-carbon", got.Models[0].Name)
		})
	}
}
