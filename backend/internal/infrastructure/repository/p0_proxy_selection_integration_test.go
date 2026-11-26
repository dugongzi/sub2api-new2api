//go:build integration

package repository

import (
	"context"
	"testing"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func newTestProxy(t *testing.T, client *dbent.Client, name string, status string) int64 {
	t.Helper()
	if status == "" {
		status = service.StatusActive
	}
	p := mustCreateProxy(t, client, &service.Proxy{Name: name, Status: status})
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM proxies WHERE id = $1", p.ID)
	})
	return p.ID
}

// TestSelectAccountProxy_RandomReturnsEligibleProxy 覆盖 random 模式只挑 active 且未过期。
func TestSelectAccountProxy_RandomReturnsEligibleProxy(t *testing.T) {
	ctx := context.Background()
	entClient := testEntClient(t)
	proxyRepo := newProxyRepositoryWithSQL(entClient, integrationDB)

	eligible := newTestProxy(t, entClient, uniqueTestValue(t, "eligible"), "active")
	disabled := newTestProxy(t, entClient, uniqueTestValue(t, "disabled"), "disabled")
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM proxies WHERE id IN ($1, $2)", eligible, disabled)
	})

	tx, err := entClient.Tx(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })

	got, err := proxyRepo.SelectAccountProxy(dbent.NewTxContext(ctx, tx), "random")
	require.NoError(t, err)
	require.Equal(t, eligible, got, "disabled 代理不得被选中")
	require.NotEqual(t, disabled, got)
}

// TestSelectAccountProxy_LeastUsedPrefersFewestBindings 覆盖 least_used 排序。
func TestSelectAccountProxy_LeastUsedPrefersFewestBindings(t *testing.T) {
	ctx := context.Background()
	entClient := testEntClient(t)
	proxyRepo := newProxyRepositoryWithSQL(entClient, integrationDB)

	busy := newTestProxy(t, entClient, uniqueTestValue(t, "busy"), "active")
	idle := newTestProxy(t, entClient, uniqueTestValue(t, "idle"), "active")

	busyAccounts := make([]int64, 0, 2)
	for i := 0; i < 2; i++ {
		account := mustCreateAccount(t, entClient, &service.Account{
			Name:     uniqueTestValue(t, "busy-account"),
			Platform: service.PlatformAnthropic,
			ProxyID:  &busy,
		})
		busyAccounts = append(busyAccounts, account.ID)
	}
	t.Cleanup(func() {
		for _, id := range busyAccounts {
			_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM accounts WHERE id = $1", id)
		}
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM proxies WHERE id IN ($1, $2)", busy, idle)
	})

	tx, err := entClient.Tx(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })

	got, err := proxyRepo.SelectAccountProxy(dbent.NewTxContext(ctx, tx), "least_used")
	require.NoError(t, err)
	require.Equal(t, idle, got, "least_used 必须挑绑定数最少的代理")
}

// TestSelectAccountProxy_RequiresTransaction 证明缺少写事务时 fail-closed，
// 不会静默退化为在事务外选择。
func TestSelectAccountProxy_RequiresTransaction(t *testing.T) {
	ctx := context.Background()
	entClient := testEntClient(t)
	proxyRepo := newProxyRepositoryWithSQL(entClient, integrationDB)

	for _, mode := range []string{"random", "least_used"} {
		_, err := proxyRepo.SelectAccountProxy(ctx, mode)
		require.Error(t, err, "无事务时必须报错: mode=%s", mode)
	}

	_, err := proxyRepo.SelectAccountProxy(ctx, "unsupported")
	require.Error(t, err, "未知模式必须报错")
}
