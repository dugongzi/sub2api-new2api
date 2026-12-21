package service

import (
	"testing"

	openaiwsv2 "github.com/DR-lin-eng/sub2api-no2api/internal/application/service/openai_ws_v2"
	"github.com/stretchr/testify/require"
)

func TestOpenAIWSRelayUsageCacheWriteTTL(t *testing.T) {
	usage := openAIWSRelayUsage(openaiwsv2.Usage{
		CacheCreationInputTokens: 11,
		CacheCreation30mTokens:   5,
		CacheCreation12hTokens:   6,
		CacheReadInputTokens:     23,
	})
	require.Equal(t, 11, usage.CacheCreationInputTokens)
	require.Equal(t, 5, usage.CacheCreation30mInputTokens)
	require.Equal(t, 6, usage.CacheCreation12hInputTokens)
	require.Equal(t, 23, usage.CacheReadInputTokens)
}
