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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestGPT6SolLunaChatOnlyToolGateWithReasoning 锁定 W 的 GPT-6 Sol/Luna 专属门：
// chat-only 账号收到 tool 调用且 reasoning_effort 不是 none 时必须提前 400，
// 而不是把请求打到上游再失败；reasoning_effort=none 时放行。
func TestGPT6SolLunaChatOnlyToolGateWithReasoning(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tools := `"tools":[{"type":"function","function":{"name":"lookup","parameters":{}}}],`

	for _, model := range []string{"gpt-6-sol", "gpt-6-luna"} {
		t.Run(model+"/tool+reasoning is rejected", func(t *testing.T) {
			account := rawChatCompletionsTestAccount()
			account.Credentials["model_mapping"] = map[string]any{"alias": model}
			upstream := &httpUpstreamRecorder{}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			body := []byte(`{"model":"alias",` + tools + `"reasoning_effort":"low","messages":[{"role":"user","content":"hi"}]}`)
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", "/fixture", bytes.NewReader(body))

			_, err := svc.forwardAsRawChatCompletionsWithStartTime(context.Background(), c, account, body, "", time.Now())
			require.Error(t, err)
			require.Contains(t, err.Error(), "requires Responses for tool calls with reasoning")
			require.Empty(t, upstream.requests)
		})

		t.Run(model+"/tool+reasoning none passes gate", func(t *testing.T) {
			account := rawChatCompletionsTestAccount()
			account.Credentials["model_mapping"] = map[string]any{"alias": model}
			upstream := &httpUpstreamRecorder{responses: []*http.Response{{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body: io.NopCloser(strings.NewReader(`{"id":"cmpl-1","object":"chat.completion","model":"` + model +
					`","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`)),
			}}}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			body := []byte(`{"model":"alias",` + tools + `"reasoning_effort":"none","messages":[{"role":"user","content":"hi"}]}`)
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", "/fixture", bytes.NewReader(body))

			_, err := svc.forwardAsRawChatCompletionsWithStartTime(context.Background(), c, account, body, "", time.Now())
			require.NoError(t, err)
			require.Len(t, upstream.requests, 1)
		})
	}
}

func TestIsOpenAIGPT6SolOrLunaModel(t *testing.T) {
	for _, model := range []string{
		"gpt-6-sol", "gpt-6-luna", "gpt-6-sol-high", "gpt-6-luna-max",
		"gpt-6-sol-openai-compact", "openai/gpt-6-sol", "gpt6sol",
	} {
		require.True(t, isOpenAIGPT6SolOrLunaModel(model), model)
	}
	for _, model := range []string{
		"gpt-6.1-sol", "gpt-6.1-terra", "gpt-6-astra", "gpt-6", "gpt-6.2-sol",
		"gpt-5.5", "claude-opus-5", "gpt-6-sol-bogus",
	} {
		require.False(t, isOpenAIGPT6SolOrLunaModel(model), model)
	}
}
