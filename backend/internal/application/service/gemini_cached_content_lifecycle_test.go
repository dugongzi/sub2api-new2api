//go:build unit

package service

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGeminiCachedContentUpstreamLifecycle(t *testing.T) {
	response := func(body string) *http.Response {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}
	}
	up := &httpUpstreamRecorder{responses: []*http.Response{
		response(`{"name":"cachedContents/vendor-id","usageMetadata":{"totalTokenCount":123},"expireTime":"2030-01-01T00:10:00Z"}`),
		response(`{"expireTime":"2030-01-01T00:20:00Z"}`),
		response(`{}`),
		response(`{"name":"cachedContents/missing-usage"}`),
	}}
	cfg := &config.Config{}
	svc := NewGeminiCachedContentService(nil, &GeminiMessagesCompatService{cfg: cfg, httpUpstream: up}, cfg)
	account := &Account{ID: 7, Platform: PlatformGemini, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"api_key": "fixture", "base_url": "https://gateway.example",
	}}
	require.False(t, IsGeminiExplicitCacheAccount(account))
	account.Credentials[GeminiExplicitCacheUpstreamCredentialKey] = true
	account.Credentials[GeminiExplicitCacheUpstreamMaxTTLCredentialKey] = 1200
	require.True(t, IsGeminiExplicitCacheAccount(account))
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	req, err := ParseGeminiCachedContentCreateRequest([]byte(`{"model":"models/alias","contents":[{"parts":[{"text":"sample"}]}]}`), now, svc.MaxTTL())
	require.NoError(t, err)
	ttl, ok := req.TTLForAccount(account)
	require.True(t, ok)
	require.Equal(t, 20*time.Minute, ttl)
	created, err := svc.CreateUpstream(t.Context(), account, req, "gemini-3.8-flash", "public", ttl)
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, up.lastReq.Method)
	require.Equal(t, "/v1beta/cachedContents", up.lastReq.URL.Path)
	require.Equal(t, "models/gemini-3.8-flash", gjson.GetBytes(up.lastBody, "model").String())
	require.Equal(t, "1200s", gjson.GetBytes(up.lastBody, "ttl").String())
	require.Equal(t, "sample", gjson.GetBytes(up.lastBody, "contents.0.parts.0.text").String())
	expires, hours := svc.CreationStorage(created.TotalTokenCount, created.ExpireTime, ttl)
	require.Equal(t, now.Add(10*time.Minute), expires)
	require.InDelta(t, 20.5, hours, 1e-9)

	record := &GeminiCachedContent{UpstreamName: created.Name, ExpireTime: expires}
	patched, err := svc.PatchUpstream(t.Context(), account, record, 20*time.Minute)
	require.NoError(t, err)
	require.Equal(t, http.MethodPatch, up.lastReq.Method)
	require.Equal(t, "/v1beta/cachedContents/vendor-id", up.lastReq.URL.Path)
	require.Equal(t, "ttl", up.lastReq.URL.Query().Get("updateMask"))
	require.Equal(t, now.Add(20*time.Minute), patched.ExpireTime)
	require.NoError(t, svc.DeleteUpstream(t.Context(), account, record))
	require.Equal(t, http.MethodDelete, up.lastReq.Method)
	require.Equal(t, "/v1beta/cachedContents/vendor-id", up.lastReq.URL.Path)
	require.Equal(t, []int64{7, 7, 7}, up.accountIDs)
	_, err = svc.CreateUpstream(t.Context(), account, req, "gemini-3.8-flash", "second", ttl)
	var malformed *GeminiCachedContentMalformedResponseError
	require.ErrorAs(t, err, &malformed)
	require.Equal(t, "cachedContents/missing-usage", malformed.Name)
}
