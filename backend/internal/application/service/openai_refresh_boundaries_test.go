//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/imroc/req/v3"
	"github.com/stretchr/testify/require"
)

func TestRefreshIfNeeded_OpenAIEnrichmentTimeoutKeepsRotatedCredentials(t *testing.T) {
	account := openAIRefreshTestAccount()
	account.Credentials["expires_at"] = time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	repo := &refreshAPIAccountRepo{account: account, respectReadContext: true}
	client := &openaiOAuthClientRefreshStub{refreshResponse: &openai.TokenResponse{
		AccessToken: "rotated-access", RefreshToken: "rotated-refresh", ExpiresIn: 3600,
	}}
	oauthService := NewOpenAIOAuthService(nil, client)
	defer oauthService.Stop()
	privacyCalls := 0
	oauthService.SetPrivacyClientFactory(func(context.Context, string) (*req.Client, error) {
		return req.C().WrapRoundTripFunc(func(req.RoundTripper) req.RoundTripFunc {
			return func(request *req.Request) (*req.Response, error) {
				privacyCalls++
				<-request.Context().Done()
				return nil, request.Context().Err()
			}
		}), nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	executor := NewOpenAITokenRefresher(oauthService, repo)

	result, err := NewOAuthRefreshAPI(repo, nil).RefreshIfNeeded(ctx, account, executor, time.Hour)

	require.NoError(t, err)
	require.ErrorIs(t, ctx.Err(), context.DeadlineExceeded)
	require.Positive(t, privacyCalls, "optional enrichment must be the operation that exhausts the context")
	require.Equal(t, int32(1), client.refreshCalls)
	require.True(t, result.Refreshed)
	require.Equal(t, "rotated-refresh", result.Account.GetOpenAIRefreshToken())
	require.Equal(t, "rotated-refresh", repo.account.GetOpenAIRefreshToken())
	require.Equal(t, 1, repo.openAISuccessCASCalls)
	require.NoError(t, repo.openAIPersistCtxErr)
}

func TestTokenRefreshService_OpenAIRotationSurvivesAttemptDeadline(t *testing.T) {
	for _, unified := range []bool{false, true} {
		name := "fallback"
		if unified {
			name = "unified"
		}
		t.Run(name, func(t *testing.T) {
			account := openAIRefreshTestAccount()
			repo := &tokenRefreshAccountRepo{snapshotReads: true, respectReadContext: true}
			repo.accountsByID = map[int64]*Account{account.ID: account}
			invalidator := &tokenCacheInvalidatorStub{}
			svc := &TokenRefreshService{
				accountRepo:            repo,
				cfg:                    &config.TokenRefreshConfig{MaxRetries: 3},
				refreshPolicy:          DefaultBackgroundRefreshPolicy(),
				cacheInvalidator:       invalidator,
				attemptTimeoutOverride: 10 * time.Millisecond,
			}
			if unified {
				svc.refreshAPI = NewOAuthRefreshAPI(repo, nil)
			}
			executor := &refreshAPIExecutorStub{
				needsRefresh:     true,
				credentials:      map[string]any{"access_token": "rotated-access", "refresh_token": "rotated-refresh"},
				onRefreshContext: func(ctx context.Context) { <-ctx.Done() },
			}

			err := svc.refreshWithRetry(context.Background(), account, executor, executor, time.Hour)

			require.NoError(t, err)
			require.Equal(t, 1, executor.refreshCalls, "received rotation must not be retried after the attempt deadline")
			require.Equal(t, 1, repo.conditionalSuccessCalls)
			require.NoError(t, repo.openAIPersistCtxErr)
			require.False(t, repo.openAIPersistDeadline.IsZero())
			require.LessOrEqual(t, time.Until(repo.openAIPersistDeadline), 10*time.Second)
			require.Equal(t, "rotated-refresh", repo.accountsByID[account.ID].GetOpenAIRefreshToken())
			require.Equal(t, 1, invalidator.calls)
			require.NoError(t, invalidator.ctxErr)
			require.Zero(t, repo.setErrorCalls)
			require.Zero(t, repo.setTempUnschedCalls)
		})
	}
}

func TestTokenRefreshService_OpenAIPersistenceFailureDoesNotRetryUpstream(t *testing.T) {
	for _, unified := range []bool{false, true} {
		for _, expireAttempt := range []bool{false, true} {
			name := fmt.Sprintf("unified=%t/expired=%t", unified, expireAttempt)
			t.Run(name, func(t *testing.T) {
				account := openAIRefreshTestAccount()
				repo := &tokenRefreshAccountRepo{snapshotReads: true, respectReadContext: true, conditionalSuccessErr: errors.New("database unavailable")}
				repo.accountsByID = map[int64]*Account{account.ID: account}
				svc := &TokenRefreshService{
					accountRepo:            repo,
					cfg:                    &config.TokenRefreshConfig{MaxRetries: 3},
					refreshPolicy:          DefaultBackgroundRefreshPolicy(),
					attemptTimeoutOverride: 10 * time.Millisecond,
				}
				if unified {
					svc.refreshAPI = NewOAuthRefreshAPI(repo, nil)
				}
				executor := &refreshAPIExecutorStub{
					needsRefresh: true,
					credentials:  map[string]any{"access_token": "rotated-access", "refresh_token": "rotated-refresh"},
				}
				if expireAttempt {
					executor.onRefreshContext = func(ctx context.Context) { <-ctx.Done() }
				}

				err := svc.refreshWithRetry(context.Background(), account, executor, executor, time.Hour)

				var containment *providerCycleContainmentRefreshError
				require.ErrorAs(t, err, &containment)
				require.Equal(t, 1, executor.refreshCalls, "a failed save must not reuse the consumed refresh token")
				require.Equal(t, 1, repo.conditionalSuccessCalls)
				require.NoError(t, repo.openAIPersistCtxErr)
				require.Equal(t, "old-refresh", account.GetOpenAIRefreshToken())
				require.Zero(t, repo.setErrorCalls)
				require.Zero(t, repo.setTempUnschedCalls)
			})
		}
	}
}

func TestTokenRefreshService_OpenAIParentCancellationStillPersists(t *testing.T) {
	for _, unified := range []bool{false, true} {
		t.Run(fmt.Sprintf("unified=%t", unified), func(t *testing.T) {
			account := openAIRefreshTestAccount()
			repo := &tokenRefreshAccountRepo{snapshotReads: true, respectReadContext: true}
			repo.accountsByID = map[int64]*Account{account.ID: account}
			invalidator := &tokenCacheInvalidatorStub{}
			svc := &TokenRefreshService{
				accountRepo: repo, cfg: &config.TokenRefreshConfig{MaxRetries: 3},
				refreshPolicy: DefaultBackgroundRefreshPolicy(), cacheInvalidator: invalidator,
			}
			if unified {
				svc.refreshAPI = NewOAuthRefreshAPI(repo, nil)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			executor := &refreshAPIExecutorStub{
				needsRefresh: true, onRefresh: cancel,
				credentials: map[string]any{"access_token": "rotated-access", "refresh_token": "rotated-refresh"},
			}

			err := svc.refreshWithRetry(ctx, account, executor, executor, time.Hour)

			require.ErrorIs(t, err, context.Canceled)
			require.Equal(t, 1, executor.refreshCalls)
			require.Equal(t, 1, repo.conditionalSuccessCalls)
			require.NoError(t, repo.openAIPersistCtxErr)
			require.Equal(t, "rotated-refresh", repo.accountsByID[account.ID].GetOpenAIRefreshToken())
			require.Equal(t, 1, invalidator.calls)
			require.NoError(t, invalidator.ctxErr)
		})
	}
}

func TestTokenRefreshService_OpenAIReauthorizationAfterTimeoutDoesNotRetry(t *testing.T) {
	for _, unified := range []bool{false, true} {
		t.Run(fmt.Sprintf("unified=%t", unified), func(t *testing.T) {
			account := openAIRefreshTestAccount()
			repo := &refreshAPIAccountRepo{account: account, respectReadContext: true}
			repo.beforeSuccessCAS = func(r *refreshAPIAccountRepo) {
				r.account.Credentials["refresh_token"] = "reauthorized"
			}
			svc := &TokenRefreshService{
				accountRepo:            repo,
				cfg:                    &config.TokenRefreshConfig{MaxRetries: 3},
				refreshPolicy:          DefaultBackgroundRefreshPolicy(),
				attemptTimeoutOverride: 10 * time.Millisecond,
			}
			if unified {
				svc.refreshAPI = NewOAuthRefreshAPI(repo, nil)
			}
			executor := &refreshAPIExecutorStub{
				needsRefresh:     true,
				credentials:      map[string]any{"access_token": "rotated-access", "refresh_token": "rotated-refresh"},
				onRefreshContext: func(ctx context.Context) { <-ctx.Done() },
			}

			err := svc.refreshWithRetry(t.Context(), account, executor, executor, time.Hour)

			require.ErrorIs(t, err, errRefreshSkipped)
			require.Equal(t, 1, executor.refreshCalls)
			require.Equal(t, 1, repo.openAISuccessCASCalls)
			require.NoError(t, repo.openAIPersistCtxErr)
			require.Equal(t, "reauthorized", repo.account.GetOpenAIRefreshToken())
		})
	}
}
