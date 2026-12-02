//go:build unit

package service

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai_compat"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Observe the outgoing request after admission and conversion. Expectations are
// endpoint contracts, independent of the resolver and provider profile table.
func TestProtocolRoutingEntrypointMatrix(t *testing.T) {
	const (
		chat      = "/v1/chat/completions"
		responses = "/v1/responses"
		messages  = "/v1/messages"
	)
	for _, tc := range []struct {
		platform, model, protocol string
		// Responses-shaped Chat uses the inbound protocol only for adaptive/by-model routing.
		want map[string]string
	}{
		{PlatformKimi, "kimi-k2", APIProtocolChatCompletions, map[string]string{"responses": chat, "chat": chat, "messages": chat}},
		{PlatformKimi, "kimi-k2", APIProtocolResponses, map[string]string{"responses": responses, "chat": responses, "messages": responses}},
		{PlatformKimi, "kimi-k2", APIProtocolAnthropic, map[string]string{"responses": messages, "chat": messages, "messages": messages}},
		{PlatformKimi, "kimi-k2", APIProtocolAdaptive, map[string]string{"responses": responses, "chat": chat, "messages": messages, "chat_responses_shape": responses}},
		{PlatformZhipu, "glm-4.7", APIProtocolAdaptive, map[string]string{"responses": chat, "chat": chat, "messages": messages, "chat_responses_shape": chat}},
	} {
		for _, in := range routingMatrixIngresses() {
			want, ok := tc.want[in.name]
			if !ok {
				continue
			}
			for _, stream := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/%s/stream=%t", tc.platform, tc.protocol, in.name, stream), func(t *testing.T) {
					account := adaptiveCNAccountTestAccount(803, tc.platform)
					account.Credentials["api_protocol"] = tc.protocol
					account.Credentials["base_url"] = "http://provider.example"
					// Pinned protocols take precedence over a stale probe result.
					account.Extra = map[string]any{openai_compat.ExtraKeyResponsesSupported: false}
					body := routingMatrixCase{ingress: in, model: tc.model}.body()
					if stream {
						body = []byte(strings.Replace(string(body), `"stream":false`, `"stream":true`, 1))
					}
					upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
					svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
					c := adaptiveProtocolTestContext(in.path, body)
					c.Request.Header.Set("Authorization", "Bearer inbound-test-token")
					_ = in.forward(svc, c, account, body)
					require.NotEmpty(t, upstream.requests)
					for i, req := range upstream.requests {
						require.Equal(t, want, req.URL.Path)
						require.Equal(t, account.ID, upstream.accountIDs[i])
						auth := getHeaderRaw(req.Header, "Authorization")
						key := getHeaderRaw(req.Header, "x-api-key")
						require.NotContains(t, auth, "inbound-test-token")
						require.True(t, auth == "Bearer sk-adaptive-test" || key == "sk-adaptive-test")
						require.Equal(t, want == responses, gjson.GetBytes(upstream.bodies[i], "input").Exists())
						require.Equal(t, want != responses, gjson.GetBytes(upstream.bodies[i], "messages").IsArray())
					}
				})
			}
		}
	}
}

func TestProtocolRoutingRejectsMappedOpenCodeModelBeforeCatalog(t *testing.T) {
	for _, in := range routingMatrixIngresses() {
		t.Run(in.name, func(t *testing.T) {
			account := routingTestAccount(PlatformOpenCodeGo, AccountTypeAPIKey, map[string]any{
				"model_mapping": map[string]any{"friendly-alias": "gemini-3.8-flash"},
			}, nil)
			upstream := &httpUpstreamRecorder{err: errors.New("unexpected upstream request")}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			body := routingMatrixCase{ingress: in, model: "friendly-alias"}.body()
			c := adaptiveProtocolTestContext(in.path, body)
			err := in.forward(svc, c, account, body)
			require.ErrorContains(t, err, "gemini-3.8-flash")
			require.Equal(t, http.StatusBadRequest, c.Writer.Status())
			require.Empty(t, upstream.requests)
		})
	}
}

func TestProtocolRoutingReasoningUsesCurrentRequestOnly(t *testing.T) {
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
	const marker = "first-request-summary"
	for _, tc := range []struct {
		name             string
		keyID, accountID int64
		thread           string
		withSummary      bool
	}{
		{"initial", 10, 80, "thread-one", true},
		{"different key", 11, 80, "thread-one", false},
		{"different thread", 10, 80, "thread-two", false},
		{"different upstream account", 10, 81, "thread-one", false},
		{"no established session", 10, 80, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			summary := ""
			if tc.withSummary {
				summary = `,"summary":[{"type":"summary_text","text":"` + marker + `"}]`
			}
			body := []byte(`{"model":"glm-4.7","input":[{"type":"reasoning","id":"rs_same"` + summary + `},{"type":"function_call","call_id":"call_x","name":"lookup","arguments":"{}"},{"type":"function_call_output","call_id":"call_x","output":"ok"}]}`)
			c := adaptiveProtocolTestContext("/v1/chat/completions", body)
			c.Set("api_key", &APIKey{ID: tc.keyID, UserID: tc.keyID})
			c.Request.Header.Set("thread-id", tc.thread)
			before := len(upstream.requests)
			_, _ = svc.ForwardAsChatCompletions(t.Context(), c, adaptiveCNAccountTestAccount(tc.accountID, PlatformZhipu), body, "", "")
			require.Greater(t, len(upstream.requests), before)
			require.Equal(t, "/v1/chat/completions", upstream.lastReq.URL.Path)
			content := gjson.GetBytes(upstream.lastBody, `messages.#(role=="assistant").reasoning_content`).String()
			if tc.withSummary {
				require.Equal(t, marker, content)
			} else {
				require.NotContains(t, string(upstream.lastBody), marker)
			}
		})
	}
}
