//go:build unit

package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func billingForwardContext(path, body string) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	return c
}

func billingUpstreamResponse(contentType, body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(body))}
}

// Explicit group card: 1000 input at $2/M and 100 output at $10/M.
func billingForwardKey(platform, model string) *APIKey {
	g := &Group{ID: 77, Platform: platform, RateMultiplier: 1.5, LongContextPricingEnabled: true}
	if model != "" {
		input, output := 2e-6, 10e-6
		g.ModelPricing = []ChannelModelPricing{{Models: []string{model}, BillingMode: BillingModeToken, InputPrice: &input, OutputPrice: &output}}
		g.compileModelPricingIndex()
	}
	return &APIKey{ID: 8, GroupID: &g.ID, Group: g}
}

func requireForwardSettlement(t *testing.T, logs *openAIRecordUsageLogRepoStub, charges *openAIRecordUsageBillingRepoStub, stream bool, input int, total, actual float64) {
	t.Helper()
	require.Equal(t, 1, logs.calls)
	require.Equal(t, 1, charges.calls)
	log := logs.lastLog
	require.Equal(t, stream, log.Stream)
	require.Equal(t, input, log.InputTokens)
	require.Equal(t, 100, log.OutputTokens)
	require.InDelta(t, total, log.TotalCost, 1e-12)
	require.InDelta(t, actual, log.ActualCost, 1e-12)
	require.InDelta(t, actual, charges.lastCmd.BalanceCost, 1e-12)
}

func TestOpenAITokenCostRequestMainPathStreamAndNonStream(t *testing.T) {
	const model = "gpt-5"
	const response = `{"id":"resp_bill","object":"response","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":1000,"output_tokens":100,"total_tokens":1100}}`
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%t", stream), func(t *testing.T) {
			logs, charges := &openAIRecordUsageLogRepoStub{}, &openAIRecordUsageBillingRepoStub{}
			svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, charges, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
			svc.billingCacheService.cfg = svc.cfg
			svc.resolver = NewModelPricingResolver(nil, svc.billingService)
			resp := billingUpstreamResponse("application/json", response)
			if stream {
				resp = billingUpstreamResponse("text/event-stream", "data: {\"type\":\"response.output_text.delta\",\"delta\":\"ok\"}\n\ndata: {\"type\":\"response.completed\",\"response\":"+response+"}\n\n")
			}
			svc.httpUpstream = &httpUpstreamRecorder{resp: resp}
			account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "test"}, Extra: map[string]any{"use_responses_api": true}}
			body := fmt.Sprintf(`{"model":%q,"stream":%t,"input":"hi"}`, model, stream)
			c := billingForwardContext("/v1/responses", body)
			SetOpenAIClientTransport(c, OpenAIClientTransportHTTP)
			result, err := svc.Forward(t.Context(), c, account, []byte(body))
			require.NoError(t, err)
			require.NoError(t, svc.RecordUsage(t.Context(), &OpenAIRecordUsageInput{Result: result, Account: account, APIKey: billingForwardKey(PlatformOpenAI, model), User: &User{ID: 9}}))
			requireForwardSettlement(t, logs, charges, stream, 1000, 0.003, 0.0045)
		})
	}
}

