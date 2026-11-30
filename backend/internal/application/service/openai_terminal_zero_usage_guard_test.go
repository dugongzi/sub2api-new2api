//go:build unit

package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// L-specific regressions for the openAIUsageHasTokens guard added (user approved
// 2026-11-30) where chat_completions streaming, messages buffered and messages
// streaming overwrite usage from the terminal event. Rule (W
// openai_gateway_response_handling.go:1330-1333): an all-zero terminal usage must
// not erase non-zero progressive usage, while a terminal usage with tokens stays
// authoritative as a whole.

const terminalGuardProgressiveFrame = "event: response.in_progress\n" +
	`data: {"type":"response.in_progress","response":{"id":"resp_g","status":"in_progress","usage":{"input_tokens":17,"output_tokens":5,"input_tokens_details":{"cached_tokens":3}}}}` + "\n\n" +
	"event: response.output_text.delta\n" +
	`data: {"type":"response.output_text.delta","output_index":0,"content_index":0,"delta":"hi"}` + "\n\n"

const terminalGuardZeroCompleted = "event: response.completed\n" +
	`data: {"type":"response.completed","response":{"id":"resp_g","status":"completed","usage":{"input_tokens":0,"output_tokens":0,"total_tokens":0,"input_tokens_details":{"cached_tokens":0}},"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"hi"}]}]}}`

const terminalGuardNonZeroCompleted = "event: response.completed\n" +
	`data: {"type":"response.completed","response":{"id":"resp_g","status":"completed","usage":{"input_tokens":2,"output_tokens":1,"total_tokens":3},"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"hi"}]}]}}`

type terminalGuardCase struct {
	name     string
	terminal string
	want     OpenAIUsage
}

func terminalGuardCases() []terminalGuardCase {
	return []terminalGuardCase{
		{"zero_terminal_keeps_progressive", terminalGuardZeroCompleted, OpenAIUsage{InputTokens: 17, OutputTokens: 5, CacheReadInputTokens: 3}},
		{"nonzero_terminal_is_authoritative", terminalGuardNonZeroCompleted, OpenAIUsage{InputTokens: 2, OutputTokens: 1}},
	}
}

func terminalGuardUsageTokens(u OpenAIUsage) OpenAIUsage {
	return OpenAIUsage{InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, CacheReadInputTokens: u.CacheReadInputTokens}
}

func terminalGuardResponse(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body))}
}

// Non-streaming: readOpenAICompatBufferedTerminal backs both chat_completions and
// messages buffered paths. Cover its loop branch (terminal followed by a blank
// line) and its EOF parser.Finish branch (terminal without trailing delimiter).
func TestTerminalZeroUsageGuardBuffered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range terminalGuardCases() {
		for _, tail := range []struct {
			name   string
			suffix string
		}{{"loop", "\n\n"}, {"finish_at_eof", ""}} {
			t.Run(tc.name+"/"+tail.name, func(t *testing.T) {
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				svc := &OpenAIGatewayService{cfg: &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}}
				final, usage, _, err := svc.readOpenAICompatBufferedTerminal(terminalGuardResponse(terminalGuardProgressiveFrame+tc.terminal+tail.suffix), "test", "test", nil, c)
				require.NoError(t, err)
				require.NotNil(t, final)
				require.Equal(t, tc.want, terminalGuardUsageTokens(usage))
			})
		}
	}
}

func TestTerminalZeroUsageGuardChatStreaming(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range terminalGuardCases() {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
			svc := &OpenAIGatewayService{cfg: &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}}
			result, err := svc.handleChatStreamingResponse(terminalGuardResponse(terminalGuardProgressiveFrame+tc.terminal+"\n\n"), c,
				&Account{ID: 1, Platform: PlatformOpenAI, Name: "acc"}, "gpt-5.5", "gpt-5.5", "gpt-5.5", time.Now(), 0)
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, tc.want, terminalGuardUsageTokens(result.Usage))
		})
	}
}

func TestTerminalZeroUsageGuardMessagesStreaming(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range terminalGuardCases() {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
			svc := &OpenAIGatewayService{cfg: &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}}
			result, err := svc.handleAnthropicStreamingResponse(terminalGuardResponse(terminalGuardProgressiveFrame+tc.terminal+"\n\n"), c,
				&Account{ID: 1, Platform: PlatformOpenAI, Name: "acc"}, "gpt-5.5", "gpt-5.5", "gpt-5.5", time.Now(), 0)
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, tc.want, terminalGuardUsageTokens(result.Usage))
		})
	}
}
