package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

type BoardSnapshotStore interface {
	ChannelMonitorBoardRepository
	BoardBindings(context.Context, []int64) (map[int64][]int64, error)
	ReadBoardCards(context.Context, int, map[string]string) (map[string]ChannelMonitorBoardCard, error)
	PublishBoardCards(context.Context, int, map[string]string, map[string]ChannelMonitorBoardCard) error
}

type BoardView struct {
	Version   string                    `json:"version"`
	Unchanged bool                      `json:"unchanged,omitempty"`
	Items     []ChannelMonitorBoardCard `json:"items"`
	Status    string                    `json:"status"`
	Days      int                       `json:"days"`
	Pending   int                       `json:"pending"`
	Stale     int                       `json:"stale"`
}

type boardDirectory struct {
	bindings   map[int64][]int64
	targets    []*ChannelMonitorBoardTarget
	monitors   map[string][]*ChannelMonitorBoardMonitor
	revisions  map[string]string
	minSamples int64
	points     int
}

func (s *ChannelMonitorService) boardDirectory(ctx context.Context, store BoardSnapshotStore, scope *ChannelMonitorViewerScope, points int) (boardDirectory, error) {
	if points < 1 || points > channelMonitorTimelinePointsMax {
		points = DefaultChannelMonitorTimelinePoints
	}
	d := boardDirectory{points: points, minSamples: int64(normalizeChannelMonitorPassiveMinSamples(s.viewerPolicy(ctx).PassiveMinSamples)), revisions: map[string]string{}}
	var cursor *ChannelMonitorBoardCursor
	var channels []int64
	for {
		page, err := store.ListStatusBoardTargets(ctx, cursor, 500)
		if err != nil {
			return d, err
		}
		for _, t := range page {
			if t.TargetType == ChannelMonitorBoardTargetChannel {
				channels = append(channels, t.TargetID)
			}
		}
		d.targets = append(d.targets, page...)
		if len(page) < 500 {
			break
		}
		last := page[len(page)-1]
		cursor = &ChannelMonitorBoardCursor{Provider: last.Provider, TargetType: last.TargetType, TargetID: last.TargetID}
	}
	bindings, err := store.BoardBindings(ctx, channels)
	if err != nil {
		return d, err
	}
	d.bindings = bindings
	visible := d.targets[:0]
	for _, t := range d.targets {
		ids := []int64{t.TargetID}
		if t.TargetType == ChannelMonitorBoardTargetChannel {
			ids = bindings[t.TargetID]
		}
		allowed := scope == nil
		if scope != nil {
			for _, id := range ids {
				if _, ok := scope.AllowedGroupIDs[id]; ok {
					allowed = true
					break
				}
			}
		}
		if allowed {
			visible = append(visible, t)
		}
	}
	d.targets = visible
	d.monitors, err = store.ListStatusBoardMonitors(ctx, visible)
	if err != nil {
		return d, err
	}
	for _, t := range visible {
		var ids []int64
		if t.TargetType == ChannelMonitorBoardTargetChannel {
			ids = bindings[t.TargetID]
		}
		raw, err := json.Marshal([]any{d.points, d.minSamples, ids, d.monitors[t.Key()]})
		if err != nil {
			return d, err
		}
		d.revisions[t.Key()] = fmt.Sprintf("%x", sha256.Sum256(raw))
	}
	return d, nil
}

func (s *ChannelMonitorService) ReadBoard(ctx context.Context, days, points int, scope *ChannelMonitorViewerScope) (BoardView, error) {
	view := BoardView{Days: days, Status: MonitorStatusUnknown, Items: []ChannelMonitorBoardCard{}}
	store, ok := s.repo.(BoardSnapshotStore)
	if !ok {
		return view, fmt.Errorf("board snapshot storage unavailable")
	}
	d, err := s.boardDirectory(ctx, store, scope, points)
	if err != nil {
		return view, err
	}
	cards, err := store.ReadBoardCards(ctx, days, d.revisions)
	if err != nil {
		return view, err
	}
	var statuses []string
	hash := sha256.New()
	enc := json.NewEncoder(hash)
	if err := enc.Encode(days); err != nil {
		return view, err
	}
	for _, t := range d.targets {
		card := cards[t.Key()]
		if card.GeneratedAt == nil || time.Since(*card.GeneratedAt) > 24*time.Hour {
			view.Pending++
			card = ChannelMonitorBoardCard{State: "pending", Active: []ChannelMonitorBoardProbe{}, Passive: ChannelMonitorBoardPassive{Status: MonitorStatusUnknown, RecentHealth: channelMonitorBoardRecentHealth(nil), Timeline: []ChannelMonitorBoardPassiveBucket{}}}
		} else {
			card.State = "ready"
			if time.Since(*card.GeneratedAt) > 2*boardInterval(days)+time.Minute {
				card.State = "stale"
				view.Stale++
			}
			for _, probe := range card.Active {
				st := latestActiveStatus(probe.Timeline)
				if st == "" {
					st = MonitorStatusUnknown
				}
				statuses = append(statuses, st)
			}
			if card.Passive.Configured {
				statuses = append(statuses, card.Passive.RecentHealth.Status)
			}
		}
		card.Key = channelMonitorBoardCardKey(s.boardKeySecret, *t, len(view.Items)+1)
		card.Provider, card.TargetType, card.Name, card.RateMin, card.RateMax = t.Provider, t.TargetType, t.Name, t.RateMin, t.RateMax
		if err := enc.Encode([]any{card.Key, card.Name, card.RateMin, card.RateMax, card.State, card.GeneratedAt, d.revisions[t.Key()]}); err != nil {
			return view, err
		}
		view.Items = append(view.Items, card)
	}
	view.Version = fmt.Sprintf("%x", hash.Sum(nil))
	if view.Pending+view.Stale == 0 {
		view.Status = boardOverallStatus(statuses)
	}
	return view, nil
}
