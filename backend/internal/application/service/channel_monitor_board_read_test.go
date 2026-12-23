package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type storedBoardStub struct {
	*channelMonitorBoardRepoStub
	saved    map[string]ChannelMonitorBoardCard
	versions map[string]string
}

func (b *storedBoardStub) BoardBindings(context.Context, []int64) (map[int64][]int64, error) {
	return map[int64][]int64{8: {10}}, nil
}
func (b *storedBoardStub) ReadBoardCards(_ context.Context, _ int, revs map[string]string) (map[string]ChannelMonitorBoardCard, error) {
	result := map[string]ChannelMonitorBoardCard{}
	for k, v := range revs {
		if b.versions[k] == v {
			result[k] = b.saved[k]
		}
	}
	return result, nil
}
func (b *storedBoardStub) PublishBoardCards(_ context.Context, _ int, revs map[string]string, cards map[string]ChannelMonitorBoardCard) error {
	for k, v := range cards {
		b.versions[k] = revs[k]
		b.saved[k] = v
	}
	return nil
}

func TestBoardSnapshotColdStartIsolationAndRevocation(t *testing.T) {
	ctx := context.Background()
	a := &ChannelMonitorBoardTarget{TargetType: "channel", TargetID: 8, Provider: "openai", Name: "channel"}
	b := &ChannelMonitorBoardTarget{TargetType: "group", TargetID: 11, Provider: "openai", Name: "group"}
	repo := &storedBoardStub{&channelMonitorBoardRepoStub{targets: []*ChannelMonitorBoardTarget{a, b}, monitors: map[string][]*ChannelMonitorBoardMonitor{
		a.Key(): {{ID: 1, MonitorMode: MonitorModeActive, PrimaryModel: "m"}},
		b.Key(): {{ID: 2, MonitorMode: MonitorModePassive, PrimaryModel: "m"}},
	}}, map[string]ChannelMonitorBoardCard{}, map[string]string{}}
	svc := NewChannelMonitorService(repo, nil)
	svc.SetStatusBoardKeySecret("test")
	svc.SetGroupRepository(boardGroupRepoStub{groups: map[int64]*Group{11: {ID: 11, Platform: "openai", Status: StatusActive}}})
	svc.SetModelSource(boardModelSourceStub{err: errors.New("catalog offline")})
	read := func(scope *ChannelMonitorViewerScope) BoardView {
		v, err := svc.ReadBoard(ctx, 7, 20, scope)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if v := read(nil); v.Pending != 2 || len(v.Items) != 2 || v.Status != "unknown" {
		t.Fatal(v)
	}
	if n, err := svc.refreshBoardCards(ctx, 7, 20); err != nil || n != 1 {
		t.Fatalf("published %d: %v", n, err)
	}
	if v := read(NewChannelMonitorViewerScope([]int64{10})); len(v.Items) != 1 || v.Items[0].State != "ready" || v.Items[0].Key == a.Key() {
		t.Fatal(v)
	}
	if v := read(NewChannelMonitorViewerScope(nil)); len(v.Items) != 0 {
		t.Fatal(v)
	}
	old := time.Now().Add(-time.Hour)
	card := repo.saved[a.Key()]
	card.GeneratedAt = &old
	repo.saved[a.Key()] = card
	if v := read(nil); v.Stale != 1 || v.Pending != 1 || v.Status != "unknown" {
		t.Fatal(v)
	}
	repo.monitors[a.Key()][0].PrimaryModel = "replacement"
	if v := read(nil); v.Pending != 2 {
		t.Fatal(v)
	}
	if len(repo.passiveQueries) != 0 {
		t.Fatal("page reads queried history")
	}
}
