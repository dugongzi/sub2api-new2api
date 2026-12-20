//go:build unit

package repository

import (
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestVideoReadSchedulerMetadataDoesNotCopyPrincipal(t *testing.T) {
	account := service.Account{Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth, Credentials: map[string]any{"chatgpt_account_id": "private-principal"}, Extra: map[string]any{service.CodexVideoReadBridgeExtraKey: false}}
	got := buildSchedulerMetadataAccount(account)
	require.Equal(t, true, got.Extra[service.VideoReadPrincipalPresentKey])
	require.Equal(t, false, got.Extra[service.CodexVideoReadBridgeExtraKey])
	require.NotContains(t, got.Credentials, "chatgpt_account_id")
	require.False(t, got.SupportsOpenAIEndpointCapability(service.OpenAIEndpointCapabilityCodexVideoRead))
}

func TestSchedulerMetadataAccountKeepsOpenAIVideoReadBridgeProjection(t *testing.T) {
	account := service.Account{
		ID:       26,
		Platform: service.PlatformOpenAI,
		Type:     service.AccountTypeOAuth,
		Credentials: map[string]any{
			"chatgpt_account_id": "acct_video_123",
			"access_token":       "secret-access-token",
			"refresh_token":      "secret-refresh-token",
		},
		Extra: map[string]any{
			service.PlatformOpenAI: map[string]any{
				service.CodexVideoReadBridgeExtraKey: true,
			},
		},
	}

	_, payload, err := marshalSchedulerCacheAccount(account)
	require.NoError(t, err)
	var metadata service.Account
	require.NoError(t, json.Unmarshal([]byte(payload), &metadata))

	// Video eligibility uses the presence bit. The virtual client namespace is separate.
	require.Empty(t, metadata.GetChatGPTAccountID())
	require.NotContains(t, metadata.Credentials, "chatgpt_account_id")
	require.NotContains(t, string(payload), "secret-access-token")
	require.NotContains(t, string(payload), "secret-refresh-token")
	require.Equal(t, true, metadata.Extra[service.VideoReadPrincipalPresentKey])
	require.Empty(t, metadata.GetCredential("access_token"))
	require.Empty(t, metadata.GetCredential("refresh_token"))
	require.True(t, metadata.SupportsOpenAIEndpointCapability(service.OpenAIEndpointCapabilityCodexVideoRead))
	override := metadata.CodexVideoReadBridgeOverride()
	require.NotNil(t, override)
	require.True(t, *override)

	disabled := account
	disabled.Extra = map[string]any{service.CodexVideoReadBridgeExtraKey: false}
	disabledMeta := buildSchedulerMetadataAccount(disabled)
	require.False(t, disabledMeta.SupportsOpenAIEndpointCapability(service.OpenAIEndpointCapabilityCodexVideoRead))
	disabledOverride := disabledMeta.CodexVideoReadBridgeOverride()
	require.NotNil(t, disabledOverride)
	require.False(t, *disabledOverride)
}
