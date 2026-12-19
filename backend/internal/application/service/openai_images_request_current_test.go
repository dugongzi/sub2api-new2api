//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/chatgptimages"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

type chatGPTImageCurrentRepo struct {
	AccountRepository
	mu      sync.Mutex
	account *Account
}

func (r *chatGPTImageCurrentRepo) GetByID(context.Context, int64) (*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return snapshotOAuthRefreshAccount(r.account), nil
}

func TestChatGPTAppImagesRejectStalePrepare(t *testing.T) {
	for _, stage := range []string{"before_prepare", "after_prepare"} {
		t.Run(stage, func(t *testing.T) {
			account := chatGPTAppImageTestAccount()
			repo := &chatGPTImageCurrentRepo{account: snapshotOAuthRefreshAccount(account)}
			changePrincipal := func() {
				repo.mu.Lock()
				defer repo.mu.Unlock()
				repo.account.Credentials["chatgpt_account_id"] = "another-workspace"
			}
			svc, upstream := newChatGPTAppImageTestServiceWithPrepare(t, func(w http.ResponseWriter, r *http.Request) {
				require.Contains(t, r.UserAgent(), "Codex Desktop/26.1212.32238")
				if stage == "after_prepare" {
					changePrincipal()
				}
				fmt.Fprint(w, `{"token":"fixture-token"}`)
			}, func(w http.ResponseWriter, _ *http.Request) {
				t.Error("stale generation reached the upstream")
				w.WriteHeader(500)
			})
			c := newOpenAIImagesContext(t, []byte(`{"model":"gpt-image-2","prompt":"draw"}`))
			session, err := svc.newChatGPTImageSession(t.Context(), c, account)
			require.NoError(t, err)
			svc.accountRepo = repo
			if stage == "before_prepare" {
				changePrincipal()
			}
			err = session.generate(t.Context(), map[string]any{}, &chatgptimages.Decoder{})
			require.True(t, isOpenAIOAuthPrincipalChangedError(err), "%v", err)
			require.Empty(t, upstream.imageCalls())
			require.False(t, session.generationAccepted)
			upstream.mu.Lock()
			defer upstream.mu.Unlock()
			want := 0
			if stage == "after_prepare" {
				want = 1
			}
			require.Len(t, upstream.calls, want)
		})
	}
}

func TestChatGPTAppImagesCurrentCheckPreservesPrincipal(t *testing.T) {
	for _, scenario := range []string{"token_refresh", "plan_upgrade", "user_changed", "plan_category_changed", "canceled"} {
		t.Run(scenario, func(t *testing.T) {
			expected := chatGPTAppImageTestAccount()
			expected.Credentials["chatgpt_user_id"] = "fixture-user"
			current := snapshotOAuthRefreshAccount(expected)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch scenario {
			case "token_refresh":
				current.Credentials["access_token"] = "new-same-principal-token"
			case "plan_upgrade":
				current.Credentials["plan_type"] = "enterprise"
			case "user_changed":
				current.Credentials["chatgpt_user_id"] = "another-user"
			case "plan_category_changed":
				current.Credentials["plan_type"] = "plus"
			case "canceled":
				cancel()
			}
			session := &chatGPTImageSession{gateway: &OpenAIGatewayService{}, account: current, credential: expected, token: expected.GetOpenAIAccessToken()}
			err := session.assertCurrent(ctx)
			switch scenario {
			case "canceled":
				require.ErrorIs(t, err, context.Canceled)
			case "user_changed", "plan_category_changed":
				require.True(t, isOpenAIOAuthPrincipalChangedError(err))
			default:
				require.NoError(t, err)
			}
		})
	}
}

