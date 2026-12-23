package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
)

func (r *channelMonitorRepository) ListStatusBoardTargets(
	ctx context.Context,
	after *service.ChannelMonitorBoardCursor,
	limit int,
) ([]*service.ChannelMonitorBoardTarget, error) {
	if limit < 1 {
		limit = 1
	}
	var afterProvider, afterType any
	var afterID any
	if after != nil {
		afterProvider, afterType, afterID = after.Provider, after.TargetType, after.TargetID
	}
	const q = `
		WITH candidate_targets AS (
			SELECT provider, 'group'::text AS target_type,
				CASE WHEN extra_headers->>'sub2api:managed_api_key_group_id' ~ '^[1-9][0-9]*$'
					THEN (extra_headers->>'sub2api:managed_api_key_group_id')::bigint END AS target_id
			FROM channel_monitors
			WHERE enabled = TRUE AND monitor_mode = 'active'
			  AND extra_headers->>'sub2api:managed_api_key_group_id' ~ '^[1-9][0-9]*$'
			  AND ($1::text IS NULL OR (provider, 'group'::text,
				CASE WHEN extra_headers->>'sub2api:managed_api_key_group_id' ~ '^[1-9][0-9]*$'
					THEN (extra_headers->>'sub2api:managed_api_key_group_id')::bigint END) > ($1::text, $2::text, $3::bigint))
			UNION ALL
			SELECT provider, 'channel'::text, channel_id
			FROM channel_monitors
			WHERE enabled = TRUE AND monitor_mode = 'passive' AND channel_id IS NOT NULL
			  AND ($1::text IS NULL OR (provider, 'channel'::text, channel_id) > ($1::text, $2::text, $3::bigint))
			UNION ALL
			SELECT provider, 'group'::text, group_id
			FROM channel_monitors
			WHERE enabled = TRUE AND monitor_mode = 'passive' AND group_id IS NOT NULL
			  AND ($1::text IS NULL OR (provider, 'group'::text, group_id) > ($1::text, $2::text, $3::bigint))
		), targets AS (
			SELECT DISTINCT provider, target_type, target_id
			FROM candidate_targets
			WHERE target_id IS NOT NULL AND target_id > 0
		), valid_targets AS (
			SELECT t.provider, t.target_type, t.target_id
			FROM targets t
			WHERE (t.target_type = 'channel' AND EXISTS (
				SELECT 1 FROM channels c
				WHERE c.id = t.target_id AND c.status = 'active' AND EXISTS (
					SELECT 1 FROM channel_groups cg
					JOIN groups g ON g.id = cg.group_id
					WHERE cg.channel_id = c.id AND g.platform = t.provider AND g.status = 'active' AND g.deleted_at IS NULL
				)
			)) OR (t.target_type = 'group' AND EXISTS (
				SELECT 1 FROM groups g
				WHERE g.id = t.target_id AND g.platform = t.provider AND g.status = 'active' AND g.deleted_at IS NULL
			))
		), target_page AS (
			SELECT provider, target_type, target_id
			FROM valid_targets
			ORDER BY provider, target_type, target_id
			LIMIT $4
		)
		SELECT t.provider, t.target_type, t.target_id,
			CASE WHEN t.target_type = 'channel' THEN c.name ELSE g.name END AS target_name,
			CASE WHEN t.target_type = 'group' THEN g.rate_multiplier::float8 ELSE rates.rate_min END AS rate_min,
			CASE WHEN t.target_type = 'group' THEN g.rate_multiplier::float8 ELSE rates.rate_max END AS rate_max
		FROM target_page t
		LEFT JOIN channels c ON t.target_type = 'channel' AND c.id = t.target_id
		LEFT JOIN groups g ON t.target_type = 'group' AND g.id = t.target_id AND g.status = 'active' AND g.deleted_at IS NULL
		LEFT JOIN LATERAL (
			SELECT MIN(rg.rate_multiplier)::float8 AS rate_min,
				MAX(rg.rate_multiplier)::float8 AS rate_max
			FROM channel_groups cg
			JOIN groups rg ON rg.id = cg.group_id
			WHERE t.target_type = 'channel' AND cg.channel_id = t.target_id
			  AND rg.platform = t.provider AND rg.status = 'active' AND rg.deleted_at IS NULL
		) rates ON TRUE
		WHERE (
			(t.target_type = 'channel' AND c.id IS NOT NULL AND EXISTS (
				SELECT 1 FROM channel_groups cg
				JOIN groups g2 ON g2.id = cg.group_id
				WHERE cg.channel_id = t.target_id AND g2.platform = t.provider AND g2.deleted_at IS NULL
			))
			OR (t.target_type = 'group' AND g.id IS NOT NULL AND g.platform = t.provider)
		  )
		ORDER BY t.provider, t.target_type, t.target_id
	`
	rows, err := r.db.QueryContext(ctx, q, afterProvider, afterType, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("query channel monitor status-board targets: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]*service.ChannelMonitorBoardTarget, 0, limit)
	for rows.Next() {
		target := &service.ChannelMonitorBoardTarget{}
		var minRate, maxRate sql.NullFloat64
		if err := rows.Scan(&target.Provider, &target.TargetType, &target.TargetID, &target.Name, &minRate, &maxRate); err != nil {
			return nil, fmt.Errorf("scan channel monitor status-board target: %w", err)
		}
		if minRate.Valid {
			v := minRate.Float64
			target.RateMin = &v
		}
		if maxRate.Valid {
			v := maxRate.Float64
			target.RateMax = &v
		}
		out = append(out, target)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate channel monitor status-board targets: %w", err)
	}
	return out, nil
}

func (r *channelMonitorRepository) ListStatusBoardMonitors(
	ctx context.Context,
	targets []*service.ChannelMonitorBoardTarget,
) (map[string][]*service.ChannelMonitorBoardMonitor, error) {
	out := make(map[string][]*service.ChannelMonitorBoardMonitor, len(targets))
	if len(targets) == 0 {
		return out, nil
	}
	providers := make([]string, 0, len(targets))
	types := make([]string, 0, len(targets))
	ids := make([]int64, 0, len(targets))
	targetByTuple := make(map[string]string, len(targets))
	for _, target := range targets {
		providers = append(providers, target.Provider)
		types = append(types, target.TargetType)
		ids = append(ids, target.TargetID)
		targetByTuple[boardTuple(target.Provider, target.TargetType, target.TargetID)] = target.Key()
		out[target.Key()] = make([]*service.ChannelMonitorBoardMonitor, 0)
	}
	const q = `
		WITH targets AS (
			SELECT * FROM unnest($1::text[], $2::text[], $3::bigint[]) AS t(provider, target_type, target_id)
		)
		SELECT t.provider, t.target_type, t.target_id,
			m.id, m.name, m.monitor_mode, m.primary_model, m.extra_models, m.group_name,
			COALESCE(m.extra_headers->>'sub2api:all_models', 'false') = 'true' AS all_models,
			COALESCE(m.extra_headers->>'sub2api:all_models_snapshot', '') AS all_models_snapshot
		FROM targets t
		JOIN channel_monitors m ON m.enabled = TRUE AND m.provider = t.provider
		WHERE (
			(t.target_type = 'channel' AND m.monitor_mode = 'passive' AND m.channel_id = t.target_id)
			OR (t.target_type = 'group' AND m.monitor_mode = 'passive' AND m.group_id = t.target_id)
			OR (t.target_type = 'group' AND m.monitor_mode = 'active'
				AND m.extra_headers->>'sub2api:managed_api_key_group_id' = t.target_id::text)
		)
		ORDER BY t.provider, t.target_type, t.target_id, m.id
	`
	rows, err := r.db.QueryContext(ctx, q, pgsql.Array(providers), pgsql.Array(types), pgsql.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("query channel monitor status-board monitor configs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var provider, targetType string
		var targetID, monitorID int64
		monitor := &service.ChannelMonitorBoardMonitor{}
		var extraModelsJSON []byte
		var allModels bool
		var snapshotJSON string
		if err := rows.Scan(&provider, &targetType, &targetID, &monitorID, &monitor.Name, &monitor.MonitorMode,
			&monitor.PrimaryModel, &extraModelsJSON, &monitor.GroupName, &allModels, &snapshotJSON); err != nil {
			return nil, fmt.Errorf("scan channel monitor status-board monitor config: %w", err)
		}
		key, ok := targetByTuple[boardTuple(provider, targetType, targetID)]
		if !ok {
			continue
		}
		monitor.ID = monitorID
		monitor.Provider = provider
		monitor.AllModels = allModels
		if len(extraModelsJSON) > 0 {
			if err := json.Unmarshal(extraModelsJSON, &monitor.ExtraModels); err != nil {
				return nil, fmt.Errorf("decode monitor extra models for board: %w", err)
			}
		}
		if snapshotJSON != "" {
			if err := json.Unmarshal([]byte(snapshotJSON), &monitor.AllModelsSnapshot); err != nil {
				// A damaged metadata snapshot must not break the public board; the
				// monitor's configured primary/manual models remain usable.
				monitor.AllModelsSnapshot = nil
			}
		}
		out[key] = append(out[key], monitor)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate channel monitor status-board monitor configs: %w", err)
	}
	return out, nil
}

func (r *channelMonitorRepository) activeBoardRows(
	ctx context.Context,
	probes []service.ChannelMonitorBoardProbeRef,
	start, end time.Time,
	buckets int,
) ([]*service.ChannelMonitorBoardActiveSample, error) {
	out := make([]*service.ChannelMonitorBoardActiveSample, 0)
	if len(probes) == 0 || buckets < 1 || !end.After(start) {
		return out, nil
	}
	ids := make([]int64, 0, len(probes))
	models := make([]string, 0, len(probes))
	seen := make(map[string]struct{}, len(probes))
	for _, probe := range probes {
		if probe.MonitorID <= 0 || strings.TrimSpace(probe.PrimaryModel) == "" {
			continue
		}
		key := fmt.Sprintf("%d:%s", probe.MonitorID, probe.PrimaryModel)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		ids = append(ids, probe.MonitorID)
		models = append(models, probe.PrimaryModel)
	}
	if len(ids) == 0 {
		return out, nil
	}
	widthSeconds := end.Sub(start).Seconds() / float64(buckets)
	const q = `
		WITH requested AS (
			SELECT * FROM unnest($1::bigint[], $2::text[]) AS p(monitor_id, model)
		), bucketed AS (
			SELECT h.id, h.monitor_id, h.status, h.latency_ms, h.checked_at,
				FLOOR(EXTRACT(EPOCH FROM (h.checked_at - $3::timestamptz)) / $5::float8)::int AS bucket
			FROM channel_monitor_histories h
			JOIN requested p ON p.monitor_id = h.monitor_id AND p.model = h.model
			WHERE h.checked_at >= $3 AND h.checked_at < $4
		), ranked AS (
			SELECT *, ROW_NUMBER() OVER (PARTITION BY monitor_id, bucket ORDER BY checked_at DESC, id DESC) AS rn
			FROM bucketed
			WHERE bucket >= 0 AND bucket < $6
		)
		SELECT monitor_id, bucket, status, latency_ms, checked_at
		FROM ranked WHERE rn = 1
		ORDER BY monitor_id, bucket
	`
	rows, err := r.db.QueryContext(ctx, q, pgsql.Array(ids), pgsql.Array(models), start, end, widthSeconds, buckets)
	if err != nil {
		return nil, fmt.Errorf("query channel monitor status-board active buckets: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		sample := &service.ChannelMonitorBoardActiveSample{}
		var latency sql.NullInt64
		if err := rows.Scan(&sample.MonitorID, &sample.Bucket, &sample.Status, &latency, &sample.CheckedAt); err != nil {
			return nil, fmt.Errorf("scan channel monitor status-board active bucket: %w", err)
		}
		if latency.Valid {
			v := int(latency.Int64)
			sample.LatencyMs = &v
		}
		out = append(out, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate channel monitor status-board active buckets: %w", err)
	}
	return out, nil
}

// Keep historical buckets and recent health on the same failure definition.
const passiveFailureFilter = `
		AND (COALESCE(e.status_code, 0) >= 500 OR e.status_code = 408)
		AND COALESCE(e.upstream_status_code, 0) <> 429
		AND NOT (
			COALESCE(e.status_code, 0) = 502
			AND COALESCE(e.upstream_status_code, 0) IN (403, 404)
			AND (COALESCE(e.error_message, '') ILIKE '%not supported by any configured account%'
				OR COALESCE(e.error_message, '') ILIKE '%insufficient account balance%'
				OR COALESCE(e.error_message, '') ILIKE '%insufficient balance%')
		)
		AND STRPOS(LOWER(COALESCE(e.error_body, '')), 'stream_timeout') = 0
		AND STRPOS(LOWER(COALESCE(e.error_body, '')), 'upstream_stream_read_error') = 0
		AND STRPOS(LOWER(COALESCE(e.error_body, '')), 'upstream_http2_stream_error') = 0
		AND e.is_business_limited = FALSE AND e.is_count_tokens = FALSE
	`

func (r *channelMonitorRepository) aggregateBoardRows(
	ctx context.Context,
	targets []service.ChannelMonitorBoardPassiveModels,
	start, end time.Time,
	buckets int,
) ([]*service.ChannelMonitorBoardPassiveSample, error) {
	out := make([]*service.ChannelMonitorBoardPassiveSample, 0)
	if len(targets) == 0 || buckets < 1 || !end.After(start) {
		return out, nil
	}
	types := make([]string, 0)
	ids := make([]int64, 0)
	providers := make([]string, 0)
	models := make([]string, 0)
	targetByTuple := make(map[string]service.ChannelMonitorBoardTarget)
	seen := make(map[string]struct{})
	for _, target := range targets {
		for _, model := range target.Models {
			model = strings.TrimSpace(model)
			if model == "" {
				continue
			}
			key := boardTuple(target.Target.Provider, target.Target.TargetType, target.Target.TargetID) + ":" + strings.ToLower(model)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			types = append(types, target.Target.TargetType)
			ids = append(ids, target.Target.TargetID)
			providers = append(providers, target.Target.Provider)
			models = append(models, model)
			targetByTuple[boardTuple(target.Target.Provider, target.Target.TargetType, target.Target.TargetID)] = target.Target
		}
	}
	if len(models) == 0 {
		return out, nil
	}
	widthSeconds := end.Sub(start).Seconds() / float64(buckets)
	recentStart := end.Add(-time.Duration(service.ChannelMonitorBoardRecentWindowSeconds) * time.Second)
	if recentStart.Before(start) {
		recentStart = start
	}
	const q = `
		WITH requested_models AS (
			SELECT target_type, target_id, provider, model, LOWER(model) AS model_key
			FROM unnest($1::text[], $2::bigint[], $3::text[], $4::text[]) AS t(target_type, target_id, provider, model)
		), requested_targets AS (
			SELECT DISTINCT target_type, target_id, provider FROM requested_models
		), covered AS MATERIALIZED (
			SELECT hour_start FROM channel_monitor_board_hours
			WHERE hour_start >= $5 AND hour_start + interval '1 hour' <= $9
			AND FLOOR(EXTRACT(EPOCH FROM (hour_start - $5::timestamptz)) / $8::float8)
			  = FLOOR(EXTRACT(EPOCH FROM (hour_start + interval '1 hour' - interval '1 microsecond' - $5::timestamptz)) / $8::float8)
		), gaps AS MATERIALIZED (
			SELECT lo, hi FROM (
				SELECT COALESCE(LAG(edge) OVER (ORDER BY edge) + interval '1 hour', $5::timestamptz) AS lo, edge AS hi
				FROM (SELECT hour_start AS edge FROM covered UNION ALL SELECT $6::timestamptz) edges
			) bounds WHERE lo < hi
		), history AS MATERIALIZED (
			SELECT a.*, FLOOR(EXTRACT(EPOCH FROM (a.hour_start - $5::timestamptz)) / $8::float8)::int AS bucket, g.platform
			FROM covered c JOIN channel_monitor_board_hourly a USING(hour_start)
			JOIN groups g ON g.id=a.group_id
			WHERE a.hour_start >= $5 AND a.hour_start < $6
		), usage_bins AS MATERIALIZED (
			SELECT ul.group_id, ul.channel_id, LOWER(COALESCE(NULLIF(ul.requested_model, ''), ul.model)) AS model_key,
				FLOOR(EXTRACT(EPOCH FROM (ul.created_at - $5::timestamptz)) / $8::float8)::int AS bucket,
				COUNT(*) FILTER (WHERE ul.created_at >= $9)::bigint AS recent_success,
				COALESCE(SUM(ul.first_token_ms) FILTER (
					WHERE ul.created_at >= $9 AND COALESCE(ul.image_count, 0) = 0 AND COALESCE(ul.video_count, 0) = 0
				), 0)::bigint AS recent_sum,
				COUNT(ul.first_token_ms) FILTER (
					WHERE ul.created_at >= $9 AND COALESCE(ul.image_count, 0) = 0 AND COALESCE(ul.video_count, 0) = 0
				)::bigint AS recent_count,
				COUNT(*)::bigint AS success_count,
				COALESCE(SUM(ul.first_token_ms) FILTER (
					WHERE ul.first_token_ms IS NOT NULL AND COALESCE(ul.image_count, 0) = 0 AND COALESCE(ul.video_count, 0) = 0
				), 0)::bigint AS ttft_sum_ms,
				COUNT(ul.first_token_ms) FILTER (
					WHERE ul.first_token_ms IS NOT NULL AND COALESCE(ul.image_count, 0) = 0 AND COALESCE(ul.video_count, 0) = 0
				)::bigint AS ttft_count
			FROM gaps x JOIN usage_logs ul ON ul.created_at >= x.lo AND ul.created_at < x.hi
			WHERE ul.created_at >= $5 AND ul.created_at < $6
			  AND (ul.group_id IN (SELECT target_id FROM requested_targets WHERE target_type='group')
				OR ul.channel_id IN (SELECT target_id FROM requested_targets WHERE target_type='channel'))
			GROUP BY 1,2,3,4
		), usage_raw AS (
			SELECT t.target_type,t.target_id,t.provider,u.bucket,u.recent_success,u.recent_sum,u.recent_count,
				u.success_count,u.ttft_sum_ms,u.ttft_count
			FROM usage_bins u JOIN groups g ON g.id=u.group_id
			JOIN requested_models t ON t.provider=g.platform AND t.model_key=u.model_key
			 AND ((t.target_type='channel' AND u.channel_id=t.target_id) OR (t.target_type='group' AND u.group_id=t.target_id))
		), usage_agg AS (
			SELECT target_type,target_id,provider,bucket, SUM(recent_success) recent_success,
				SUM(recent_sum) recent_sum, SUM(recent_count) recent_count, SUM(success_count)::bigint success_count,
				SUM(ttft_sum_ms)::bigint ttft_sum_ms, SUM(ttft_count)::bigint ttft_count
			FROM (
				SELECT * FROM usage_raw
				UNION ALL
				SELECT t.target_type,t.target_id,t.provider,a.bucket,0,0,0,a.successes,a.ttft_sum,a.ttft_count
				FROM history a JOIN requested_models t ON t.provider=a.platform AND t.model_key=a.model_key
				 AND ((t.target_type='channel' AND t.target_id=a.channel_id) OR (t.target_type='group' AND t.target_id=a.group_id))
				WHERE a.successes>0
			) u GROUP BY 1,2,3,4
		), error_bins AS MATERIALIZED (
			SELECT e.group_id, LOWER(COALESCE(NULLIF(e.requested_model, ''), e.model)) AS model_key,
				FLOOR(EXTRACT(EPOCH FROM (e.created_at - $5::timestamptz)) / $8::float8)::int AS bucket,
				COUNT(*) FILTER (WHERE e.created_at >= $9)::bigint AS recent_failure,
				COUNT(*)::bigint AS failure_count
			FROM gaps x JOIN ops_error_logs e ON e.created_at >= x.lo AND e.created_at < x.hi
			WHERE e.created_at >= $5 AND e.created_at < $6
			  ` + passiveFailureFilter + `
			GROUP BY 1,2,3
		), error_raw AS (
			SELECT t.target_type,t.target_id,t.provider,e.bucket,e.recent_failure,e.failure_count
			FROM error_bins e JOIN groups g ON g.id=e.group_id
			JOIN requested_models t ON t.provider=g.platform AND t.model_key=e.model_key
			 AND ((t.target_type='channel' AND EXISTS (SELECT 1 FROM channel_groups cg WHERE cg.channel_id=t.target_id AND cg.group_id=e.group_id))
			 OR (t.target_type='group' AND t.target_id=e.group_id))
		), error_agg AS (
			SELECT target_type,target_id,provider,bucket,SUM(recent_failure) recent_failure,SUM(failure_count)::bigint failure_count
			FROM (
				SELECT * FROM error_raw
				UNION ALL
				SELECT t.target_type,t.target_id,t.provider,a.bucket,0,a.failures
				FROM history a JOIN requested_models t ON t.provider=a.platform AND t.model_key=a.model_key
				 AND ((t.target_type='channel' AND EXISTS (SELECT 1 FROM channel_groups cg WHERE cg.channel_id=t.target_id AND cg.group_id=a.group_id))
				 OR (t.target_type='group' AND t.target_id=a.group_id))
				WHERE a.failures>0
			) f GROUP BY 1,2,3,4
		), recent_usage_agg AS (
			SELECT target_type, target_id, provider, SUM(recent_success)::bigint AS success_count,
				SUM(recent_sum)::bigint AS ttft_sum_ms, SUM(recent_count)::bigint AS ttft_count
			FROM usage_agg GROUP BY target_type, target_id, provider
		), recent_error_agg AS (
			SELECT target_type, target_id, provider, SUM(recent_failure)::bigint AS failure_count
			FROM error_agg GROUP BY target_type, target_id, provider
		), recent_stats AS (
			SELECT t.target_type, t.target_id, t.provider,
				COALESCE(u.success_count, 0)::bigint AS success_count,
				COALESCE(e.failure_count, 0)::bigint AS failure_count,
				CASE WHEN COALESCE(u.ttft_count, 0) > 0 THEN ROUND(u.ttft_sum_ms::numeric / u.ttft_count)::int ELSE NULL END AS avg_ttft_ms,
				COALESCE(u.ttft_sum_ms, 0)::bigint AS ttft_sum_ms,
				COALESCE(u.ttft_count, 0)::bigint AS ttft_count
			FROM requested_targets t
			LEFT JOIN recent_usage_agg u USING (target_type, target_id, provider)
			LEFT JOIN recent_error_agg e USING (target_type, target_id, provider)
		)
		SELECT COALESCE(u.target_type, e.target_type), COALESCE(u.target_id, e.target_id), COALESCE(u.provider, e.provider),
			COALESCE(u.bucket, e.bucket), COALESCE(u.success_count, 0), COALESCE(e.failure_count, 0),
			CASE WHEN COALESCE(u.ttft_count, 0) > 0 THEN ROUND(u.ttft_sum_ms::numeric / u.ttft_count)::int ELSE NULL END,
			COALESCE(u.ttft_sum_ms, 0), COALESCE(u.ttft_count, 0), FALSE AS is_recent
		FROM usage_agg u
		FULL OUTER JOIN error_agg e USING (target_type, target_id, provider, bucket)
		WHERE COALESCE(u.bucket, e.bucket) >= 0 AND COALESCE(u.bucket, e.bucket) < $7
		UNION ALL
		SELECT target_type, target_id, provider, NULL::int AS bucket,
			success_count, failure_count, avg_ttft_ms, ttft_sum_ms, ttft_count, TRUE AS is_recent
		FROM recent_stats
		ORDER BY 1, 2, 10, 4
	`
	rows, err := r.db.QueryContext(ctx, q, pgsql.Array(types), pgsql.Array(ids), pgsql.Array(providers), pgsql.Array(models), start, end, buckets, widthSeconds, recentStart)
	if err != nil {
		return nil, fmt.Errorf("query channel monitor status-board passive buckets: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var targetType, provider string
		var targetID int64
		sample := &service.ChannelMonitorBoardPassiveSample{}
		var bucket sql.NullInt64
		var avgTTFT sql.NullInt64
		if err := rows.Scan(&targetType, &targetID, &provider, &bucket, &sample.SuccessCount, &sample.FailureCount,
			&avgTTFT, &sample.TTFTSumMs, &sample.TTFTCount, &sample.IsRecent); err != nil {
			return nil, fmt.Errorf("scan channel monitor status-board passive bucket: %w", err)
		}
		if bucket.Valid {
			sample.Bucket = int(bucket.Int64)
		}
		target, ok := targetByTuple[boardTuple(provider, targetType, targetID)]
		if !ok || (!sample.IsRecent && (sample.Bucket < 0 || sample.Bucket >= buckets)) {
			continue
		}
		sample.Target = target
		if avgTTFT.Valid {
			v := int(avgTTFT.Int64)
			sample.AvgTTFTMs = &v
		}
		out = append(out, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate channel monitor status-board passive buckets: %w", err)
	}
	return out, nil
}

func boardTuple(provider, targetType string, targetID int64) string {
	return fmt.Sprintf("%s\x00%s\x00%d", provider, targetType, targetID)
}

var _ service.ChannelMonitorBoardRepository = (*channelMonitorRepository)(nil)
