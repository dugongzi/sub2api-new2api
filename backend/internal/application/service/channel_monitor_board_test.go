package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

type channelMonitorBoardRepoStub struct {
	ChannelMonitorRepository
	targets        []*ChannelMonitorBoardTarget
	monitors       map[string][]*ChannelMonitorBoardMonitor
	activeSamples  []*ChannelMonitorBoardActiveSample
	passiveSamples []*ChannelMonitorBoardPassiveSample
	passiveQueries []ChannelMonitorBoardPassiveModels
	targetCalls    int
}

type boardModelSourceStub struct {
	calls         *int
	modelsByGroup map[int64][]string
	err           error
}

func (s boardModelSourceStub) GetAvailableModelsWithError(_ context.Context, groupID *int64, _ string) ([]string, error) {
	if s.calls != nil {
		*s.calls++
	}
	if s.err != nil {
		return nil, s.err
	}
	if groupID == nil {
		return nil, nil
	}
	return append([]string(nil), s.modelsByGroup[*groupID]...), nil
}

type boardGroupRepoStub struct{ groups map[int64]*Group }

func (s boardGroupRepoStub) GetByID(_ context.Context, id int64) (*Group, error) {
	return s.groups[id], nil
}

type boardChannelRepoStub struct {
	ChannelRepository
	channels map[int64]*Channel
	groups   map[int64][]int64
}

func (s boardChannelRepoStub) GetByID(_ context.Context, id int64) (*Channel, error) {
	return s.channels[id], nil
}
func (s boardChannelRepoStub) GetGroupIDs(_ context.Context, id int64) ([]int64, error) {
	return append([]int64(nil), s.groups[id]...), nil
}

func (r *channelMonitorBoardRepoStub) ListStatusBoardTargets(_ context.Context, after *ChannelMonitorBoardCursor, limit int) ([]*ChannelMonitorBoardTarget, error) {
	r.targetCalls++
	start := 0
	if after != nil {
		for start < len(r.targets) {
			t := r.targets[start]
			if t.Provider > after.Provider || (t.Provider == after.Provider && (t.TargetType > after.TargetType || (t.TargetType == after.TargetType && t.TargetID > after.TargetID))) {
				break
			}
			start++
		}
	}
	end := start + limit
	if end > len(r.targets) {
		end = len(r.targets)
	}
	return append([]*ChannelMonitorBoardTarget(nil), r.targets[start:end]...), nil
}

func (r *channelMonitorBoardRepoStub) ListStatusBoardMonitors(_ context.Context, targets []*ChannelMonitorBoardTarget) (map[string][]*ChannelMonitorBoardMonitor, error) {
	out := make(map[string][]*ChannelMonitorBoardMonitor, len(targets))
	for _, target := range targets {
		out[target.Key()] = r.monitors[target.Key()]
	}
	return out, nil
}

func (r *channelMonitorBoardRepoStub) ListStatusBoardActiveSamples(_ context.Context, _ []ChannelMonitorBoardProbeRef, _, _ time.Time, _ int) ([]*ChannelMonitorBoardActiveSample, error) {
	return r.activeSamples, nil
}

func (r *channelMonitorBoardRepoStub) AggregateStatusBoardPassive(_ context.Context, targets []ChannelMonitorBoardPassiveModels, _, _ time.Time, _ int) ([]*ChannelMonitorBoardPassiveSample, error) {
	r.passiveQueries = append(r.passiveQueries, targets...)
	return r.passiveSamples, nil
}

