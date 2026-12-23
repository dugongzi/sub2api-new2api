package service

import (
	"context"
	"log/slog"
	"time"
)

func boardInterval(days int) time.Duration {
	switch days {
	case 7:
		return time.Minute
	case 15:
		return 3 * time.Minute
	default:
		return 5 * time.Minute
	}
}

// A single producer per window. Failed groups never overwrite their last good cards.
func (r *ChannelMonitorRunner) runBoardSnapshots(s *ChannelMonitorService) {
	defer r.wg.Done()
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-r.parentCtx.Done():
			return
		case <-timer.C:
			for _, days := range []int{7, 15, 30} {
				if r.parentCtx.Err() != nil {
					return
				}
				r.refreshBoardWindow(s, days)
			}
			timer.Reset(15 * time.Second)
		}
	}
}

func (r *ChannelMonitorRunner) refreshBoardWindow(s *ChannelMonitorService, days int) {
	ctx, cancel := context.WithTimeout(r.parentCtx, 2*time.Minute)
	defer cancel()
	if r.settingService != nil && !r.settingService.GetChannelMonitorRuntime(ctx).Enabled {
		return
	}
	release, ok := tryAcquireSingletonLeaderLock(ctx, r.lockCache, r.db, "channel_monitor:board:producer", r.instanceID, 3*time.Minute)
	if !ok {
		return
	}
	defer release()
	start := time.Now()
	count, err := s.refreshBoardCards(ctx, days, r.settingService.GetChannelMonitorTimelinePoints(ctx))
	if err != nil && r.parentCtx.Err() == nil {
		slog.Warn("board refresh failed", "days", days, "error", err)
	}
	if count > 0 {
		slog.Info("board snapshots published", "days", days, "cards", count, "elapsed", time.Since(start))
	}
}

func (s *ChannelMonitorService) refreshBoardCards(ctx context.Context, days, points int) (int, error) {
	store, ok := s.repo.(BoardSnapshotStore)
	if !ok {
		return 0, nil
	}
	d, err := s.boardDirectory(ctx, store, nil, points)
	if err != nil {
		return 0, err
	}
	old, err := store.ReadBoardCards(ctx, days, d.revisions)
	if err != nil {
		return 0, err
	}
	var due []*ChannelMonitorBoardTarget
	for _, t := range d.targets {
		at := old[t.Key()].GeneratedAt
		if at == nil || time.Since(*at) >= boardInterval(days) {
			due = append(due, t)
		}
	}
	if len(due) == 0 {
		return 0, nil
	}
	loader := &channelMonitorBoardModelLoader{service: s, groups: map[string][]string{}, bindings: d.bindings, failures: map[string]error{}}
	if len(d.bindings) > 1 && s.channelRepo != nil {
		if channels, err := s.channelRepo.ListAll(ctx); err == nil {
			loader.channels = make(map[int64]*Channel, len(channels))
			for i := range channels {
				loader.channels[channels[i].ID] = &channels[i]
			}
		}
	}
	if batch, ok := s.groupRepo.(interface {
		GetByIDs(context.Context, []int64) ([]Group, error)
	}); ok {
		var ids []int64
		for _, t := range due {
			if t.TargetType == ChannelMonitorBoardTargetGroup {
				ids = append(ids, t.TargetID)
			} else {
				ids = append(ids, d.bindings[t.TargetID]...)
			}
		}
		if groups, err := batch.GetByIDs(ctx, ids); err == nil {
			loader.loaded = make(map[int64]*Group, len(groups))
			for i := range groups {
				loader.loaded[groups[i].ID] = &groups[i]
			}
		}
	}
	published := 0
	end := time.Now().UTC().Truncate(channelMonitorBoardStatsTTL)
	// Resolve each passive policy once. A broken catalog must not force repeated
	// full-window SQL queries or suppress healthy neighbors.
	ready := due[:0]
	for _, target := range due {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		valid := true
		for _, monitor := range d.monitors[target.Key()] {
			if monitor.MonitorMode != MonitorModePassive {
				continue
			}
			check, stop := context.WithTimeout(ctx, 4*time.Second)
			models, err := loader.load(check, *target)
			stop()
			if err != nil {
				valid = false
				slog.Warn("board target catalog unavailable", "target", target.Key(), "error", err)
			} else {
				if loader.resolved == nil {
					loader.resolved = map[string][]string{}
				}
				loader.resolved[target.Key()] = models
			}
			break
		}
		if valid {
			ready = append(ready, target)
		}
	}
	due = ready
	generate := func(batch []*ChannelMonitorBoardTarget) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		var statuses []string
		query, cancel := context.WithTimeout(ctx, 45*time.Second)
		cards, err := s.buildBoardCards(query, store, loader, batch, d.monitors, 0, end.Add(-time.Duration(days)*24*time.Hour), end, d.points, d.minSamples, &statuses)

		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Warn("board batch unavailable", "days", days, "count", len(batch), "error", err)
			return ctx.Err()
		}
		updates := make(map[string]ChannelMonitorBoardCard, len(cards))
		for i, card := range cards {
			card.GeneratedAt = &end
			card.Key = ""
			updates[batch[i].Key()] = card
		}
		if err := store.PublishBoardCards(ctx, days, d.revisions, updates); err != nil {
			return err
		}
		published += len(updates)
		return nil
	}
	for len(due) > 0 {
		n := min(len(due), 256)
		if err := generate(due[:n]); err != nil {
			return published, err
		}
		due = due[n:]
	}
	return published, nil
}
