package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/typesafe"
	"github.com/stretchr/testify/require"
)

func TestContentModerationEngineProfilesPreserveLegacyConfig(t *testing.T) {
	repo := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyContentModerationConfig: `{"enabled":true,"mode":"pre_block","api_key":"old-openai-key","base_url":"https://openai.example","model":"omni","thresholds":{"sexual":0.65},"auto_ban_enabled":true}`,
	}}
	s := &ContentModerationService{settingRepo: repo}
	view, err := s.GetConfig(context.Background())
	require.NoError(t, err)
	require.Equal(t, ContentModerationEngineOpenAI, view.Engine)
	require.Equal(t, 1, view.APIKeyCount)
	require.Equal(t, 0.8, view.EngineConfigs[ContentModerationEngineTypeSafe].Thresholds["sexual"])

	engine := ContentModerationEngineTypeSafe
	base := "https://typesafe.example"
	model := "jev-test"
	keys := []string{"new-typesafe-key"}
	thresholds := map[string]float64{"sexual": 0.92}
	view, err = s.UpdateConfig(context.Background(), UpdateContentModerationConfigInput{
		Engine: &engine, BaseURL: &base, Model: &model, APIKeys: &keys, Thresholds: &thresholds,
	})
	require.NoError(t, err)
	require.Equal(t, base, view.BaseURL)
	require.Equal(t, 0.92, view.Thresholds["sexual"])
	require.True(t, view.AutoBanEnabled)
	require.Equal(t, "pre_block", view.Mode)

	var stored ContentModerationConfig
	require.NoError(t, json.Unmarshal([]byte(repo.values[SettingKeyContentModerationConfig]), &stored))
	require.Equal(t, "https://openai.example", stored.BaseURL)
	require.Equal(t, []string{"old-openai-key"}, stored.APIKeys)
	require.Equal(t, keys, stored.TypeSafe.APIKeys)
	serialized, err := json.Marshal(view)
	require.NoError(t, err)
	require.NotContains(t, string(serialized), "new-typesafe-key")
	require.NotContains(t, string(serialized), "old-openai-key")
}

func TestContentModerationTypeSafeAuditsTextAndRecordsSkippedImages(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		require.Equal(t, "/v1/systemone", r.URL.Path)
		var request typesafe.Request
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		require.Equal(t, "需要审核的文字", request.State)
		require.Len(t, request.Questions, len(ContentModerationCategories()))
		for _, category := range ContentModerationCategories() {
			question, ok := request.Questions[category]
			require.True(t, ok, "missing TypeSafe question for %s", category)
			require.Equal(t, "noul", question.Type, "unexpected TypeSafe question type for %s", category)
			require.NotEmpty(t, question.Instructions, "missing TypeSafe instructions for %s", category)
		}
		answers := map[string]any{}
		for _, category := range ContentModerationCategories() {
			answers[category] = map[string]any{"type": "noul", "noul": 0.1}
		}
		answers["sexual"] = map[string]any{"type": "noul", "noul": 0.9}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"model": "jev-fixed", "answers": answers}))
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Engine = ContentModerationEngineTypeSafe
	cfg.BaseURL = server.URL
	cfg.Model = "jev-latest"
	cfg.APIKeys = []string{"test-key"}
	s := &ContentModerationService{httpClient: server.Client()}
	content := ContentModerationInput{Text: "需要审核的文字", Images: []string{"https://private.invalid/image.png"}}
	result, err := s.callModeration(context.Background(), cfg, content.ModerationInput())
	require.NoError(t, err)
	require.Equal(t, int32(1), calls.Load())
	require.Len(t, result.CategoryScores, len(ContentModerationCategories()))
	require.Equal(t, &ContentModerationEngineMeta{Engine: ContentModerationEngineTypeSafe, Model: "jev-fixed", RulesVersion: TypeSafeModerationRulesVersion, SkippedImages: 1}, result.EngineMeta)

	_, err = s.callModeration(context.Background(), cfg, ContentModerationInput{Images: content.Images}.ModerationInput())
	require.ErrorContains(t, err, "no text to audit")
	require.Equal(t, int32(1), calls.Load())
}

