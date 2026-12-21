package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContentModerationEngineRejectsUnknownSelectionAndProfile(t *testing.T) {
	unknown := "unknown-engine"
	for _, input := range []UpdateContentModerationConfigInput{
		{Engine: &unknown},
		{EngineConfigs: map[string]UpdateContentModerationEngineInput{unknown: {}}},
	} {
		repo := &contentModerationTestSettingRepo{values: map[string]string{}}
		svc := &ContentModerationService{settingRepo: repo}
		_, err := svc.UpdateConfig(t.Context(), input)
		require.Error(t, err)
		require.Empty(t, repo.values)
	}
}

func TestContentModerationLegacyConfigKeepsOpenAIEngine(t *testing.T) {
	cfg, err := parseContentModerationConfig(`{"enabled":true,"mode":"pre_block","base_url":"https://moderation.example","model":"omni-legacy","api_key":"legacy-key","thresholds":{"sexual":0.65}}`)
	require.NoError(t, err)
	require.Equal(t, ContentModerationEngineOpenAI, cfg.Engine)
	require.Equal(t, "https://moderation.example", cfg.BaseURL)
	require.Equal(t, "omni-legacy", cfg.Model)
	require.Equal(t, []string{"legacy-key"}, cfg.apiKeys())
	require.Equal(t, 0.65, cfg.Thresholds["sexual"])

	var request moderationAPIRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/moderations", r.URL.Path)
		require.Equal(t, "Bearer legacy-key", r.Header.Get("Authorization"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		_, _ = w.Write([]byte(`{"model":"omni-legacy","results":[{"flagged":false,"category_scores":{"sexual":0.1}}]}`))
	}))
	defer server.Close()
	cfg.BaseURL = server.URL
	service := &ContentModerationService{httpClient: server.Client()}
	result, err := service.callModerationOnceWithInput(context.Background(), cfg, "legacy-key", "review this", nil)
	require.NoError(t, err)
	require.Equal(t, "omni-legacy", request.Model)
	require.Equal(t, "review this", request.Input)
	require.False(t, result.Flagged)
	require.Equal(t, 0.1, result.CategoryScores["sexual"])
}
