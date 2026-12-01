//go:build integration

package repository

import (
	"context"
	"sync"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Exercise the same reserve, bind, owner lookup and terminal transitions used by
// the native handler, with real SQL money, dedup rows, usage logs and Redis keys.
func TestSeedanceBillingLifecycle(t *testing.T) {
	for _, scenario := range []string{"submit_reserves_only", "concurrent_completion_once", "completion_races_cancelled", "failure_releases_owner_once", "redis_snapshot_loss"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			repo, fixture := newVideoBillingFixture(t, 100)
			gateway := service.NewOpenAIGatewayService(nil, nil, repo, nil, nil, nil, NewGatewayCache(testRedis(t)), nil, nil, nil, service.NewBillingService(nil, nil), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			user := &service.User{ID: fixture.UserID}
			key := &service.APIKey{ID: fixture.APIKeyID, UserID: user.ID, User: user}
			account := &service.Account{ID: fixture.AccountID, Type: service.AccountTypeAPIKey}
			// A priced model alias lets the fixture use the ordinary token pricing service.
			model := "claude-sonnet-4"
			hold, err := gateway.ReserveSeedanceBalance(ctx, key, user.ID, service.InflightEstimateRequest{Kind: service.InflightEstimateToken, Model: model, MaxTokens: 100})
			require.NoError(t, err)
			require.Positive(t, hold.HoldAmount)
			id := service.SeedanceTaskKey(uuid.NewString())
			require.NoError(t, gateway.BindSeedanceTask(ctx, key, hold, account.ID, id, service.GrokVideoPendingBilling{Model: model}))
			owned, err := gateway.SeedanceBalanceHold(ctx, key, user.ID, id)
			require.NoError(t, err)
			require.Equal(t, hold.HoldKey, owned.HoldKey)
			poll := func(row *service.BalanceHoldRecord, status string) error {
				return gateway.SettleSeedanceHold(ctx, row, &service.OpenAIRecordUsageInput{APIKey: key, User: user, Account: account, Result: &service.OpenAIForwardResult{ResponseID: id, SeedanceTaskStatus: status, Usage: service.OpenAIUsage{OutputTokens: 1000}}})
			}
			balance, frozen := videoBalanceForTest(t, hold)
			require.InDelta(t, 100-hold.HoldAmount, balance, 1e-8)
			require.InDelta(t, hold.HoldAmount, frozen, 1e-8)
			wantStatus := service.BalanceHoldStatusPending
			wantLogs := 0
			otherFrozen := 0.0
			switch scenario {
			case "submit_reserves_only":
				require.NoError(t, poll(owned, "running"))
			case "concurrent_completion_once":
				// Two polls can load the same pending row before either commits.
				var wg sync.WaitGroup
				errs := make(chan error, 2)
				for range 2 {
					wg.Go(func() { row := *owned; errs <- poll(&row, "succeeded") })
				}
				wg.Wait()
				close(errs)
				for err := range errs {
					require.NoError(t, err)
				}
				wantStatus = service.BalanceHoldStatusSettled
				wantLogs = 1
			case "completion_races_cancelled":
				other, err := gateway.ReserveSeedanceBalance(ctx, key, user.ID, service.InflightEstimateRequest{Kind: service.InflightEstimateToken, Model: model, MaxTokens: 200})
				require.NoError(t, err)
				otherFrozen = other.HoldAmount
				require.Positive(t, otherFrozen)

				// Both polls observed pending before either can change the database row.
				start := make(chan struct{})
				run := func(status string) <-chan error {
					done := make(chan error, 1)
					row := *owned
					go func() {
						<-start
						done <- poll(&row, status)
					}()
					return done
				}
				completed, cancelled := run("succeeded"), run("cancelled")
				close(start)
				completionErr, cancellationErr := <-completed, <-cancelled
				require.NoError(t, cancellationErr)

				var captures, releases int
				require.NoError(t, integrationDB.QueryRow(`SELECT count(*) FILTER (WHERE request_id=$1),
                    count(*) FILTER (WHERE request_id=$2) FROM usage_billing_dedup WHERE api_key_id=$3`,
					service.BalanceCaptureRequestID(hold.HoldKey), service.BalanceReleaseRequestID(hold.HoldKey), key.ID).Scan(&captures, &releases))
				require.Equal(t, 1, captures+releases)
				if captures == 1 {
					wantStatus, wantLogs = service.BalanceHoldStatusSettled, 1
					require.NoError(t, completionErr)
				} else {
					wantStatus = service.BalanceHoldStatusReleased
					// Snapshot already removed: release replay. Snapshot already loaded: capture loses the row lock race.
					if completionErr != nil {
						require.ErrorIs(t, completionErr, service.ErrBalanceHoldFailed)
					}
				}
				t.Logf("terminal=%s captures=%d releases=%d", wantStatus, captures, releases)
			case "failure_releases_owner_once":
				for _, mutate := range []func(*service.APIKey){func(k *service.APIKey) { k.UserID++ }, func(k *service.APIKey) { k.ID++ }, func(k *service.APIKey) { group := int64(1); k.GroupID = &group }} {
					other := *key
					mutate(&other)
					_, err := gateway.SeedanceBalanceHold(ctx, &other, other.UserID, id)
					require.ErrorIs(t, err, service.ErrBalanceHoldNotFound)
				}
				stale := *owned
				require.NoError(t, poll(owned, "failed"))
				require.NoError(t, poll(&stale, "failed"))
				wantStatus = service.BalanceHoldStatusReleased
			case "redis_snapshot_loss":
				// An unavailable Redis read must leave funds intact for a later poll.
				canceled, cancel := context.WithCancel(ctx)
				cancel()
				err = gateway.SettleSeedanceHold(canceled, owned, &service.OpenAIRecordUsageInput{APIKey: key, User: user, Account: account, Result: &service.OpenAIForwardResult{ResponseID: id, SeedanceTaskStatus: "succeeded", Usage: service.OpenAIUsage{OutputTokens: 1000}}})
				require.Error(t, err)
				balance, frozen = videoBalanceForTest(t, hold)
				require.InDelta(t, hold.HoldAmount, frozen, 1e-8)
				require.NoError(t, gateway.DiscardGrokVideoPendingBilling(ctx, id, user.ID, key.ID))
				require.NoError(t, poll(owned, "succeeded"))
				wantStatus = service.BalanceHoldStatusReleased
			}
			row, err := repo.GetBalanceHoldByUpstreamRequestID(ctx, id)
			require.NoError(t, err)
			require.Equal(t, wantStatus, row.Status)
			var logs int
			var tokens int
			require.NoError(t, integrationDB.QueryRow(`SELECT count(*), COALESCE(sum(output_tokens),0) FROM usage_logs WHERE api_key_id=$1`, key.ID).Scan(&logs, &tokens))
			require.Equal(t, wantLogs, logs)
			balance, frozen = videoBalanceForTest(t, hold)
			switch wantStatus {
			case service.BalanceHoldStatusPending:
				require.InDelta(t, hold.HoldAmount, frozen, 1e-8)
				require.InDelta(t, 100-frozen, balance, 1e-8)
			case service.BalanceHoldStatusSettled:
				require.Equal(t, 1000, tokens)
				require.Greater(t, *row.ActualAmount, hold.HoldAmount)
				require.InDelta(t, 100-otherFrozen-*row.ActualAmount, balance, 1e-8)
				require.InDelta(t, otherFrozen, frozen, 1e-8)
			case service.BalanceHoldStatusReleased:
				require.Zero(t, tokens)
				require.InDelta(t, 100-otherFrozen, balance, 1e-8)
				require.InDelta(t, otherFrozen, frozen, 1e-8)
			}
		})
	}
}
