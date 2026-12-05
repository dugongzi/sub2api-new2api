package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type channelMonitorModelSourceStub struct {
	models []string
	err    error
}

func (s channelMonitorModelSourceStub) GetAvailableModelsWithError(context.Context, *int64, string) ([]string, error) {
	return append([]string(nil), s.models...), s.err
}

func TestLoadAvailablePassiveModelsUsesTargetCatalogAndDeduplicatesPrimary(t *testing.T) {
	groupID := int64(9)
	svc := &ChannelMonitorService{modelSource: channelMonitorModelSourceStub{models: []string{"claude-sonnet-4-6", "claude-haiku-4-5", "Claude-Haiku-4-5"}}}
	models, err := svc.loadAvailablePassiveModels(context.Background(), &ChannelMonitor{GroupID: &groupID, Provider: MonitorProviderAnthropic, PrimaryModel: "claude-sonnet-4-6"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"claude-haiku-4-5"}; !reflect.DeepEqual(models, want) {
		t.Fatalf("models = %#v, want %#v", models, want)
	}
}

func TestExpandAllPassiveModelsKeepsLastKnownModelsOnCatalogError(t *testing.T) {
	svc := &ChannelMonitorService{modelSource: channelMonitorModelSourceStub{err: errors.New("catalog unavailable")}}
	monitor := &ChannelMonitor{AllModels: true, MonitorMode: MonitorModePassive, GroupID: int64Pointer(9), Provider: MonitorProviderAnthropic, PrimaryModel: "primary", ExtraModels: []string{"manual"}, AllModelsSnapshot: []string{"previous"}}
	svc.expandAllPassiveModels(context.Background(), monitor)
	if want := []string{"manual", "previous"}; !reflect.DeepEqual(monitor.ExtraModels, want) {
		t.Fatalf("models after source error = %#v, want %#v", monitor.ExtraModels, want)
	}
}

func TestExpandAllPassiveModelsAcceptsSuccessfullyEmptyCatalog(t *testing.T) {
	svc := &ChannelMonitorService{modelSource: channelMonitorModelSourceStub{models: []string{}}}
	monitor := &ChannelMonitor{AllModels: true, MonitorMode: MonitorModePassive, GroupID: int64Pointer(9), Provider: MonitorProviderAnthropic, PrimaryModel: "primary", ExtraModels: []string{"manual"}, AllModelsSnapshot: []string{"removed"}}
	svc.expandAllPassiveModels(context.Background(), monitor)
	if want := []string{"manual"}; !reflect.DeepEqual(monitor.ExtraModels, want) {
		t.Fatalf("models after empty catalog = %#v, want %#v", monitor.ExtraModels, want)
	}
	if monitor.AllModelsSnapshot == nil || len(monitor.AllModelsSnapshot) != 0 {
		t.Fatalf("empty successful catalog should replace snapshot, got %#v", monitor.AllModelsSnapshot)
	}
}

func int64Pointer(value int64) *int64 { return &value }
