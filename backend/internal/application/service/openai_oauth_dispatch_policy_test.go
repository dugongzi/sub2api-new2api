package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/singleflight"
	"net/http"
	"testing"
	"time"
)

func TestOpenAIDispatchPreservesDeadlineThroughDetach(t *testing.T) {
	client, cancel := context.WithCancel(context.Background())
	upstream, release := detachOpenAIUpstreamContext(client, &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth})
	defer release()
	cancel()
	require.NoError(t, upstream.Err())
	require.ErrorIs(t, checkOpenAIDispatch(upstream), context.Canceled)
	require.True(t, IsOpenAIDispatchStopped(checkOpenAIDispatch(upstream)))
}

func TestOpenAIDispatchRejectsExpiredPreparation(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	require.ErrorIs(t, checkOpenAIDispatch(ctx), context.DeadlineExceeded)
	var group singleflight.Group
	ran := false
	_, err := shareOpenAIPreparation(ctx, &group, "x", func() (any, error) { ran = true; return nil, nil })
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.False(t, ran)
}

func TestOpenAIWorkspaceIPPolicyPreservesCredential(t *testing.T) {
	a := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{"refresh_token": "fixture"}}
	for _, code := range []string{"ip_not_authorized", "workspace_ip_not_authorized", "validate_whitelist_failed"} {
		body := []byte(`{"error":{"code":"` + code + `"}}`)
		require.True(t, IsOpenAIWorkspaceIPDenied(a, 401, body))
		require.False(t, shouldRefreshOpenAIOAuth401(a, 401, body))
		e := openAIWorkspaceIPFailure(a, 401, http.Header{"Retry-After": []string{"7"}}, body)
		require.Equal(t, 403, e.ClientStatusCode)
		require.Equal(t, NextAccountStop, e.NextAccountAction)
		require.Equal(t, "7", e.ResponseHeaders.Get("Retry-After"))
	}
	require.False(t, IsOpenAIWorkspaceIPDenied(a, 403, []byte(`{"error":{"code":"ip_not_authorized"}}`)))
	require.False(t, IsOpenAIWorkspaceIPDenied(a, 401, []byte(`{"error":{"message":"ip_not_authorized"}}`)))
}
