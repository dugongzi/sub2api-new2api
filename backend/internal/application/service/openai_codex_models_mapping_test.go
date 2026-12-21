package service

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCodexManifestAccountMappingPreservesMetadataAndCache(t *testing.T) {
	body := []byte(`{"revision":"fixture","models":[{"slug":"target","future":{"keep":true},"service_tiers":[]},{"slug":"other"}]}`)
	account := &Account{Credentials: map[string]any{"model_mapping": map[string]any{"alias": "target"}}}
	manifest := &OpenAIModelsResponse{Body: body, ETag: `"original"`}
	projected, err := ProjectCodexModelsManifestForAccount(manifest, account, &Group{}, "")
	require.NoError(t, err)
	require.JSONEq(t, `{"revision":"fixture","models":[{"slug":"alias","display_name":"alias","future":{"keep":true},"service_tiers":[]}]}`, string(projected.Body))
	require.Equal(t, body, manifest.Body)
	require.Equal(t, `"original"`, manifest.ETag)
	require.NotEqual(t, manifest.ETag, projected.ETag)
	conditional, err := ProjectCodexModelsManifestForAccount(manifest, account, &Group{}, projected.ETag)
	require.NoError(t, err)
	require.True(t, conditional.NotModified)
}

func TestCodexManifestIdentityMappingKeepsExactBytesAndETag(t *testing.T) {
	body := []byte("{\n \"models\": [ {\"slug\":\"target\",\"future\":true} ]\n}")
	account := &Account{Credentials: map[string]any{"model_mapping": map[string]any{"target": "target"}}}
	manifest := &OpenAIModelsResponse{Body: body, ETag: `"original"`}
	projected, err := ProjectCodexModelsManifestForAccount(manifest, account, &Group{}, "")
	require.NoError(t, err)
	require.True(t, bytes.Equal(body, projected.Body))
	require.Equal(t, manifest.ETag, projected.ETag)
}

func TestCodexManifestNullServiceTiersUsesEmptyArray(t *testing.T) {
	out, err := adjustAPIKeyCodexModelsManifest([]byte(`{"models":[{"slug":"custom","service_tiers":null,"future":"kept"}]}`), nil)
	require.NoError(t, err)
	var envelope struct {
		Models []map[string]json.RawMessage `json:"models"`
	}
	require.NoError(t, json.Unmarshal(out, &envelope))
	require.Equal(t, "[]", string(envelope.Models[0]["service_tiers"]))
	require.Equal(t, `"kept"`, string(envelope.Models[0]["future"]))
}

func TestCodexManifestFallbackAdvertisesUltrafastOnlyForUltrafastModels(t *testing.T) {
	const fast = `{"id":"priority","name":"Fast","description":"Priority processing for lower latency."}`
	const ultra = `{"id":"ultrafast","name":"Ultrafast","description":"Ultra-low latency processing."}`
	for _, model := range []string{"gpt-6-astra", "gpt-6.1-sol", "gpt-6.2-sol", "vendor/gpt-6.2-astra"} {
		require.JSONEq(t, "["+fast+","+ultra+"]", string(codexManifestFallbackServiceTiers(model)), model)
	}
	for _, model := range []string{"gpt-5.6", "gpt-6.3", "gpt-6-sol"} {
		require.JSONEq(t, "["+fast+"]", string(codexManifestFallbackServiceTiers(model)), model)
	}
	body := []byte(`{"models":[{"slug":"gpt-6-astra"},{"slug":"gpt-6-astra","service_tiers":[]},{"slug":"gpt-6-astra","service_tiers":null},{"slug":"gpt-6-astra","service_tiers":[{"id":"custom"}]}]}`)
	out, err := adjustAPIKeyCodexModelsManifest(body, nil)
	require.NoError(t, err)
	var envelope struct {
		Models []map[string]json.RawMessage `json:"models"`
	}
	require.NoError(t, json.Unmarshal(out, &envelope))
	require.Len(t, envelope.Models, 4)
	for i, want := range []string{"[" + fast + "," + ultra + "]", "[]", "[]", `[{"id":"custom"}]`} {
		require.JSONEq(t, want, string(envelope.Models[i]["service_tiers"]))
	}
}

func TestCodexSearchToolBridgeAliasesAndCache(t *testing.T) {
	a := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Extra: map[string]any{"openai_responses_supported": false}, Credentials: map[string]any{"model_mapping": map[string]any{"draw": "gpt-image-1", "text": "gpt-5.4", "off": "explicit-off"}}}
	require.True(t, shouldForwardOpenAIResponsesViaRawChatCompletions(a))
	src := []byte(`{"models":[{"slug":"gpt-image-1"},{"slug":"gpt-5.4"},{"slug":"explicit-off","supports_search_tool":false}]}`)
	manifest := &OpenAIModelsResponse{Body: src, apiKeyUpstream: true}
	projected, err := ProjectCodexModelsManifestForAccount(manifest, a, &Group{}, "")
	require.NoError(t, err)
	var envelope struct {
		Models []map[string]json.RawMessage `json:"models"`
	}
	require.NoError(t, json.Unmarshal(projected.Body, &envelope))
	got := map[string]string{}
	for _, m := range envelope.Models {
		got[string(m["slug"])] = string(m["supports_search_tool"])
	}
	require.Equal(t, map[string]string{`"draw"`: "", `"text"`: "true", `"off"`: "false"}, got)
	require.Equal(t, src, manifest.Body)
	request := openAIModelsRequest{account: a, accountID: 1, useAPIKeyUpstream: true}
	bridge := buildOpenAIModelsCacheKey(request)
	a.Extra["openai_responses_supported"] = true
	require.NotEqual(t, bridge, buildOpenAIModelsCacheKey(request))
	native, err := adjustAPIKeyCodexModelsManifest(src, a)
	require.NoError(t, err)
	require.NotContains(t, string(native), `"supports_search_tool":true`)
}

func TestAdjustAPIKeyCodexManifestSkipsSearchToolForImageModels(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Extra: map[string]any{
		"openai_responses_supported": false,
		"openai_force_image_api":     true,
	}}
	out, err := adjustAPIKeyCodexModelsManifest([]byte(`{"models":[{"slug":"gpt-image-1"},{"slug":"gpt-5.4"}]}`), account)
	require.NoError(t, err)
	var envelope struct {
		Models []map[string]json.RawMessage `json:"models"`
	}
	require.NoError(t, json.Unmarshal(out, &envelope))
	_, imageAdvertised := envelope.Models[0]["supports_search_tool"]
	require.False(t, imageAdvertised)
	require.Equal(t, "true", string(envelope.Models[1]["supports_search_tool"]))
}
