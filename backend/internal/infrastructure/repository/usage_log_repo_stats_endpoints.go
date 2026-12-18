package repository

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/usagestats"
)

// resolveEndpointColumn maps endpoint type to the corresponding DB column name.
func resolveEndpointColumn(endpointType string) string {
	switch endpointType {
	case "upstream":
		return "ul.upstream_endpoint"
	case "path":
		return "ul.inbound_endpoint || ' -> ' || ul.upstream_endpoint"
	default:
		return "ul.inbound_endpoint"
	}
}

// GetGlobalStats gets usage statistics for all users within a time range
func (r *usageLogRepository) GetGlobalStats(ctx context.Context, startTime, endTime time.Time) (*UsageStats, error) {
	query := `
		SELECT
			COUNT(*) as total_requests,
			COALESCE(SUM(input_tokens), 0) as total_input_tokens,
			COALESCE(SUM(output_tokens), 0) as total_output_tokens,
			COALESCE(SUM(cache_creation_tokens + cache_read_tokens), 0) as total_cache_tokens,
			COALESCE(SUM(total_cost), 0) as total_cost,
			COALESCE(SUM(actual_cost), 0) as total_actual_cost,
			COALESCE(AVG(duration_ms), 0) as avg_duration_ms
		FROM usage_logs
		WHERE created_at >= $1 AND created_at < $2
	`

	stats := &UsageStats{}
	if err := scanSingleRow(
		ctx,
		r.sql,
		query,
		[]any{startTime, endTime},
		&stats.TotalRequests,
		&stats.TotalInputTokens,
		&stats.TotalOutputTokens,
		&stats.TotalCacheTokens,
		&stats.TotalCost,
		&stats.TotalActualCost,
		&stats.AverageDurationMs,
	); err != nil {
		return nil, err
	}
	stats.TotalTokens = stats.TotalInputTokens + stats.TotalOutputTokens + stats.TotalCacheTokens
	return stats, nil
}

