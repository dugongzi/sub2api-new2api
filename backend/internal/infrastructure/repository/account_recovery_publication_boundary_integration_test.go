//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/stretchr/testify/require"
)

// Exercise the service that owns Commit and its real post-commit callback.
// Observe the durable row and outbox through a separate database connection.
func TestScopedAccountRecoveryPublicationBoundary(t *testing.T) {
	for _, clear := range []struct {
		key string
		run func(*accountRepository, context.Context, int64) error
	}{
		{"antigravity_quota_scopes", (*accountRepository).ClearAntigravityQuotaScopes},
		{"model_rate_limits", (*accountRepository).ClearModelRateLimits},
	} {
		for _, outcome := range []string{"commit", "rollback", "commit_failure", "cancel_after_commit"} {
			t.Run(clear.key+"/"+outcome, func(t *testing.T) {
				observer := t.Context()
				client := testEntClient(t)
				a := mustCreateAccount(t, client, &service.Account{
					Name: uniqueTestValue(t, "recovery"), Extra: map[string]any{clear.key: map[string]any{"old": true}, "keep": true},
				})
				t.Cleanup(func() {
					ctx := context.Background()
					_, err := integrationDB.ExecContext(ctx, "DELETE FROM scheduler_outbox WHERE account_id=$1", a.ID)
					require.NoError(t, err)
					_, err = integrationDB.ExecContext(ctx, "DELETE FROM accounts WHERE id=$1", a.ID)
					require.NoError(t, err)
				})
				cache := NewSchedulerCache(testRedis(t))
				require.NoError(t, cache.SetAccount(observer, a))
				checkSnapshot := func(wantOld bool) {
					t.Helper()
					snapshot, err := cache.GetAccount(observer, a.ID)
					require.NoError(t, err)
					require.NotNil(t, snapshot)
					require.Equal(t, a.ID, snapshot.ID)
					_, old := snapshot.Extra[clear.key]
					require.Equal(t, wantOld, old)
					require.Equal(t, true, snapshot.Extra["keep"])
				}
				repo := newAccountRepositoryWithSQL(client, integrationDB, cache)
				admin := service.NewAdminService(nil, nil, repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
					client, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil).(service.ScopedAdminAccounts)
				request, cancel := context.WithCancel(observer)
				defer cancel()
				request = adminaccess.WithPrincipal(request, &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{{
					Permissions: []string{"accounts.recover"}, IncludeUngrouped: true, AccountTypes: []string{a.Type}, Platforms: []string{a.Platform},
				}}}})
				checkCommitted := func(wantOld bool, wantEvents int) {
					t.Helper()
					var old bool
					var events int
					err := integrationDB.QueryRowContext(observer, `SELECT extra ? $2::text,
						(SELECT count(*) FROM scheduler_outbox WHERE account_id=$1 AND event_type=$3)
						FROM accounts WHERE id=$1`, a.ID, clear.key, service.SchedulerOutboxEventAccountChanged).Scan(&old, &events)
					require.NoError(t, err)
					require.Equal(t, wantOld, old)
					require.Equal(t, wantEvents, events)
				}
				rollback := errors.New("abort recovery after clear")
				_, err := admin.ScopedAdminWrite(request, a.ID, "accounts.recover", nil, func(ctx context.Context, _ *service.Account) (*service.Account, error) {
					require.NoError(t, clear.run(repo, ctx, a.ID))
					tx := dbent.TxFromContext(ctx)
					changed, err := tx.Client().Account.Get(ctx, a.ID)
					require.NoError(t, err)
					require.NotContains(t, changed.Extra, clear.key)
					checkCommitted(true, 0)
					checkSnapshot(true)
					switch outcome {
					case "rollback":
						return nil, rollback
					case "commit_failure":
						_, err = tx.Client().ExecContext(ctx, `CREATE TEMP TABLE recovery_commit_check (v int UNIQUE DEFERRABLE INITIALLY DEFERRED) ON COMMIT DROP`)
						require.NoError(t, err)
						_, err = tx.Client().ExecContext(ctx, `INSERT INTO recovery_commit_check VALUES (1), (1)`)
						require.NoError(t, err)
					case "cancel_after_commit":
						tx.OnCommit(func(next dbent.Committer) dbent.Committer {
							return dbent.CommitFunc(func(commitCtx context.Context, tx *dbent.Tx) error {
								if err := next.Commit(commitCtx, tx); err != nil {
									return err
								}
								cancel()
								return nil
							})
						})
					}
					return a, nil
				})
				if outcome == "rollback" || outcome == "commit_failure" {
					if outcome == "rollback" {
						require.ErrorIs(t, err, rollback)
					} else {
						require.ErrorContains(t, err, "recovery_commit_check")
					}
					checkCommitted(true, 0)
					checkSnapshot(true)
					return
				}
				require.NoError(t, err)
				checkCommitted(false, 1)
				checkSnapshot(false)
			})
		}
	}
}

type recoveryBlockClearRecorder struct {
	service.AccountRuntimeBlocker
	cleared []int64
}

func (r *recoveryBlockClearRecorder) ClearAccountSchedulingBlock(id int64) {
	r.cleared = append(r.cleared, id)
}

func TestClearAccountErrorRollbackPreservesRuntimeSchedulingBlock(t *testing.T) {
	testRecoveryBlockPublication(t, false)
}

func TestClearAccountErrorCommitReleasesRuntimeSchedulingBlock(t *testing.T) {
	testRecoveryBlockPublication(t, true)
}

func testRecoveryBlockPublication(t *testing.T, commit bool) {
	t.Helper()
	client := testEntClient(t)
	a := mustCreateAccount(t, client, &service.Account{Name: uniqueTestValue(t, "recovery-block"), Status: service.StatusError})
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM scheduler_outbox WHERE account_id=$1", a.ID)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM accounts WHERE id=$1", a.ID)
		require.NoError(t, err)
	})
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(t.Context(), tx)
	repo := newAccountRepositoryWithSQL(client, integrationDB, nil)
	blocker := &recoveryBlockClearRecorder{}
	admin := service.NewAdminService(nil, nil, repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		client, nil, nil, nil, nil, blocker, nil, nil, nil, nil, nil, nil)
	recovered, err := admin.ClearAccountError(ctx, a.ID)
	require.NoError(t, err)
	require.Equal(t, service.StatusActive, recovered.Status)
	require.Empty(t, blocker.cleared, "active transaction must preserve the runtime scheduling block")
	wantStatus := service.StatusError
	if commit {
		require.NoError(t, tx.Commit())
		require.Equal(t, []int64{a.ID}, blocker.cleared)
		wantStatus = service.StatusActive
	} else {
		require.NoError(t, tx.Rollback())
		require.Empty(t, blocker.cleared)
	}
	persisted, err := client.Account.Get(t.Context(), a.ID)
	require.NoError(t, err)
	require.Equal(t, wantStatus, persisted.Status)
}
