package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanonicalRequestedReasoningEffortPrefersLatestConfigurationUpdate(t *testing.T) {
	body := []byte(`{"model":"gpt-5.6-xhigh","reasoning":{"effort":"low"},"reasoning_effort":"medium","output_config":{"effort":"high"},"input":[{"type":"configuration_update","reasoning":{"effort":"max"}},{"type":"configuration_update","reasoning":{"effort":"xhigh"}}]}`)

	got := CanonicalRequestedReasoningEffort(body, "gpt-5.6-high")
	require.NotNil(t, got)
	require.Equal(t, "xhigh", *got)
}

func TestCanonicalRequestedReasoningEffortKeepsExplicitMaxAndDoesNotFallbackUnknown(t *testing.T) {
	max := CanonicalRequestedReasoningEffort([]byte(`{"reasoning":{"effort":" max "}}`), "gpt-5.6-xhigh")
	require.NotNil(t, max)
	require.Equal(t, "max", *max)

	unknown := CanonicalRequestedReasoningEffort([]byte(`{"reasoning":{"effort":"experimental"}}`), "gpt-5.6-xhigh")
	require.Nil(t, unknown)
}

func TestCanonicalRequestedReasoningEffortUsesModelSuffixWhenNotExplicit(t *testing.T) {
	got := CanonicalRequestedReasoningEffort([]byte(`{"model":"gpt-5.6-high"}`))
	require.NotNil(t, got)
	require.Equal(t, "high", *got)
}
