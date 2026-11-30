//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/modelcatalog"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGPT61CompatEffortAliases(t *testing.T) {
	for _, model := range []string{"gpt-6.1-sol", "gpt-6.1-terra"} {
		for _, effort := range []string{"none", "low", "medium", "high", "xhigh", "max"} {
			req := &apicompat.AnthropicRequest{Model: "openai/" + model + "-" + effort}
			applyOpenAICompatModelNormalization(req)
			require.Equal(t, model, req.Model)
			require.NotNil(t, req.OutputConfig)
			require.Equal(t, effort, req.OutputConfig.Effort)
			converted, err := apicompat.AnthropicToResponses(req)
			require.NoError(t, err)
			require.Equal(t, effort, converted.Reasoning.Effort)
			req.Thinking = &apicompat.AnthropicThinking{Type: "disabled"}
			converted, err = apicompat.AnthropicToResponses(req)
			require.NoError(t, err)
			require.Equal(t, "none", converted.Reasoning.Effort)
		}
	}
	req := &apicompat.AnthropicRequest{Model: "gpt-6.1-terra-max", OutputConfig: &apicompat.AnthropicOutputConfig{Effort: "low"}}
	applyOpenAICompatModelNormalization(req)
	require.Equal(t, "low", req.OutputConfig.Effort)
}
func TestMappedGPT62RejectsUnsupportedEffort(t *testing.T) {
	account := rawChatCompletionsTestAccount()
	account.Credentials["model_mapping"] = map[string]any{"alias": "gpt-6.2-sol"}
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusBadRequest,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"upstream reached"}}`)),
	}}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
	body := []byte(`{"model":"alias","messages":[{"role":"user","content":"hi"}],"reasoning_effort":"none"}`)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(body))
	_, err := svc.forwardAsRawChatCompletionsWithStartTime(context.Background(), c, account, body, "", time.Now())
	require.ErrorContains(t, err, "does not support reasoning effort")
	require.Equal(t, http.StatusBadRequest, recorder.Code)
	require.Empty(t, upstream.requests)
}

func TestMappedGPT62AllowedEffort(t *testing.T) {
	for _, tc := range []struct{ client, target, effort string }{
		{"gpt-6.2-astra", "gpt-6.1-terra", "none"},
		{"alias", "gpt-6.2-sol", "max"},
		{"alias", "gpt-6.2-astra", "max"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			account := rawChatCompletionsTestAccount()
			account.Credentials["model_mapping"] = map[string]any{tc.client: tc.target}
			upstream := &httpUpstreamRecorder{resp: catalogHTTPResponse(`{"id":"c","choices":[{"message":{"role":"assistant","content":"ok"}}]}`)}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			body := []byte(fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"hi"}],"reasoning_effort":%q}`, tc.client, tc.effort))
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(body))
			_, err := svc.forwardAsRawChatCompletionsWithStartTime(context.Background(), c, account, body, "", time.Now())
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, rec.Code)
			require.Len(t, upstream.requests, 1)
			var sent map[string]any
			require.NoError(t, json.Unmarshal(upstream.lastBody, &sent))
			require.Equal(t, tc.target, sent["model"])
			require.Equal(t, tc.effort, sent["reasoning_effort"])
		})
	}
}

