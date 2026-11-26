package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/modelcatalog"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/claude"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// anthropicModelMetadata 构造本地上游模型目录快照（与 W 的
// UpstreamModelMetadataSnapshot 同语义，只是本地用 modelcatalog.Snapshot 承载）。
func anthropicModelMetadata(windows map[string]int64) map[string]modelcatalog.Descriptor {
	models := make(map[string]modelcatalog.Descriptor, len(windows))
	for id, window := range windows {
		models[id] = modelcatalog.Descriptor{"context_window": json.RawMessage(itoa(window))}
	}
	return models
}

func itoa(v int64) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func anthropicModelCatalogExtra(windows map[string]int64) map[string]any {
	if len(windows) == 0 {
		return nil
	}
	return map[string]any{modelcatalog.ExtraKey: modelcatalog.Snapshot{
		Version: modelcatalog.Version,
		Source:  "test",
		Models:  anthropicModelMetadata(windows),
	}}
}

func TestGatewayModelsAnthropicLongContextVariants(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const groupID int64 = 8880
	for _, test := range []struct {
		name          string
		platform      string
		mapping       map[string]any
		windows       map[string]int64
		allowlist     []string
		routing       map[string][]int64
		otherAccounts []service.Account
		wantVariants  []string
		absent        []string
	}{
		{name: "mapped target and threshold", mapping: map[string]any{"public": "upstream", "short": "short", "max-only": "max-only"},
			windows:      map[string]int64{"upstream": 900_000, "short": 899_999, "hidden": 1_000_000},
			wantVariants: []string{"public[1m]"}, absent: []string{"upstream", "upstream[1m]", "hidden", "hidden[1m]", "short[1m]", "max-only[1m]", claude.DefaultModels[0].ID}},
		{name: "wildcard mappings are not concrete variants", mapping: map[string]any{"public*": "upstream"},
			windows: map[string]int64{"upstream": 1_000_000}, absent: []string{"public*[1m]"}},
		{name: "source metadata cannot override mapped target", mapping: map[string]any{"public": "short"},
			windows: map[string]int64{"public": 1_000_000, "short": 200_000}, absent: []string{"public[1m]"}},
		{name: "no duplicate suffix", mapping: map[string]any{"public": "upstream", "public[1m]": "upstream", "other[1M]": "upstream"},
			windows: map[string]int64{"upstream": 1_000_000}, wantVariants: []string{"public[1m]", "other[1M]"}, absent: []string{"public[1m][1m]", "other[1M][1m]"}},
		{name: "allowlist filters variants", mapping: map[string]any{"public": "upstream", "private": "upstream"},
			windows: map[string]int64{"upstream": 1_000_000}, allowlist: []string{"public"}, absent: []string{"public[1m]", "private", "private[1m]"}},
		{name: "allowlist can select variant", mapping: map[string]any{"public": "upstream"},
			windows: map[string]int64{"upstream": 1_000_000}, allowlist: []string{"public[1m]"}, wantVariants: []string{"public[1m]"}, absent: []string{"public"}},
		{name: "routing excludes metadata account", mapping: map[string]any{"public": "upstream"},
			windows: map[string]int64{"upstream": 1_000_000}, routing: map[string][]int64{"public": {2}}, absent: []string{"public[1m]"}},
		{name: "routing includes metadata account", mapping: map[string]any{"public": "upstream"},
			windows: map[string]int64{"upstream": 1_000_000}, routing: map[string][]int64{"pub*": {1}}, wantVariants: []string{"public[1m]"}},
		{name: "non-Anthropic listing", platform: service.PlatformOpenAI, mapping: map[string]any{"public": "upstream"},
			windows: map[string]int64{"upstream": 1_000_000}, absent: []string{"public[1m]"}},
		{name: "unmapped defaults", windows: map[string]int64{claude.DefaultModels[0].ID: 1_000_000, "hidden": 1_000_000},
			wantVariants: []string{claude.DefaultModels[0].ID + "[1m]"}, absent: []string{"hidden", "hidden[1m]"}},
		{name: "other platform account metadata", mapping: map[string]any{"public": "upstream"},
			otherAccounts: []service.Account{{ID: 2, Platform: service.PlatformOpenAI, Extra: anthropicModelCatalogExtra(map[string]int64{"upstream": 1_000_000})}}, absent: []string{"public[1m]"}},
		{name: "unsupported model metadata", mapping: map[string]any{"public": "upstream"},
			otherAccounts: []service.Account{{ID: 2, Platform: service.PlatformAnthropic, Credentials: map[string]any{"model_mapping": map[string]any{"private": "private"}}, Extra: anthropicModelCatalogExtra(map[string]int64{"public": 1_000_000})}}, absent: []string{"public[1m]"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			platform := test.platform
			if platform == "" {
				platform = service.PlatformAnthropic
			}
			account := service.Account{ID: 1, Platform: platform, Type: service.AccountTypeOAuth, Credentials: map[string]any{"model_mapping": test.mapping}}
			account.Extra = anthropicModelCatalogExtra(test.windows)
			outsideAccount := service.Account{ID: 3, Platform: service.PlatformAnthropic}
			outsideAccount.Extra = anthropicModelCatalogExtra(map[string]int64{"upstream": 1_000_000})
			h := newGatewayModelsHandlerForTest(&gatewayModelsAccountRepoStub{byGroup: map[int64][]service.Account{
				groupID: append([]service.Account{account}, test.otherAccounts...), groupID + 1: {outsideAccount},
			}})
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/models", nil)
			ctx.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{Group: &service.Group{
				ID: groupID, Platform: platform,
				ModelAllowlist:      service.GroupModelAllowlist{Enabled: test.allowlist != nil, Models: test.allowlist},
				ModelRoutingEnabled: test.routing != nil, ModelRouting: test.routing,
			}})
			h.Models(ctx)
			require.Equal(t, http.StatusOK, rec.Code)
			var response gatewayModelsResponseForTest
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
			ids := modelIDsForTest(response.Data)
			for _, variant := range test.wantVariants {
				require.Contains(t, ids, variant)
			}
			for _, absent := range test.absent {
				require.NotContains(t, ids, absent)
			}
			require.Len(t, mergeModelIDs(ids, nil), len(ids))
		})
	}
}
