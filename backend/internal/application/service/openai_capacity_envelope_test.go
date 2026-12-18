package service

import (
	"testing"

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
	visible, changed := sanitizeOpenAICapacityShedErrorCodeForClient(out)
	require.True(t, changed)
	require.NotContains(t, string(visible), "retry-after")
}