func TestD5MessagesMappedEffort(t *testing.T) {
	for _, route := range []string{"responses", "chat"} {
		for _, tc := range []struct{ name, client, mapped, compact, fields, from, to, want string }{
			{"raw_before_policy", "alias", "gpt-6.2-sol", "", `"output_config":{"effort":"minimal"}`, "minimal", "high", ""},
			{"wire_after_policy", "alias", "gpt-6.2-astra", "", `"output_config":{"effort":"high"}`, "high", "minimal", ""},
			{"disabled", "alias", "gpt-6.2-sol", "", `"thinking":{"type":"disabled"},"output_config":{"effort":"high"}`, "", "", ""},
			{"conflict_nested", "alias", "gpt-6.1-sol", "", `"reasoning":{"effort":"none"},"output_config":{"effort":"high"}`, "", "", ""},
			{"conflict_flat", "alias", "gpt-6.1-terra", "", `"reasoning":{"effort":"high"},"reasoning_effort":"minimal"`, "", "", ""},
			{"model_suffix", "openai/gpt-6.2-sol-none", "gpt-6.2-sol", "", `"output_config":{"effort":"high"}`, "", "", ""},
			{"business_suffix", "business-none", "gpt-6.2-sol", "", `"output_config":{"effort":"max"}`, "", "", "max"},
			{"terra_none", "gpt-6.2-astra", "gpt-6.1-terra", "", `"thinking":{"type":"disabled"}`, "", "", "none"},
			{"compact_allow", "alias", "gpt-6.2-sol", "gpt-6.1-terra", `"output_config":{"effort":"none"}`, "", "", "none"},
			{"compact_reject", "alias", "gpt-6.1-terra", "gpt-6.2-sol", `"reasoning_effort":"none","output_config":{"effort":"high"}`, "", "", ""},
		} {
			if tc.compact != "" && route == "chat" {
				continue
			} // Chat compact uses a separate chunk/merge path.
			for _, stream := range []bool{false, true} {
				if stream && tc.want != "" {
					continue
				}
				t.Run(fmt.Sprintf("%s/%s/stream=%t", route, tc.name, stream), func(t *testing.T) {
					account := rawChatCompletionsTestAccount()
					target, content := tc.mapped, "hi"
					if tc.compact != "" {
						target, content = tc.compact, testClaudeCodeCompactPrompt()
						account.Credentials["compact_model_mapping"] = map[string]any{tc.mapped: target}
					}
					path, field := "/v1/responses", "reasoning.effort"
					resp := testOpenAICompatSSECompletedResponse("resp_ok", target, "ok", 1, 1)
					if route == "chat" {
						account = forceChatMessagesFallbackAccount()
						path, field = "/v1/chat/completions", "reasoning_effort"
						resp = catalogHTTPResponse(`{"id":"c","choices":[{"message":{"role":"assistant","content":"ok"}}]}`)
					}
					account.Credentials["model_mapping"] = map[string]any{tc.client: tc.mapped}
					up := &httpUpstreamRecorder{resp: resp}
					svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: up}
					body := []byte(fmt.Sprintf(`{"model":%q,"max_tokens":16,"stream":%t,"messages":[{"role":"user","content":%s}],%s}`, tc.client, stream, quoteCompactJSON(content), tc.fields))
					rec := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(rec)
					c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))
					ctx := context.Background()
					if tc.from != "" {
						ctx = WithOpenAIReasoningEffortPolicy(ctx, "", []ReasoningEffortMapping{{From: tc.from, To: tc.to}}, "")
					}
					_, err := svc.ForwardAsAnthropic(ctx, c, account, body, "", "")
					if tc.want == "" {
						require.Empty(t, up.requests)
						require.ErrorContains(t, err, "does not support reasoning effort")
						require.Equal(t, http.StatusBadRequest, rec.Code)
						require.Equal(t, "error", gjson.Get(rec.Body.String(), "type").String())
						require.Equal(t, "invalid_request_error", gjson.Get(rec.Body.String(), "error.type").String())
						require.Contains(t, gjson.Get(rec.Body.String(), "error.message").String(), target)
						return
					}
					require.NoError(t, err)
					require.Equal(t, http.StatusOK, rec.Code)
					require.Len(t, up.requests, 1)
					require.Equal(t, path, up.lastReq.URL.Path)
					require.Equal(t, target, gjson.GetBytes(up.lastBody, "model").String())
					require.Equal(t, tc.want, gjson.GetBytes(up.lastBody, field).String())
				})
			}
		}
	}
}

