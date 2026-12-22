//go:build unit

package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const chatUsageFrame = "data: " + `{"id":"chatcmpl_f","choices":[],"usage":{"prompt_tokens":4,"completion_tokens":3,"total_tokens":7}}` + "\n\n"

func TestRawChatIdleSlowDownstreamKeepsFinalUsage(t *testing.T) {
	cfg := rawChatCompletionsTestConfig()
	cfg.Gateway.StreamDataIntervalTimeout = 1
	svc := &OpenAIGatewayService{cfg: cfg, settingService: streamFlushTestSettings(true)}
	w := &flushCountingRecorder{ResponseRecorder: httptest.NewRecorder()}
	w.onFlush = func(_ string) {
		if w.flushes == 1 {
			time.Sleep(1200 * time.Millisecond)
		}
	}
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	r, p := io.Pipe()
	defer func() { _ = r.Close() }()
	go func() {
		defer func() { _ = p.Close() }()
		_, _ = io.WriteString(p, rawStreamFlushTestEvent("first"))
		_, _ = io.WriteString(p, chatUsageFrame+"data: [DONE]\n\n")
	}()
	result, err := svc.streamRawChatCompletions(c, &http.Response{Header: http.Header{}, Body: r}, rawChatCompletionsTestAccount(), "m", "m", "m", nil, nil, time.Now(), 0)
	require.NoError(t, err)
	require.Equal(t, 3, result.Usage.OutputTokens)
	require.Contains(t, w.Body.String(), "data: [DONE]")
}

func TestChatIdleStalledUpstream(t *testing.T) {
	for _, mode := range []string{"before", "after", "terminal", "responses", "messages"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			cfg := rawChatCompletionsTestConfig()
			cfg.Gateway.StreamDataIntervalTimeout = 1
			svc := &OpenAIGatewayService{cfg: cfg}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/"+mode, nil)
			r, p := io.Pipe()
			defer func() { _ = p.Close() }()
			timer := time.AfterFunc(6*time.Second, func() { _ = p.Close() })
			defer timer.Stop()
			frames := rawStreamFlushTestEvent("first")
			if mode == "before" {
				frames = ""
			} else if mode != "after" {
				frames += chatUsageFrame
			}
			if frames != "" {
				go func() { _, _ = io.WriteString(p, frames) }()
			}
			resp := &http.Response{Header: http.Header{}, Body: r}
			account := rawChatCompletionsTestAccount()
			start := time.Now()
			var result *OpenAIForwardResult
			var err error
			switch mode {
			case "responses":
				result, err = svc.streamChatCompletionsAsResponses(c, resp, account, "m", nil, false, nil, "m", "m", nil, nil, start, false)
			case "messages":
				result, err = svc.streamChatCompletionsAsAnthropic(c, resp, account, "m", "m", "m", nil, nil, start)
			default:
				result, err = svc.streamRawChatCompletions(c, resp, account, "m", "m", "m", nil, nil, start, 0)
			}
			require.Less(t, time.Since(start), 5*time.Second)
			switch mode {
			case "before":
				var failover *UpstreamFailoverError
				require.ErrorAs(t, err, &failover)
				require.False(t, c.Writer.Written())
			case "after":
				require.ErrorIs(t, err, errAnthropicNativeStreamIdle)
				require.Contains(t, w.Body.String(), "first")
				require.NotContains(t, w.Body.String(), "[DONE]")
			case "terminal":
				require.NoError(t, err)
				require.Equal(t, 3, result.Usage.OutputTokens)
			default:
				require.ErrorIs(t, err, errAnthropicNativeStreamIdle)
				require.Equal(t, 3, result.Usage.OutputTokens)
				require.NotContains(t, w.Body.String(), "response.completed")
				require.NotContains(t, w.Body.String(), "message_stop")
			}
		})
	}
}
