package service

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCapacityEnvelopePreservesRetryHintsUntilProjection(t *testing.T) {
	delta := []byte(`{"type":"response.output_text.delta","delta":"server_is_overloaded","message":"server_is_overloaded"}`)
	_, changed := normalizeOpenAIResponsesErrorEvent(delta)
	require.False(t, changed)
	require.False(t, openAIResponsesCapacityFailure(delta))
	failure := []byte(`{"type":"error","code":"server_is_overloaded","message":"server is overloaded","headers":{"retry-after":"3","authorization":"private"},"response":{"usage":{"input_tokens":7}}}`)
	out, changed := normalizeOpenAIResponsesErrorEvent(failure)
	require.True(t, changed)
	require.NotContains(t, string(out), "private")
	require.Equal(t, "3", gjson.GetBytes(out, "response.error.headers.retry-after").String())
	require.Equal(t, int64(7), gjson.GetBytes(out, "response.usage.input_tokens").Int())
	visible, changed := sanitizeOpenAICapacityShedErrorForClient(out)
	require.True(t, changed)
	require.NotContains(t, string(visible), "retry-after")
}

func TestOpenAIPassthroughOverloadRejectionFormats(t *testing.T) {
	const message = "Our servers are currently overloaded. Please try again later."
	for _, rejection := range []string{message, `{"detail":"` + message + `"}`} {
		require.True(t, shouldFailoverOpenAIPassthroughResponse(nil, http.StatusBadRequest, []byte(rejection)))
	}
	body := []byte(`{"error":{"type":"invalid_request_error","message":"Invalid input"},"input":"` + message + `"}`)
	require.False(t, shouldFailoverOpenAIPassthroughResponse(nil, http.StatusBadRequest, body))
}

func TestOpenAIFlatOverloadPreservesOnlyRetryHintsUntilProjection(t *testing.T) {
	payload := []byte(`{"type":"error","message":"Our servers are currently overloaded. Please try again later.","headers":{"retry-after":"326","other":"private"}}`)
	normalized, changed := normalizeOpenAIResponsesErrorEvent(payload)
	require.True(t, changed)
	require.NotContains(t, string(normalized), "private")
	delay, ok := parseUpstreamRetryAfterDelay(nil, normalized)
	require.True(t, ok)
	require.Equal(t, 326*time.Second, delay)
	projected, changed := sanitizeOpenAIResponseFailedEventForClient(normalized, "response.failed", true)
	require.True(t, changed)
	require.NotContains(t, string(projected), "retry-after")
	require.Contains(t, string(projected), `"code":"server_error"`)
}
