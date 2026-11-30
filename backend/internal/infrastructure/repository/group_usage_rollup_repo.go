package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
)

const (
	groupUsageInsertBarrierKeyHigh int32 = 1398096434 // SUB2
	groupUsageInsertBarrierKeyLow  int32 = 1196576853 // GRPU
)

// SyncGroupUsageRollups publishes every completed local calendar day. A short
// advisory barrier first drains transactions that mutated the former current
// day across midnight. The expensive aggregation runs after that barrier is
// released, so current-day gateway writes are not blocked by a backfill.
func (r *dashboardAggregationRepository) SyncGroupUsageRollups(ctx context.Context, todayStart time.Time) error {
	if r == nil || r.sql == nil {
		return nil
	}
	todayStart = service.GroupUsageTodayStart(todayStart)

	needsSync, err := r.groupUsageRollupsNeedSync(ctx, todayStart)
	if err != nil || !needsSync {
		return err
	}

	if db, ok := r.sql.(*sql.DB); ok {
		if err := waitForGroupUsageInsertBarrier(ctx, db); err != nil {
			return fmt.Errorf("wait for group usage insert barrier: %w", err)
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		txRepo := newDashboardAggregationRepositoryWithSQL(tx)
		txRepo.clock = r.clock
		if err := txRepo.syncGroupUsageRollupsInTx(ctx, todayStart); err != nil {
			_ = tx.Rollback()
			return err
		}
		return tx.Commit()
	}
	return r.syncGroupUsageRollupsInTx(ctx, todayStart)
}

func (r *dashboardAggregationRepository) groupUsageRollupsNeedSync(ctx context.Context, todayStart time.Time) (bool, error) {
	var closedBefore string
	var timezoneName string
	if err := scanSingleRow(ctx, r.sql, `
		SELECT closed_before::text, timezone_name
		FROM usage_group_rollup_state
		WHERE id = 1
	`, nil, &closedBefore, &timezoneName); err != nil {
		return false, fmt.Errorf("read group usage rollup state: %w", err)
	}
	todayDate := service.GroupUsageDate(todayStart)
	if timezoneName != service.GroupUsageTimezoneName() {
		return true, nil
	}
	closedTime, err := service.ParseGroupUsageDate(closedBefore)
	if err != nil {
		return false, fmt.Errorf("parse group usage rollup watermark %q: %w", closedBefore, err)
	}
	todayTime, err := service.ParseGroupUsageDate(todayDate)
	if err != nil {
		return false, err
	}
	if closedTime.After(todayTime) {
		return false, fmt.Errorf("group usage rollup watermark is in the future: %s", closedBefore)
	}
	return closedBefore != todayDate, nil
}

func waitForGroupUsageInsertBarrier(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(
		ctx,
		"SELECT pg_advisory_xact_lock($1, $2)",
		groupUsageInsertBarrierKeyHigh,
		groupUsageInsertBarrierKeyLow,
	); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *dashboardAggregationRepository) syncGroupUsageRollupsInTx(ctx context.Context, todayStart time.Time) error {
	var closedBefore string
	var previousRetainedFrom time.Time
	var stateTimezoneName string
	var expiredBefore time.Time
	if err := scanSingleRow(ctx, r.sql, `
		SELECT closed_before::text, retained_from, timezone_name, expired_before
		FROM usage_group_rollup_state
		WHERE id = 1
		FOR UPDATE
	`, nil, &closedBefore, &previousRetainedFrom, &stateTimezoneName, &expiredBefore); err != nil {
		return fmt.Errorf("read group usage rollup watermark: %w", err)
	}

	todayDate := service.GroupUsageDate(todayStart)
	timezoneName := service.GroupUsageTimezoneName()
	timezoneChanged := stateTimezoneName != timezoneName
	var closedTime time.Time
	if !timezoneChanged {
		var err error
		closedTime, err = service.ParseGroupUsageDate(closedBefore)
		if err != nil {
			return fmt.Errorf("parse group usage rollup watermark %q: %w", closedBefore, err)
		}
		todayDateTime, err := service.ParseGroupUsageDate(todayDate)
		if err != nil {
			return err
		}
		if closedTime.After(todayDateTime) {
			return fmt.Errorf("group usage rollup watermark is in the future: %s", closedBefore)
		}
		if closedBefore == todayDate {
			return nil
		}
	}

	// 借鉴 W custom_group_usage_rollup_repo.go:382-400：可读日桶起点不早于保留下界 expired_before，
	// 早于它的 usage_logs（保留期清理的边界残留）不参与重算。
	expiredBefore = expiredBefore.UTC()
	var earliest sql.NullTime
	if err := scanSingleRow(ctx, r.sql, `
		SELECT MIN(created_at)
		FROM usage_logs
		WHERE created_at >= $1
	`, []any{expiredBefore}, &earliest); err != nil {
		return fmt.Errorf("read earliest usage log: %w", err)
	}
	retainedFrom := todayStart
	if earliest.Valid {
		retainedFrom = earliest.Time.UTC()
	}
	if retainedFrom.Before(expiredBefore) {
		retainedFrom = expiredBefore
	}
	retainedDate := service.GroupUsageDate(retainedFrom)
	retainedDateTime, err := service.ParseGroupUsageDate(retainedDate)
	if err != nil {
		return err
	}
	rebuildStartDate := retainedDate
	if !timezoneChanged && closedTime.After(retainedDateTime) {
		rebuildStartDate = closedBefore
	}
	rebuildStart, err := service.ParseGroupUsageDate(rebuildStartDate)
	if err != nil {
		return err
	}

	if _, err := r.sql.ExecContext(ctx, `
		DELETE FROM usage_group_daily_rollups
		WHERE bucket_date < $1::date
			OR bucket_date >= $2::date
	`, retainedDate, rebuildStartDate); err != nil {
		return fmt.Errorf("clean group usage daily rollups: %w", err)
	}

	if _, err := r.sql.ExecContext(ctx, `
		INSERT INTO usage_group_daily_rollups (bucket_date, group_id, actual_cost, computed_at)
		SELECT
			(created_at AT TIME ZONE $3::text)::date AS bucket_date,
			group_id,
			COALESCE(SUM(actual_cost), 0) AS actual_cost,
			NOW()
		FROM usage_logs
		WHERE group_id IS NOT NULL
			AND created_at >= $1
			AND created_at < $2
		GROUP BY 1, 2
		ON CONFLICT (bucket_date, group_id)
		DO UPDATE SET
			actual_cost = EXCLUDED.actual_cost,
			computed_at = EXCLUDED.computed_at
	`, rebuildStart.UTC(), todayStart.UTC(), timezoneName); err != nil {
		return fmt.Errorf("rebuild group usage daily rollups: %w", err)
	}

	if _, err := r.sql.ExecContext(ctx, `
		UPDATE usage_group_rollup_state
		SET closed_before = $1::date,
			retained_from = $2,
			timezone_name = $3,
			updated_at = NOW()
		WHERE id = 1
	`, todayDate, retainedFrom, timezoneName); err != nil {
		return fmt.Errorf("update group usage rollup watermark: %w", err)
	}
	return nil
}

// lockGroupUsageRollupState 对状态行加 FOR UPDATE，并返回当前保留下界 expired_before。
func lockGroupUsageRollupState(ctx context.Context, tx *sql.Tx) (time.Time, error) {
	var id int16
	var expiredBefore time.Time
	if err := tx.QueryRowContext(ctx, `
		SELECT id, expired_before
		FROM usage_group_rollup_state
		WHERE id = 1
		FOR UPDATE
	`).Scan(&id, &expiredBefore); err != nil {
		return time.Time{}, fmt.Errorf("lock group usage rollup watermark: %w", err)
	}
	return expiredBefore.UTC(), nil
}

// expireGroupUsageRollupsBefore 把保留下界推进到 cutoff：早于 cutoff 的 usage_logs 不属于任何可读日桶，
// 删除它们不触发失效。cutoff 须为服务端配置时区的自然日零点，使边界日桶不包含被删除的记录。
// 借鉴 W custom_group_usage_rollup_repo.go:529-541；返回推进后的 expired_before。
func expireGroupUsageRollupsBefore(ctx context.Context, q sqlExecutor, cutoff time.Time) (time.Time, error) {
	var expiredBefore time.Time
	if err := scanSingleRow(ctx, q, `
		UPDATE usage_group_rollup_state
		SET expired_before = GREATEST(expired_before, $1),
			retained_from = GREATEST(retained_from, $1),
			updated_at = NOW()
		WHERE id = 1
		RETURNING expired_before
	`, []any{cutoff.UTC()}, &expiredBefore); err != nil {
		return time.Time{}, fmt.Errorf("advance group usage rollup expiry bound: %w", err)
	}
	return expiredBefore.UTC(), nil
}

// invalidateGroupUsageRollupsAt 使 affectedAt 所在自然日及之后的日桶失效；
// 借鉴 W 251_group_usage_rollup_nonblocking_build.sql:43-65：早于保留下界的时刻按 expired_before 起算，
// 不把水位拉回到已过期的日期。
func invalidateGroupUsageRollupsAt(ctx context.Context, tx *sql.Tx, affectedAt time.Time) error {
	timezoneName := service.GroupUsageTimezoneName()
	_, err := tx.ExecContext(ctx, `
		UPDATE usage_group_rollup_state
		SET closed_before = LEAST(
			closed_before,
			(GREATEST($1::timestamptz, expired_before) AT TIME ZONE $2::text)::date
		),
			updated_at = NOW()
		WHERE id = 1
	`, affectedAt.UTC(), timezoneName)
	return err
}
