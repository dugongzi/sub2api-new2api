//go:build unit

package service

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/stretchr/testify/require"
)

type sessionLeaseCacheFake struct {
	SessionLimitCache
	mu       sync.Mutex
	members  map[string]bool
	leases   map[string]string
	released []string
	plain    int
}

func newSessionLeaseCacheFake() *sessionLeaseCacheFake {
	return &sessionLeaseCacheFake{members: map[string]bool{}, leases: map[string]string{}}
}

func (f *sessionLeaseCacheFake) RegisterSession(_ context.Context, accountID int64, session string, _ int, _ time.Duration) (bool, error) {
	session = sessionLeaseFakeKey(accountID, session)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.plain++
	f.members[session] = true
	delete(f.leases, session)
	return true, nil
}

func (f *sessionLeaseCacheFake) RegisterSessionLease(_ context.Context, accountID int64, session string, _ int, _ time.Duration, token string) (bool, bool, error) {
	session = sessionLeaseFakeKey(accountID, session)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.members[session] {
		delete(f.leases, session)
		return true, false, nil
	}
	f.members[session] = true
	f.leases[session] = token
	return true, true, nil
}

func (f *sessionLeaseCacheFake) ReleaseSessionLease(_ context.Context, accountID int64, session, token string) (bool, error) {
	session = sessionLeaseFakeKey(accountID, session)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.leases[session] != token {
		return false, nil
	}
	delete(f.leases, session)
	delete(f.members, session)
	f.released = append(f.released, session)
	return true, nil
}

func sessionLeaseFakeKey(accountID int64, session string) string {
	return strconv.FormatInt(accountID, 10) + ":" + session
}

func sessionLeaseTestAccount(id int64) *Account {
	return &Account{ID: id, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Extra: map[string]any{"max_sessions": 2}}
}

func TestSessionSlotLeaseDisabledByDefaultUsesPlainRegistration(t *testing.T) {
	cache := newSessionLeaseCacheFake()
	svc := &GatewayService{sessionLimitCache: cache, cfg: &config.Config{}}
	leases := NewSessionSlotLeases()
	ctx := WithSessionSlotLeases(context.Background(), leases)

	require.False(t, svc.SessionLimitReleaseOnFailureEnabled())
	require.True(t, svc.checkAndRegisterSession(ctx, sessionLeaseTestAccount(1), "s1"))
	require.Equal(t, 1, cache.plain)
	svc.ReleaseAllSessionSlotLeases(leases)
	require.Empty(t, cache.released)
	require.True(t, cache.members["1:s1"])
}

func TestSessionSlotLeaseReleasesOnlyCreatedRegistrations(t *testing.T) {
	cache := newSessionLeaseCacheFake()
	cfg := &config.Config{}
	cfg.Gateway.SessionLimitReleaseOnFailure = true
	svc := &GatewayService{sessionLimitCache: cache, cfg: cfg}

	first := NewSessionSlotLeases()
	require.True(t, svc.checkAndRegisterSession(WithSessionSlotLeases(context.Background(), first), sessionLeaseTestAccount(1), "s1"))
	second := NewSessionSlotLeases()
	require.True(t, svc.checkAndRegisterSession(WithSessionSlotLeases(context.Background(), second), sessionLeaseTestAccount(1), "s1"))

	svc.ReleaseAllSessionSlotLeases(second)
	svc.ReleaseAllSessionSlotLeases(first)
	require.Empty(t, cache.released, "concurrent registration revoked the creator lease")
	require.True(t, cache.members["1:s1"])

	failing := NewSessionSlotLeases()
	ctx := WithSessionSlotLeases(context.Background(), failing)
	require.True(t, svc.checkAndRegisterSession(ctx, sessionLeaseTestAccount(2), "s2"))
	require.True(t, svc.checkAndRegisterSession(ctx, sessionLeaseTestAccount(3), "s2"))
	svc.ReleaseSessionSlotLease(failing, 2)
	require.Equal(t, []string{"2:s2"}, cache.released)
	svc.ReleaseAllSessionSlotLeases(failing)
	require.Len(t, cache.released, 2)

	served := NewSessionSlotLeases()
	require.True(t, svc.checkAndRegisterSession(WithSessionSlotLeases(context.Background(), served), sessionLeaseTestAccount(4), "s4"))
	served.Forget()
	svc.ReleaseAllSessionSlotLeases(served)
	require.Len(t, cache.released, 2)
	require.True(t, cache.members["4:s4"])
}

func TestSessionSlotLeaseNilSafe(t *testing.T) {
	var leases *SessionSlotLeases
	leases.Forget()
	svc := &GatewayService{}
	svc.ReleaseSessionSlotLease(nil, 1)
	svc.ReleaseAllSessionSlotLeases(nil)
	require.False(t, svc.SessionLimitReleaseOnFailureEnabled())
}

