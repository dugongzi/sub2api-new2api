package repository

import (
	"reflect"
	"testing"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
)

func TestChannelMonitorManagedMetadataRoundTripsWithoutExposingHeaders(t *testing.T) {
	monitor := &service.ChannelMonitor{
		ExtraHeaders:    map[string]string{"X-Custom": "value"},
		ManagedAPIKeyID: 31, ManagedAPIKeyGroupID: 12, ManagedAPIKeyOwnerID: 7,
		AllModels: true, AllModelsSnapshot: []string{"model-a", "model-b"},
	}
	persisted := channelMonitorHeadersForPersistence(monitor)
	for _, key := range []string{service.ChannelMonitorManagedAPIKeyIDMetadataKey, service.ChannelMonitorManagedAPIKeyGroupMetadataKey, service.ChannelMonitorManagedAPIKeyOwnerMetadataKey, service.ChannelMonitorAllModelsMetadataKey, service.ChannelMonitorAllModelsSnapshotMetadataKey} {
		if _, ok := monitor.ExtraHeaders[key]; ok {
			t.Fatalf("internal metadata leaked into input headers: %s", key)
		}
		if _, ok := persisted[key]; !ok {
			t.Fatalf("persisted metadata missing %s", key)
		}
	}
	loaded := entToServiceMonitor(&dbent.ChannelMonitor{ExtraHeaders: persisted})
	if loaded.ManagedAPIKeyID != 31 || loaded.ManagedAPIKeyGroupID != 12 || loaded.ManagedAPIKeyOwnerID != 7 || !loaded.AllModels {
		t.Fatalf("managed metadata did not round-trip: %+v", loaded)
	}
	if !reflect.DeepEqual(loaded.AllModelsSnapshot, []string{"model-a", "model-b"}) {
		t.Fatalf("snapshot = %#v", loaded.AllModelsSnapshot)
	}
	if !reflect.DeepEqual(loaded.ExtraHeaders, map[string]string{"X-Custom": "value"}) {
		t.Fatalf("custom headers = %#v", loaded.ExtraHeaders)
	}
}
