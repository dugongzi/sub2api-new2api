package service

import (
	"context"
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestContentModerationServiceUsesConfiguredWorkersAndStops(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.WorkerCount = 2
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	service := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyContentModerationConfig: string(raw),
		}},
		&contentModerationTestRepo{},
		nil,
		nil,
		nil,
		nil,
		nil,
	)

	service.workerMu.Lock()
	workerCount := len(service.workerCancels)
	service.workerMu.Unlock()
	if workerCount != 2 {
		t.Fatalf("expected 2 configured workers, got %d", workerCount)
	}

	service.Stop()
	service.Stop()
	service.workerMu.Lock()
	workerCount = len(service.workerCancels)
	service.workerMu.Unlock()
	if workerCount != 0 {
		t.Fatalf("expected all workers to stop, got %d", workerCount)
	}
	if !service.stopped.Load() {
		t.Fatal("service did not record stopped lifecycle state")
	}
}

func TestContentModerationServicePrunesRemovedAPIKeyHealth(t *testing.T) {
	service := &ContentModerationService{keyHealth: make(map[string]*contentModerationKeyHealth)}
	service.beginModerationAPIKeyCall("keep")
	service.beginModerationAPIKeyCall("remove")
	service.pruneAPIKeyHealth([]string{"keep"})

	service.keyHealthMu.Lock()
	defer service.keyHealthMu.Unlock()
	if len(service.keyHealth) != 1 || service.keyHealth[moderationAPIKeyHash("keep")] == nil {
		t.Fatalf("unexpected retained key health: %#v", service.keyHealth)
	}
}

func TestContentModerationLazyQueueGrowthAndStop(t *testing.T) {
	s := NewContentModerationService(nil, nil, nil, nil, nil, nil, nil)
	t.Cleanup(s.Stop)
	require.Nil(t, s.asyncQueueOf())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	received := make(chan *contentModerationTask, 1)
	go func() { task, _ := s.dequeueAsyncTask(ctx, 0); received <- task }()
	cfg := &ContentModerationConfig{QueueSize: 130}
	task := &contentModerationTask{}
	accepted, _ := s.enqueueTask(cfg, task)
	require.True(t, accepted)
	require.Same(t, task, <-received)
	require.Equal(t, 64, cap(s.asyncQueueOf()))
	tasks := make([]*contentModerationTask, 130)
	for i := range tasks {
		tasks[i] = &contentModerationTask{}
		accepted, _ := s.enqueueTask(cfg, tasks[i])
		require.True(t, accepted)
	}
	require.Equal(t, 130, cap(s.asyncQueueOf()))
	accepted, _ = s.enqueueTask(cfg, task)
	require.False(t, accepted)
	for _, want := range tasks {
		got, ok := s.dequeueAsyncTask(ctx, time.Second)
		require.True(t, ok)
		require.Same(t, want, got)
	}
	s.Stop()
	accepted, _ = s.enqueueTask(cfg, task)
	require.False(t, accepted)
}