func (f *sessionLeaseCacheFake) UnregisterSession(_ context.Context, accountID int64, session string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.members, sessionLeaseFakeKey(accountID, session))
	return nil
}

func TestSessionSlotLeaseRetryAndCanceledCleanup(t *testing.T) {
	cache := newSessionLeaseCacheFake()
	svc := &GatewayService{sessionLimitCache: cache, cfg: &config.Config{}}
	svc.cfg.Gateway.SessionLimitReleaseOnFailure = true
	leases := svc.StartSessionSlotLeases("s")
	require.NotNil(t, leases)
	first := sessionLeaseTestAccount(1)
	first.Type = AccountTypeSetupToken
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	require.True(t, svc.checkAndRegisterSession(svc.SessionSelectionContext(ctx, leases), first, "s"))
	svc.ReleaseAccountSession(ctx, first, "s")
	require.True(t, cache.members["1:s"], "legacy unregistration must not bypass the lease")

	next := svc.SessionSelectionContext(ctx, leases)
	require.Equal(t, []string{"1:s"}, cache.released)
	require.True(t, svc.checkAndRegisterSession(next, sessionLeaseTestAccount(2), "s"))
	require.True(t, svc.checkAndRegisterSession(next, sessionLeaseTestAccount(3), "other"))
	leases.KeepServed(2)
	cancel()
	svc.ReleaseAllSessionSlotLeases(leases)
	svc.ReleaseAllSessionSlotLeases(leases)
	require.Equal(t, []string{"1:s", "3:other"}, cache.released)
	require.True(t, cache.members["2:s"], "a served session must remain registered")
}

func TestSessionSlotLeaseDisabledKeepsPolicyRejectionCleanup(t *testing.T) {
	cache := newSessionLeaseCacheFake()
	svc := &GatewayService{sessionLimitCache: cache, cfg: &config.Config{}}
	require.Nil(t, svc.StartSessionSlotLeases("s"))
	account := sessionLeaseTestAccount(1)
	require.True(t, svc.checkAndRegisterSession(t.Context(), account, "s"))
	svc.ReleaseAccountSession(t.Context(), account, "s")
	require.Empty(t, cache.members)
}

func TestSessionSlotLeaseSelectionPreservesExclusionsAndConcurrency(t *testing.T) {
	cache := newSessionLeaseCacheFake()
	cfg := &config.Config{RunMode: config.RunModeStandard}
	cfg.Gateway.SessionLimitReleaseOnFailure = true
	accounts := []Account{*sessionLeaseTestAccount(1), *sessionLeaseTestAccount(2)}
	for i := range accounts {
		accounts[i].Status = StatusActive
		accounts[i].Schedulable = true
		accounts[i].Concurrency = 2
		accounts[i].Priority = i + 1
	}
	concurrency := &stubConcurrencyCacheForTest{acquireResult: true}
	svc := &GatewayService{
		cfg: cfg, sessionLimitCache: cache,
		cache:              &stickyGatewayCacheHotpathStub{stickyID: 1},
		accountRepo:        stubOpenAIAccountRepo{accounts: accounts},
		concurrencyService: NewConcurrencyService(concurrency),
	}
	ctx := context.WithValue(t.Context(), ctxkey.ForcePlatform, PlatformAnthropic)
	leases := svc.StartSessionSlotLeases("s")
	defer svc.ReleaseAllSessionSlotLeases(leases)
	first, err := svc.SelectAccountWithLoadAwareness(svc.SessionSelectionContext(ctx, leases), nil, "s", "", nil, "", 0)
	require.NoError(t, err)
	require.True(t, first.Acquired)
	require.Equal(t, int64(1), first.Account.ID)
	first.ReleaseFunc()
	require.True(t, cache.members["1:s"])
	excluded := map[int64]struct{}{1: {}}
	selected, err := svc.SelectAccountWithLoadAwareness(svc.SessionSelectionContext(ctx, leases), nil, "s", "", excluded, "", 0)
	require.NoError(t, err)
	require.True(t, selected.Acquired)
	require.Equal(t, int64(2), selected.Account.ID)
	selected.ReleaseFunc()
	leases.KeepServed(selected.Account.ID)
	svc.ReleaseAllSessionSlotLeases(leases)
	require.True(t, cache.members["2:s"])
	require.False(t, cache.members["1:s"])
	require.Equal(t, []int64{1, 2}, concurrency.releasedAccountIDs)
	require.Equal(t, map[int64]struct{}{1: {}}, excluded)
}
