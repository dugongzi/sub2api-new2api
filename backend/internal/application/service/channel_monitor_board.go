package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	channelMonitorBoardEventMeta  = "meta"
	channelMonitorBoardEventCards = "cards"
	channelMonitorBoardEventDone  = "done"
)

// StreamStatusBoard emits a bounded snapshot in target batches. Each batch is
// fully queried and encoded before the next target page is loaded, so a slow
// later batch does not delay cards from the first one.
func (s *ChannelMonitorService) StreamStatusBoard(
	ctx context.Context,
	days, timelinePoints int,
	emit func(ChannelMonitorBoardFrame) error,
) error {
	return s.StreamStatusBoardForViewer(ctx, days, timelinePoints, nil, emit)
}

func (s *ChannelMonitorService) StreamStatusBoardForViewer(
	ctx context.Context,
	days, timelinePoints int,
	scope *ChannelMonitorViewerScope,
	emit func(ChannelMonitorBoardFrame) error,
) error {
	resolver := s.newScopeResolver(scope)
	minSamples := int64(normalizeChannelMonitorPassiveMinSamples(s.viewerPolicy(ctx).PassiveMinSamples))
	repo, ok := s.repo.(ChannelMonitorBoardRepository)
	if !ok {
		return fmt.Errorf("channel monitor repository does not support status board queries")
	}
	if days != 7 && days != 15 && days != 30 {
		return fmt.Errorf("unsupported channel monitor board window: %d days", days)
	}
	if timelinePoints < channelMonitorTimelinePointsMin || timelinePoints > channelMonitorTimelinePointsMax {
		timelinePoints = channelMonitorTimelinePointsFallback
	}
	// A common snapshot boundary allows concurrent viewers to reuse expensive
	// statistics without changing their independently checked visibility/model policy.
	end := time.Now().UTC().Truncate(channelMonitorBoardStatsTTL)
	start := end.Add(-time.Duration(days) * 24 * time.Hour)
	if err := emit(ChannelMonitorBoardFrame{
		Event: channelMonitorBoardEventMeta,
		Data:  ChannelMonitorBoardMeta{Days: days, StartAt: start, EndAt: end, TimelinePoints: timelinePoints},
	}); err != nil {
		return err
	}

	var cursor *ChannelMonitorBoardCursor
	targetCount := 0
	allStatuses := make([]string, 0)
	batchSize := channelMonitorBoardFirstBatchSize
	models := &channelMonitorBoardModelLoader{service: s, groups: make(map[string][]string)}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		targets, err := repo.ListStatusBoardTargets(ctx, cursor, batchSize+1)
		if err != nil {
			return fmt.Errorf("list status board targets: %w", err)
		}
		if len(targets) == 0 {
			break
		}
		hasMore := len(targets) > batchSize
		if hasMore {
			targets = targets[:batchSize]
		}
		// Always advance by the raw page, even if all of its targets are hidden.
		last := targets[len(targets)-1]
		cursor = &ChannelMonitorBoardCursor{Provider: last.Provider, TargetType: last.TargetType, TargetID: last.TargetID}
		if scope != nil {
			visible := make([]*ChannelMonitorBoardTarget, 0, len(targets))
			for _, target := range targets {
				m := &ChannelMonitor{}
				switch target.TargetType {
				case ChannelMonitorBoardTargetGroup:
					m.GroupID = &target.TargetID
				case ChannelMonitorBoardTargetChannel:
					m.ChannelID = &target.TargetID
				default:
					continue
				}
				allowed, err := resolver.visible(ctx, m)
				if err != nil {
					return err
				}
				if allowed {
					visible = append(visible, target)
				}
			}
			targets = visible
		}
		if len(targets) != 0 {
			if err := s.emitStatusBoardBatch(ctx, repo, models, targets, targetCount, start, end, timelinePoints, minSamples, &allStatuses, emit); err != nil {
				return err
			}
			targetCount += len(targets)
		}
		if !hasMore {
			break
		}
		batchSize = min(batchSize*2, channelMonitorBoardBatchSize)
	}
	return emit(ChannelMonitorBoardFrame{
		Event: channelMonitorBoardEventDone,
		Data:  ChannelMonitorBoardDone{TargetCount: targetCount, Status: boardOverallStatus(allStatuses)},
	})
}

