//go:build unit

package service

// Subset of W backend/internal/service/openai_response_terminal_usage_compat_test.go
// covering progressive SSE usage. The other W tests in that file exercise
// terminal-event extraction, bare-error synthesis, forEachOpenAISSEFrame and the
// missing-usage sampler, which are separate W changes not ported here.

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

// Ported verbatim from W backend/internal/service/openai_response_terminal_usage_compat_test.go:15-21.
func TestEffectiveOpenAISSEEventTypePrefersPayload(t *testing.T) {
	t.Parallel()

	require.Equal(t, "response.failed", effectiveOpenAISSEEventType([]byte(`{"type":"response.failed"}`), "error"))
	require.Equal(t, "error", effectiveOpenAISSEEventType([]byte(`{"error":{"message":"failed"}}`), " error "))
	// Deviation: W line 20 asserts openAICompatPayloadWithEventType replacing an empty
	// payload "type"; that is a separate W change not ported here, so it is omitted.
}

// Ported verbatim from W backend/internal/service/openai_response_terminal_usage_compat_test.go:46-60.
func TestParseSSEUsageEffectiveTerminalRules(t *testing.T) {
	t.Parallel()

	svc := &OpenAIGatewayService{}
	usage := &OpenAIUsage{}
	svc.parseSSEUsageBytesWithType([]byte(`{"usage":{"input_tokens":17,"output_tokens":5,"input_tokens_details":{"cached_tokens":3}}}`), "response.in_progress", usage)
	svc.parseSSEUsageBytesWithType([]byte(`{"response":{"id":"resp_1"}}`), "response.completed", usage)
	require.Equal(t, OpenAIUsage{InputTokens: 17, OutputTokens: 5, CacheReadInputTokens: 3}, *usage)

	svc.parseSSEUsageBytesWithType([]byte(`{"response":{"usage":{"input_tokens":0,"output_tokens":0,"input_tokens_details":{"cached_tokens":0}}}}`), "response.completed", usage)
	require.Equal(t, OpenAIUsage{InputTokens: 17, OutputTokens: 5, CacheReadInputTokens: 3}, *usage)

	svc.parseSSEUsageBytesWithType([]byte(`{"response":{"usage":{"input_tokens":2,"output_tokens":0,"input_tokens_details":{"cached_tokens":0}}}}`), "response.completed", usage)
	require.Equal(t, OpenAIUsage{InputTokens: 2}, *usage)
}

// Ported from W backend/internal/service/openai_response_terminal_usage_compat_test.go:99-115.
func TestSampleOpenAIMissingUsageLogRateLimitsAndCounts(t *testing.T) {
	var sampler openAIMissingUsageLogSampler
	now := time.Unix(100, 0)
	logNow, total, suppressed := sampler.sample(now)
	require.True(t, logNow)
	require.Equal(t, uint64(1), total)
	require.Zero(t, suppressed)

	logNow, total, _ = sampler.sample(now.Add(time.Second))
	require.False(t, logNow)
	require.Equal(t, uint64(2), total)

	logNow, total, suppressed = sampler.sample(now.Add(openAIMissingUsageLogInterval))
	require.True(t, logNow)
	require.Equal(t, uint64(3), total)
	require.Equal(t, uint64(1), suppressed)
}

// Ported verbatim from W backend/internal/service/openai_response_terminal_usage_compat_test.go:62-71.
func BenchmarkParseSSEUsageNoUsageDelta(b *testing.B) {
	svc := &OpenAIGatewayService{}
	usage := &OpenAIUsage{}
	payload := []byte(`{"type":"response.output_text.delta","delta":"hello"}`)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		svc.parseSSEUsageBytesWithType(payload, "response.output_text.delta", usage)
	}
}

// L-specific regression (no W counterpart at this level): progressive usage via
// the W call sites must survive a terminal event without usage on both the
// buffered (non-streaming, W openai_gateway_messages.go:996) and the streaming
// (W openai_gateway_response_handling.go:583/777) paths.
const progressiveUsageSSE = "data: {\"type\":\"response.in_progress\",\"response\":{\"id\":\"resp_p\",\"status\":\"in_progress\",\"usage\":{\"input_tokens\":17,\"output_tokens\":5,\"input_tokens_details\":{\"cached_tokens\":3}}}}\n\n" +
	"data: {\"type\":\"response.output_text.delta\",\"delta\":\"hi\"}\n\n" +
	"data: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_p\",\"status\":\"completed\",\"output\":[]}}\n\n"

func TestProgressiveUsageSurvivesTerminalWithoutUsageBuffered(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := &OpenAIGatewayService{}
	resp := &http.Response{Body: io.NopCloser(strings.NewReader(progressiveUsageSSE))}
	final, usage, _, err := svc.readOpenAICompatBufferedTerminal(resp, "test", "test", nil, c)
	require.NoError(t, err)
	require.Equal(t, "completed", final.Status)
	require.Equal(t, 17, usage.InputTokens)
	require.Equal(t, 5, usage.OutputTokens)
	require.Equal(t, 3, usage.CacheReadInputTokens)
}

func TestProgressiveUsageSurvivesTerminalWithoutUsageStreaming(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}
	svc := &OpenAIGatewayService{cfg: cfg, responseHeaderFilter: compileResponseHeaderFilter(cfg)}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(progressiveUsageSSE))}
	result, err := svc.handleStreamingResponse(c.Request.Context(), resp, c, &Account{ID: 1, Platform: PlatformOpenAI}, time.Now(), "model", "model")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 17, result.usage.InputTokens)
	require.Equal(t, 5, result.usage.OutputTokens)
	require.Equal(t, 3, result.usage.CacheReadInputTokens)
	require.Contains(t, rec.Body.String(), "response.completed")
}