func TestStatusBoardCacheSeparatesModelsTargetsAndWindows(t *testing.T) {
	var cache channelMonitorBoardStatsCache
	repo := &channelMonitorBoardRepoStub{}
	end := time.Now().UTC()
	load := func(id int64, model string, points int, until time.Time) {
		target := ChannelMonitorBoardTarget{Provider: "openai", TargetType: "group", TargetID: id}
		queries := []ChannelMonitorBoardPassiveModels{{Target: target, Models: []string{model}}}
		if _, err := cache.load(context.Background(), repo, queries, until.Add(-7*24*time.Hour), until, points); err != nil {
			t.Fatal(err)
		}
	}
	load(1, "a", 20, end)
	load(1, "a", 20, end)
	load(2, "a", 20, end)
	load(1, "b", 20, end)
	load(1, "a", 60, end)
	load(1, "a", 20, end.Add(channelMonitorBoardStatsTTL))
	if len(repo.passiveQueries) != 5 {
		t.Fatalf("expected 5 independent aggregates, got %d", len(repo.passiveQueries))
	}
}

func TestStreamStatusBoardMergesOnlyExactTargetsAndWeightsRequests(t *testing.T) {
	calls := 0
	group := &ChannelMonitorBoardTarget{Provider: MonitorProviderOpenAI, TargetType: ChannelMonitorBoardTargetGroup, TargetID: 10, Name: "A", RateMin: floatPointer(1), RateMax: floatPointer(1)}
	channel := &ChannelMonitorBoardTarget{Provider: MonitorProviderOpenAI, TargetType: ChannelMonitorBoardTargetChannel, TargetID: 20, Name: "Production"}
	end := time.Now().UTC()
	groupSample := &ChannelMonitorBoardPassiveSample{Target: *group, Bucket: 7, SuccessCount: 99, FailureCount: 1, AvgTTFTMs: boardIntPointer(120), TTFTSumMs: 12000, TTFTCount: 100}
	groupSampleSecondModel := &ChannelMonitorBoardPassiveSample{Target: *group, Bucket: 8, SuccessCount: 0, FailureCount: 1}
	groupRecentSample := &ChannelMonitorBoardPassiveSample{Target: *group, IsRecent: true, SuccessCount: 14, FailureCount: 0, AvgTTFTMs: boardIntPointer(820), TTFTSumMs: 11480, TTFTCount: 14}
	channelSample := &ChannelMonitorBoardPassiveSample{Target: *channel, Bucket: 8, SuccessCount: 1, FailureCount: 0, AvgTTFTMs: boardIntPointer(200), TTFTSumMs: 200, TTFTCount: 1}
	repo := &channelMonitorBoardRepoStub{
		targets: []*ChannelMonitorBoardTarget{channel, group},
		monitors: map[string][]*ChannelMonitorBoardMonitor{
			group.Key(): {
				{ID: 1, Name: "probe", Provider: MonitorProviderOpenAI, MonitorMode: MonitorModeActive, PrimaryModel: "gpt-4.1"},
				{ID: 2, Name: "traffic A", Provider: MonitorProviderOpenAI, MonitorMode: MonitorModePassive, PrimaryModel: "gpt-4.1", ExtraModels: []string{"gpt-4.1-mini", "gpt-4.1"}},
			},
			channel.Key(): {
				{ID: 3, Name: "channel traffic", Provider: MonitorProviderOpenAI, MonitorMode: MonitorModePassive, PrimaryModel: "gpt-4.1"},
			},
		},
		activeSamples:  []*ChannelMonitorBoardActiveSample{{MonitorID: 1, Bucket: 19, Status: MonitorStatusOperational, LatencyMs: boardIntPointer(120), CheckedAt: end.Add(-time.Minute)}},
		passiveSamples: []*ChannelMonitorBoardPassiveSample{groupSample, groupSampleSecondModel, groupRecentSample, channelSample},
	}
	svc := &ChannelMonitorService{
		repo:        repo,
		modelSource: boardModelSourceStub{calls: &calls, modelsByGroup: map[int64][]string{10: {"gpt-4.1", "gpt-4.1-mini"}}},
		groupRepo:   boardGroupRepoStub{groups: map[int64]*Group{10: {ID: 10, Platform: MonitorProviderOpenAI, Status: StatusActive}}},
		channelRepo: boardChannelRepoStub{channels: map[int64]*Channel{20: {ID: 20, Status: StatusActive, ModelPricing: []ChannelModelPricing{{Platform: MonitorProviderOpenAI, Models: []string{"gpt-4.1"}}}}}, groups: map[int64][]int64{20: {10}}},
	}
	frames := make([]ChannelMonitorBoardFrame, 0)
	err := svc.StreamStatusBoard(context.Background(), 7, 20, func(frame ChannelMonitorBoardFrame) error {
		frames = append(frames, frame)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 3 || frames[0].Event != "meta" || frames[1].Event != "cards" || frames[2].Event != "done" {
		t.Fatalf("frames = %#v", frames)
	}
	if calls != 1 {
		t.Fatalf("shared group catalog loaded %d times", calls)
	}
	cards, ok := frames[1].Data.(struct {
		Items []ChannelMonitorBoardCard `json:"items"`
	})
	if !ok {
		t.Fatalf("cards data type = %T", frames[1].Data)
	}
	items := cards.Items
	if len(items) != 2 {
		t.Fatalf("cards = %d, want distinct exact targets", len(items))
	}
	byName := map[string]ChannelMonitorBoardCard{}
	for _, item := range items {
		byName[item.Name] = item
	}
	groupCard := byName[group.Name]
	if len(groupCard.Active) != 1 || len(groupCard.Passive.MonitorIDs) != 1 || groupCard.Active[0].MonitorID != 1 {
		t.Fatalf("group target observations were not joined exactly: %+v", groupCard)
	}
	if groupCard.Passive.SuccessCount != 99 || groupCard.Passive.FailureCount != 2 || groupCard.Passive.SuccessRate == nil || fmt.Sprintf("%.2f", *groupCard.Passive.SuccessRate) != "98.02" {
		t.Fatalf("weighted request success rate = %v, want 98.02", groupCard.Passive.SuccessRate)
	}
	if groupCard.Passive.Status != MonitorStatusDegraded {
		t.Fatalf("passive status = %s, want degraded", groupCard.Passive.Status)
	}
	// 有足够样本的桶正常判定；只有零星失败的桶必须保持 unknown，不能染色成红。
	if got := groupCard.Passive.Timeline[7].Status; got != MonitorStatusOperational {
		t.Fatalf("bucket 7 status = %s, want operational", got)
	}
	if got := groupCard.Passive.Timeline[8].Status; got != MonitorStatusUnknown {
		t.Fatalf("bucket 8 status = %s, want unknown for insufficient samples", got)
	}
	if groupCard.Passive.RecentHealth.Status != MonitorStatusOperational || groupCard.Passive.RecentHealth.SampleCount != 14 {
		t.Fatalf("recent passive health = %+v, want operational with 14 samples", groupCard.Passive.RecentHealth)
	}
	if len(groupCard.Active[0].Timeline) != 20 || groupCard.Active[0].Timeline[0].Status != MonitorStatusUnknown || groupCard.Active[0].Timeline[19].LatencyMs == nil {
		t.Fatalf("active buckets were not padded/assigned: %+v", groupCard.Active[0].Timeline)
	}
	channelCard := byName[channel.Name]
	if channelCard.ActiveConfigured || len(channelCard.Active) != 0 || len(channelCard.Passive.MonitorIDs) != 1 {
		t.Fatalf("channel target was incorrectly merged with group target: %+v", channelCard)
	}
	if len(repo.passiveQueries) != 2 {
		t.Fatalf("passive targets queried = %d, want one batch containing both targets", len(repo.passiveQueries))
	}
	var groupModels []string
	for _, query := range repo.passiveQueries {
		if query.Target.Key() == group.Key() {
			groupModels = query.Models
		}
	}
	if !reflect.DeepEqual(groupModels, []string{"gpt-4.1", "gpt-4.1-mini"}) {
		t.Fatalf("models must be unioned and deduplicated: %#v", groupModels)
	}
}

func TestStreamStatusBoardEmitsTargetPagesBeforeLoadingNextPage(t *testing.T) {
	targets := make([]*ChannelMonitorBoardTarget, 51)
	for i := range targets {
		targets[i] = &ChannelMonitorBoardTarget{Provider: MonitorProviderOpenAI, TargetType: ChannelMonitorBoardTargetGroup, TargetID: int64(i + 1), Name: fmt.Sprintf("group-%02d", i+1)}
	}
	repo := &channelMonitorBoardRepoStub{targets: targets, monitors: map[string][]*ChannelMonitorBoardMonitor{}}
	svc := &ChannelMonitorService{repo: repo}
	var batchSizes []int
	err := svc.StreamStatusBoard(context.Background(), 15, 20, func(frame ChannelMonitorBoardFrame) error {
		if frame.Event == "cards" {
			cards, ok := frame.Data.(struct {
				Items []ChannelMonitorBoardCard `json:"items"`
			})
			if !ok {
				t.Fatalf("cards data type = %T", frame.Data)
			}
			batchSizes = append(batchSizes, len(cards.Items))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// A small first page paints quickly; pages then double up to the batch size.
	if !reflect.DeepEqual(batchSizes, []int{2, 4, 8, 16, 20, 1}) {
		t.Fatalf("streamed batch sizes = %#v, want [2 4 8 16 20 1]", batchSizes)
	}
	if repo.targetCalls != 6 {
		t.Fatalf("target page queries = %d, want 6", repo.targetCalls)
	}
}

func TestStreamStatusBoardStopsAfterEmitterCancellation(t *testing.T) {
	target := &ChannelMonitorBoardTarget{Provider: MonitorProviderOpenAI, TargetType: ChannelMonitorBoardTargetGroup, TargetID: 1, Name: "g"}
	repo := &channelMonitorBoardRepoStub{targets: []*ChannelMonitorBoardTarget{target}, monitors: map[string][]*ChannelMonitorBoardMonitor{}}
	svc := &ChannelMonitorService{repo: repo}
	wantErr := errors.New("client disconnected")
	err := svc.StreamStatusBoard(context.Background(), 7, 20, func(frame ChannelMonitorBoardFrame) error {
		if frame.Event == "cards" {
			return wantErr
		}
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want client disconnect", err)
	}
	if repo.targetCalls != 1 {
		t.Fatalf("target page queries = %d, want no next query after emitter failed", repo.targetCalls)
	}
}

func TestChannelMonitorBoardRecentHealthUsesMinimumSampleFloor(t *testing.T) {
	tests := []struct {
		name       string
		success    int64
		failure    int64
		ttft       *int
		wantStatus string
		wantRate   *float64
	}{
		{name: "no requests is unknown", wantStatus: MonitorStatusUnknown},
		{name: "few successes remain unknown", success: 9, wantStatus: MonitorStatusUnknown, wantRate: boardFloatPointer(100)},
		{name: "recovered after enough requests", success: 14, wantStatus: MonitorStatusOperational, wantRate: boardFloatPointer(100)},
		{name: "ten percent failures are degraded", success: 9, failure: 1, wantStatus: MonitorStatusDegraded, wantRate: boardFloatPointer(90)},
		{name: "below ninety percent is failed", success: 8, failure: 2, wantStatus: MonitorStatusFailed, wantRate: boardFloatPointer(80)},
		{name: "slow recent successes are degraded", success: 10, ttft: boardIntPointer(7000), wantStatus: MonitorStatusDegraded, wantRate: boardFloatPointer(100)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			health := channelMonitorBoardRecentHealth(&ChannelMonitorBoardPassiveSample{
				SuccessCount: test.success, FailureCount: test.failure, AvgTTFTMs: test.ttft,
			})
			if health.Status != test.wantStatus || health.WindowSeconds != 15*60 || health.MinSamples != 10 {
				t.Fatalf("recent health = %+v", health)
			}
			if test.wantRate == nil {
				if health.SuccessRate != nil {
					t.Fatalf("success rate = %v, want nil", *health.SuccessRate)
				}
			} else if health.SuccessRate == nil || *health.SuccessRate != *test.wantRate {
				t.Fatalf("success rate = %v, want %v", health.SuccessRate, *test.wantRate)
			}
		})
	}
}

func boardFloatPointer(value float64) *float64 { return &value }

func TestBoardOverallStatusDoesNotTreatUnknownAsHealthy(t *testing.T) {
	if got := boardOverallStatus([]string{MonitorStatusOperational, MonitorStatusUnknown}); got != MonitorStatusUnknown {
		t.Fatalf("overall with missing history = %s, want unknown", got)
	}
	if got := boardOverallStatus([]string{MonitorStatusOperational, MonitorStatusFailed}); got != MonitorStatusDegraded {
		t.Fatalf("overall with failure = %s, want degraded", got)
	}
	if got := boardOverallStatus([]string{MonitorStatusOperational}); got != MonitorStatusOperational {
		t.Fatalf("overall all healthy = %s, want operational", got)
	}
}

func TestStatusBoardFiltersPassiveModelsByExactTargetPolicy(t *testing.T) {
	groupTarget := &ChannelMonitorBoardTarget{Provider: MonitorProviderOpenAI, TargetType: ChannelMonitorBoardTargetGroup, TargetID: 7, Name: "Selected Group"}
	channelTarget := &ChannelMonitorBoardTarget{Provider: MonitorProviderOpenAI, TargetType: ChannelMonitorBoardTargetChannel, TargetID: 8, Name: "Selected Channel"}
	repo := &channelMonitorBoardRepoStub{
		targets: []*ChannelMonitorBoardTarget{groupTarget, channelTarget},
		monitors: map[string][]*ChannelMonitorBoardMonitor{
			groupTarget.Key():   {{ID: 70, Name: "Group passive", Provider: MonitorProviderOpenAI, MonitorMode: MonitorModePassive, PrimaryModel: "gpt-4.1", ExtraModels: []string{"gpt-not-in-group"}}},
			channelTarget.Key(): {{ID: 80, Name: "Channel passive", Provider: MonitorProviderOpenAI, MonitorMode: MonitorModePassive, PrimaryModel: "gpt-4.1", ExtraModels: []string{"gpt-4.1-mini"}}},
		},
	}
	channel := &Channel{
		ID: 8, Name: "Selected Channel", Status: StatusActive,
		ModelPricing: []ChannelModelPricing{{Platform: MonitorProviderOpenAI, Models: []string{"gpt-4.1", "gpt-4.1-mini"}}},
	}
	svc := &ChannelMonitorService{
		repo: repo,
		modelSource: boardModelSourceStub{modelsByGroup: map[int64][]string{
			7:  {"gpt-4.1", "gpt-group-only"},
			11: {"gpt-4.1", "gpt-4.1-mini", "gpt-channel-only"},
		}},
		groupRepo: boardGroupRepoStub{groups: map[int64]*Group{
			7:  {ID: 7, Platform: MonitorProviderOpenAI, Status: StatusActive},
			11: {ID: 11, Platform: MonitorProviderOpenAI, Status: StatusActive, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"gpt-4.1", "gpt-channel-only"}}},
		}},
		channelRepo: boardChannelRepoStub{channels: map[int64]*Channel{8: channel}, groups: map[int64][]int64{8: {11}}},
	}
	var batches []ChannelMonitorBoardCard
	if err := svc.StreamStatusBoard(context.Background(), 7, 20, func(frame ChannelMonitorBoardFrame) error {
		if frame.Event == channelMonitorBoardEventCards {
			cards, ok := frame.Data.(struct {
				Items []ChannelMonitorBoardCard `json:"items"`
			})
			if !ok {
				t.Fatalf("cards data type = %T", frame.Data)
			}
			batches = append(batches, cards.Items...)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	modelsByTarget := make(map[string][]string)
	for _, batch := range repo.passiveQueries {
		modelsByTarget[batch.Target.Key()] = batch.Models
	}
	if want := []string{"gpt-4.1"}; !reflect.DeepEqual(modelsByTarget[groupTarget.Key()], want) {
		t.Fatalf("group target models = %#v, want only exact group catalog", modelsByTarget[groupTarget.Key()])
	}
	if want := []string{"gpt-4.1"}; !reflect.DeepEqual(modelsByTarget[channelTarget.Key()], want) {
		t.Fatalf("channel target models = %#v, want channel-supported intersection", modelsByTarget[channelTarget.Key()])
	}
}

func TestStatusBoardCatalogFailureStopsBeforePassiveAggregation(t *testing.T) {
	target := &ChannelMonitorBoardTarget{Provider: MonitorProviderOpenAI, TargetType: ChannelMonitorBoardTargetGroup, TargetID: 7}
	repo := &channelMonitorBoardRepoStub{targets: []*ChannelMonitorBoardTarget{target}, monitors: map[string][]*ChannelMonitorBoardMonitor{
		target.Key(): {{MonitorMode: MonitorModePassive, PrimaryModel: "manual", AllModels: true, AllModelsSnapshot: []string{"stale"}}},
	}}
	lookupErr := errors.New("catalog unavailable")
	svc := &ChannelMonitorService{repo: repo, modelSource: boardModelSourceStub{err: lookupErr}, groupRepo: boardGroupRepoStub{groups: map[int64]*Group{7: {ID: 7, Platform: MonitorProviderOpenAI, Status: StatusActive}}}}
	err := svc.StreamStatusBoard(context.Background(), 7, 20, func(ChannelMonitorBoardFrame) error { return nil })
	if !errors.Is(err, lookupErr) || len(repo.passiveQueries) != 0 {
		t.Fatalf("lookup error = %v, passive queries = %+v", err, repo.passiveQueries)
	}
}

func floatPointer(v float64) *float64 { return &v }
func boardIntPointer(v int) *int      { return &v }

func TestGroupActiveTimelines(t *testing.T) {
	now := time.Now()
	repo := &channelMonitorBoardRepoStub{
		monitors: map[string][]*ChannelMonitorBoardMonitor{
			"openai:group:1": {
				{ID: 10, MonitorMode: MonitorModeActive, PrimaryModel: "a"},
				{ID: 11, MonitorMode: MonitorModeActive, PrimaryModel: "b"},
			},
			"openai:group:2": {{ID: 12, MonitorMode: MonitorModePassive, PrimaryModel: "c"}},
			"openai:group:3": {{ID: 13, MonitorMode: MonitorModeActive, PrimaryModel: "d"}},
		},
		activeSamples: []*ChannelMonitorBoardActiveSample{
			{MonitorID: 10, Bucket: 1, Status: MonitorStatusFailed, CheckedAt: now},
			{MonitorID: 11, Bucket: 1, Status: MonitorStatusOperational, CheckedAt: now.Add(time.Minute)},
			{MonitorID: 12, Bucket: 0, Status: MonitorStatusFailed, CheckedAt: now},
			{MonitorID: 13, Bucket: 0, Status: MonitorStatusFailed, CheckedAt: now},
		},
	}
	svc := &ChannelMonitorService{repo: repo}
	got, err := svc.GroupActiveTimelines(context.Background(), []Group{{ID: 1, Platform: "openai"}, {ID: 2, Platform: "openai"}}, 2)
	if err != nil || len(got) != 1 || len(got[1]) != 2 || got[1][0].Status != MonitorStatusUnknown || got[1][1].Status != MonitorStatusFailed || len(repo.passiveQueries) != 0 {
		t.Fatalf("unexpected active timelines: %#v, err=%v", got, err)
	}
}
