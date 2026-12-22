package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGrokFlatErrorsDoNotBroadenOtherPlatformModelFailover(t *testing.T) {
	for _, body := range []string{
		`{"object":"error","message":"model not found: foo","type":"BadRequestError","param":null,"code":400}`,
		`{"code":"invalid_argument","message":"Unknown model: foo"}`,
		`{"error":{"message":"The model is not supported"},"code":"bad_request"}`,
	} {
		t.Run(body, func(t *testing.T) {
			require.False(t, isUpstreamModelNotFoundError(http.StatusBadRequest, []byte(body)))
		})
	}
}

func TestCodexPassthroughModelFilterRetainsSourceNamesAndSharedManifest(t *testing.T) {
	body := []byte(`{"models":[{"slug":"qwen-max","display_name":"Qwen"},{"slug":"qwen-plus"},{"slug":"gpt-6.1-sol"}]}`)
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Extra:       map[string]any{"openai_passthrough": true, "openai_passthrough_model_filter": true},
		Credentials: map[string]any{"model_mapping": map[string]any{"qwen-*": "must-not-rewrite", "absent": "gpt-6.1-sol"}}}
	manifest := &OpenAIModelsResponse{Body: body, ETag: `"shared"`}
	got, err := ProjectCodexModelsManifestForAccount(manifest, account, nil, "")
	require.NoError(t, err)
	require.JSONEq(t, `{"models":[{"slug":"qwen-max","display_name":"Qwen"},{"slug":"qwen-plus"}]}`, string(got.Body))
	require.Equal(t, body, manifest.Body)
	require.NotEqual(t, manifest.ETag, got.ETag)
}

func TestPinnedManifestAuthSnapshotRoundTrip(t *testing.T) {
	group := &Group{ID: 31, Platform: PlatformOpenAI, Status: StatusActive}
	svc := &APIKeyService{}
	key := &APIKey{ID: 1, UserID: 2, User: &User{ID: 2, Status: StatusActive}, Group: group, GroupID: &group.ID}
	for _, enabled := range []bool{false, true} {
		if enabled {
			group.CodexModelsManifestConfig = GroupCodexModelsManifestConfig{Enabled: true, AccountIDs: []int64{3, 2}}
		}
		raw, err := json.Marshal(svc.snapshotFromAPIKey(t.Context(), key))
		require.NoError(t, err)
		var snap APIKeyAuthSnapshot
		require.NoError(t, json.Unmarshal(raw, &snap))
		decoded := svc.snapshotToAPIKey("sk-test", &snap)
		require.Equal(t, enabled, decoded.Group.CodexModelsManifestConfig.Enabled)
		require.Equal(t, group.CodexModelsManifestConfig, decoded.Group.CodexModelsManifestConfig)
	}
}

func TestAutoResetCreditCandidatesStayPrivateAndTargeted(t *testing.T) {
	now := time.Now().UTC()
	account := &Account{ID: 100, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Credentials: map[string]any{"chatgpt_account_id": "fixture-parent"}}
	repo := &stubQuotaAccountRepo{accounts: map[int64]*Account{100: account}}
	tokens := &stubQuotaTokenCache{tokens: map[string]string{OpenAITokenCacheKey(account): "fixture-token"}}
	var requests []map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/backend-api/wham/usage":
			_, _ = w.Write([]byte(`{"rate_limit_reset_credits":{"available_count":1}}`))
		case "/backend-api/wham/rate-limit-reset-credits":
			_, _ = fmt.Fprintf(w, `{"available_count":1,"credits":[{"id":"private-credit-id","expires_at":%q}]}`, now.Add(time.Hour).Format(time.RFC3339))
		case "/backend-api/wham/rate-limit-reset-credits/consume":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			requests = append(requests, body)
			_, _ = w.Write([]byte(`{"code":"ok","windows_reset":2}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	svc := NewOpenAIQuotaService(repo, nil, NewOpenAITokenProvider(repo, tokens, nil), newQuotaRedirectingFactory(srv))
	usage, err := svc.QueryUsage(context.Background(), 100)
	require.NoError(t, err)
	require.Len(t, usage.autoResetCandidates, 1)
	require.Equal(t, "private-credit-id", usage.autoResetCandidates[0].ID)
	public, err := json.Marshal(usage)
	require.NoError(t, err)
	require.NotContains(t, string(public), "private-credit-id")
	for range 2 {
		result, err := svc.ResetCreditTargeted(context.Background(), 100, "private-credit-id", "stable-redeem-id")
		require.NoError(t, err)
		require.Equal(t, 2, result.WindowsReset)
	}
	require.Len(t, requests, 2)
	require.Equal(t, requests[0], requests[1])
	require.Equal(t, map[string]string{"credit_id": "private-credit-id", "redeem_request_id": "stable-redeem-id"}, requests[0])
	capture := &quotaAccountTransportCapture{responseBody: `{"code":"ok","windows_reset":2}`}
	svc.SetHTTPUpstream(capture, nil)
	_, err = svc.resetCreditWithAccountTransport(context.Background(), 100, "private-credit-id", "stable-redeem-id")
	require.NoError(t, err)
	var accountBody map[string]string
	require.NoError(t, json.Unmarshal([]byte(capture.requestBody), &accountBody))
	require.Equal(t, requests[0], accountBody)
}

func TestOpenAIAutoResetNotifyIsBounded(t *testing.T) {
	svc := NewOpenAIQuotaAutoResetService(nil, nil, nil, nil, nil, nil, nil)
	defer svc.Stop()
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() { svc.Notify(1) })
	}
	wg.Wait()
	require.Len(t, svc.queue, 1)
	for id := int64(2); id <= int64(cap(svc.queue))+1; id++ {
		svc.Notify(id)
	}
	require.Len(t, svc.queue, openAIAutoResetQueueCapacity)
	count := 0
	svc.pending.Range(func(_, _ any) bool {
		count++
		return true
	})
	require.Equal(t, len(svc.queue), count)
}

func TestAutoResetPartialPatchCannotDisableFinalCondition(t *testing.T) {
	a := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth, Extra: map[string]any{
		OpenAIAutoResetCreditEnabledExtraKey:     true,
		OpenAIAutoResetCredit5hDisabledExtraKey:  true,
		OpenAIAutoResetCredit7dThresholdExtraKey: 0.7,
	}}
	patch := map[string]any{OpenAIAutoResetCredit7dDisabledExtraKey: true}
	_, err := normalizeOpenAIAutoResetCreditUpdate(a, a.Type, patch)
	require.Error(t, err)
	require.Len(t, patch, 1)
	patch[OpenAIAutoResetCreditEnabledExtraKey] = false
	got, err := normalizeOpenAIAutoResetCreditUpdate(a, a.Type, patch)
	require.NoError(t, err)
	require.Equal(t, 0.7, got[OpenAIAutoResetCredit7dThresholdExtraKey])
	require.Equal(t, true, got[OpenAIAutoResetCredit5hDisabledExtraKey])
	_, err = normalizeOpenAIAutoResetCreditUpdate(a, AccountTypeAPIKey, patch)
	require.Error(t, err)
}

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
