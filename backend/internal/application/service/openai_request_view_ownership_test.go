package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenAIRequestView_FieldsDoNotAliasBody(t *testing.T) {
	body := []byte(`{"model":"gpt-5","prompt_cache_key":"session-1","previous_response_id":"resp-1","service_tier":"flex","reasoning":{"effort":"high"}}`)

	view := newOpenAIRequestView(body)
	for i := range body {
		body[i] = 'x'
	}

	require.Equal(t, "gpt-5", view.Model)
	require.Equal(t, "session-1", view.PromptCacheKey)
	require.Equal(t, "resp-1", view.PreviousResponseID)
	require.Equal(t, "flex", view.ServiceTier)
	require.Equal(t, "high", view.ReasoningEffort)
}