// GetStatsWithFilters gets usage statistics with optional filters
func (r *usageLogRepository) GetStatsWithFilters(ctx context.Context, filters UsageLogFilters) (*UsageStats, error) {
	conditions := make([]string, 0, 9)
	args := make([]any, 0, 9)

	if filters.UserID > 0 {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)+1))
		args = append(args, filters.UserID)
	}
	if filters.APIKeyID > 0 {
		conditions = append(conditions, fmt.Sprintf("api_key_id = $%d", len(args)+1))
		args = append(args, filters.APIKeyID)
	}
	if filters.AccountID > 0 {
		conditions = append(conditions, fmt.Sprintf("account_id = $%d", len(args)+1))
		args = append(args, filters.AccountID)
	}
	if filters.GroupID > 0 {
		conditions = append(conditions, fmt.Sprintf("group_id = $%d", len(args)+1))
		args = append(args, filters.GroupID)
	}
	conditions, args = appendUsageLogModelWhereCondition(conditions, args, filters.Model, filters.ModelFilterSource)
	conditions, args = appendRequestTypeOrStreamWhereCondition(conditions, args, filters.RequestType, filters.Stream)
	if filters.BillingType != nil {
		conditions = append(conditions, fmt.Sprintf("billing_type = $%d", len(args)+1))
		args = append(args, int16(*filters.BillingType))
	}
	conditions, args = appendUsageLogBillingModeWhereCondition(conditions, args, filters.BillingMode)
	conditions, args = appendNativeCompactionV2WhereCondition(conditions, args, filters.NativeCompactionV2, "")
	if filters.UpstreamModelMismatch != nil {
		conditions = append(conditions, upstreamModelMismatchCondition("upstream_model_mismatch", *filters.UpstreamModelMismatch))
	}
	if filters.StartTime != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", len(args)+1))
		args = append(args, *filters.StartTime)
	}
	if filters.EndTime != nil {
		conditions = append(conditions, fmt.Sprintf("created_at < $%d", len(args)+1))
		args = append(args, *filters.EndTime)
	}

	query := fmt.Sprintf(`
		WITH scoped AS (
			SELECT
				input_tokens,
				output_tokens,
				cache_creation_tokens,
				cache_read_tokens,
				total_cost,
				actual_cost,
				account_stats_cost,
				account_rate_multiplier,
				duration_ms,
				COALESCE(NULLIF(TRIM(inbound_endpoint), ''), 'unknown') AS inbound_dim,
				COALESCE(NULLIF(TRIM(upstream_endpoint), ''), 'unknown') AS upstream_dim
			FROM usage_logs
			%s
		)
		SELECT
			inbound_dim,
			upstream_dim,
			COUNT(*) AS requests,
			COALESCE(SUM(input_tokens), 0) AS input_tokens,
			COALESCE(SUM(output_tokens), 0) AS output_tokens,
			COALESCE(SUM(cache_creation_tokens), 0) AS cache_creation_tokens,
			COALESCE(SUM(cache_read_tokens), 0) AS cache_read_tokens,
			COALESCE(SUM(input_tokens + output_tokens + cache_creation_tokens + cache_read_tokens), 0) AS total_tokens,
			COALESCE(SUM(total_cost), 0) AS cost,
			COALESCE(SUM(actual_cost), 0) AS actual_cost,
			COALESCE(SUM(COALESCE(account_stats_cost, total_cost) * COALESCE(account_rate_multiplier, 1)), 0) AS account_cost,
			COALESCE(SUM(duration_ms), 0) AS duration_sum,
			COUNT(duration_ms) AS duration_count
		FROM scoped
		GROUP BY inbound_dim, upstream_dim
		ORDER BY requests DESC, inbound_dim ASC, upstream_dim ASC
	`, buildWhere(conditions))

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	stats := &UsageStats{
		Endpoints:         make([]EndpointStat, 0),
		UpstreamEndpoints: make([]EndpointStat, 0),
		EndpointPaths:     make([]EndpointStat, 0),
	}
	inbound := make(map[string]*EndpointStat)
	upstream := make(map[string]*EndpointStat)
	var totalAccountCost, durationSum float64
	var durationCount int64
	endpointActualCost := func(actualCost, accountCost float64) float64 {
		if filters.AccountID > 0 && filters.UserID == 0 && filters.APIKeyID == 0 {
			return accountCost
		}
		return actualCost
	}
	for rows.Next() {
		var (
			inboundEndpoint, upstreamEndpoint                 string
			requests, inputTokens, outputTokens               int64
			cacheCreationTokens, cacheReadTokens, totalTokens int64
			rowDurationCount                                  int64
			cost, actualCost, accountCost, rowDurationSum     float64
		)
		if err := rows.Scan(
			&inboundEndpoint,
			&upstreamEndpoint,
			&requests,
			&inputTokens,
			&outputTokens,
			&cacheCreationTokens,
			&cacheReadTokens,
			&totalTokens,
			&cost,
			&actualCost,
			&accountCost,
			&rowDurationSum,
			&rowDurationCount,
		); err != nil {
			return nil, err
		}

		stats.TotalRequests += requests
		stats.TotalInputTokens += inputTokens
		stats.TotalOutputTokens += outputTokens
		stats.TotalCacheCreationTokens += cacheCreationTokens
		stats.TotalCacheReadTokens += cacheReadTokens
		stats.TotalTokens += totalTokens
		stats.TotalCost += cost
		stats.TotalActualCost += actualCost
		totalAccountCost += accountCost
		durationSum += rowDurationSum
		durationCount += rowDurationCount

		displayActualCost := endpointActualCost(actualCost, accountCost)
		mergeUsageEndpoint(inbound, inboundEndpoint, requests, totalTokens, cost, displayActualCost, accountCost)
		mergeUsageEndpoint(upstream, upstreamEndpoint, requests, totalTokens, cost, displayActualCost, accountCost)
		stats.EndpointPaths = append(stats.EndpointPaths, EndpointStat{
			Endpoint:    inboundEndpoint + " -> " + upstreamEndpoint,
			Requests:    requests,
			TotalTokens: totalTokens,
			Cost:        cost,
			ActualCost:  displayActualCost,
			AccountCost: &accountCost,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	stats.TotalCacheTokens = stats.TotalCacheCreationTokens + stats.TotalCacheReadTokens
	if durationCount > 0 {
		stats.AverageDurationMs = durationSum / float64(durationCount)
	}
	for _, item := range inbound {
		stats.Endpoints = append(stats.Endpoints, *item)
	}
	for _, item := range upstream {
		stats.UpstreamEndpoints = append(stats.UpstreamEndpoints, *item)
	}
	sort.Slice(stats.Endpoints, func(i, j int) bool {
		if stats.Endpoints[i].Requests != stats.Endpoints[j].Requests {
			return stats.Endpoints[i].Requests > stats.Endpoints[j].Requests
		}
		return stats.Endpoints[i].Endpoint < stats.Endpoints[j].Endpoint
	})
	sort.Slice(stats.UpstreamEndpoints, func(i, j int) bool {
		if stats.UpstreamEndpoints[i].Requests != stats.UpstreamEndpoints[j].Requests {
			return stats.UpstreamEndpoints[i].Requests > stats.UpstreamEndpoints[j].Requests
		}
		return stats.UpstreamEndpoints[i].Endpoint < stats.UpstreamEndpoints[j].Endpoint
	})
	stats.TotalAccountCost = &totalAccountCost
	return stats, nil
}

// AccountUsageHistory represents daily usage history for an account
type AccountUsageHistory = usagestats.AccountUsageHistory

// AccountUsageSummary represents summary statistics for an account
type AccountUsageSummary = usagestats.AccountUsageSummary

// AccountUsageStatsResponse represents the full usage statistics response for an account
type AccountUsageStatsResponse = usagestats.AccountUsageStatsResponse

// EndpointStat represents endpoint usage statistics row.
type EndpointStat = usagestats.EndpointStat

func mergeUsageEndpoint(target map[string]*EndpointStat, endpoint string, requests, totalTokens int64, cost, actualCost, accountCost float64) {
	item := target[endpoint]
	if item == nil {
		item = &EndpointStat{Endpoint: endpoint, AccountCost: new(float64)}
		target[endpoint] = item
	}
	item.Requests += requests
	item.TotalTokens += totalTokens
	item.Cost += cost
	item.ActualCost += actualCost
	*item.AccountCost += accountCost
}

func (r *usageLogRepository) getEndpointStatsByColumnWithFilters(ctx context.Context, endpointColumn string, startTime, endTime time.Time, userID, apiKeyID, accountID, groupID int64, model string, modelSource string, requestType *int16, stream *bool, billingType *int8, billingMode string) (results []EndpointStat, err error) {
	const accountCostExpr = "COALESCE(SUM(COALESCE(account_stats_cost, total_cost) * COALESCE(account_rate_multiplier, 1)), 0)"
	actualCostExpr := "COALESCE(SUM(actual_cost), 0)"
	if accountID > 0 && userID == 0 && apiKeyID == 0 {
		actualCostExpr = accountCostExpr
	}

	query := fmt.Sprintf(`
		SELECT
			COALESCE(NULLIF(TRIM(%s), ''), 'unknown') AS endpoint,
			COUNT(*) AS requests,
			COALESCE(SUM(input_tokens + output_tokens + cache_creation_tokens + cache_read_tokens), 0) AS total_tokens,
			COALESCE(SUM(total_cost), 0) as cost,
			%s as actual_cost,
			%s as account_cost
		FROM usage_logs
		WHERE created_at >= $1 AND created_at < $2
	`, endpointColumn, actualCostExpr, accountCostExpr)

	args := []any{startTime, endTime}
	if userID > 0 {
		query += fmt.Sprintf(" AND user_id = $%d", len(args)+1)
		args = append(args, userID)
	}
	if apiKeyID > 0 {
		query += fmt.Sprintf(" AND api_key_id = $%d", len(args)+1)
		args = append(args, apiKeyID)
	}
	if accountID > 0 {
		query += fmt.Sprintf(" AND account_id = $%d", len(args)+1)
		args = append(args, accountID)
	}
	if groupID > 0 {
		query += fmt.Sprintf(" AND group_id = $%d", len(args)+1)
		args = append(args, groupID)
	}
	query, args = appendUsageLogModelQueryFilter(query, args, model, modelSource)
	query, args = appendRequestTypeOrStreamQueryFilter(query, args, requestType, stream)
	if billingType != nil {
		query += fmt.Sprintf(" AND billing_type = $%d", len(args)+1)
		args = append(args, int16(*billingType))
	}
	query, args = appendUsageLogBillingModeQueryFilter(query, args, billingMode, "")
	query += " GROUP BY endpoint ORDER BY requests DESC"

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil && err == nil {
			err = closeErr
			results = nil
		}
	}()

	results = make([]EndpointStat, 0)
	for rows.Next() {
		var row EndpointStat
		if err := rows.Scan(&row.Endpoint, &row.Requests, &row.TotalTokens, &row.Cost, &row.ActualCost, &row.AccountCost); err != nil {
			return nil, err
		}
		results = append(results, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// GetEndpointStatsWithFilters returns inbound endpoint statistics with optional filters.
func (r *usageLogRepository) GetEndpointStatsWithFilters(ctx context.Context, startTime, endTime time.Time, userID, apiKeyID, accountID, groupID int64, model string, requestType *int16, stream *bool, billingType *int8) ([]EndpointStat, error) {
	return r.getEndpointStatsByColumnWithFilters(ctx, "inbound_endpoint", startTime, endTime, userID, apiKeyID, accountID, groupID, model, "", requestType, stream, billingType, "")
}

// GetUpstreamEndpointStatsWithFilters returns upstream endpoint statistics with optional filters.
func (r *usageLogRepository) GetUpstreamEndpointStatsWithFilters(ctx context.Context, startTime, endTime time.Time, userID, apiKeyID, accountID, groupID int64, model string, requestType *int16, stream *bool, billingType *int8) ([]EndpointStat, error) {
	return r.getEndpointStatsByColumnWithFilters(ctx, "upstream_endpoint", startTime, endTime, userID, apiKeyID, accountID, groupID, model, "", requestType, stream, billingType, "")
}
