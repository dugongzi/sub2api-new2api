package repository

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
)

const boardSnapshotLimit = 1 << 20

// Snapshot only pre-authorized statistics. Never cache visibility, card keys or viewer policy.
func (r *channelMonitorRepository) AggregateStatusBoardPassive(ctx context.Context, targets []service.ChannelMonitorBoardPassiveModels, start, end time.Time, buckets int) ([]*service.ChannelMonitorBoardPassiveSample, error) {
	return boardSnapshot(ctx, r, "passive", targets, start, end, buckets, r.aggregateBoardRows)
}

func (r *channelMonitorRepository) ListStatusBoardActiveSamples(ctx context.Context, probes []service.ChannelMonitorBoardProbeRef, start, end time.Time, buckets int) ([]*service.ChannelMonitorBoardActiveSample, error) {
	return boardSnapshot(ctx, r, "active", probes, start, end, buckets, r.activeBoardRows)
}

func boardSnapshot[T, S any](ctx context.Context, r *channelMonitorRepository, kind string, targets []T, start, end time.Time, buckets int,
	load func(context.Context, []T, time.Time, time.Time, int) ([]*S, error)) ([]*S, error) {
	if r.rdb == nil || len(targets) == 0 {
		return load(ctx, targets, start, end, buckets)
	}
	data, err := json.Marshal([]any{targets, start, end, buckets})
	if err != nil {
		return load(ctx, targets, start, end, buckets)
	}
	key := fmt.Sprintf("channel-monitor:board:v1:%s:%x", kind, sha256.Sum256(data))
	const timeout = 75 * time.Millisecond
	client := r.rdb.WithTimeout(timeout)
	read, cancel := context.WithTimeout(ctx, timeout)
	raw, err := client.Get(read, key).Bytes()
	cancel()
	if err == nil && len(raw) <= boardSnapshotLimit {
		var rows []*S
		if json.Unmarshal(raw, &rows) == nil && rows != nil {
			return rows, nil
		}
	}
	rows, err := load(ctx, targets, start, end, buckets)
	if err != nil {
		return nil, err
	}
	if payload, err := json.Marshal(rows); err == nil && len(payload) <= boardSnapshotLimit {
		write, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		_ = client.Set(write, key, payload, 15*time.Second).Err()
	}
	return rows, nil
}
