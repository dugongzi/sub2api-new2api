//go:build unit

package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestOpenAIUpstreamSafetyReviewDetailsStripEscapedAndDuplicateErrors(t *testing.T) {
	payload := []byte(`{"type":"response.failed","response":{"error":{"misalignment":{"internal":"secret"}},"error":{"code":"policy_violation","message":"refused","misalignm\u0065nt":{"internal":"secret"}}}}`)
	cleaned, ok := stripOpenAISafetyReviewDetailsForClient(payload)
	require.True(t, ok)
	require.NotContains(t, string(cleaned), "secret")
	require.Equal(t, "policy_violation", gjson.GetBytes(cleaned, "response.error.code").Str)
	require.Equal(t, "refused", gjson.GetBytes(cleaned, "response.error.message").Str)
	other := []byte(`{"type":"response.completed","output":[{"text":"misalignment"}]}`)
	got, _ := stripOpenAISafetyReviewDetailsForClient(other)
	require.Equal(t, other, got)
}

func TestOpenAIManualResetUsesEarliestWhenAllAvailableCreditsAreKnown(t *testing.T) {
	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	const raw = `{"available_count":2,"credits":[{"status":"available","id":"late","expires_at":"2026-12-12T00:00:00Z"},{"status":"available","credit_id":"early","expires_at":"2026-12-03T00:00:00Z"},{"status":"consumed","id":"spent","expires_at":"2026-12-02T00:00:01Z"}]}`
	details, err := parseOpenAIRateLimitResetCreditDetails([]byte(raw))
	require.NoError(t, err)
	require.Equal(t, "early", earliestOpenAIResetCreditID(&details, now))
	require.Empty(t, earliestOpenAIResetCreditID(&details, now.Add(48*time.Hour)))
	details, err = parseOpenAIRateLimitResetCreditDetails([]byte(`{"available_count":2,"credits":[{"id":"only","expires_at":"2026-12-03T00:00:00Z"}]}`))
	require.NoError(t, err)
	require.Empty(t, earliestOpenAIResetCreditID(&details, now))
}

func TestVertexToolSchemaRetainsPropertyNamesAndExistingAnyOf(t *testing.T) {
	cleaned, ok := cleanToolSchemaNodeForTarget(map[string]any{
		"type":          "object",
		"propertyNames": map[string]any{"pattern": "^x-"},
		"properties": map[string]any{
			"propertyNames": map[string]any{"type": "string", "format": "uri", "minLength": 2},
		},
		"anyOf": []any{map[string]any{"type": "string"}},
		"oneOf": []any{map[string]any{"type": "number"}},
	}, true, true).(map[string]any)
	require.True(t, ok)
	require.NotContains(t, cleaned, "propertyNames")
	properties, ok := cleaned["properties"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, map[string]any{"type": "STRING", "minLength": 2}, properties["propertyNames"])
	require.Equal(t, []any{map[string]any{"type": "STRING"}}, cleaned["anyOf"])
}

func TestSafetyReviewEscapedFieldOnBareResponse(t *testing.T) {
	payload := []byte(`{"status":"failed","error":{"misalignm\u0065nt":{"internal":"secret"},"message":"refused"}}`)
	cleaned := stripOpenAISafetyReviewDetailsFromFailedResponseForClient(payload)
	require.NotContains(t, string(cleaned), "secret")
	require.Equal(t, "refused", gjson.GetBytes(cleaned, "error.message").String())
}
func TestVertexToolSchemaForwardingKeepsBounds(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":"hi"}],"tools":[{"name":"lookup","input_schema":{"type":"object","properties":{"propertyNames":{"type":"string","minLength":2,"maxLength":5}}}}]}`)
	for _, vertex := range []bool{false, true} {
		payload, err := buildGeminiGenerateContentForTarget(body, "gemini-2.5-pro", true, nil, vertex)
		require.NoError(t, err)
		field := gjson.GetBytes(payload, "tools.0.functionDeclarations.0.parameters.properties.propertyNames")
		require.Equal(t, "STRING", field.Get("type").String())
		require.Equal(t, vertex, field.Get("minLength").Exists())
		require.Equal(t, vertex, field.Get("maxLength").Exists())
	}
}
