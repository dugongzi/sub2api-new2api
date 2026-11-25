//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

// 三字段必须穿过全部四条写入路径并在读回时保持一致：
// native_compaction_v2、requested_reasoning_effort、upstream_request_id。
func TestUsageLogPersistentUpstreamFieldsPersistence(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	client := tx.Client()
	user := mustCreateUser(t, client, &service.User{Email: "upstream-fields-persistence@test.invalid"})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, Key: "upstream-fields-persistence-fixture", Name: "upstream"})
	account := mustCreateAccount(t, client, &service.Account{Name: "upstream"})
	repo := newUsageLogRepositoryWithSQL(client, tx)

	requested := "max"
	upstreamID := "req_upstream_abc123"
	for _, mode := range []string{"single", "batch", "best-effort", "no-result"} {
		for _, populated := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/populated=%t", mode, populated), func(t *testing.T) {
				log := &service.UsageLog{
					UserID: user.ID, APIKeyID: key.ID, AccountID: account.ID,
					RequestID: fmt.Sprintf("upstream-fields-%s-%t", mode, populated), Model: "gpt-5.1",
					InputTokens: 10, OutputTokens: 20,
				}
				if populated {
					log.NativeCompactionV2 = true
					log.RequestedReasoningEffort = &requested
					log.UpstreamRequestID = &upstreamID
				}
				prepared := prepareUsageLogInsert(log)
				switch mode {
				case "single":
					_, err := repo.createSingle(ctx, tx, log)
					require.NoError(t, err)
				case "batch":
					batchKey := usageLogBatchKey(log.RequestID, key.ID)
					query, args := buildUsageLogBatchInsertQuery([]string{batchKey}, map[string]usageLogInsertPrepared{batchKey: prepared})
					_, err := tx.ExecContext(ctx, query, args...)
					require.NoError(t, err)
				case "best-effort":
					query, args := buildUsageLogBestEffortInsertQuery([]usageLogInsertPrepared{prepared})
					_, err := tx.ExecContext(ctx, query, args...)
					require.NoError(t, err)
				case "no-result":
					require.NoError(t, execUsageLogInsertNoResult(ctx, tx, prepared))
				}
				rows, err := tx.QueryContext(ctx, "SELECT "+usageLogSelectColumns+" FROM usage_logs WHERE request_id=$1 AND api_key_id=$2", log.RequestID, key.ID)
				require.NoError(t, err)
				require.True(t, rows.Next())
				got, err := scanUsageLog(rows)
				require.NoError(t, err)
				require.NoError(t, rows.Close())

				require.Equal(t, populated, got.NativeCompactionV2)
				if populated {
					require.NotNil(t, got.RequestedReasoningEffort)
					require.Equal(t, requested, *got.RequestedReasoningEffort)
					require.NotNil(t, got.UpstreamRequestID)
					require.Equal(t, upstreamID, *got.UpstreamRequestID)
				} else {
					require.Nil(t, got.RequestedReasoningEffort)
					require.Nil(t, got.UpstreamRequestID)
				}
			})
		}
	}
}