func (s *ChannelMonitorService) emitStatusBoardBatch(
	ctx context.Context,
	repo ChannelMonitorBoardRepository,
	modelLoader *channelMonitorBoardModelLoader,
	targets []*ChannelMonitorBoardTarget,
	firstCardIndex int,
	start, end time.Time,
	points int,
	minSamples int64,
	allStatuses *[]string,
	emit func(ChannelMonitorBoardFrame) error,
) error {
	monitorsByTarget, err := repo.ListStatusBoardMonitors(ctx, targets)
	if err != nil {
		return fmt.Errorf("list status board monitors: %w", err)
	}
	cards, err := s.buildBoardCards(ctx, repo, modelLoader, targets, monitorsByTarget, firstCardIndex, start, end, points, minSamples, allStatuses)
	if err != nil {
		return err
	}
	return emit(ChannelMonitorBoardFrame{Event: channelMonitorBoardEventCards, Data: struct {
		Items []ChannelMonitorBoardCard `json:"items"`
	}{Items: cards}})
}

func (s *ChannelMonitorService) buildBoardCards(ctx context.Context, repo ChannelMonitorBoardRepository, modelLoader *channelMonitorBoardModelLoader, targets []*ChannelMonitorBoardTarget, monitorsByTarget map[string][]*ChannelMonitorBoardMonitor, firstCardIndex int, start, end time.Time, points int, minSamples int64, allStatuses *[]string) ([]ChannelMonitorBoardCard, error) {
	activeRefs := make([]ChannelMonitorBoardProbeRef, 0)
	passiveQueries := make([]ChannelMonitorBoardPassiveModels, 0)
	passiveConfigured := make(map[string]bool, len(targets))
	passiveMonitorIDs := make(map[string][]int64, len(targets))
	for _, target := range targets {
		monitors := monitorsByTarget[target.Key()]
		models := make([]string, 0)
		allModels := false
		for _, monitor := range monitors {
			switch monitor.MonitorMode {
			case MonitorModeActive:
				if monitor.PrimaryModel != "" {
					activeRefs = append(activeRefs, ChannelMonitorBoardProbeRef{MonitorID: monitor.ID, PrimaryModel: monitor.PrimaryModel})
				}
			case MonitorModePassive:
				passiveConfigured[target.Key()] = true
				passiveMonitorIDs[target.Key()] = append(passiveMonitorIDs[target.Key()], monitor.ID)
				models = append(models, monitor.PrimaryModel)
				models = append(models, monitor.ExtraModels...)
				allModels = allModels || monitor.AllModels
			}
		}
		if passiveConfigured[target.Key()] {
			available, err := modelLoader.load(ctx, *target)
			if err != nil {
				return nil, fmt.Errorf("load status board target models: %w", err)
			}
			if allModels {
				models = available
			} else {
				allowed := make(map[string]struct{}, len(available))
				for _, model := range available {
					allowed[strings.ToLower(strings.TrimSpace(model))] = struct{}{}
				}
				models = filterBoardModels(models, allowed)
			}
			passiveQueries = append(passiveQueries, ChannelMonitorBoardPassiveModels{Target: *target, Models: models})
		}
	}

	activeSamples, err := repo.ListStatusBoardActiveSamples(ctx, activeRefs, start, end, points)
	if err != nil {
		return nil, fmt.Errorf("query status board active history: %w", err)
	}
	passiveSamples, err := s.boardStatsCache.load(ctx, repo, passiveQueries, start, end, points)
	if err != nil {
		return nil, fmt.Errorf("query status board passive samples: %w", err)
	}

	activeByMonitor := make(map[int64]map[int]*ChannelMonitorBoardActiveSample, len(activeRefs))
	for _, sample := range activeSamples {
		if sample == nil || sample.Bucket < 0 || sample.Bucket >= points {
			continue
		}
		if activeByMonitor[sample.MonitorID] == nil {
			activeByMonitor[sample.MonitorID] = make(map[int]*ChannelMonitorBoardActiveSample)
		}
		activeByMonitor[sample.MonitorID][sample.Bucket] = sample
	}
	passiveByTarget := make(map[string]map[int]*ChannelMonitorBoardPassiveSample, len(targets))
	passiveRecentByTarget := make(map[string]*ChannelMonitorBoardPassiveSample, len(targets))
	for _, sample := range passiveSamples {
		if sample == nil {
			continue
		}
		key := sample.Target.Key()
		if sample.IsRecent {
			passiveRecentByTarget[key] = sample
			continue
		}
		if sample.Bucket < 0 || sample.Bucket >= points {
			continue
		}
		if passiveByTarget[key] == nil {
			passiveByTarget[key] = make(map[int]*ChannelMonitorBoardPassiveSample)
		}
		passiveByTarget[key][sample.Bucket] = sample
	}

	bucketWidth := end.Sub(start) / time.Duration(points)
	cards := make([]ChannelMonitorBoardCard, 0, len(targets))
	for _, target := range targets {
		card := ChannelMonitorBoardCard{
			Key: channelMonitorBoardCardKey(s.boardKeySecret, *target, firstCardIndex+len(cards)+1), Provider: target.Provider, TargetType: target.TargetType,
			Name: target.Name, RateMin: target.RateMin, RateMax: target.RateMax,
			Active: make([]ChannelMonitorBoardProbe, 0),
			Passive: ChannelMonitorBoardPassive{
				Configured: passiveConfigured[target.Key()],
				Status:     MonitorStatusUnknown,
				RecentHealth: ChannelMonitorBoardRecentHealth{
					WindowSeconds: ChannelMonitorBoardRecentWindowSeconds,
					MinSamples:    ChannelMonitorBoardRecentMinSamples,
					Status:        MonitorStatusUnknown,
				},
			},
		}
		for _, monitor := range monitorsByTarget[target.Key()] {
			if monitor.MonitorMode != MonitorModeActive || monitor.PrimaryModel == "" {
				continue
			}
			card.ActiveConfigured = true
			probe := ChannelMonitorBoardProbe{
				MonitorID: monitor.ID, Name: monitor.Name, Model: monitor.PrimaryModel,
				Timeline: make([]ChannelMonitorBoardActiveBucket, points),
			}
			for i := 0; i < points; i++ {
				probe.Timeline[i].Status = MonitorStatusUnknown
				if sample := activeByMonitor[monitor.ID][i]; sample != nil {
					checkedAt := sample.CheckedAt.UTC()
					probe.Timeline[i] = ChannelMonitorBoardActiveBucket{
						Status: sample.Status, LatencyMs: sample.LatencyMs, CheckedAt: &checkedAt,
					}
				}
			}
			if latest := latestActiveStatus(probe.Timeline); latest != "" {
				*allStatuses = append(*allStatuses, latest)
			} else {
				*allStatuses = append(*allStatuses, MonitorStatusUnknown)
			}
			card.Active = append(card.Active, probe)
		}
		if card.Passive.Configured {
			card.Passive.MonitorIDs = passiveMonitorIDs[target.Key()]
			card.Passive.Timeline = make([]ChannelMonitorBoardPassiveBucket, points)
			var successTotal, failureTotal, ttftWeightedSum, ttftCount int64
			for i := 0; i < points; i++ {
				bucket := ChannelMonitorBoardPassiveBucket{Status: MonitorStatusUnknown, BucketStart: start.Add(time.Duration(i) * bucketWidth)}
				if sample := passiveByTarget[target.Key()][i]; sample != nil {
					bucket.SuccessCount = sample.SuccessCount
					bucket.FailureCount = sample.FailureCount
					bucket.AvgTTFTMs = sample.AvgTTFTMs
					if sample.SuccessCount+sample.FailureCount >= minSamples {
						bucket.Status = passiveStatus(passiveSuccessRate(sample.SuccessCount, sample.FailureCount), sample.AvgTTFTMs)
					}
					successTotal += sample.SuccessCount
					failureTotal += sample.FailureCount
					if sample.TTFTCount > 0 {
						ttftWeightedSum += sample.TTFTSumMs
						ttftCount += sample.TTFTCount
					}
				}
				card.Passive.Timeline[i] = bucket
			}
			card.Passive.SuccessCount = successTotal
			card.Passive.FailureCount = failureTotal
			if total := successTotal + failureTotal; total > 0 {
				rate := passiveSuccessRate(successTotal, failureTotal)
				card.Passive.SuccessRate = &rate
				var avgTTFT *int
				if ttftCount > 0 {
					v := int(math.Round(float64(ttftWeightedSum) / float64(ttftCount)))
					avgTTFT = &v
					card.Passive.AvgTTFTMs = avgTTFT
				}
				// 与单监控检测/看板 bucket 一致：样本不足时只暴露成功率，不判状态。
				if total >= minSamples {
					card.Passive.Status = passiveStatus(rate, avgTTFT)
				}
			}
			card.Passive.RecentHealth = channelMonitorBoardRecentHealth(passiveRecentByTarget[target.Key()])
			*allStatuses = append(*allStatuses, card.Passive.RecentHealth.Status)
		} else {
			card.Passive.Timeline = make([]ChannelMonitorBoardPassiveBucket, 0)
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func channelMonitorBoardRecentHealth(sample *ChannelMonitorBoardPassiveSample) ChannelMonitorBoardRecentHealth {
	health := ChannelMonitorBoardRecentHealth{
		WindowSeconds: ChannelMonitorBoardRecentWindowSeconds,
		MinSamples:    ChannelMonitorBoardRecentMinSamples,
		Status:        MonitorStatusUnknown,
	}
	if sample == nil {
		return health
	}
	health.SuccessCount = sample.SuccessCount
	health.FailureCount = sample.FailureCount
	health.SampleCount = sample.SuccessCount + sample.FailureCount
	health.AvgTTFTMs = sample.AvgTTFTMs
	if health.SampleCount > 0 {
		rate := passiveSuccessRate(health.SuccessCount, health.FailureCount)
		health.SuccessRate = &rate
		if health.SampleCount >= health.MinSamples {
			health.Status = passiveStatus(rate, health.AvgTTFTMs)
		}
	}
	return health
}
func filterBoardModels(models []string, allowed map[string]struct{}) []string {
	filtered := make([]string, 0, len(models))
	for _, model := range models {
		if _, ok := allowed[strings.ToLower(strings.TrimSpace(model))]; ok {
			filtered = append(filtered, model)
		}
	}
	return normalizePassiveModels("", filtered)
}

// channelMonitorBoardModelLoader intersects the gateway's group-aware model
// catalog with the exact target's platform/model policy. This prevents a stale
// group configuration or a channel-wide union from contributing samples for a
// model that the requested target does not expose.
type channelMonitorBoardModelLoader struct {
	resolved map[string][]string
	channels map[int64]*Channel
	failures map[string]error
	bindings map[int64][]int64
	loaded   map[int64]*Group
	service  *ChannelMonitorService
	groups   map[string][]string
}

func (l *channelMonitorBoardModelLoader) groupModels(ctx context.Context, id int64, provider string) ([]string, error) {
	key := fmt.Sprintf("%s:%d", provider, id)
	if err := l.failures[key]; err != nil {
		return nil, err
	}
	if models, ok := l.groups[key]; ok {
		return models, nil
	}
	var models []string
	var err error
	if l.loaded != nil {
		group := l.loaded[id]
		if group != nil && group.Status == StatusActive && strings.EqualFold(group.Platform, provider) {
			models, err = l.service.monitorGroupModels(ctx, group)
		}
	} else {
		models, err = l.service.boardGroupModels(ctx, id, provider)
	}
	if err == nil {
		l.groups[key] = models
	} else if l.failures != nil && ctx.Err() == nil {
		l.failures[key] = err
	}
	return models, err
}

func (l *channelMonitorBoardModelLoader) load(ctx context.Context, target ChannelMonitorBoardTarget) ([]string, error) {
	if models, ok := l.resolved[target.Key()]; ok {
		return models, nil
	}
	s := l.service
	if target.TargetType == ChannelMonitorBoardTargetChannel {
		if s.channelRepo == nil {
			return nil, fmt.Errorf("channel repository is unavailable")
		}
		channel := l.channels[target.TargetID]
		var err error
		if l.channels == nil {
			channel, err = s.channelRepo.GetByID(ctx, target.TargetID)
		}
		if err != nil {
			return nil, err
		}
		if channel == nil || channel.Status != StatusActive {
			return []string{}, nil
		}
		supported := make(map[string]struct{})
		for _, model := range channel.SupportedModels() {
			if model.Platform == target.Provider {
				supported[strings.ToLower(strings.TrimSpace(model.Name))] = struct{}{}
			}
		}
		groupIDs := l.bindings[target.TargetID]
		if l.bindings == nil {
			groupIDs, err = s.channelRepo.GetGroupIDs(ctx, target.TargetID)
		}
		if err != nil {
			return nil, err
		}
		var models []string
		for _, id := range groupIDs {
			available, err := l.groupModels(ctx, id, target.Provider)
			if err != nil {
				return nil, err
			}
			models = append(models, available...)
		}
		return filterBoardModels(models, supported), nil
	}
	if target.TargetType != ChannelMonitorBoardTargetGroup {
		return nil, fmt.Errorf("unsupported channel monitor board target")
	}
	return l.groupModels(ctx, target.TargetID, target.Provider)
}

func (s *ChannelMonitorService) boardGroupModels(ctx context.Context, groupID int64, provider string) ([]string, error) {
	if s.groupRepo == nil {
		return nil, fmt.Errorf("group repository is unavailable")
	}
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if group == nil || group.Status != StatusActive || !strings.EqualFold(group.Platform, provider) {
		return []string{}, nil
	}
	return s.monitorGroupModels(ctx, group)
}

func (s *ChannelMonitorService) monitorGroupModels(ctx context.Context, group *Group) ([]string, error) {
	if group.Status != StatusActive {
		return nil, nil
	}
	models, err := s.loadAvailablePassiveModels(ctx, &ChannelMonitor{GroupID: &group.ID, Provider: group.Platform})
	if err != nil {
		return nil, err
	}
	if group.ModelAllowlistEnabled() {
		models = group.ModelAllowlist.FilterForListing(models)
	} else if group.CustomModelsListEnabled() {
		models = (GroupModelAllowlist{Enabled: true, Models: group.ModelsListConfig.Models}).FilterForListing(models)
	}
	return normalizePassiveModels("", models), nil
}

func passiveSuccessRate(success, failure int64) float64 {
	total := success + failure
	if total == 0 {
		return 0
	}
	return float64(success) * 100 / float64(total)
}

func latestActiveStatus(points []ChannelMonitorBoardActiveBucket) string {
	for i := len(points) - 1; i >= 0; i-- {
		if points[i].CheckedAt != nil {
			return points[i].Status
		}
	}
	return ""
}

func boardOverallStatus(statuses []string) string {
	if len(statuses) == 0 {
		return MonitorStatusUnknown
	}
	unknown := false
	for _, status := range statuses {
		switch status {
		case MonitorStatusFailed, MonitorStatusError, MonitorStatusDegraded:
			return MonitorStatusDegraded
		case MonitorStatusUnknown:
			unknown = true
		}
	}
	if unknown {
		return MonitorStatusUnknown
	}
	return MonitorStatusOperational
}
