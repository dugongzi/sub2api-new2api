//go:build unit

package service

import (
	"context"
	"sync"
	"testing"
)

// --- fetcher 依赖 stub ---

type stubMonitorUsageSource struct {
	usage *UsageInfo
	err   error
	// block 非 nil 时 GetUsageForAccount 阻塞在该 channel 上，用于并发/singleflight 测试。
	block chan struct{}

	mu          sync.Mutex
	calls       int
	lastCtx     context.Context
	lastAccount *Account
}

func (s *stubMonitorUsageSource) GetUsageForAccount(ctx context.Context, account *Account, force ...bool) (*UsageInfo, error) {
	s.mu.Lock()
	s.calls++
	s.lastCtx = ctx
	s.lastAccount = account
	s.mu.Unlock()
	if s.block != nil {
		<-s.block
	}
	return s.usage, s.err
}

func (s *stubMonitorUsageSource) getCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *stubMonitorUsageSource) getLastAccount() *Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastAccount
}

type stubMonitorCNQuotaSource struct {
	result      *CNProviderQuotaProbeResult
	err         error
	calls       int
	lastAccount *Account
}

func (s *stubMonitorCNQuotaSource) QueryUsageForAccount(ctx context.Context, account *Account) (*CNProviderQuotaProbeResult, error) {
	s.calls++
	s.lastAccount = account
	return s.result, s.err
}

type stubMonitorCNBalanceSource struct {
	result      *CNProviderBalanceResult
	err         error
	calls       int
	lastAccount *Account
}

func (s *stubMonitorCNBalanceSource) QueryBalanceForAccount(ctx context.Context, account *Account) (*CNProviderBalanceResult, error) {
	s.calls++
	s.lastAccount = account
	return s.result, s.err
}

type stubMonitorAccountSource struct {
	accounts map[int64]*Account
	err      error
	calls    int
}

func (s *stubMonitorAccountSource) GetByID(ctx context.Context, id int64) (*Account, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	return s.accounts[id], nil
}

func newQuotaFetcherTestSetup(t *testing.T) (*ChannelMonitorQuotaFetcher, *stubMonitorUsageSource, *stubMonitorCNQuotaSource, *stubMonitorCNBalanceSource, *stubMonitorAccountSource) {
	t.Helper()
	usage := &stubMonitorUsageSource{}
	cnQuota := &stubMonitorCNQuotaSource{}
	cnBalance := &stubMonitorCNBalanceSource{}
	accounts := &stubMonitorAccountSource{accounts: make(map[int64]*Account)}
	fetcher := &ChannelMonitorQuotaFetcher{
		usage:            usage,
		cnQuota:          cnQuota,
		cnBalance:        cnBalance,
		accounts:         accounts,
		balanceThreshold: monitorBalanceThreshold(nil),
		cache:            make(map[int64]monitorQuotaCacheEntry),
	}
	return fetcher, usage, cnQuota, cnBalance, accounts
}

// --- 分派 ---