func TestGPT61ChatOnlyToolGateUsesMappedModel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, model := range []string{"gpt-6.1-sol", "gpt-6.1-terra", "gpt-6.2-sol", "gpt-6.2-astra"} {
		for _, entry := range []string{"chat", "functions", "responses", "messages"} {
			for _, stream := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/stream=%t", model, entry, stream), func(t *testing.T) {
					account := rawChatCompletionsTestAccount()
					account.Credentials["model_mapping"] = map[string]any{"alias": model}
					upstream := &httpUpstreamRecorder{}
					svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
					var body []byte
					switch entry {
					case "chat":
						body = []byte(fmt.Sprintf(`{"model":"alias","messages":[{"role":"user","content":"hi"}],"tools":[{"type":"function","name":"lookup","function":{"name":"lookup","parameters":{}}}],"stream":%t}`, stream))
					case "functions":
						body = []byte(fmt.Sprintf(`{"model":"alias","messages":[{"role":"user","content":"hi"}],"functions":[{"name":"lookup","parameters":{}}],"stream":%t}`, stream))
					case "responses":
						body = []byte(fmt.Sprintf(`{"model":"alias","input":"hi","tools":[{"type":"function","name":"lookup","parameters":{}}],"stream":%t}`, stream))
					case "messages":
						body = []byte(fmt.Sprintf(`{"model":"alias","messages":[{"role":"user","content":"hi"}],"max_tokens":10,"tools":[{"name":"lookup","input_schema":{"type":"object"}}],"stream":%t}`, stream))
					}
					rec := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(rec)
					c.Request = httptest.NewRequest("POST", "/fixture", bytes.NewReader(body))
					var err error
					switch entry {
					case "chat", "functions":
						_, err = svc.forwardAsRawChatCompletionsWithStartTime(context.Background(), c, account, body, "", time.Now())
					case "responses":
						_, err = svc.forwardResponsesViaRawChatCompletions(context.Background(), c, account, body, time.Now())
					case "messages":
						_, err = svc.forwardAnthropicViaRawChatCompletions(context.Background(), c, account, body, "")
					}
					require.Error(t, err)
					require.Contains(t, err.Error(), model+" requires Responses")
					require.Equal(t, http.StatusBadRequest, rec.Code)
					if entry == "messages" {
						require.Equal(t, "error", gjson.Get(rec.Body.String(), "type").String())
						require.Equal(t, "invalid_request_error", gjson.Get(rec.Body.String(), "error.type").String())
					} else {
						require.False(t, gjson.Get(rec.Body.String(), "type").Exists())
						require.Equal(t, "invalid_request_error", gjson.Get(rec.Body.String(), "error.type").String())
					}
					require.Contains(t, gjson.Get(rec.Body.String(), "error.message").String(), model)
					if entry == "chat" || entry == "functions" {
						require.True(t, IsResponseCommitted(c))
					}
					require.Empty(t, upstream.requests)
				})
			}
		}
	}
}
func TestGrokCatalogMalformedResponsesNeverPersist(t *testing.T) {
	for _, raw := range []string{`{"error":"failed","data":[{"id":"grok-4.6"}]}`, `{"data":null}`, `{"data":[null]}`, `{"data":[1]}`, `{"data":[{}]}`, `{"data":["bad id"]}`, `{}`, `null`} {
		ids, err := extractGrokUpstreamModelIDs([]byte(raw))
		require.Error(t, err, raw)
		require.Empty(t, ids)
	}
	ids, err := extractGrokUpstreamModelIDs([]byte(`{"data":["grok-4.6",{"name":"Display","_meta":{"model":"grok-4.5"}}]}`))
	require.NoError(t, err)
	require.Equal(t, []string{"grok-4.5", "grok-4.6"}, ids)
	account := &Account{ID: 1, Platform: PlatformGrok, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture", "base_url": "https://upstream.example/v1"}, Extra: map[string]any{"other": "kept"}}
	upstream := &httpUpstreamRecorder{responses: []*http.Response{catalogHTTPResponse(`{"data":[{"id":"grok-4.6"}]}`)}}
	repo := &sync20261027Repo{updates: map[int64]map[string]any{}}
	svc := &AccountTestService{accountRepo: repo, httpUpstream: upstream, cfg: upstreamModelSyncTestConfig()}
	catalog, err := svc.SyncUpstreamModelCatalog(context.Background(), account)
	require.NoError(t, err)
	require.NotEmpty(t, catalog.DiscoveryScope)
	require.Equal(t, "fresh", GetGrokModelDiagnostics(account).State)
	before, _ := json.Marshal(repo.updates)
	upstream.responses = []*http.Response{catalogHTTPResponse(`{"data":[{"id":"grok-4.5"}],"has_more":true}`)}
	_, err = svc.SyncUpstreamModelCatalog(context.Background(), account)
	require.Error(t, err)
	after, _ := json.Marshal(repo.updates)
	require.Equal(t, string(before), string(after))
	account.Credentials["base_url"] = "https://changed.example/v1"
	require.Equal(t, "source_changed", GetGrokModelDiagnostics(account).State)
}
func TestGrokResponsesPropagateAuditForJSONAndSSE(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, stream := range []bool{false, true} {
		body := []byte(fmt.Sprintf(`{"model":"grok-4.5","input":"hello","stream":%t}`, stream))
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/v1/responses", bytes.NewReader(body))
		beginUpstreamResponseModelObservation(c)
		response := `{"id":"resp_fixture","model":"grok-4.6","status":"completed","output":[],"usage":{"input_tokens":100,"output_tokens":1}}`
		contentType := "application/json"
		if stream {
			contentType = "text/event-stream"
			response = "data: {\"type\":\"response.created\",\"response\":{\"model\":\"grok-4.5\"}}\n\ndata: {\"type\":\"response.completed\",\"response\":" + response + "}\n\n"
		}
		upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{contentType}}, Body: io.NopCloser(strings.NewReader(response))}}
		account := &Account{ID: 1, Platform: PlatformGrok, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture", "base_url": "https://api.x.ai"}, Concurrency: 1}
		result, err := (&OpenAIGatewayService{httpUpstream: upstream}).forwardGrokResponses(context.Background(), c, account, body, "grok-4.5", stream, time.Now())
		require.NoError(t, err)
		require.Equal(t, "grok-4.6", result.UpstreamResponseModel)
		require.Equal(t, stream, result.UpstreamResponseModelConflict)
	}
}
func TestGrokBufferedAuditGatedAndBounded(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set("grok_buffered_model_audit", enabled)
		o := beginUpstreamResponseModelObservation(c)
		resp := &http.Response{Body: io.NopCloser(strings.NewReader("data: {\"type\":\"response.created\",\"response\":{\"model\":\"grok-4.5\"}}\n\ndata: {\"type\":\"response.completed\",\"response\":{\"model\":\"grok-4.6\"}}"))}
		final, _, _, err := (&OpenAIGatewayService{}).readOpenAICompatBufferedTerminal(resp, "fixture", "fixture", &Account{Platform: PlatformGrok}, c)
		require.NoError(t, err)
		o.Observe(final.Model, true)
		require.Equal(t, enabled, o.Conflict())
	}
	require.Equal(t, strings.Repeat("界", 200), normalizeObservedUpstreamResponseModel(strings.Repeat("界", 1<<20)))
	// JSON string-model entries still pass through the shared metadata parser.
	_, err := modelcatalog.Parse([]byte(`{"data":["grok-4.6"]}`), []string{"grok-4.6"})
	require.NoError(t, err)
}

type sync20261027Repo struct {
	AccountRepository
	updates map[int64]map[string]any
}

func (r *sync20261027Repo) UpdateUpstreamModelCatalog(_ context.Context, a *Account, s *modelcatalog.Snapshot) error {
	r.updates[a.ID] = map[string]any{modelcatalog.ExtraKey: s}
	return nil
}