func TestContentModerationTypeSafeFailureOpenAndKeyHealthIsolated(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	repo := &contentModerationTestRepo{}
	s := &ContentModerationService{httpClient: server.Client(), repo: repo}
	cfg := defaultContentModerationConfig()
	cfg.Engine = ContentModerationEngineTypeSafe
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"shared-key"}
	cfg.RecordNonHits = true
	decision := s.checkSync(context.Background(), ContentModerationCheckInput{UserID: 123, Model: "business-model", Provider: "business-provider"}, cfg, ContentModerationInput{Text: "normal text"}, "hash", nil, true)
	require.True(t, decision.Allowed)
	require.False(t, decision.Flagged)
	require.Equal(t, int32(1), calls.Load())
	require.Len(t, repo.logs, 1)
	require.Equal(t, ContentModerationActionError, repo.logs[0].Action)
	require.False(t, repo.logs[0].Flagged)
	require.Equal(t, ContentModerationEngineTypeSafe, repo.logs[0].EngineMeta.Engine)
	require.Empty(t, repo.logs[0].EngineMeta.Model)
	require.True(t, s.isAPIKeyFrozen("shared-key", time.Now(), ContentModerationEngineTypeSafe))
	require.False(t, s.isAPIKeyFrozen("shared-key", time.Now(), ContentModerationEngineOpenAI))
	require.Equal(t, "frozen", s.apiKeyStatuses(cfg.APIKeys, ContentModerationEngineTypeSafe)[0].Status)
	require.Equal(t, "unknown", s.apiKeyStatuses(cfg.APIKeys, ContentModerationEngineOpenAI)[0].Status)
}

func TestContentModerationTypeSafeTestDoesNotSwitchActiveEngine(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer typesafe-key", r.Header.Get("Authorization"))
		require.Equal(t, "/v1/systemone", r.URL.Path)
		answers := map[string]any{}
		for _, category := range ContentModerationCategories() {
			answers[category] = map[string]any{"type": "noul", "noul": 0.4}
		}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"model": "jev-test", "answers": answers}))
	}))
	defer server.Close()

	repo := &contentModerationTestSettingRepo{values: map[string]string{}}
	cfg := defaultContentModerationConfig()
	cfg.APIKeys = []string{"openai-key"}
	cfg.TypeSafe = moderationEngineDefaults(ContentModerationEngineTypeSafe)
	cfg.TypeSafe.APIKeys = []string{"typesafe-key"}
	cfg.TypeSafe.BaseURL = server.URL
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	repo.values[SettingKeyContentModerationConfig] = string(raw)
	s := &ContentModerationService{settingRepo: repo, httpClient: server.Client()}
	thresholds := map[string]float64{"sexual": 0.3}
	result, err := s.TestAPIKeys(context.Background(), TestContentModerationAPIKeysInput{Engine: ContentModerationEngineTypeSafe, Prompt: "test", Thresholds: &thresholds})
	require.NoError(t, err)
	require.NotNil(t, result.AuditResult)
	require.True(t, result.AuditResult.Flagged)
	require.Equal(t, "jev-test", result.AuditResult.EngineMeta.Model)
	require.Equal(t, string(raw), repo.values[SettingKeyContentModerationConfig])
}

