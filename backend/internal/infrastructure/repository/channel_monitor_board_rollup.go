package repository

import (
	"context"
	"time"
)

// RefreshBoardHour backfills one closed UTC hour at a time, newest first.
// Refresh old hours in rotation to reconcile late imports and log retention.
func (r *channelMonitorRepository) RefreshBoardHour(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var ready bool
	if err = tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(404, 72913)
 AND EXISTS (SELECT 1 FROM channel_monitors WHERE enabled AND monitor_mode='passive')`).Scan(&ready); err != nil || !ready {
		return err
	}
	end := time.Now().UTC().Truncate(time.Hour)
	if _, err = tx.ExecContext(ctx, "DELETE FROM channel_monitor_board_snapshots WHERE generated_at < now() - interval '24 hours'"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM channel_monitor_board_hours WHERE hour_start < $1`, end.Add(-30*24*time.Hour)); err != nil {
		return err
	}
	var hour *time.Time
	if err = tx.QueryRowContext(ctx, `SELECT (
 SELECT h FROM generate_series($1::timestamptz - interval '720 hours', $1::timestamptz - interval '1 hour', interval '1 hour') h
 LEFT JOIN channel_monitor_board_hours b ON b.hour_start=h
 WHERE b.refreshed_at IS NULL OR b.refreshed_at < now() - CASE WHEN h >= $1 - interval '3 hours' THEN interval '5 minutes' ELSE interval '6 hours' END
 ORDER BY (h >= $1 - interval '3 hours') DESC, CASE WHEN h >= $1 - interval '3 hours' THEN h END DESC,b.refreshed_at ASC NULLS FIRST,h DESC LIMIT 1)`, end).Scan(&hour); err != nil || hour == nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM channel_monitor_board_hours WHERE hour_start=$1`, *hour); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO channel_monitor_board_hours(hour_start) VALUES ($1)`, *hour); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO channel_monitor_board_hourly
(hour_start, group_id, channel_id, model_key, successes, failures, ttft_sum, ttft_count)
SELECT $1::timestamptz, group_id, channel_id, LOWER(COALESCE(NULLIF(requested_model,''),model)), COUNT(*), 0,
 COALESCE(SUM(first_token_ms) FILTER (WHERE COALESCE(image_count,0)=0 AND COALESCE(video_count,0)=0),0),
 COUNT(first_token_ms) FILTER (WHERE COALESCE(image_count,0)=0 AND COALESCE(video_count,0)=0)
FROM usage_logs WHERE created_at >= $1 AND created_at < $2 AND group_id IS NOT NULL AND COALESCE(NULLIF(requested_model,''),model) IS NOT NULL
GROUP BY 2,3,4
UNION ALL
SELECT $1::timestamptz, group_id, NULL::bigint, LOWER(COALESCE(NULLIF(requested_model,''),model)), 0, COUNT(*), 0, 0
FROM ops_error_logs e WHERE created_at >= $1 AND created_at < $2 AND group_id IS NOT NULL AND COALESCE(NULLIF(requested_model,''),model) IS NOT NULL
`+passiveFailureFilter+` GROUP BY 2,4`, *hour, hour.Add(time.Hour))
	if err != nil {
		return err
	}
	return tx.Commit()
}
