//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// rotatedTokenAccountRepo 只实现 GetByID；其余 AccountRepository 方法通过嵌入
// nil 接口占位，避免为一条分支实现整个接口。
type rotatedTokenAccountRepo struct {
	AccountRepository
	account *Account
	err     error
	calls   int
}

func (r *rotatedTokenAccountRepo) GetByID(context.Context, int64) (*Account, error) {
	r.calls++
	return r.account, r.err
}

func rotatedTokenAccount(token string) *Account {
	return &Account{
		ID:          7,
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"access_token": token},
	}
}

// TestRotatedClaudeAccessToken 覆盖 401 轮换 token 恢复的判定边界：
// 只有在请求发送后上游返回 401、且账号快照里已存在另一枚 token 时才恢复，
// 并且必须让本地的 token 缓存失效，避免下一次请求继续取到被拒的旧 token。
func TestRotatedClaudeAccessToken(t *testing.T) {
	t.Run("recovers rotated token and invalidates cache", func(t *testing.T) {
		latest := rotatedTokenAccount("new-token")
		repo := &rotatedTokenAccountRepo{account: latest}
		cache := newClaudeTokenCacheStub()
		require.NoError(t, cache.SetAccessToken(context.Background(), ClaudeTokenCacheKey(latest), "new-token", 0))
		svc := &GatewayService{
			accountRepo:         repo,
			claudeTokenProvider: &ClaudeTokenProvider{tokenCache: cache},
		}

		got := svc.rotatedClaudeAccessToken(context.Background(), rotatedTokenAccount("old-token"), "old-token")

		require.Equal(t, "new-token", got)
		require.Equal(t, 1, repo.calls)
		_, cached := cache.tokens[ClaudeTokenCacheKey(latest)]
		require.False(t, cached, "cache entry for the rotated account must be invalidated")
	})

	t.Run("unchanged token keeps the normal 401 policy", func(t *testing.T) {
		latest := rotatedTokenAccount("same-token")
		repo := &rotatedTokenAccountRepo{account: latest}
		svc := &GatewayService{accountRepo: repo, claudeTokenProvider: &ClaudeTokenProvider{tokenCache: newClaudeTokenCacheStub()}}

		require.Empty(t, svc.rotatedClaudeAccessToken(context.Background(), rotatedTokenAccount("same-token"), "same-token"))
		require.Equal(t, 1, repo.calls)
	})

	t.Run("cache invalidation failure still returns the token", func(t *testing.T) {
		latest := rotatedTokenAccount("new-token")
		cache := newClaudeTokenCacheStub()
		cache.deleteErr = errors.New("redis down")
		svc := &GatewayService{
			accountRepo:         &rotatedTokenAccountRepo{account: latest},
			claudeTokenProvider: &ClaudeTokenProvider{tokenCache: cache},
		}

		require.Equal(t, "new-token", svc.rotatedClaudeAccessToken(context.Background(), rotatedTokenAccount("old-token"), "old-token"))
	})

	t.Run("nil token provider is tolerated", func(t *testing.T) {
		svc := &GatewayService{accountRepo: &rotatedTokenAccountRepo{account: rotatedTokenAccount("new-token")}}

		require.Equal(t, "new-token", svc.rotatedClaudeAccessToken(context.Background(), rotatedTokenAccount("old-token"), "old-token"))
	})

	for _, tt := range []struct {
		name    string
		svc     *GatewayService
		account *Account
		token   string
		ctx     context.Context
	}{
		{
			name:    "nil account",
			svc:     &GatewayService{},
			account: nil,
			token:   "old",
			ctx:     context.Background(),
		},
		{
			name:    "nil account repo",
			svc:     &GatewayService{},
			account: rotatedTokenAccount("old"),
			token:   "old",
			ctx:     context.Background(),
		},
		{
			name:    "non oauth account",
			svc:     &GatewayService{accountRepo: &rotatedTokenAccountRepo{account: rotatedTokenAccount("new")}},
			account: &Account{ID: 7, Platform: PlatformAnthropic, Type: AccountTypeAPIKey},
			token:   "old",
			ctx:     context.Background(),
		},
		{
			name:    "empty rejected token",
			svc:     &GatewayService{accountRepo: &rotatedTokenAccountRepo{account: rotatedTokenAccount("new")}},
			account: rotatedTokenAccount("old"),
			token:   "",
			ctx:     context.Background(),
		},
		{
			name:    "repo error",
			svc:     &GatewayService{accountRepo: &rotatedTokenAccountRepo{err: errors.New("db down")}},
			account: rotatedTokenAccount("old"),
			token:   "old",
			ctx:     context.Background(),
		},
		{
			name:    "latest account missing",
			svc:     &GatewayService{accountRepo: &rotatedTokenAccountRepo{}},
			account: rotatedTokenAccount("old"),
			token:   "old",
			ctx:     context.Background(),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Empty(t, tt.svc.rotatedClaudeAccessToken(tt.ctx, tt.account, tt.token))
		})
	}

	t.Run("cancelled context skips lookup", func(t *testing.T) {
		repo := &rotatedTokenAccountRepo{account: rotatedTokenAccount("new-token")}
		svc := &GatewayService{accountRepo: repo}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		require.Empty(t, svc.rotatedClaudeAccessToken(ctx, rotatedTokenAccount("old-token"), "old-token"))
		require.Zero(t, repo.calls)
	})

	t.Run("unschedulable latest account is rejected", func(t *testing.T) {
		latest := rotatedTokenAccount("new-token")
		latest.Schedulable = false
		svc := &GatewayService{accountRepo: &rotatedTokenAccountRepo{account: latest}}

		require.Empty(t, svc.rotatedClaudeAccessToken(context.Background(), rotatedTokenAccount("old-token"), "old-token"))
	})
}
