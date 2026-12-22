//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type earlyPinRepo struct {
	AccountRepository
	accounts []Account
}

func (r *earlyPinRepo) ListByGroup(context.Context, int64) ([]Account, error) {
	return r.accounts, nil
}

func TestPinnedOpenAIModelsSources(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"models":[{"slug":"gpt-6.3-astra","context_window":1050000,"max_context_window":1050000,"display_name":"Astra","instructions":"private"},{"slug":"bad-meta","context_window":-1,"max_context_window":"invalid"}]}`)
	}))
	defer srv.Close()
	previous := chatgptCodexModelsURL
	chatgptCodexModelsURL = srv.URL
	defer func() { chatgptCodexModelsURL = previous }()
	var requests atomic.Int32
	svc := newCodexModelsAPIKeyTestService(&codexModelsHTTPUpstreamStub{do: func(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
		if strings.HasPrefix(req.URL.String(), srv.URL+"?") {
			return srv.Client().Do(req)
		}
		requests.Add(1)
		if req.URL.String() != "https://api.openai.com/v1/models" || req.Header.Get("Originator") != "" {
			t.Errorf("unexpected API key request %v", req.URL)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"gpt-image-2","owned_by":"api-provider"},{"id":"gpt-api"}]}`))}, nil
	}})
	oauth, key := newCodexModelsTestAccount(), newCodexModelsAPIKeyTestAccount("")
	oauth.Extra = map[string]any{"openai_passthrough": true}
	for _, a := range []*Account{oauth, key} {
		a.Status = StatusActive
		a.Schedulable = true
		a.GroupIDs = []int64{45}
	}
	svc.accountRepo = &earlyPinRepo{accounts: []Account{*key, *oauth}}
	pins := &GroupCodexModelsManifestConfig{Enabled: true, AccountIDs: []int64{1, 2}}
	g := &Group{ID: 45, Platform: PlatformOpenAI, CodexModelsManifestConfig: *pins, AllowImageGeneration: true}
	m, first, err := svc.FetchPinnedOpenAIModelsList(t.Context(), g, 1, "")
	require.NoError(t, err)
	require.Equal(t, int64(1), first.ID)
	require.NotContains(t, string(m.Body), "private")
	require.Equal(t, "gpt-6.3-astra", gjson.GetBytes(m.Body, "data.0.id").Str)
	require.EqualValues(t, 1050000, gjson.GetBytes(m.Body, "data.0.context_window").Int())
	require.EqualValues(t, 1050000, gjson.GetBytes(m.Body, "data.0.max_context_window").Int())
	require.False(t, gjson.GetBytes(m.Body, "data.1.context_window").Exists())
	require.False(t, gjson.GetBytes(m.Body, "data.1.max_context_window").Exists())
	require.Equal(t, "api-provider", gjson.GetBytes(m.Body, `data.#(id=="gpt-image-2").owned_by`).Str)
	require.Contains(t, string(m.Body), "gpt-image-2.6-flare")
	again, _, err := svc.FetchPinnedOpenAIModelsList(t.Context(), g, 1, m.ETag)
	require.NoError(t, err)
	require.True(t, again.NotModified)
	require.EqualValues(t, 1, requests.Load())

	g.CodexModelsManifestConfig.AccountIDs = []int64{1}
	g.AllowImageGeneration = false
	m, _, err = svc.FetchPinnedOpenAIModelsList(t.Context(), g, 1, "")
	require.NoError(t, err)
	require.NotContains(t, string(m.Body), "gpt-image")
}
