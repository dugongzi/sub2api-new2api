//go:build unit

package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSettingHandler_SaveEchoMatchesGet(t *testing.T) {
	for _, tc := range []struct {
		name         string
		searchConfig string
		wantSearch   bool
	}{
		{"enabled with provider", `{"enabled":true,"providers":[{"type":"brave"}]}`, true},
		{"enabled without providers", `{"enabled":true,"providers":[]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, repo := newStepUpSwitchTestHandler(t, map[string]string{
				service.SettingKeyWebSearchEmulationConfig:    tc.searchConfig,
				service.SettingKeyAccountSchedulingThresholds: `{"openai":88}`,
			})
			put := doUpdateSettings(t, h, map[string]any{
				"account_scheduling_thresholds": map[string]int{"openai": 71},
			}, nil)
			require.Equal(t, http.StatusOK, put.Code, put.Body.String())
			var stored map[string]int
			require.NoError(t, json.Unmarshal([]byte(repo.values[service.SettingKeyAccountSchedulingThresholds]), &stored))
			require.Equal(t, 71, stored["openai"])
			require.Equal(t, 100, stored["anthropic"], "save fills the omitted platform default")
			require.JSONEq(t, tc.searchConfig, repo.values[service.SettingKeyWebSearchEmulationConfig])

			get := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(get)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings", nil)
			h.GetSettings(c)
			require.Equal(t, http.StatusOK, get.Code, get.Body.String())

			for _, response := range []*httptest.ResponseRecorder{put, get} {
				var body struct {
					Data struct {
						Thresholds    map[string]int `json:"account_scheduling_thresholds"`
						SearchEnabled *bool          `json:"web_search_emulation_enabled"`
					} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
				require.Equal(t, stored, body.Data.Thresholds)
				require.NotNil(t, body.Data.SearchEnabled)
				require.Equal(t, tc.wantSearch, *body.Data.SearchEnabled)
			}
		})
	}
}
