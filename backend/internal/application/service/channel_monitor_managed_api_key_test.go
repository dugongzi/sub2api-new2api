package service

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func TestSameMonitorOrigin(t *testing.T) {
	tests := []struct {
		name, endpoint, origin string
		want                   bool
	}{
		{"same origin", "https://status.example/v1", "https://status.example", true},
		{"default https port", "https://status.example:443/v1", "https://status.example", true},
		{"different host", "https://upstream.example/v1", "https://status.example", false},
		{"different scheme", "http://status.example/v1", "https://status.example", false},
		{"origin path", "https://status.example/v1", "https://status.example/admin", false},
		{"missing origin", "https://status.example/v1", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sameMonitorOrigin(tt.endpoint, tt.origin); got != tt.want {
				t.Fatalf("sameMonitorOrigin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateCreateParamsAllowsManagedKeyInPlaceOfManualKey(t *testing.T) {
	groupID := int64(3)
	params := ChannelMonitorCreateParams{
		Name: "Production", Provider: MonitorProviderAnthropic, MonitorMode: MonitorModeActive,
		ManagedAPIKeyGroupID: &groupID, Endpoint: "https://status.example", PrimaryModel: "claude-sonnet-4-6",
		IntervalSeconds: 60, Enabled: true,
	}
	if err := validateActiveMonitorAPIKey(params); err != nil {
		t.Fatalf("managed key should satisfy active credential validation: %v", err)
	}
	params.ManagedAPIKeyGroupID = nil
	if err := validateActiveMonitorAPIKey(params); err != ErrChannelMonitorMissingAPIKey {
		t.Fatalf("missing manual key error = %v, want %v", err, ErrChannelMonitorMissingAPIKey)
	}
}

type managedKeyGroupRepoStub struct{ group *Group }

func (r managedKeyGroupRepoStub) GetByID(context.Context, int64) (*Group, error) { return r.group, nil }

type managedKeyRepoStub struct {
	ChannelMonitorRepository
	mu       sync.Mutex
	monitors []*ChannelMonitor
}

func (r *managedKeyRepoStub) List(_ context.Context, p ChannelMonitorListParams) ([]*ChannelMonitor, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	start := (p.Page - 1) * p.PageSize
	if start >= len(r.monitors) {
		return []*ChannelMonitor{}, int64(len(r.monitors)), nil
	}
	end := start + p.PageSize
	if end > len(r.monitors) {
		end = len(r.monitors)
	}
	return append([]*ChannelMonitor(nil), r.monitors[start:end]...), int64(len(r.monitors)), nil
}
func (r *managedKeyRepoStub) add(m *ChannelMonitor) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.monitors = append(r.monitors, m)
}

type managedKeyServiceStub struct {
	mu               sync.Mutex
	keys             map[int64]*APIKey
	creates, deletes int
}

func newManagedKeyServiceStub() *managedKeyServiceStub {
	return &managedKeyServiceStub{keys: map[int64]*APIKey{}}
}
func (s *managedKeyServiceStub) GetByID(_ context.Context, id int64) (*APIKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := s.keys[id]
	if key == nil {
		return nil, fmt.Errorf("key missing")
	}
	copy := *key
	return &copy, nil
}
func (s *managedKeyServiceStub) Create(_ context.Context, userID int64, req CreateAPIKeyRequest) (*APIKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.creates++
	id := int64(s.creates)
	groupID := *req.GroupID
	key := &APIKey{ID: id, UserID: userID, Key: fmt.Sprintf("generated-%d", id), Name: req.Name, GroupID: &groupID, Status: StatusActive}
	s.keys[id] = key
	copy := *key
	return &copy, nil
}
func (s *managedKeyServiceStub) Delete(_ context.Context, id, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key := s.keys[id]; key != nil && key.UserID == userID {
		delete(s.keys, id)
		s.deletes++
	}
	return nil
}

func TestManagedChannelMonitorKeyCreatesOnceForConcurrentSameGroup(t *testing.T) {
	repo := &managedKeyRepoStub{}
	keys := newManagedKeyServiceStub()
	svc := NewChannelMonitorService(repo, nil)
	svc.SetGroupRepository(managedKeyGroupRepoStub{&Group{ID: 12, Name: "Production", Platform: MonitorProviderAnthropic, Status: StatusActive}})
	svc.SetManagedAPIKeyService(keys)
	const count = 12
	var wg sync.WaitGroup
	errCh := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			release, err := svc.acquireManagedAPIKeyLock(context.Background(), 7, 12)
			if err != nil {
				errCh <- err
				return
			}
			defer release()
			key, created, err := svc.getOrCreateManagedAPIKey(context.Background(), 7, MonitorProviderAnthropic, "https://status.example/v1", "https://status.example", 12)
			if err != nil {
				errCh <- err
				return
			}
			if created && i != 0 { /* creation order is intentionally nondeterministic */
			}
			repo.add(&ChannelMonitor{ID: int64(i + 1), CreatedBy: 7, ManagedAPIKeyID: key.ID, ManagedAPIKeyGroupID: 12, ManagedAPIKeyOwnerID: 7})
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
	keys.mu.Lock()
	defer keys.mu.Unlock()
	if keys.creates != 1 {
		t.Fatalf("generated keys=%d, want 1", keys.creates)
	}
	if got := keys.keys[1].Name; got != "check-Production" {
		t.Fatalf("key name=%q", got)
	}
}

func TestManagedChannelMonitorKeyCleanupWaitsForLastReference(t *testing.T) {
	repo := &managedKeyRepoStub{monitors: []*ChannelMonitor{{ID: 2, ManagedAPIKeyID: 9}}}
	keys := newManagedKeyServiceStub()
	keys.keys[9] = &APIKey{ID: 9, UserID: 7, Key: "managed"}
	svc := NewChannelMonitorService(repo, nil)
	svc.SetManagedAPIKeyService(keys)
	svc.deleteManagedAPIKeyIfUnreferenced(context.Background(), 9, 7, 1)
	if keys.deletes != 0 {
		t.Fatal("managed key deleted while another monitor references it")
	}
	repo.monitors = nil
	svc.deleteManagedAPIKeyIfUnreferenced(context.Background(), 9, 7, 1)
	if keys.deletes != 1 {
		t.Fatalf("deletes=%d, want 1 after last reference is removed", keys.deletes)
	}
}

func TestNormalizeTrustedMonitorOriginUsesOnlyConfiguredOrigin(t *testing.T) {
	if got := normalizeTrustedMonitorOrigin("https://status.example/admin"); got != "https://status.example" {
		t.Fatalf("normalized trusted origin=%q, want https://status.example", got)
	}
	for _, raw := range []string{"", "//status.example", "javascript://status.example", "https://user@status.example", "https://status.example?query=1"} {
		if got := normalizeTrustedMonitorOrigin(raw); got != "" {
			t.Errorf("normalizeTrustedMonitorOrigin(%q)=%q, want empty", raw, got)
		}
	}
}