func TestContentModerationTypeSafeProfileStaysIsolatedDuringRuntimeSwitch(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.APIKeys = []string{"openai-key"}
	cfg.BaseURL = "https://openai.example"
	cfg.Model = "omni-legacy"
	cfg.TypeSafe = moderationEngineDefaults(ContentModerationEngineTypeSafe)
	cfg.TypeSafe.APIKeys = []string{"typesafe-key"}
	cfg.TypeSafe.Thresholds["sexual"] = 0.91
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	repo := &contentModerationRuntimeSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(raw),
	}}
	s := runtimeCacheTestService(repo, time.Hour)
	old, err := s.loadRuntimeSnapshot(context.Background())
	require.NoError(t, err)

	engine := ContentModerationEngineTypeSafe
	_, err = s.UpdateConfig(context.Background(), UpdateContentModerationConfigInput{Engine: &engine})
	require.NoError(t, err)
	current, err := s.loadRuntimeSnapshot(context.Background())
	require.NoError(t, err)
	require.Equal(t, ContentModerationEngineTypeSafe, current.config.Engine)
	active := current.config.effectiveEngine(current.config.Engine)
	require.Equal(t, []string{"typesafe-key"}, active.apiKeys())
	require.Equal(t, 0.91, active.Thresholds["sexual"])
	require.Equal(t, ContentModerationEngineOpenAI, old.config.Engine)
	require.Equal(t, []string{"openai-key"}, old.config.apiKeys())
	require.Equal(t, "https://openai.example", old.config.BaseURL)
	require.Equal(t, "omni-legacy", old.config.Model)

	status, err := s.GetStatus(context.Background())
	require.NoError(t, err)
	require.Equal(t, ContentModerationEngineTypeSafe, status.Engine)
	require.Equal(t, scopedModerationKeyHash("typesafe-key", ContentModerationEngineTypeSafe), status.APIKeyStatuses[0].KeyHash)
}

func TestContentModerationUnconfiguredTypeSafeDoesNotCallOpenAIProvider(t *testing.T) {
	var providerCalls atomic.Int32
	openAIRequest := make(chan moderationAPIRequest, 1)
	openAIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerCalls.Add(1)
		if r.URL.Path != "/v1/moderations" {
			t.Errorf("legacy OpenAI path changed: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer legacy-openai-key" {
			t.Errorf("legacy OpenAI authorization changed: %q", got)
		}
		var request moderationAPIRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode legacy OpenAI request: %v", err)
		}
		openAIRequest <- request
		_, _ = w.Write([]byte(`{"model":"omni-legacy","results":[{"flagged":false,"category_scores":{"sexual":0.1}}]}`))
	}))
	defer openAIServer.Close()

	cfg, err := parseContentModerationConfig(`{"enabled":true,"mode":"pre_block","api_key":"legacy-openai-key","base_url":"` + openAIServer.URL + `","model":"omni-legacy","thresholds":{"sexual":0.65}}`)
	require.NoError(t, err)
	require.NotNil(t, cfg.TypeSafe)
	require.Empty(t, cfg.TypeSafe.APIKeys)
	require.Equal(t, ContentModerationEngineOpenAI, cfg.Engine)
	require.Equal(t, "omni-legacy", cfg.Model)

	s := &ContentModerationService{httpClient: openAIServer.Client()}
	result, err := s.callModerationOnceWithInput(context.Background(), cfg, "legacy-openai-key", "review legacy text", nil)
	require.NoError(t, err)
	require.False(t, result.Flagged)
	require.Equal(t, &ContentModerationEngineMeta{Engine: ContentModerationEngineOpenAI, Model: "omni-legacy"}, result.EngineMeta)
	require.Equal(t, moderationAPIRequest{Model: "omni-legacy", Input: "review legacy text"}, <-openAIRequest)
	require.EqualValues(t, 1, providerCalls.Load())

	typeSafeCfg := cfg.effectiveEngine(ContentModerationEngineTypeSafe)
	typeSafeSvc := &ContentModerationService{httpClient: openAIServer.Client()}
	_, err = typeSafeSvc.callModeration(context.Background(), typeSafeCfg, "review legacy text")
	require.ErrorContains(t, err, "no moderation api key available")
	require.EqualValues(t, 1, providerCalls.Load(), "unconfigured TypeSafe must not fall back to OpenAI")
}
