//go:build unit

package service

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/stretchr/testify/require"
)

func TestCopyOpenAIUsageFromResponsesUsageTrustsCanonicalCacheCreationValue(t *testing.T) {
	usage := &apicompat.ResponsesUsage{
		InputTokens:              20,
		OutputTokens:             2,
		CacheCreationInputTokens: 0,
		InputTokensDetails: &apicompat.ResponsesInputTokensDetails{
			CachedTokens:     3,
			CacheWriteTokens: 19,
		},
	}

	got := copyOpenAIUsageFromResponsesUsage(usage)

	require.Equal(t, 20, got.InputTokens)
	require.Equal(t, 3, got.CacheReadInputTokens)
	require.Zero(t, got.CacheCreationInputTokens)
}

func TestMessagesCacheWriteLifetimeBuckets(t *testing.T) {
	const sse = `data: {"type":"response.created","response":{"id":"resp_1","model":"gpt-5.5"}}

data: {"type":"response.output_text.delta","output_index":0,"content_index":0,"delta":"found it"}

data: {"type":"response.completed","response":{"id":"resp_1","status":"completed","output":[{"type":"message","id":"msg_1","role":"assistant","status":"completed","content":[{"type":"output_text","text":"found it"}]}],"usage":{"input_tokens":20,"output_tokens":2,"input_tokens_details":{"cache_write_tokens":10,"cache_write_tokens_details":{"ttl_30m_tokens":3,"ttl_12h_tokens":7}}}}}

`
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig()}
	account := rawChatCompletionsTestAccount()
	resp := func() *http.Response {
		return &http.Response{Header: http.Header{}, StatusCode: 200, Body: io.NopCloser(strings.NewReader(sse))}
	}
	_, buffered, _, err := svc.readOpenAICompatBufferedTerminal(resp(), "test", "req", account)
	require.NoError(t, err)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	stream, err := svc.handleAnthropicStreamingResponse(resp(), c, account, "gpt-5.5", "gpt-5.5", "gpt-5.5", time.Now(), 0)
	require.NoError(t, err)
	for _, u := range []OpenAIUsage{buffered, stream.Usage} {
		require.Equal(t, 10, u.CacheCreationInputTokens)
		require.Equal(t, 3, u.CacheCreation30mInputTokens)
		require.Equal(t, 7, u.CacheCreation12hInputTokens)
	}
	summed := sumOpenAIUsage(buffered, stream.Usage)
	require.Equal(t, 6, summed.CacheCreation30mInputTokens)
	require.Equal(t, 14, summed.CacheCreation12hInputTokens)
}

func TestResponsesUsageKeepsCacheWriteTTLSplit(t *testing.T) {
	var usage apicompat.ResponsesUsage
	require.NoError(t, json.Unmarshal([]byte(`{"input_tokens":12,"cache_creation_input_tokens":99,"input_tokens_details":{"cache_write_tokens":10,"cache_write_tokens_details":{"ttl_30m_tokens":3,"ttl_12h_tokens":7}}}`), &usage))
	got := copyOpenAIUsageFromResponsesUsage(&usage)
	require.Equal(t, 10, got.CacheCreationInputTokens)
	require.Equal(t, 3, got.CacheCreation30mInputTokens)
	require.Equal(t, 7, got.CacheCreation12hInputTokens)
	data, err := json.Marshal(usage)
	require.NoError(t, err)
	require.NotContains(t, string(data), "ttl_")
	require.NotContains(t, string(data), "CacheCreation")

	require.NoError(t, json.Unmarshal([]byte(`{"input_tokens":5,"cache_creation_input_tokens":3}`), &usage))
	require.Zero(t, usage.CacheCreation30mInputTokens)
	require.Zero(t, usage.CacheCreation12hInputTokens)
}
