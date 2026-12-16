package service

import (
	"context"
	"fmt"
	"time"
)

// GroupActiveTimelines reads existing board samples only for groups the user can bind.
// Multiple active probes share one strip. The worst observed state wins each bucket.
func (s *ChannelMonitorService) GroupActiveTimelines(ctx context.Context, groups []Group, points int) (map[int64][]ChannelMonitorBoardActiveBucket, error) {
	out := make(map[int64][]ChannelMonitorBoardActiveBucket)
	if len(groups) == 0 {
		return out, nil
	}
	repo, ok := s.repo.(ChannelMonitorBoardRepository)
	if !ok {
		return nil, fmt.Errorf("channel monitor repository does not support status board queries")
	}
	if points < channelMonitorTimelinePointsMin || points > channelMonitorTimelinePointsMax {
		points = DefaultChannelMonitorTimelinePoints
	}
	targets := make([]*ChannelMonitorBoardTarget, 0, len(groups))
	for _, group := range groups {
		targets = append(targets, &ChannelMonitorBoardTarget{Provider: group.Platform, TargetType: ChannelMonitorBoardTargetGroup, TargetID: group.ID})
	}
	monitors, err := repo.ListStatusBoardMonitors(ctx, targets)
	if err != nil {
		return nil, err
	}
	owners := make(map[int64]int64)
	var refs []ChannelMonitorBoardProbeRef
	for _, target := range targets {
		for _, monitor := range monitors[target.Key()] {
			if monitor.MonitorMode != MonitorModeActive || monitor.PrimaryModel == "" {
				continue
			}
			owners[monitor.ID] = target.TargetID
			refs = append(refs, ChannelMonitorBoardProbeRef{MonitorID: monitor.ID, PrimaryModel: monitor.PrimaryModel})
			if out[target.TargetID] == nil {
				line := make([]ChannelMonitorBoardActiveBucket, points)
				for i := range line {
					line[i].Status = MonitorStatusUnknown
				}
				out[target.TargetID] = line
			}
		}
	}
	if len(refs) == 0 {
		return out, nil
	}
	end := time.Now().UTC()
	samples, err := repo.ListStatusBoardActiveSamples(ctx, refs, end.Add(-7*24*time.Hour), end, points)
	if err != nil {
		return nil, err
	}
	severity := map[string]int{MonitorStatusOperational: 1, MonitorStatusDegraded: 2, MonitorStatusFailed: 3, MonitorStatusError: 3}
	for _, sample := range samples {
		if sample == nil || sample.Bucket < 0 || sample.Bucket >= points {
			continue
		}
		id, ok := owners[sample.MonitorID]
		if !ok {
			continue
		}
		point := &out[id][sample.Bucket]
		if point.CheckedAt == nil || severity[sample.Status] > severity[point.Status] ||
			(severity[sample.Status] == severity[point.Status] && sample.CheckedAt.After(*point.CheckedAt)) {
			*point = ChannelMonitorBoardActiveBucket{Status: sample.Status, CheckedAt: &sample.CheckedAt, LatencyMs: sample.LatencyMs}
		}
	}
	return out, nil
}
