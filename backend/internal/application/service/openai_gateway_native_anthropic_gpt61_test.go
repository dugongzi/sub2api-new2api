//go:build unit

package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestForwardAnthropicViaNativeAnthropicEndpoint_RejectsMappedGPT61Effort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non_streaming", true: "streaming"}[stream], func(t *testing.T) {
			body := []byte(`{"model":"client-alias","max_tokens":16,"messages":[{"role":"user","content":"hi"}],"output_config":{"effort":"none"},"stream":` + map[bool]string{false: "false", true: "true"}[stream] + `}`)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")

			account := nativeAnthropicTestAccount()
			account.Credentials["model_mapping"] = map[string]any{"client-alias": "gpt-6.1-sol"}
			upstreamResponse := &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"type":"message","id":"msg_test","model":"gpt-6.1-sol","content":[],"usage":{"input_tokens":1,"output_tokens":1}}`)),
			}
			if stream {
				upstreamResponse = nativeAnthropicStreamResponse()
			}
			upstream := &httpUpstreamRecorder{resp: upstreamResponse}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}

			_, err := svc.forwardAnthropicViaNativeAnthropicEndpoint(context.Background(), c, account, body, "")

			require.Error(t, err)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Equal(t, "error", gjson.Get(rec.Body.String(), "type").String())
			require.Equal(t, "invalid_request_error", gjson.Get(rec.Body.String(), "error.type").String())
			require.Len(t, upstream.requests, 0)
		})
	}
}

func TestForwardChatCompletionsViaNativeAnthropic_RejectsMappedGPT61Effort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non_streaming", true: "streaming"}[stream], func(t *testing.T) {
			body := []byte(`{"model":"client-alias","messages":[{"role":"user","content":"hi"}],"reasoning_effort":"none","stream":` + map[bool]string{false: "false", true: "true"}[stream] + `}`)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")

			account := nativeAnthropicTestAccount()
			account.Credentials["model_mapping"] = map[string]any{"client-alias": "gpt-6.1-sol"}
			upstream := &httpUpstreamRecorder{resp: nativeAnthropicStreamResponse()}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}

			_, err := svc.forwardChatCompletionsViaNativeAnthropic(context.Background(), c, account, body, "")

			require.Error(t, err)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Equal(t, "invalid_request_error", gjson.Get(rec.Body.String(), "error.type").String())
			require.Len(t, upstream.requests, 0)
		})
	}
}

func TestForwardAsAnthropicRejectsMappedGPT61Effort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non_streaming", true: "streaming"}[stream], func(t *testing.T) {
			body := []byte(`{"model":"client-alias","max_tokens":16,"messages":[{"role":"user","content":"hi"}],"output_config":{"effort":"none"},"stream":` + map[bool]string{false: "false", true: "true"}[stream] + `}`)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")

			account := nativeAnthropicTestAccount()
			account.Credentials["model_mapping"] = map[string]any{"client-alias": "gpt-6.1-sol"}
			upstreamResponse := &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"type":"message","id":"msg_test","model":"gpt-6.1-sol","content":[],"usage":{"input_tokens":1,"output_tokens":1}}`)),
			}
			if stream {
				upstreamResponse = nativeAnthropicStreamResponse()
			}
			upstream := &httpUpstreamRecorder{resp: upstreamResponse}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}

			_, err := svc.ForwardAsAnthropic(context.Background(), c, account, body, "", "")

			require.Error(t, err)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Equal(t, "error", gjson.Get(rec.Body.String(), "type").String())
			require.Equal(t, "invalid_request_error", gjson.Get(rec.Body.String(), "error.type").String())
			require.Len(t, upstream.requests, 0)
		})
	}
}

func TestForwardAsChatCompletionsRejectsMappedGPT61EffortOnAnthropicUpstream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non_streaming", true: "streaming"}[stream], func(t *testing.T) {
			body := []byte(`{"model":"client-alias","messages":[{"role":"user","content":"hi"}],"reasoning_effort":"none","stream":` + map[bool]string{false: "false", true: "true"}[stream] + `}`)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")

			account := nativeAnthropicTestAccount()
			account.Credentials["model_mapping"] = map[string]any{"client-alias": "gpt-6.1-sol"}
			upstream := &httpUpstreamRecorder{resp: nativeAnthropicStreamResponse()}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}

			_, err := svc.ForwardAsChatCompletions(context.Background(), c, account, body, "", "")

			require.Error(t, err)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Equal(t, "invalid_request_error", gjson.Get(rec.Body.String(), "error.type").String())
			require.Len(t, upstream.requests, 0)
		})
	}
}
