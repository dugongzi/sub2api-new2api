//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/stretchr/testify/require"
)

func TestProxyOptionsLargePoolPageAndCredentialSearch(t *testing.T) {
	tx := testEntTx(t)
	repo := newProxyRepositoryWithSQL(tx.Client(), tx)
	ctx := t.Context()
	prefix := uniqueTestValue(t, "pool")
	_, err := tx.Client().ExecContext(ctx, `INSERT INTO proxies(name,protocol,host,port,username,status,expires_at,deleted_at)
 SELECT $1::text || i, 'http', '192.0.2.1', 8080, $2, CASE WHEN i<=2 THEN 'inactive' ELSE 'active' END,
 CASE WHEN i=3 THEN now()-interval '1 hour' END, CASE WHEN i=4 THEN now() END
 FROM generate_series(1,20005) i ORDER BY i`, prefix, "credential-"+prefix)
	require.NoError(t, err)
	page := pagination.PaginationParams{Page: 2, PageSize: 100}
	items, meta, err := repo.ListOptions(ctx, page, prefix)
	require.NoError(t, err)
	require.EqualValues(t, 20002, meta.Total)
	require.Len(t, items, 100)
	require.Equal(t, prefix+"19905", items[0].Name)
	require.Equal(t, prefix+"19806", items[99].Name)
	scoped := adminaccess.WithPrincipal(ctx, &adminaccess.Principal{Policy: adminaccess.Policy{GlobalPermissions: []string{"proxies.read"}}})
	for _, principalCtx := range []context.Context{ctx, scoped} {
		matches, meta, err := repo.ListOptions(principalCtx, pagination.PaginationParams{Page: 1, PageSize: 100}, "credential-"+prefix)
		require.NoError(t, err)
		require.Empty(t, matches)
		require.Zero(t, meta.Total)
	}
}

func TestSelectAccountProxy_NoEligibleCandidate(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(t.Context(), tx)
	repo := newProxyRepositoryWithSQL(tx.Client(), tx)
	// 在本事务内排除其它用例留下的候选；回滚恢复原状。
	_, err := tx.Client().ExecContext(ctx, `UPDATE proxies SET status='inactive' WHERE status='active'`)
	require.NoError(t, err)
	_, err = tx.Client().ExecContext(ctx, `INSERT INTO proxies(name,protocol,host,port,status,expires_at,deleted_at) VALUES
 ('expired','http','192.0.2.1',8080,'active',now()-interval '1 hour',NULL),
 ('deleted','http','192.0.2.2',8080,'active',NULL,now()),
 ('inactive','http','192.0.2.3',8080,'inactive',NULL,NULL)`)
	require.NoError(t, err)
	for _, mode := range []string{"random", "least_used"} {
		id, err := repo.SelectAccountProxy(ctx, mode)
		require.NoError(t, err)
		require.Zero(t, id, mode)
	}
}

func TestSelectAccountProxy_ConcurrentLeastUsedObservesCommittedBinding(t *testing.T) {
	client := testEntClient(t)
	repo := newProxyRepositoryWithSQL(client, integrationDB)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	// 负 ID 排在普通 fixture 前；逆序插入，平局时应选较小 ID。
	first := -time.Now().UnixNano()
	next := first + 1
	_, err := integrationDB.ExecContext(ctx, `INSERT INTO proxies(id,name,protocol,host,port) VALUES
 ($1,'next','http','192.0.2.1',8080),($2,'first','http','192.0.2.2',8080)`, next, first)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec(`DELETE FROM accounts WHERE proxy_id IN ($1,$2)`, first, next)
		require.NoError(t, err)
		_, err = integrationDB.Exec(`DELETE FROM proxies WHERE id IN ($1,$2)`, first, next)
		require.NoError(t, err)
	})
	writer := testEntTx(t)
	writerCtx := dbent.NewTxContext(ctx, writer)
	deleted := mustCreateAccount(t, writer.Client(), &service.Account{Name: "deleted-binding", ProxyID: &first})
	_, err = writer.Client().ExecContext(writerCtx, `UPDATE accounts SET deleted_at=now() WHERE id=$1`, deleted.ID)
	require.NoError(t, err)
	selected, err := repo.SelectAccountProxy(writerCtx, "least_used")
	require.NoError(t, err)
	require.Equal(t, first, selected, "软删绑定不得打破平局")
	mustCreateAccount(t, writer.Client(), &service.Account{Name: "live-binding", ProxyID: &selected})

	waiter := testEntTx(t)
	waiterCtx := dbent.NewTxContext(ctx, waiter)
	rows, err := waiter.Client().QueryContext(waiterCtx, `SELECT pg_backend_pid()`)
	require.NoError(t, err)
	defer rows.Close()
	require.True(t, rows.Next())
	var pid int
	require.NoError(t, rows.Scan(&pid))
	require.NoError(t, rows.Close())
	type selection struct {
		id  int64
		err error
	}
	done := make(chan selection, 1)
	go func() {
		id, err := repo.SelectAccountProxy(waiterCtx, "least_used")
		done <- selection{id, err}
	}()
	// 从独立连接观察真实锁等待，再允许第一个事务提交。
	require.Eventually(t, func() bool {
		var blocked bool
		err := integrationDB.QueryRowContext(ctx, `SELECT cardinality(pg_blocking_pids($1)) > 0`, pid).Scan(&blocked)
		return err == nil && blocked
	}, 5*time.Second, 10*time.Millisecond)
	require.NoError(t, writer.Commit())
	select {
	case result := <-done:
		require.NoError(t, result.err)
		require.Equal(t, next, result.id)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
