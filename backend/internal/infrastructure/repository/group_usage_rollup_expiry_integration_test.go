//go:build integration

package repository

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

type groupUsageRollupBucket struct {
	cost       float64
	computedAt time.Time
}

func TestGroupUsageRollupCurrentWriteDuringInterruptedRebuild(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	schema := createGroupUsageRollupTestSchema(t, ctx, false)
	db := openGroupUsageRollupSchemaDB(t, schema)
	today := service.GroupUsageTodayStart(time.Now())
	_, err := db.ExecContext(ctx, "INSERT INTO users VALUES (1); INSERT INTO groups VALUES (10)")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO usage_logs VALUES (1,1,10,2,$1)", today.Add(-time.Hour))
	require.NoError(t, err)

	// Stall the real rebuild after the advisory barrier, before it can publish.
	blocker, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = blocker.Rollback() }()
	_, err = blocker.ExecContext(ctx, "LOCK TABLE usage_group_daily_rollups IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	repo := newDashboardAggregationRepositoryWithSQL(db)
	buildCtx, stopBuild := context.WithCancel(ctx)
	defer stopBuild()
	done := make(chan error, 1)
	go func() { done <- repo.SyncGroupUsageRollups(buildCtx, today) }()
	require.Eventually(t, func() bool {
		var waiting bool
		err := blocker.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM pg_locks
				WHERE relation = 'usage_group_daily_rollups'::regclass
				AND NOT granted AND pg_backend_pid() = ANY(pg_blocking_pids(pid)))
		`).Scan(&waiting)
		return err == nil && waiting
	}, 5*time.Second, 20*time.Millisecond)
	writeCtx, stopWrite := context.WithTimeout(ctx, 2*time.Second)
	defer stopWrite()
	_, err = db.ExecContext(writeCtx, "INSERT INTO usage_logs VALUES (2,1,10,3,clock_timestamp())")
	require.NoError(t, err)
	stopBuild()
	require.Error(t, <-done)
	require.NoError(t, blocker.Rollback())
	require.NoError(t, repo.SyncGroupUsageRollups(ctx, today))
	require.NoError(t, repo.SyncGroupUsageRollups(ctx, today))
	summary, err := newUsageLogRepositoryWithSQL(nil, db).GetAllGroupUsageSummary(ctx, today)
	require.NoError(t, err)
	require.Len(t, summary, 1)
	require.Equal(t, 5.0, summary[0].TotalCost)
	require.Equal(t, 3.0, summary[0].TodayCost)
	require.Equal(t, 2.0, summary[0].YesterdayCost)
}

// openGroupUsageRollupSchemaDB 打开一个 search_path 固定到测试 schema 的独立连接池，
// 使需要 *sql.DB 的清理路径（每批独立事务）也能在隔离 schema 内运行。
func openGroupUsageRollupSchemaDB(t *testing.T, schema string) *sql.DB {
	t.Helper()
	dsn := integrationPostgresDSN
	switch {
	case strings.Contains(dsn, "://") && strings.Contains(dsn, "?"):
		dsn += "&search_path=" + schema
	case strings.Contains(dsn, "://"):
		dsn += "?search_path=" + schema
	default:
		dsn += " search_path=" + schema
	}
	db, err := pgsql.Open(dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(4)
	return db
}

func readGroupUsageRollupBuckets(t *testing.T, ctx context.Context, db *sql.DB) map[string]groupUsageRollupBucket {
	t.Helper()
	rows, err := db.QueryContext(ctx, `
		SELECT bucket_date::text || '/' || group_id::text, actual_cost::float8, computed_at
		FROM usage_group_daily_rollups
	`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	out := map[string]groupUsageRollupBucket{}
	for rows.Next() {
		var key string
		var b groupUsageRollupBucket
		require.NoError(t, rows.Scan(&key, &b.cost, &b.computedAt))
		out[key] = b
	}
	require.NoError(t, rows.Err())
	return out
}

func readGroupUsageRollupClosedBefore(t *testing.T, ctx context.Context, db *sql.DB) string {
	t.Helper()
	var closedBefore string
	require.NoError(t, db.QueryRowContext(ctx, `
		SELECT closed_before::text FROM usage_group_rollup_state WHERE id = 1
	`).Scan(&closedBefore))
	return closedBefore
}

func groupUsageSummaryByGroup(t *testing.T, ctx context.Context, db *sql.DB, todayStart time.Time) map[int64]float64 {
	t.Helper()
	result, err := newUsageLogRepositoryWithSQL(nil, db).GetAllGroupUsageSummary(ctx, todayStart)
	require.NoError(t, err)
	out := map[int64]float64{}
	for _, row := range result {
		out[row.GroupID] = row.TotalCost
	}
	return out
}

func TestGroupUsageRollupRetentionCleanupKeepsWatermark(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	schema := createGroupUsageRollupTestSchema(t, ctx, false)
	db := openGroupUsageRollupSchemaDB(t, schema)

	todayStart := service.GroupUsageTodayStart(time.Now())
	day := func(offset int) time.Time { return todayStart.AddDate(0, 0, offset) }
	date := func(offset int) string { return service.GroupUsageDate(day(offset)) }
	key := func(offset int, group int64) string { return date(offset) + "/" + strconv.FormatInt(group, 10) }

	_, err := db.ExecContext(ctx, `
		INSERT INTO groups (id) VALUES (10), (20);
		INSERT INTO users (id) VALUES (1);
	`)
	require.NoError(t, err)

	// a. 多天、多分组 usage_logs：-5..-1 日与今日；金额 = 分组号 + 距今天数。
	id := int64(0)
	for offset := -5; offset <= 0; offset++ {
		for _, group := range []int64{10, 20} {
			id++
			_, err := db.ExecContext(ctx, `
				INSERT INTO usage_logs (id, user_id, group_id, actual_cost, created_at)
				VALUES ($1, 1, $2, $3, $4)
			`, id, group, float64(group)+float64(-offset), day(offset).Add(time.Hour))
			require.NoError(t, err)
		}
	}

	repo := newDashboardAggregationRepositoryWithSQL(db)
	require.NoError(t, repo.SyncGroupUsageRollups(ctx, todayStart))
	require.Equal(t, date(0), readGroupUsageRollupClosedBefore(t, ctx, db))
	before := readGroupUsageRollupBuckets(t, ctx, db)
	for offset := -5; offset <= -1; offset++ {
		for _, group := range []int64{10, 20} {
			require.Contains(t, before, key(offset, group))
			require.InDelta(t, float64(group)+float64(-offset), before[key(offset, group)].cost, 1e-9)
		}
	}
	summaryBefore := groupUsageSummaryByGroup(t, ctx, db, todayStart)
	// 10: 15+14+13+12+11+10 = 75；20: 25+24+23+22+21+20 = 135。
	require.InDelta(t, 75, summaryBefore[10], 1e-9)
	require.InDelta(t, 135, summaryBefore[20], 1e-9)

	// b. 保留期清理：传入非零点 cutoff，仓储归一到 -3 日零点。
	require.NoError(t, repo.CleanupUsageLogs(ctx, day(-3).Add(5*time.Hour)))

	var remainingExpired, remainingBoundary int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM usage_logs WHERE created_at < $1`, day(-3)).Scan(&remainingExpired))
	require.Zero(t, remainingExpired)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM usage_logs WHERE created_at >= $1 AND created_at < $2`, day(-3), day(-2)).Scan(&remainingBoundary))
	require.Equal(t, 2, remainingBoundary, "boundary day must be kept after cutoff normalisation")
	var expiredBefore, retainedFrom time.Time
	require.NoError(t, db.QueryRowContext(ctx, `
		SELECT expired_before, retained_from FROM usage_group_rollup_state WHERE id = 1
	`).Scan(&expiredBefore, &retainedFrom))
	require.True(t, expiredBefore.Equal(day(-3)), "expired_before=%s", expiredBefore)
	require.False(t, retainedFrom.Before(day(-3)))
	require.Equal(t, date(0), readGroupUsageRollupClosedBefore(t, ctx, db), "retention cleanup must not pull closed_before back")
	needsSync, err := repo.groupUsageRollupsNeedSync(ctx, todayStart)
	require.NoError(t, err)
	require.False(t, needsSync)

	after := readGroupUsageRollupBuckets(t, ctx, db)
	for offset := -3; offset <= -1; offset++ {
		for _, group := range []int64{10, 20} {
			k := key(offset, group)
			require.InDelta(t, before[k].cost, after[k].cost, 1e-9)
			require.True(t, before[k].computedAt.Equal(after[k].computedAt), "bucket %s was recomputed", k)
		}
	}
	// 过期日（-5、-4）不再被读出：10 = 13+12+11+10，20 = 23+22+21+20。
	summaryAfter := groupUsageSummaryByGroup(t, ctx, db, todayStart)
	require.InDelta(t, 46, summaryAfter[10], 1e-9)
	require.InDelta(t, 86, summaryAfter[20], 1e-9)

	// 过期区间的写入与管理员删除不拉回水位，也不进入读侧。
	_, err = db.ExecContext(ctx, `
		INSERT INTO usage_logs (id, user_id, group_id, actual_cost, created_at)
		VALUES (1001, 1, 10, 99, $1)
	`, day(-4).Add(2*time.Hour))
	require.NoError(t, err)
	require.Equal(t, date(0), readGroupUsageRollupClosedBefore(t, ctx, db))
	require.InDelta(t, 46, groupUsageSummaryByGroup(t, ctx, db, todayStart)[10], 1e-9)
	cleanupRepo := &usageCleanupRepository{sql: db}
	deleted, err := cleanupRepo.DeleteUsageLogsBatch(ctx, service.UsageCleanupFilters{
		StartTime: day(-5),
		EndTime:   day(-3).Add(-time.Second),
	}, 100)
	require.NoError(t, err)
	require.Equal(t, int64(1), deleted)
	require.Equal(t, date(0), readGroupUsageRollupClosedBefore(t, ctx, db))

	// c. 修改保留期内历史日的记录，仍把 closed_before 拉回到该日。
	_, err = db.ExecContext(ctx, `
		UPDATE usage_logs SET actual_cost = actual_cost + 100
		WHERE group_id = 10 AND created_at >= $1 AND created_at < $2
	`, day(-2), day(-1))
	require.NoError(t, err)
	require.Equal(t, date(-2), readGroupUsageRollupClosedBefore(t, ctx, db))
	require.NoError(t, repo.SyncGroupUsageRollups(ctx, todayStart))
	require.Equal(t, date(0), readGroupUsageRollupClosedBefore(t, ctx, db))
	require.InDelta(t, 146, groupUsageSummaryByGroup(t, ctx, db, todayStart)[10], 1e-9)
	final := readGroupUsageRollupBuckets(t, ctx, db)
	require.InDelta(t, 112, final[key(-2, 10)].cost, 1e-9)
	require.NotContains(t, final, key(-4, 10))
	require.NotContains(t, final, key(-5, 10))

	// 管理员删除保留期内记录仍失效。
	deleted, err = cleanupRepo.DeleteUsageLogsBatch(ctx, service.UsageCleanupFilters{
		StartTime: day(-1),
		EndTime:   day(0).Add(-time.Second),
	}, 100)
	require.NoError(t, err)
	require.Equal(t, int64(2), deleted)
	require.Equal(t, date(-1), readGroupUsageRollupClosedBefore(t, ctx, db))
}

// 一条 INSERT 同时含过期行与当天行时，剔除过期行后仍须走当天共享屏障。
func TestGroupUsageRollupInsertMixingExpiredAndCurrentTakesBarrier(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	schema := createGroupUsageRollupTestSchema(t, ctx, false)
	seedGroupUsageRollupTestRows(t, ctx, schema)
	db := openGroupUsageRollupSchemaDB(t, schema)
	todayStart := service.GroupUsageTodayStart(time.Now())
	_, err := db.ExecContext(ctx, `UPDATE usage_group_rollup_state SET expired_before = $1 WHERE id = 1`, todayStart.AddDate(0, 0, -3))
	require.NoError(t, err)

	insertTx := beginGroupUsageRollupTestTx(t, ctx, schema)
	_, err = insertTx.ExecContext(ctx, `
		INSERT INTO usage_logs (id, user_id, group_id, actual_cost, created_at) VALUES
			(1, 1, 10, 1, $1),
			(2, 1, 10, 1, clock_timestamp())
	`, todayStart.AddDate(0, 0, -5))
	require.NoError(t, err)

	barrierResult := make(chan error, 1)
	go func() { barrierResult <- waitForGroupUsageInsertBarrier(ctx, integrationDB) }()
	select {
	case err := <-barrierResult:
		_ = insertTx.Rollback()
		require.NoError(t, err)
		t.Fatal("barrier passed although the insert carried a current-day row")
	case <-time.After(150 * time.Millisecond):
	}
	require.NoError(t, insertTx.Commit())
	require.NoError(t, <-barrierResult)
	require.Equal(t, service.GroupUsageDate(todayStart), readGroupUsageRollupClosedBefore(t, ctx, db))
}