func TestGeminiForwardTokenCostSettlement(t *testing.T) {
	const model = "gemini-3.1-pro"
	const body = `{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`
	const response = `{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":210000,"candidatesTokenCount":100,"totalTokenCount":210100}}`
	for _, platform := range []string{PlatformGemini, PlatformAntigravity} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream=%t", platform, stream), func(t *testing.T) {
				action := "generateContent"
				if stream {
					action = "streamGenerateContent"
				}
				c := billingForwardContext("/v1beta/models/"+model+":"+action, body)
				account := geminiCompatThinkingTestAccount()
				var result *ForwardResult
				var err error
				if platform == PlatformAntigravity {
					// Antigravity also collects an upstream SSE response for non-streaming clients.
					account = &Account{ID: 2, Platform: platform, Type: AccountTypeOAuth, Credentials: map[string]any{"access_token": "test", "project_id": "test-project", "model_mapping": map[string]any{model: model}}}
					upstream := billingUpstreamResponse("text/event-stream", "data: {\"response\":"+response+"}\n\n")
					svc := &AntigravityGatewayService{
						settingService: NewSettingService(&antigravitySettingRepoStub{}, &config.Config{}),
						tokenProvider:  &AntigravityTokenProvider{},
						httpUpstream:   &httpUpstreamStub{resp: upstream},
					}
					result, err = svc.ForwardGemini(t.Context(), c, account, model, action, stream, []byte(body), false)
				} else {
					svc, upstream := newGeminiClientAbortTestService()
					upstream.response = billingUpstreamResponse("application/json", response)
					if stream {
						upstream.response = billingUpstreamResponse("text/event-stream", "data: "+response+"\n\n")
					}
					result, err = svc.ForwardNative(t.Context(), c, account, model, action, stream, []byte(body))
				}
				require.NoError(t, err)
				logs, charges := &openAIRecordUsageLogRepoStub{}, &openAIRecordUsageBillingRepoStub{}
				svc := newGatewayRecordUsageServiceWithBillingRepoForTest(logs, charges, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{})
				svc.billingCacheService.cfg = svc.cfg
				svc.resolver = NewModelPricingResolver(nil, svc.billingService)
				require.NoError(t, svc.RecordUsageWithLongContext(t.Context(), &RecordUsageLongContextInput{Result: result, Account: account, User: &User{ID: 9}, APIKey: billingForwardKey(platform, ""), LongContextThreshold: 200000, LongContextMultiplier: 2}))
				// Catalog pricing: (210000 * $2/M + 100 * $12/M) * 1.5. Legacy ActualCost was $0.6618.
				requireForwardSettlement(t, logs, charges, stream, 210000, 0.4212, 0.6318)
			})
		}
	}
}

func billingMessagesResponse(t *testing.T, bedrock, stream bool) *http.Response {
	t.Helper()
	if !stream {
		return billingUpstreamResponse("application/json", `{"type":"message","content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":1000,"output_tokens":100}}`)
	}
	events := []struct{ kind, data string }{
		{"message_start", `{"type":"message_start","message":{"type":"message","usage":{"input_tokens":1000}}}`},
		{"message_delta", `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":100}}`},
		{"message_stop", `{"type":"message_stop"}`},
	}
	var buf bytes.Buffer
	if bedrock {
		enc := eventstream.NewEncoder()
		for _, event := range events {
			payload, err := json.Marshal(map[string][]byte{"bytes": []byte(event.data)})
			require.NoError(t, err)
			var headers eventstream.Headers
			headers.Set(":event-type", eventstream.StringValue("chunk"))
			headers.Set(":message-type", eventstream.StringValue("event"))
			require.NoError(t, enc.Encode(&buf, eventstream.Message{Headers: headers, Payload: payload}))
		}
		return billingUpstreamResponse("application/vnd.amazon.eventstream", buf.String())
	}
	for _, event := range events {
		fmt.Fprintf(&buf, "event: %s\ndata: %s\n\n", event.kind, event.data)
	}
	return billingUpstreamResponse("text/event-stream", buf.String())
}

func TestMessagesForwardTokenCostSettlement(t *testing.T) {
	const model = "claude-sonnet-4-5"
	for _, kind := range []string{AccountTypeOAuth, AccountTypeBedrock} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream=%t", kind, stream), func(t *testing.T) {
				account := newAnthropicOAuthAccountForPartialUsageTest()
				if kind == AccountTypeBedrock {
					account.Type = kind
					account.Credentials = map[string]any{"auth_mode": "apikey", "api_key": "test", "aws_region": "us-east-1"}
				}
				body := fmt.Sprintf(`{"model":%q,"stream":%t,"max_tokens":150,"messages":[{"role":"user","content":"hi"}]}`, model, stream)
				parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(body)), PlatformAnthropic)
				require.NoError(t, err)
				forward := newForwardPartialUsageServiceForTest(&anthropicHTTPUpstreamRecorder{resp: billingMessagesResponse(t, kind == AccountTypeBedrock, stream)})
				result, err := forward.Forward(t.Context(), billingForwardContext("/v1/messages", body), account, parsed)
				require.NoError(t, err)
				logs, charges := &openAIRecordUsageLogRepoStub{}, &openAIRecordUsageBillingRepoStub{}
				svc := newGatewayRecordUsageServiceWithBillingRepoForTest(logs, charges, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{})
				svc.billingCacheService.cfg = svc.cfg
				svc.resolver = NewModelPricingResolver(nil, svc.billingService)
				require.NoError(t, svc.RecordUsage(t.Context(), &RecordUsageInput{Result: result, APIKey: billingForwardKey(PlatformAnthropic, model), User: &User{ID: 9}, Account: account}))
				requireForwardSettlement(t, logs, charges, stream, 1000, 0.003, 0.0045)
			})
		}
	}
}
