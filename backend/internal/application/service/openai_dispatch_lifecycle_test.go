//go:build unit

package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/stretchr/testify/require"
)

type dispatchLookupCache struct {
	*openAITokenCacheStub
	lookup func()
}

func (c *dispatchLookupCache) GetAccessToken(context.Context, string) (string, error) {
	if c.lookup != nil {
		c.lookup()
	}
	return "stored-token", nil
}

func TestOpenAIOAuthDispatchCancellation(t *testing.T) {
	for _, stage := range []string{"expired", "lookup", "before_send", "after_discovery"} {
		for _, passthrough := range []bool{false, true} {
			for _, stream := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/passthrough=%t/stream=%t", stage, passthrough, stream), func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					cache := &dispatchLookupCache{openAITokenCacheStub: newOpenAITokenCacheStub()}
					provider := NewOpenAITokenProvider(nil, cache, nil)
					upstream := &httpUpstreamRecorder{resp: workspaceRoutingCompletedResponse()}
					svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream, openAITokenProvider: provider}
					account := workspaceRoutingTestAccount()
					account.Extra = map[string]any{"openai_passthrough": passthrough}
					c := newWorkspaceRoutingTestContext(t)
					wantErr := context.Canceled
					wantCalls := 0
					switch stage {
					case "expired":
						expired, stop := context.WithDeadline(ctx, time.Now().Add(-time.Minute))
						defer stop()
						ctx, wantErr = expired, context.DeadlineExceeded
						cache.lookup = func() { t.Error("expired request entered credential lookup") }
					case "lookup":
						cache.lookup = cancel
					case "before_send":
						ctx = withOpenAIRequestCurrentCheck(ctx, func(context.Context) error {
							cancel()
							return nil
						})
					case "after_discovery":
						svc.enableOpenAIWorkspaceRouting()
						wantCalls = 1
						upstream.onDo = cancel
						upstream.responses = []*http.Response{workspaceRoutingResponse(401, `{"detail":"Unauthorized"}`)}
					}
					c.Request = c.Request.WithContext(ctx)
					body := []byte(fmt.Sprintf(`{"model":"gpt-5.5","stream":%t,"input":"hello"}`, stream))
					result, err := svc.Forward(ctx, c, account, body)
					require.Nil(t, result)
					require.ErrorIs(t, err, wantErr)
					require.True(t, IsOpenAIDispatchStopped(err), "%v", err)
					require.Len(t, upstream.requests, wantCalls)
					require.Nil(t, svc.openAIAccountRuntimeBlockedFailover(account))
					_, logged := c.Get(OpsUpstreamErrorsKey)
					require.False(t, logged)
					_, timed := c.Get(OpsUpstreamLatencyMsKey)
					require.False(t, timed)
				})
			}
		}
	}
}

func TestOpenAIOAuthDispatchKeepsAcceptedRequestAlive(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	account := workspaceRoutingTestAccount()
	upstream := &httpUpstreamRecorder{resp: workspaceRoutingCompletedResponse(), onDo: cancel}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	c := newWorkspaceRoutingTestContext(t)
	result, err := svc.Forward(ctx, c, account, []byte(`{"model":"gpt-5.5","stream":false,"input":"hello"}`))
	require.NoError(t, err)
	require.Len(t, upstream.requests, 1)
	require.ErrorIs(t, ctx.Err(), context.Canceled)
	require.NoError(t, upstream.lastReq.Context().Err())
	require.Equal(t, 4, result.Usage.InputTokens)
	require.Equal(t, 2, result.Usage.OutputTokens)
}

