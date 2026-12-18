//go:build unit

package repository

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestVideoReadSchedulerMetadataDoesNotCopyPrincipal(t *testing.T) {
	account := service.Account{Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth, Credentials: map[string]any{"chatgpt_account_id": "private-principal"}, Extra: map[string]any{service.CodexVideoReadBridgeExtraKey: false}}
	got := buildSchedulerMetadataAccount(account)
	require.Equal(t, true, got.Extra[service.VideoReadPrincipalPresentKey])
	require.Equal(t, false, got.Extra[service.CodexVideoReadBridgeExtraKey])
	require.NotContains(t, got.Credentials, "chatgpt_account_id")
	require.False(t, got.SupportsOpenAIEndpointCapability(service.OpenAIEndpointCapabilityCodexVideoRead))
}
