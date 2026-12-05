package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProviderAdapterSelectsNativeAndOpenAICompatibleProtocols(t *testing.T) {
	tests := []struct {
		name, provider, mode, wantMode, wantPath string
	}{
		{"anthropic native", MonitorProviderAnthropic, MonitorAPIModeNative, MonitorAPIModeNative, providerAnthropicPath},
		{"anthropic chat compatible", MonitorProviderAnthropic, MonitorAPIModeChatCompletions, MonitorAPIModeChatCompletions, providerOpenAIPath},
		{"gemini responses compatible", MonitorProviderGemini, MonitorAPIModeResponses, MonitorAPIModeResponses, providerOpenAIResponsesPath},
		{"openai legacy default", MonitorProviderOpenAI, "", MonitorAPIModeChatCompletions, providerOpenAIPath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter, mode, ok := providerAdapterFor(tt.provider, tt.mode)
			require.True(t, ok)
			require.Equal(t, tt.wantMode, mode)
			require.Equal(t, tt.wantPath, adapter.buildPath("test-model"))
		})
	}
}

func TestValidateAPIModeAllowsCompatibleProtocolsForEveryProvider(t *testing.T) {
	for _, provider := range []string{MonitorProviderOpenAI, MonitorProviderAnthropic, MonitorProviderGemini, MonitorProviderGrok, MonitorProviderKimi, MonitorProviderZhipu, MonitorProviderDeepseek, MonitorProviderMiniMax, MonitorProviderOpenCode} {
		require.NoError(t, validateAPIMode(provider, MonitorAPIModeChatCompletions), provider)
		require.NoError(t, validateAPIMode(provider, MonitorAPIModeResponses), provider)
	}
	require.NoError(t, validateAPIMode(MonitorProviderAnthropic, MonitorAPIModeNative))
	require.Error(t, validateAPIMode(MonitorProviderOpenAI, MonitorAPIModeNative))
}

func TestCompatibleProbeBodiesUseOpenAIWireShape(t *testing.T) {
	chat, err := providerOpenAIChatAdapter.buildBody("m", "prompt")
	require.NoError(t, err)
	require.True(t, strings.Contains(string(chat), "\"messages\""))
	responses, err := providerOpenAIResponsesAdapter.buildBody("m", "prompt")
	require.NoError(t, err)
	require.True(t, strings.Contains(string(responses), "\"instructions\""))
	require.True(t, strings.Contains(string(responses), "\"input\""))
}