func TestOpenAIRequestCurrentCheckRunsAtSend(t *testing.T) {
	upstream := &httpUpstreamRecorder{}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	expected := errors.New("request became stale")
	checked := false
	ctx := withOpenAIRequestCurrentCheck(t.Context(), func(context.Context) error {
		checked = true
		return expected
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://example.invalid/f/conversation/prepare", nil)
	require.NoError(t, err)
	_, err = svc.doAccountHTTPUpstream(req, "", &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey})
	// The callback is evaluated at the common send boundary, even for a port
	// implementation that would otherwise ignore the request's context.
	require.ErrorIs(t, err, expected)
	require.True(t, checked)
	require.Empty(t, upstream.requests)
}

func TestOpenAIOAuthDesktopDeviceCheckCancellation(t *testing.T) {
	for _, tc := range []struct {
		stage string
		want  error
	}{
		{"timeout", context.DeadlineExceeded}, {"canceled", context.Canceled}, {"registration", context.Canceled},
	} {
		t.Run(tc.stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			provider := nativeProofFixture{err: fmt.Errorf("private detail: %w", tc.want)}
			upstream := &httpUpstreamRecorder{resp: workspaceRoutingResponse(200, "{}")}
			wantRequests := 0
			if tc.stage == "registration" {
				provider.err = nil
				upstream.onDo = cancel
				upstream.resp.Header.Set("Set-Cookie", "_devicecheck=fixture; Path=/; Secure; Max-Age=300")
				wantRequests = 1
			}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream, liveAttestation: provider}
			svc.cfg.Gateway.OpenAIDesktopDeviceCheckEnabled = true
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://chatgpt.com/backend-api/messaging/rooms/room/messages", nil)
			require.NoError(t, err)
			_, err = svc.doAccountHTTPUpstream(req, "", workspaceRoutingTestAccount())
			require.ErrorIs(t, err, tc.want)
			require.NotContains(t, err.Error(), "private detail")
			require.Len(t, upstream.requests, wantRequests)
			require.Empty(t, svc.openAIDeviceCookies)
		})
	}
}

func TestOpenAIOAuthDispatchImageCancelAfterPrepare(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	svc, upstream := newChatGPTAppImageTestServiceWithPrepare(t, func(w http.ResponseWriter, r *http.Request) {
		cancel()
		_, _ = fmt.Fprint(w, `{"token":"fixture-requirements-token"}`)
	}, func(http.ResponseWriter, *http.Request) { t.Error("canceled image request reached generation") })
	body := []byte(`{"model":"gpt-image-2","prompt":"local fixture"}`)
	c := newOpenAIImagesContext(t, body)
	parsed, err := svc.ParseOpenAIImagesRequest(c, body)
	require.NoError(t, err)
	result, err := svc.ForwardImages(ctx, c, chatGPTAppImageTestAccount(), body, parsed, "")
	require.Nil(t, result)
	require.ErrorIs(t, err, context.Canceled)
	require.True(t, IsOpenAIDispatchStopped(err))
	require.Empty(t, upstream.imageCalls())
}

func TestOpenAIImagesOAuthWorkspaceIPDenial(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			svc, upstream := newChatGPTAppImageTestService(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Retry-After", "3")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = fmt.Fprint(w, `{"error":{"code":"ip_not_authorized","message":"private workspace detail"}}`)
			})
			if legacy {
				enableLegacyOpenAIImagesForTest(svc)
			}
			body := []byte(`{"model":"gpt-image-2","prompt":"fixture"}`)
			c := newOpenAIImagesContext(t, body)
			parsed, err := svc.ParseOpenAIImagesRequest(c, body)
			require.NoError(t, err)
			result, err := svc.ForwardImages(t.Context(), c, chatGPTAppImageTestAccount(), body, parsed, "")
			require.Nil(t, result)
			var denied *UpstreamFailoverError
			require.ErrorAs(t, err, &denied)
			require.Equal(t, OpenAIWorkspaceIPDeniedReason, denied.Reason)
			require.Equal(t, http.StatusForbidden, denied.ClientStatusCode)
			require.False(t, denied.ShouldRetryNextAccount())
			require.Equal(t, "3", denied.ResponseHeaders.Get("Retry-After"))
			require.NotContains(t, string(denied.ResponseBody), "private workspace detail")
			require.Len(t, upstream.imageCalls(), 1)
		})
	}
}

func TestOpenAIOAuthDispatchImageStopsNextTurnAfterAcceptedOutput(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	encoded := encodeOpenAIImageTestPNG(t, 4, 3)
	svc, upstream := newChatGPTAppImageTestService(t, func(w http.ResponseWriter, _ *http.Request) {
		cancel()
		chatGPTAppImageStream(w, "data:image/png;base64,"+encoded)
	})
	body := []byte(`{"model":"gpt-image-2","prompt":"fixture","n":2}`)
	c := newOpenAIImagesContext(t, body)
	parsed, err := svc.ParseOpenAIImagesRequest(c, body)
	require.NoError(t, err)
	result, err := svc.ForwardImages(ctx, c, chatGPTAppImageTestAccount(), body, parsed, "")
	require.NotNil(t, result)
	require.Equal(t, 1, result.ImageCount)
	require.Len(t, upstream.imageCalls(), 1)
	require.ErrorIs(t, err, context.Canceled)
}
