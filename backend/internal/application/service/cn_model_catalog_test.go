package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCNModelCatalogCandidates(t *testing.T) {
	for platform, want := range map[string][]string{
		PlatformKimi:     {"kimi-k3.1-pro", "kimi-k3.1-pro-highspeed", "kimi-k3", "kimi-k2.7-code", "kimi-k2.7-code-highspeed", "kimi-k2.6"},
		PlatformZhipu:    {"glm-5.3", "glm-5.3-flash", "glm-5.3-flashx", "glm-5.2", "glm-5.1", "glm-5", "glm-4.7", "glm-4.6"},
		PlatformDeepseek: {"deepseek-flash", "deepseek-v4-pro", "deepseek-v4-flash", "deepseek-v4-flash-vision-exp"},
		PlatformMiniMax:  {"MiniMax-M3", "MiniMax-M3.1-Flash", "MiniMax-M2.7", "MiniMax-M2.5"},
	} {
		require.Equal(t, want, defaultModelsListCandidateIDs(platform))
	}
}
