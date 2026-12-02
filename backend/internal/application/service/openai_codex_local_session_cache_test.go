package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCodexLocalOAuthSessionCacheIsolation(t *testing.T) {
	const raw = "shared-client-key"
	const body = `{"prompt_cache_key":"shared-client-key","client_metadata":{"installation_id":"client-install","session_id":"shared-client-key","device_id":"client-device"}}`
	keys := func(apiKeyID, accountID int64) [2]string {
		t.Helper()
		account := &Account{ID: accountID, Platform: PlatformOpenAI, Type: AccountTypeOAuth}
		require.Empty(t, codexAccountIdentityNamespace(account))
		session := isolateOpenAIUpstreamSessionID(apiKeyID, account, raw)
		patched, changed, err := applyCodexAccountIdentityClientMetadataRaw([]byte(body), account, apiKeyID, raw)
		require.NoError(t, err)
		require.True(t, changed)
		cacheKey := gjson.GetBytes(patched, "prompt_cache_key").String()
		require.NotEmpty(t, cacheKey)
		require.NotEqual(t, raw, cacheKey)
		require.Equal(t, gjson.Get(body, "client_metadata").Raw, gjson.GetBytes(patched, "client_metadata").Raw)
		var mapped map[string]any
		require.NoError(t, json.Unmarshal([]byte(body), &mapped))
		require.True(t, applyCodexAccountIdentityClientMetadataMap(mapped, account, apiKeyID, raw))
		encoded, err := json.Marshal(mapped)
		require.NoError(t, err)
		require.JSONEq(t, string(patched), string(encoded))
		h := http.Header{}
		h.Set("x-codex-installation-id", "client-install")
		original := h.Clone()
		applyCodexAccountIdentityHeaders(h, account, apiKeyID)
		require.Equal(t, original, h)
		require.Empty(t, account.Extra)
		return [2]string{session, cacheKey}
	}
	first := keys(77, 11)
	switched := keys(77, 19)
	otherCaller := keys(78, 11)
	for i := range first {
		require.NotEqual(t, first[i], switched[i])
		require.NotEqual(t, first[i], otherCaller[i])
	}
	require.Equal(t, first, keys(77, 11))
}

func TestCodexLocalOAuthSessionCacheFallbackBoundaries(t *testing.T) {
	const raw = "session"
	for _, account := range []*Account{nil, {Platform: PlatformOpenAI, Type: AccountTypeOAuth}, {ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}} {
		require.Equal(t, isolateOpenAISessionID(77, raw), isolateOpenAIUpstreamSessionID(77, account, raw))
		body := map[string]any{"prompt_cache_key": raw}
		require.False(t, applyCodexAccountIdentityClientMetadataMap(body, account, 77, raw))
		require.Equal(t, raw, body["prompt_cache_key"])
	}
	account := &Account{ID: 11, Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	require.Empty(t, isolateOpenAIUpstreamSessionID(77, account, "  "))
	const metadataOnly = `{"client_metadata":{"installation_id":"client-install"}}`
	patched, changed, err := applyCodexAccountIdentityClientMetadataRaw([]byte(metadataOnly), account, 77, "")
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, metadataOnly, string(patched))
}

func TestCodexLocalOAuthSessionCacheOutboundHeaders(t *testing.T) {
	const raw = "client-session"
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	c.Set("api_key", &APIKey{ID: 77})
	svc := &OpenAIGatewayService{}
	build := func(id int64) http.Header {
		t.Helper()
		req, err := svc.buildUpstreamRequest(t.Context(), c, &Account{ID: id, Platform: PlatformOpenAI, Type: AccountTypeOAuth},
			[]byte(`{"model":"gpt-test","prompt_cache_key":"client-session"}`), "fixture-token", true, raw, true)
		require.NoError(t, err)
		return req.Header
	}
	first, switched, retry := build(11), build(19), build(11)
	for _, key := range []string{"session_id", "conversation_id"} {
		require.NotEmpty(t, first.Get(key), key)
		require.NotEmpty(t, switched.Get(key), key)
		require.NotEqual(t, first.Get(key), switched.Get(key), key)
		require.Equal(t, first.Get(key), retry.Get(key), key)
	}
}
