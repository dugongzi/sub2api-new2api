package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

const (
	channelMonitorBoardStatsTTL   = 15 * time.Second
	channelMonitorBoardStatsLimit = 128
)

// Entries contain read-only aggregates, never viewer permissions or rendered cards.
type channelMonitorBoardStatsCache struct {
	mu      sync.Mutex
	entries map[string]boardStatsEntry
	flight  singleflight.Group
}

type boardStatsEntry struct {
	expires time.Time
	rows    []*ChannelMonitorBoardPassiveSample
}

func (c *channelMonitorBoardStatsCache) get(key string) ([]*ChannelMonitorBoardPassiveSample, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	return entry.rows, ok && time.Now().Before(entry.expires)
}

func (c *channelMonitorBoardStatsCache) load(ctx context.Context, repo ChannelMonitorBoardRepository,
	targets []ChannelMonitorBoardPassiveModels, start, end time.Time, points int,
) ([]*ChannelMonitorBoardPassiveSample, error) {
	if len(targets) == 0 {
		return nil, nil
	}
	// Include the exact authorized tuples and effective model lists, even when
	// two viewers have the same window but different subsets of a raw page.
	h := sha256.New()
	enc := json.NewEncoder(h)
	if err := enc.Encode([]int64{start.UnixNano(), end.UnixNano(), int64(points)}); err != nil {
		return nil, err
	}
	for _, target := range targets {
		if err := enc.Encode([]any{target.Target.Provider, target.Target.TargetType, target.Target.TargetID, target.Models}); err != nil {
			return nil, err
		}
	}
	key := string(h.Sum(nil))
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if rows, ok := c.get(key); ok {
			return rows, nil
		}
		result := c.flight.DoChan(key, func() (any, error) {
			if rows, ok := c.get(key); ok {
				return rows, nil
			}
			rows, err := repo.AggregateStatusBoardPassive(ctx, targets, start, end, points)
			if err != nil {
				return nil, err
			}
			c.mu.Lock()
			defer c.mu.Unlock()
			now := time.Now()
			if c.entries == nil {
				c.entries = make(map[string]boardStatsEntry)
			}
			if len(c.entries) >= channelMonitorBoardStatsLimit {
				for k, entry := range c.entries {
					if !now.Before(entry.expires) {
						delete(c.entries, k)
					}
				}
			}
			if len(c.entries) < channelMonitorBoardStatsLimit {
				c.entries[key] = boardStatsEntry{now.Add(channelMonitorBoardStatsTTL), rows}
			}
			return rows, nil
		})
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case r := <-result:
			// A disconnected leader cancels its SQL. Other viewers can retry.
			if attempt == 0 && r.Shared && ctx.Err() == nil && (errors.Is(r.Err, context.Canceled) || errors.Is(r.Err, context.DeadlineExceeded)) {
				continue
			}
			if r.Err != nil {
				return nil, r.Err
			}
			rows, ok := r.Val.([]*ChannelMonitorBoardPassiveSample)
			if !ok {
				return nil, errors.New("invalid status board aggregate result")
			}
			return rows, nil
		}
	}
}
