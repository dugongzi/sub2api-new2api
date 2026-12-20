package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sync/singleflight"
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

func TestOpenAIOAuthDispatchSharedDiscoveryCancellation(t *testing.T) {
	for _, cancelLeader := range []bool{true, false} {
		t.Run(fmt.Sprintf("cancel_leader=%t", cancelLeader), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				started, release := make(chan struct{}), make(chan struct{})
				upstream := &openAIWorkspaceRoutingUpstream{responses: []*http.Response{
					workspaceRoutingResponse(401, `{"detail":"Unauthorized"}`),
					workspaceRoutingResponse(401, `{"detail":"Unauthorized"}`),
				}}
				upstream.onFirst = func() {
					close(started)
					<-release
				}
				svc := &OpenAIGatewayService{httpUpstream: upstream}
				svc.enableOpenAIWorkspaceRouting()
				account := workspaceRoutingTestAccount()
				leader, cancelFirst := context.WithCancel(t.Context())
				defer cancelFirst()
				waiter, cancelSecond := context.WithCancel(t.Context())
				defer cancelSecond()
				resolve := func(ctx context.Context) <-chan error {
					done := make(chan error, 1)
					go func() {
						upstreamCtx, cleanup := detachOpenAIUpstreamContext(ctx, account)
						defer cleanup()
						route, err := svc.resolveOpenAIWorkspaceRouting(upstreamCtx, account, "stored-token")
						if err == nil && (route == nil || route.backendOrigin != "NO_CONSTRAINT") {
							err = errors.New("missing discovery result")
						}
						done <- err
					}()
					return done
				}
				first := resolve(leader)
				<-started
				second := resolve(waiter)
				synctest.Wait()
				if cancelLeader {
					cancelFirst()
				} else {
					cancelSecond()
				}
				close(release)
				firstErr, secondErr := <-first, <-second
				if cancelLeader {
					require.ErrorIs(t, firstErr, context.Canceled)
					require.NoError(t, secondErr)
				} else {
					require.NoError(t, firstErr)
					require.ErrorIs(t, secondErr, context.Canceled)
					require.Len(t, upstream.requests, 1)
				}
				require.LessOrEqual(t, len(upstream.requests), 2)
				_, cached := svc.openAIWorkspaceRoutingCache.Load(account.ID)
				require.True(t, cached)
			})
		})
	}
}

func TestOpenAI401RefreshSharedAcrossTransportsAndShadows(t *testing.T) {
	c := newWorkspaceRoutingTestContext(t)
	owner := workspaceRoutingTestAccount()
	shadow := &Account{ID: owner.ID + 1, ParentAccountID: &owner.ID, Platform: PlatformOpenAI}
	require.True(t, claimOpenAI401Refresh(c, shadow, "ws_handshake"))
	require.False(t, claimOpenAI401Refresh(c, owner, "http"))
	require.False(t, claimOpenAI401Refresh(c, shadow, "ws_event"))
	require.True(t, claimOpenAI401Refresh(c, &Account{ID: owner.ID + 2}, "http_passthrough"))
	events, ok := c.MustGet(OpsUpstreamErrorsKey).([]*OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 2)
	require.Equal(t, "ws_handshake", events[0].Stage)
	require.Equal(t, "auth_retry", events[0].Kind)
	require.True(t, events[1].Passthrough)
	require.True(t, claimOpenAI401Refresh(newWorkspaceRoutingTestContext(t), owner, "http"))
}