func TestOpenAIOAuthDispatchWSLargeDialogueIsNotActivityLabelInference(t *testing.T) {
	svc, account, c, _, conn := newCodexPrewarmNonStreamFixture(t,
		`{"type":"response.completed","response":{"id":"resp_warm","output":[]}}`,
		`{"type":"response.completed","response":{"id":"resp_final","status":"completed","output":[],"usage":{"input_tokens":3,"output_tokens":2}}}`,
	)
	svc.cfg.Gateway.OpenAIWS.HTTPBridgeEnabled = true
	text := strings.Repeat("a", 189000)
	body := []byte(`{"model":"gpt-5.5","stream":false,"input":[{"role":"user","content":"` + text + `"}]}`)
	result, err := svc.Forward(t.Context(), c, account, body)
	require.NoError(t, err)
	require.True(t, result.OpenAIWSMode)
	require.Equal(t, "resp_final", result.RequestID)
	require.Equal(t, "resp_final", result.ResponseID)
	conn.mu.Lock()
	defer conn.mu.Unlock()
	require.Len(t, conn.writes, 2)
	require.Equal(t, "resp_warm", conn.writes[1]["previous_response_id"])
	input, ok := conn.writes[1]["input"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, input)
	user, ok := input[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "user", user["role"])
	require.Contains(t, fmt.Sprint(user["content"]), text)
}

func TestOpenAIOAuthDispatchExpiredIsDistinctFromTransportTimeout(t *testing.T) {
	require.False(t, IsOpenAIDispatchStopped(context.DeadlineExceeded))
	require.ErrorIs(t, errOpenAIExpiredBeforeDispatch, context.DeadlineExceeded)
	require.True(t, IsOpenAIDispatchStopped(errOpenAIExpiredBeforeDispatch))
}

type dispatchRefreshClient struct {
	tokenExpiredRecoveryOAuthClient
	before func()
}

func (c *dispatchRefreshClient) RefreshToken(ctx context.Context, token, proxy string) (*openai.TokenResponse, error) {
	return c.RefreshTokenWithClientID(ctx, token, proxy, "")
}

func (c *dispatchRefreshClient) RefreshTokenWithClientID(ctx context.Context, token, proxy, id string) (*openai.TokenResponse, error) {
	c.before()
	return c.tokenExpiredRecoveryOAuthClient.RefreshTokenWithClientID(ctx, token, proxy, id)
}

func TestOpenAIOAuthDispatchAfter401(t *testing.T) {
	for _, passthrough := range []bool{false, true} {
		for _, stream := range []bool{false, true} {
			for _, cancelRefresh := range []bool{false, true} {
				t.Run(fmt.Sprintf("passthrough=%t/stream=%t/cancel=%t", passthrough, stream, cancelRefresh), func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					c := newWorkspaceRoutingTestContext(t)
					account := workspaceRoutingTestAccount()
					account.Credentials["refresh_token"] = "local-refresh-fixture"
					account.Extra = map[string]any{"openai_passthrough": passthrough}
					upstream := &httpUpstreamRecorder{responses: []*http.Response{
						workspaceRoutingResponse(401, `{"error":{"code":"token_expired","message":"sensitive-diagnostic"}}`),
						workspaceRoutingCompletedResponse(),
					}}
					calls := 0
					client := &dispatchRefreshClient{before: func() {
						calls++
						events := openAICompatOpsEvents(t, c)
						require.Len(t, events, 1)
						require.Equal(t, "auth_retry", events[0].Kind)
						require.Equal(t, http.StatusUnauthorized, events[0].UpstreamStatusCode)
						require.Equal(t, passthrough, events[0].Passthrough)
						require.NotContains(t, fmt.Sprintf("%+v", events[0]), "sensitive-diagnostic")
						if cancelRefresh {
							cancel()
						}
					}}
					account.Credentials["expires_at"] = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
					repo := &refreshAPIAccountRepo{account: account}
					cache := newOpenAITokenCacheStub()
					oauth := NewOpenAIOAuthService(nil, client)
					t.Cleanup(oauth.Stop)
					provider := NewOpenAITokenProvider(repo, cache, oauth)
					provider.SetRefreshAPI(NewOAuthRefreshAPI(repo, cache), NewOpenAITokenRefresher(oauth, repo))
					svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream, openAITokenProvider: provider}
					body := []byte(fmt.Sprintf(`{"model":"gpt-5.5","stream":%t,"input":"hello"}`, stream))
					result, err := svc.Forward(ctx, c, account, body)
					require.Equal(t, 1, calls)
					if cancelRefresh {
						require.ErrorIs(t, err, context.Canceled)
						require.Nil(t, result)
						require.Len(t, upstream.requests, 1)
						return
					}
					require.NoError(t, err)
					require.Len(t, upstream.requests, 2)
					require.Equal(t, 4, result.Usage.InputTokens)
				})
			}
		}
	}
}
