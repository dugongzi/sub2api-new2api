package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/tlsfingerprint"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

type ollamaUsageTestEncryptor struct{}

func (ollamaUsageTestEncryptor) Encrypt(value string) (string, error) { return "cipher:" + value, nil }
func (ollamaUsageTestEncryptor) Decrypt(value string) (string, error) {
	if !strings.HasPrefix(value, "cipher:") {
		return "", errors.New("authentication failed")
	}
	return strings.TrimPrefix(value, "cipher:"), nil
}

type ollamaUsageSettingsCacheRepo struct {
	*upstreamBillingProbeSettingRepo
	reads     atomic.Int64
	failReads atomic.Bool
}

func (r *ollamaUsageSettingsCacheRepo) GetValue(ctx context.Context, key string) (string, error) {
	r.reads.Add(1)
	if r.failReads.Load() {
		return "", errors.New("settings read failed")
	}
	return r.upstreamBillingProbeSettingRepo.GetValue(ctx, key)
}

type ollamaUsageTestRepo struct {
	*upstreamBillingProbeAccountRepo
	due                 []Account
	beforeSnapshot      func()
	disableAutoAttempts atomic.Int64
	disableAutoCalls    atomic.Int64
	groupResolveCalls   atomic.Int64
	getByIDCalls        atomic.Int64
}

// GetByID counts loads so a test can wait for a caller to reach the point just
// before the singleflight group, instead of guessing with a sleep.
func (r *ollamaUsageTestRepo) GetByID(ctx context.Context, id int64) (*Account, error) {
	r.getByIDCalls.Add(1)
	return r.upstreamBillingProbeAccountRepo.GetByID(ctx, id)
}

func (r *ollamaUsageTestRepo) ListOllamaCloudUsageGroupAccounts(_ context.Context, anchors []*Account) ([]Account, error) {
	r.groupResolveCalls.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	wanted := make(map[string]struct{}, len(anchors))
	for _, anchor := range anchors {
		if fingerprint, ok := ollamaCloudUsageGroupFingerprint(anchor); ok {
			wanted[fingerprint] = struct{}{}
		}
	}
	result := make([]Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		fingerprint, ok := ollamaCloudUsageGroupFingerprint(account)
		if _, match := wanted[fingerprint]; !ok || !match {
			continue
		}
		result = append(result, cloneOllamaUsageTestAccount(*account))
	}
	return result, nil
}

// cloneOllamaUsageTestAccount 深拷贝共享 map，模拟真实仓储每次查询返回全新行：
// 组写在 r.mu 下改成员 map，浅拷贝会让 RunDue 过滤循环无锁读到同一 map 而竞争。
func cloneOllamaUsageTestAccount(account Account) Account {
	account.Credentials = mergeMap(nil, account.Credentials)
	account.Extra = mergeMap(nil, account.Extra)
	return account
}

func (r *ollamaUsageTestRepo) SaveOllamaCloudUsageSession(_ context.Context, expected *Account, ciphertext string, autoRefresh bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	members, err := r.ollamaGroupMembersLocked(expected)
	if err != nil {
		return err
	}
	for _, account := range members {
		account.Extra[OllamaCloudUsageSessionExtraKey] = ciphertext
		account.Extra[OllamaCloudUsageAutoRefreshExtraKey] = autoRefresh
		delete(account.Extra, OllamaCloudUsageSnapshotExtraKey)
	}
	return nil
}

func (r *ollamaUsageTestRepo) DeleteOllamaCloudUsageSession(_ context.Context, expected *Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	members, err := r.ollamaGroupMembersLocked(expected)
	if err != nil {
		return err
	}
	for _, account := range members {
		delete(account.Extra, OllamaCloudUsageSessionExtraKey)
		delete(account.Extra, OllamaCloudUsageAutoRefreshExtraKey)
		delete(account.Extra, OllamaCloudUsageSnapshotExtraKey)
	}
	return nil
}

func (r *ollamaUsageTestRepo) SetOllamaCloudUsageAutoRefresh(_ context.Context, expected *Account, enabled bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	members, err := r.ollamaGroupMembersLocked(expected)
	if err != nil || !r.ollamaExpectedSessionExistsLocked(members, expected) {
		return ErrOllamaCloudUsageIdentityChanged
	}
	for _, account := range members {
		applyOllamaUsageTestManagedExtra(account, expected)
		account.Extra[OllamaCloudUsageAutoRefreshExtraKey] = enabled
	}
	return nil
}

func (r *ollamaUsageTestRepo) UpdateOllamaCloudUsageSnapshot(_ context.Context, expected *Account, snapshot *OllamaCloudUsageSnapshot) error {
	if r.beforeSnapshot != nil {
		r.beforeSnapshot()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	members, err := r.ollamaGroupMembersLocked(expected)
	if err != nil || !r.ollamaExpectedSessionExistsLocked(members, expected) {
		return ErrOllamaCloudUsageIdentityChanged
	}
	for _, account := range members {
		applyOllamaUsageTestManagedExtra(account, expected)
		account.Extra[OllamaCloudUsageSnapshotExtraKey] = snapshot
	}
	return nil
}

func (r *ollamaUsageTestRepo) DisableOllamaCloudUsageAutoRefresh(_ context.Context, expected *Account) error {
	r.disableAutoAttempts.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	members, err := r.ollamaGroupMembersLocked(expected)
	if err != nil || !r.ollamaExpectedSessionExistsLocked(members, expected) {
		return ErrOllamaCloudUsageIdentityChanged
	}
	for _, account := range members {
		applyOllamaUsageTestManagedExtra(account, expected)
		account.Extra[OllamaCloudUsageAutoRefreshExtraKey] = false
		delete(account.Extra, OllamaCloudUsageSnapshotExtraKey)
	}
	r.disableAutoCalls.Add(1)
	return nil
}

func (r *ollamaUsageTestRepo) ollamaGroupMembersLocked(expected *Account) ([]*Account, error) {
	anchor := r.accounts[expected.ID]
	if !sameOllamaUsageTestIdentity(anchor, expected) {
		return nil, ErrOllamaCloudUsageIdentityChanged
	}
	fingerprint, ok := ollamaCloudUsageGroupFingerprint(expected)
	if !ok {
		return nil, ErrOllamaCloudUsageAccountInvalid
	}
	members := make([]*Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		candidate, valid := ollamaCloudUsageGroupFingerprint(account)
		if valid && candidate == fingerprint {
			if account.Extra == nil {
				account.Extra = make(map[string]any)
			}
			members = append(members, account)
		}
	}
	return members, nil
}

func (r *ollamaUsageTestRepo) ollamaExpectedSessionExistsLocked(members []*Account, expected *Account) bool {
	for _, member := range members {
		if member.Extra[OllamaCloudUsageSessionExtraKey] == expected.Extra[OllamaCloudUsageSessionExtraKey] {
			return true
		}
	}
	return false
}

func applyOllamaUsageTestManagedExtra(account, source *Account) {
	for _, key := range []string{OllamaCloudUsageSessionExtraKey, OllamaCloudUsageAutoRefreshExtraKey, OllamaCloudUsageSnapshotExtraKey} {
		delete(account.Extra, key)
		if value, ok := source.Extra[key]; ok {
			account.Extra[key] = value
		}
	}
}

func (r *ollamaUsageTestRepo) ListDueOllamaCloudUsageAccounts(_ context.Context, _ time.Time, _, _ time.Duration, limit int) ([]Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.due) > 0 {
		out := make([]Account, 0, min(limit, len(r.due)))
		for _, account := range r.due[:min(limit, len(r.due))] {
			out = append(out, cloneOllamaUsageTestAccount(account))
		}
		return out, nil
	}
	out := make([]Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		out = append(out, cloneOllamaUsageTestAccount(*account))
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

type ollamaRefreshPreflightIdentityChangeRepo struct {
	*ollamaUsageTestRepo
	getCalls atomic.Int64
}

func (r *ollamaRefreshPreflightIdentityChangeRepo) GetByID(ctx context.Context, id int64) (*Account, error) {
	if r.getCalls.Add(1) == 2 {
		r.mu.Lock()
		r.accounts[id].Credentials["api_key"] = "rotated-before-refresh"
		r.mu.Unlock()
	}
	return r.upstreamBillingProbeAccountRepo.GetByID(ctx, id)
}

type ollamaManagedExtraUpdateRepo struct {
	AccountRepository
	account *Account
	updated *Account
}

func (r *ollamaManagedExtraUpdateRepo) GetByID(_ context.Context, _ int64) (*Account, error) {
	return r.account, nil
}

func (r *ollamaManagedExtraUpdateRepo) Update(_ context.Context, account *Account) error {
	r.updated = account
	return nil
}

func sameOllamaUsageTestIdentity(left, right *Account) bool {
	return left != nil && right != nil && left.Platform == right.Platform && left.Type == right.Type &&
		reflect.DeepEqual(left.Credentials, right.Credentials) && reflect.DeepEqual(left.ProxyID, right.ProxyID)
}

type ollamaUsageHTTPStub struct {
	status         int
	body           []byte
	header         http.Header
	calls          atomic.Int64
	active         atomic.Int64
	maxActive      atomic.Int64
	beforeResponse func(*http.Request)
	lastRequest    *http.Request
	lastProxyURL   string
	mu             sync.Mutex
}

func (s *ollamaUsageHTTPStub) Do(req *http.Request, proxyURL string, _ int64, _ int) (*http.Response, error) {
	s.calls.Add(1)
	active := s.active.Add(1)
	defer s.active.Add(-1)
	for {
		peak := s.maxActive.Load()
		if active <= peak || s.maxActive.CompareAndSwap(peak, active) {
			break
		}
	}
	s.mu.Lock()
	s.lastRequest = req
	s.lastProxyURL = proxyURL
	s.mu.Unlock()
	if s.beforeResponse != nil {
		s.beforeResponse(req)
	}
	status := s.status
	if status == 0 {
		status = http.StatusOK
	}
	header := s.header
	if header == nil {
		header = http.Header{"Content-Type": []string{"text/html; charset=utf-8"}}
	}
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(string(s.body))), Request: req}, nil
}

func (s *ollamaUsageHTTPStub) DoWithTLS(req *http.Request, proxyURL string, accountID int64, concurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return s.Do(req, proxyURL, accountID, concurrency)
}

func ollamaUsageAccount(id int64) *Account {
	return &Account{
		ID: id, Name: fmt.Sprintf("ollama-%d", id), Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://ollama.com", "api_key": fmt.Sprintf("key-%d", id)},
		Extra:       map[string]any{}, Status: StatusActive, Schedulable: true, Concurrency: 1,
	}
}

func newOllamaUsageTestService(t *testing.T, repo *ollamaUsageTestRepo, upstream HTTPUpstream, settingsRepo SettingRepository, fixedKey bool) *OllamaCloudUsageService {
	t.Helper()
	svc := NewOllamaCloudUsageService(repo, upstream, NewSettingService(settingsRepo, nil), ollamaUsageTestEncryptor{}, fixedKey)
	t.Cleanup(svc.Stop)
	return svc
}

func ollamaUsageFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile("testdata/ollama_settings_usage.html")
	require.NoError(t, err)
	return body
}

func TestOllamaCloudUsageSettingsDefaultOffAndValidation(t *testing.T) {
	repo := &upstreamBillingProbeSettingRepo{}
	settingsService := NewSettingService(repo, nil)
	settings, err := settingsService.GetOllamaCloudUsageSettings(context.Background())
	require.NoError(t, err)
	require.False(t, settings.Enabled)
	require.Equal(t, 60, settings.IntervalMinutes)
	require.Equal(t, 1, settings.DebounceMinutes)

	err = settingsService.SetOllamaCloudUsageSettings(context.Background(), &OllamaCloudUsageSettings{Enabled: true, IntervalMinutes: 14, DebounceMinutes: 1})
	require.Error(t, err)
	err = settingsService.SetOllamaCloudUsageSettings(context.Background(), &OllamaCloudUsageSettings{Enabled: true, IntervalMinutes: 90, DebounceMinutes: 61})
	require.Error(t, err)
	// DebounceMinutes=0 (legacy omit) defaults to 1 on write.
	err = settingsService.SetOllamaCloudUsageSettings(context.Background(), &OllamaCloudUsageSettings{Enabled: true, IntervalMinutes: 90, DebounceMinutes: 0})
	require.NoError(t, err)
	settings, err = settingsService.GetOllamaCloudUsageSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, settings.DebounceMinutes)
	err = settingsService.SetOllamaCloudUsageSettings(context.Background(), &OllamaCloudUsageSettings{Enabled: true, IntervalMinutes: 90, DebounceMinutes: 2})
	require.NoError(t, err)
	settings, err = settingsService.GetOllamaCloudUsageSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.Enabled)
	require.Equal(t, 90, settings.IntervalMinutes)
	require.Equal(t, 2, settings.DebounceMinutes)

	// debounce >= interval would make the debounce term unreachable in
	// min(lastUsed+debounce, fetchedAt+maxWait), silently ignoring the operator's
	// setting, so it is rejected rather than accepted and dropped.
	err = settingsService.SetOllamaCloudUsageSettings(context.Background(), &OllamaCloudUsageSettings{Enabled: true, IntervalMinutes: 15, DebounceMinutes: 15})
	require.Error(t, err, "debounce equal to interval must be rejected")
	err = settingsService.SetOllamaCloudUsageSettings(context.Background(), &OllamaCloudUsageSettings{Enabled: true, IntervalMinutes: 15, DebounceMinutes: 60})
	require.Error(t, err, "debounce greater than interval must be rejected")
	err = settingsService.SetOllamaCloudUsageSettings(context.Background(), &OllamaCloudUsageSettings{Enabled: true, IntervalMinutes: 16, DebounceMinutes: 15})
	require.NoError(t, err, "debounce below interval stays valid")

	// Legacy JSON without debounce_minutes defaults to 1.
	repo.values[SettingKeyOllamaCloudUsageSettings] = `{"enabled":true,"interval_minutes":45}`
	settings, err = settingsService.GetOllamaCloudUsageSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, 45, settings.IntervalMinutes)
	require.Equal(t, 1, settings.DebounceMinutes)
}

func TestOllamaCloudUsageRunnerSettingsCacheBoundsDisabledReadsAndReturnsCopies(t *testing.T) {
	repo := &ollamaUsageSettingsCacheRepo{upstreamBillingProbeSettingRepo: &upstreamBillingProbeSettingRepo{}}
	svc := NewOllamaCloudUsageService(nil, nil, NewSettingService(repo, nil), nil, false)
	t.Cleanup(svc.Stop)
	now := time.Date(2026, time.July, 23, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	settings, err := svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.False(t, settings.Enabled)
	require.Equal(t, int64(1), repo.reads.Load())
	settings.Enabled = true
	settings.IntervalMinutes = 999

	cached, err := svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.False(t, cached.Enabled, "callers must receive a cache copy")
	require.Equal(t, ollamaCloudUsageDefaultIntervalMinutes, cached.IntervalMinutes)
	now = now.Add(ollamaCloudUsageDisabledSettingsTTL - time.Second)
	_, err = svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(1), repo.reads.Load(), "disabled runner must not query settings every minute")

	now = now.Add(time.Second)
	_, err = svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(2), repo.reads.Load())

	_, err = svc.GetSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(3), repo.reads.Load(), "public settings reads must bypass the runner cache")
}

func TestOllamaCloudUsageUpdateSettingsRefreshesEnabledRunnerCacheImmediately(t *testing.T) {
	repo := &ollamaUsageSettingsCacheRepo{upstreamBillingProbeSettingRepo: &upstreamBillingProbeSettingRepo{}}
	svc := NewOllamaCloudUsageService(nil, nil, NewSettingService(repo, nil), nil, false)
	t.Cleanup(svc.Stop)
	now := time.Date(2026, time.July, 23, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	_, err := svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(1), repo.reads.Load())
	require.NoError(t, svc.UpdateSettings(context.Background(), &OllamaCloudUsageSettings{
		Enabled: true, IntervalMinutes: 90,
	}))

	settings, err := svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.Enabled)
	require.Equal(t, 90, settings.IntervalMinutes)
	require.Equal(t, int64(1), repo.reads.Load(), "local update must replace the cache without another read")
	now = now.Add(ollamaCloudUsageEnabledSettingsTTL - time.Second)
	_, err = svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(1), repo.reads.Load())

	now = now.Add(time.Second)
	settings, err = svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.Enabled)
	require.Equal(t, int64(2), repo.reads.Load(), "enabled instances retain one-minute cross-instance convergence")
}

func TestOllamaCloudUsageRunnerSettingsReadErrorDoesNotExtendExpiredCache(t *testing.T) {
	repo := &ollamaUsageSettingsCacheRepo{upstreamBillingProbeSettingRepo: &upstreamBillingProbeSettingRepo{}}
	svc := NewOllamaCloudUsageService(nil, nil, NewSettingService(repo, nil), nil, false)
	t.Cleanup(svc.Stop)
	now := time.Date(2026, time.July, 23, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	_, err := svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	now = now.Add(ollamaCloudUsageDisabledSettingsTTL)
	repo.failReads.Store(true)
	_, err = svc.getRunnerSettings(context.Background())
	require.ErrorContains(t, err, "settings read failed")
	require.Equal(t, int64(2), repo.reads.Load())

	repo.failReads.Store(false)
	_, err = svc.getRunnerSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(3), repo.reads.Load(), "a failed refresh must not renew the expired cache")
}

func TestIsOllamaCloudUsageAccountStrictOfficialHost(t *testing.T) {
	tests := []struct {
		baseURL  string
		platform string
		want     bool
	}{
		{"https://ollama.com", PlatformOpenAI, true},
		{"HTTPS://OLLAMA.COM", PlatformAnthropic, true},
		{"https://www.OLLAMA.com:443/v1", PlatformOpenAI, true},
		{"https://ollama.com:443", PlatformOpenAI, true},
		{"https://ollama.com/", PlatformAnthropic, false},
		{"https://ollama.com/v1/", PlatformOpenAI, false},
		{"http://ollama.com", PlatformOpenAI, false},
		{"https://ollama.com.evil.test", PlatformOpenAI, false},
		{"https://ollama.com:444", PlatformOpenAI, false},
		{"https://user@ollama.com", PlatformOpenAI, false},
		{"https://ollama.com/v2", PlatformOpenAI, false},
		{"https://ollama.com?next=https://evil.test", PlatformOpenAI, false},
		{"https://ollama.com#usage", PlatformOpenAI, false},
	}
	for _, test := range tests {
		t.Run(test.baseURL+test.platform, func(t *testing.T) {
			account := ollamaUsageAccount(1)
			account.Platform = test.platform
			account.Credentials["base_url"] = test.baseURL
			require.Equal(t, test.want, IsOllamaCloudUsageAccount(account))
		})
	}
}

// OllamaCloudUsageState.EligibleReason：三种不合格各自返回对应原因码，合格时
// 原因为空；与 IsOllamaCloudUsageAccount 判定保持一致。
func TestOllamaCloudUsageStateEligibleReason(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(account *Account)
		// eligible 期望值；reason 为 "" 时断言合格且原因码为空。
		reason string
	}{
		{
			name:   "platform 不在白名单",
			mutate: func(account *Account) { account.Platform = PlatformGemini },
			reason: "platform_not_eligible",
		},
		{
			name:   "oauth 类型",
			mutate: func(account *Account) { account.Type = AccountTypeOAuth },
			reason: "wrong_account_type",
		},
		{
			name:   "反代 base_url",
			mutate: func(account *Account) { account.Credentials["base_url"] = "https://ollama.example.test" },
			reason: "unsupported_base_url",
		},
		{
			name: "platform=ollama_cloud + 官方 host 合格",
			mutate: func(account *Account) {
				account.Platform = PlatformOllamaCloud
				account.Extra[OllamaCloudUsageSessionExtraKey] = "cipher:wos-session=secret"
			},
			reason: "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			account := ollamaUsageAccount(1)
			account.Platform = PlatformOllamaCloud
			test.mutate(account)

			state := OllamaCloudUsageStateFromAccount(account)
			require.Equal(t, state.EligibleReason == "", state.Eligible)
			require.Equal(t, test.reason, state.EligibleReason)
			require.Equal(t, test.reason == "", IsOllamaCloudUsageAccount(account))
			if test.reason == "" {
				require.True(t, state.Configured)
			}
		})
	}

	// nil 账号保持既有行为：空 state、不合格、无原因码。
	state := OllamaCloudUsageStateFromAccount(nil)
	require.False(t, state.Eligible)
	require.Empty(t, state.EligibleReason)
}

// OllamaCloudUsageState 的双额度字段（D7）：mode 由 GetOllamaCloudAccountMode
// 解析（缺省/不认识 → legacy，非 ollama_cloud 平台留空），monthly_credit_usd
// 缺失或非法时为 nil（无该字段语义，不报错不填假值）。
func TestOllamaCloudUsageStateModeAndMonthlyCredit(t *testing.T) {
	tests := []struct {
		name              string
		credentials       map[string]any
		wantMode          string
		wantMonthlyCredit *float64
	}{
		{
			name:        "未设置 account_mode 默认 legacy，无月度信用池",
			credentials: map[string]any{},
			wantMode:    AccountModeOllamaLegacy,
		},
		{
			name:        "显式 legacy",
			credentials: map[string]any{"account_mode": AccountModeOllamaLegacy},
			wantMode:    AccountModeOllamaLegacy,
		},
		{
			name:              "credits + 月度信用池 60（JSONB 数字为 float64）",
			credentials:       map[string]any{"account_mode": AccountModeOllamaCredits, "monthly_credit_usd": float64(60)},
			wantMode:          AccountModeOllamaCredits,
			wantMonthlyCredit: float64Ptr(60),
		},
		{
			name:              "月度信用池手写字符串也可解析",
			credentials:       map[string]any{"account_mode": AccountModeOllamaCredits, "monthly_credit_usd": "300"},
			wantMode:          AccountModeOllamaCredits,
			wantMonthlyCredit: float64Ptr(300),
		},
		{
			name:        "credits 但信用池缺失 → 只透出 mode",
			credentials: map[string]any{"account_mode": AccountModeOllamaCredits},
			wantMode:    AccountModeOllamaCredits,
		},
		{
			name:        "信用池为 0 / 负数 / 垃圾值 → 视为无该字段",
			credentials: map[string]any{"account_mode": AccountModeOllamaCredits, "monthly_credit_usd": float64(0)},
			wantMode:    AccountModeOllamaCredits,
		},
		{
			// strconv.ParseFloat 接受 "Inf"/"NaN"：非有限值进 DTO 会让 JSON 序列化失败，
			// 账号列表接口整页返回空响应体。
			name:        "信用池为 Inf 字符串 → 视为无该字段",
			credentials: map[string]any{"account_mode": AccountModeOllamaCredits, "monthly_credit_usd": "Inf"},
			wantMode:    AccountModeOllamaCredits,
		},
		{
			name:        "信用池为 NaN 字符串 → 视为无该字段",
			credentials: map[string]any{"account_mode": AccountModeOllamaCredits, "monthly_credit_usd": "NaN"},
			wantMode:    AccountModeOllamaCredits,
		},
		{
			name:        "不认识的 mode 值保守回落 legacy",
			credentials: map[string]any{"account_mode": "ollama_turbo"},
			wantMode:    AccountModeOllamaLegacy,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			account := ollamaUsageAccount(1)
			account.Platform = PlatformOllamaCloud
			account.Credentials = map[string]any{"base_url": "https://ollama.com", "api_key": "key-1"}
			for key, value := range test.credentials {
				account.Credentials[key] = value
			}

			state := OllamaCloudUsageStateFromAccount(account)
			require.True(t, state.Eligible)
			require.Equal(t, test.wantMode, state.Mode)
			if test.wantMonthlyCredit == nil {
				require.Nil(t, state.MonthlyCreditUSD)
			} else {
				require.NotNil(t, state.MonthlyCreditUSD)
				require.InDelta(t, *test.wantMonthlyCredit, *state.MonthlyCreditUSD, 1e-9)
			}
		})
	}

	// 非 ollama_cloud 平台（legacy 宿主平台）mode 留空，JSON 随 omitempty 缺省。
	hostAccount := ollamaUsageAccount(2)
	hostAccount.Credentials["account_mode"] = AccountModeOllamaCredits
	hostState := OllamaCloudUsageStateFromAccount(hostAccount)
	require.Empty(t, hostState.Mode)

	payload, err := json.Marshal(hostState)
	require.NoError(t, err)
	require.NotContains(t, string(payload), `"mode"`)

	// credits 账号的 JSON 形状：mode + monthly_credit_usd 均按 tag 透出。
	creditsAccount := ollamaUsageAccount(3)
	creditsAccount.Platform = PlatformOllamaCloud
	creditsAccount.Credentials["account_mode"] = AccountModeOllamaCredits
	creditsAccount.Credentials["monthly_credit_usd"] = float64(60)
	creditsState := OllamaCloudUsageStateFromAccount(creditsAccount)
	payload, err = json.Marshal(creditsState)
	require.NoError(t, err)
	require.Contains(t, string(payload), `"mode":"ollama_credits"`)
	require.Contains(t, string(payload), `"monthly_credit_usd":60`)
}

// 错误文案由平台白名单派生（D2）：platform 化后必须包含 ollama_cloud，不再
// 残留「OpenAI or Anthropic」旧文案；错误码是对外契约，保持不变。
func TestOllamaCloudUsageAccountInvalidMessageDerivedFromWhitelist(t *testing.T) {
	message := ErrOllamaCloudUsageAccountInvalid.Error()
	require.Contains(t, message, "OLLAMA_CLOUD_USAGE_ACCOUNT_INVALID")
	require.Contains(t, message, "ollama_cloud")
	for _, platform := range OllamaCloudUsagePlatforms {
		require.Contains(t, message, platform)
	}
	require.NotContains(t, message, "OpenAI or Anthropic")
}

func TestNormalizeOllamaCloudUsageCookieAllowlist(t *testing.T) {
	normalized, err := normalizeOllamaCloudUsageCookie(" tracking=discard ; wos-session=secret ; __Secure-authjs.session-token.0=part-a ; device=discard ")
	require.NoError(t, err)
	require.Equal(t, "wos-session=secret; __Secure-authjs.session-token.0=part-a", normalized)

	normalized, err = normalizeOllamaCloudUsageCookie(" \t\r\nwos-session=secret; tracking=discard\r\n\t ")
	require.NoError(t, err)
	require.Equal(t, "wos-session=secret", normalized)

	_, err = normalizeOllamaCloudUsageCookie("wos-session=secret\r\nHost: evil.test")
	require.ErrorContains(t, err, "invalid header")

	for _, allowed := range []string{
		"wos-session", "__Secure-session", "session", "ollama_session", "__Host-ollama_session",
		"next-auth.session-token", "next-auth.session-token.0", "__Secure-next-auth.session-token.12",
		"authjs.session-token", "__Secure-authjs.session-token.1",
	} {
		normalized, err := normalizeOllamaCloudUsageCookie(allowed + "=value")
		require.NoError(t, err, allowed)
		require.Equal(t, allowed+"=value", normalized)
	}

	for _, invalid := range []string{
		"", "Domain=ollama.com; wos-session=x", "wos-session=x; Path=/",
		"wos-session=x; wos-session=y", "Secure", "tracking=only", "__session=arbitrary",
		"authjs.session-token.bad=not-a-shard", "Authjs.session-token=wrong-case",
	} {
		_, err := normalizeOllamaCloudUsageCookie(invalid)
		require.Error(t, err, invalid)
	}
	_, err = normalizeOllamaCloudUsageCookie("wos-session=" + strings.Repeat("x", ollamaCloudUsageMaxSessionBytes))
	require.ErrorContains(t, err, "too large")
}

func TestParseOllamaCloudUsageHTMLFixture(t *testing.T) {
	data, err := parseOllamaCloudUsageHTML(ollamaUsageFixture(t))
	require.NoError(t, err)
	require.Equal(t, "max", data.Plan)
	require.NotNil(t, data.FiveHour)
	require.Equal(t, 5.6, data.FiveHour.UsedPercent)
	require.NotNil(t, data.FiveHour.ResetAt)
	require.Equal(t, time.Date(2026, time.July, 23, 3, 0, 0, 0, time.UTC), *data.FiveHour.ResetAt)
	require.NotNil(t, data.SevenDay)
	require.Equal(t, 14.2, data.SevenDay.UsedPercent)
	require.NotNil(t, data.SevenDay.ResetAt)
	require.Equal(t, time.Date(2026, time.July, 29, 0, 0, 0, 0, time.UTC), *data.SevenDay.ResetAt)
	require.Equal(t, "$0", data.Balance)
	require.Equal(t, []OllamaCloudUsageModel{
		{Model: "gpt-oss:120b-cloud", Window: OllamaCloudUsageModelWindowFiveHour, Requests: 2},
		{Model: "qwen3-coder:480b-cloud", Window: OllamaCloudUsageModelWindowFiveHour, Requests: 3},
		{Model: "gpt-oss:120b-cloud", Window: OllamaCloudUsageModelWindowSevenDay, Requests: 12},
		{Model: "qwen3-coder:480b-cloud", Window: OllamaCloudUsageModelWindowSevenDay, Requests: 13},
	}, data.Models)

	_, err = parseOllamaCloudUsageHTML([]byte(`<html><body><main>Sign in to Ollama</main></body></html>`))
	require.ErrorIs(t, err, errOllamaCloudUsageUnauthorizedHTML)
	_, err = parseOllamaCloudUsageHTML([]byte(`<html><body><p>5 hour usage 42% used</p><form>Sign in to Ollama</form></body></html>`))
	require.ErrorIs(t, err, errOllamaCloudUsageUnauthorizedHTML)
	_, err = parseOllamaCloudUsageHTML([]byte(`<html><body><main>unrelated settings</main></body></html>`))
	require.Error(t, err)
}

func TestParseOllamaCloudUsageHTMLMissingOptionalFieldsAndCSSWidthFallback(t *testing.T) {
	data, err := parseOllamaCloudUsageHTML([]byte(`
		<section>
			<p>5 hour usage</p>
			<div data-usage-track>
				<div data-usage-segment style="width: 23.5%"><span data-model="model-a" data-requests="1,234"></span></div>
				<div data-usage-segment data-model="model-a" data-requests="9,999" style="width: 0%"></div>
			</div>
		</section>`))
	require.NoError(t, err)
	require.Equal(t, 23.5, data.FiveHour.UsedPercent)
	require.Nil(t, data.FiveHour.ResetAt)
	require.Empty(t, data.Plan)
	require.Nil(t, data.SevenDay)
	require.Empty(t, data.Balance)
	require.Equal(t, []OllamaCloudUsageModel{{
		Model: "model-a", Window: OllamaCloudUsageModelWindowFiveHour, Requests: 1234,
	}}, data.Models)
}

func TestParseOllamaCloudUsageHTMLResetElementVariants(t *testing.T) {
	const want = "2026-07-23T03:00:00Z"
	for name, element := range map[string]string{
		"time datetime":  `<time datetime="` + want + `">2 hours.</time>`,
		"custom element": `<local-time data-time="` + want + `">2 hours.</local-time>`,
		"class token":    `<span class="text-xs local-time tabular-nums" data-time="` + want + `">2 hours.</span>`,
	} {
		t.Run(name, func(t *testing.T) {
			data, err := parseOllamaCloudUsageHTML([]byte(
				`<div><div><span>Session usage</span><span>1% used</span></div><div>Resets in ` + element + `</div></div>`,
			))
			require.NoError(t, err)
			require.NotNil(t, data.FiveHour)
			require.NotNil(t, data.FiveHour.ResetAt)
			require.Equal(t, want, data.FiveHour.ResetAt.Format(time.RFC3339))
		})
	}
}

func TestParseOllamaCloudUsageHTMLPlanAndBalanceFallbacks(t *testing.T) {
	data, err := parseOllamaCloudUsageHTML([]byte(`
		<section>
			<h2><span>Cloud usage</span><span>max</span></h2>
			<div><span>Plan</span><span>Pro</span></div>
			<p>Credits currently available: USD $9.50</p>
		</section>`))
	require.NoError(t, err)
	require.Equal(t, "max", data.Plan)
	require.Equal(t, "USD$9.50", data.Balance)

	data, err = parseOllamaCloudUsageHTML([]byte(`<div><span>Subscription</span><span>Pro</span></div>`))
	require.NoError(t, err)
	require.Equal(t, "Pro", data.Plan)
}

func TestOllamaLabelIndexUsesBoundedLinearTextCollection(t *testing.T) {
	var page strings.Builder
	_, err := page.WriteString(`<html><body><main>`)
	require.NoError(t, err)
	for index := 0; index < 2_000; index++ {
		_, err = fmt.Fprintf(&page, `<div><span>unrelated setting %d</span><span>%s</span></div>`, index, strings.Repeat("x", 32))
		require.NoError(t, err)
	}
	_, err = page.WriteString(`<section><div><span><strong>5 hour usage</strong></span><span>42% used</span></div></section>`)
	require.NoError(t, err)
	_, err = page.WriteString(`</main></body></html>`)
	require.NoError(t, err)
	doc, err := html.Parse(strings.NewReader(page.String()))
	require.NoError(t, err)

	labels := buildOllamaLabelIndex(doc)
	label := labels.find(ollamaFiveHourUsageAliases)

	require.NotNil(t, label)
	require.Equal(t, "span", label.Data)
	require.Equal(t, "5 hour usage", normalizedNodeText(label))
	require.Greater(t, len(labels.candidates), 4_000)
	for _, candidate := range labels.candidates {
		if !candidate.overflow {
			require.LessOrEqual(t, len(candidate.text), ollamaLabelTextMaxBytes)
		}
	}
}

func BenchmarkFindLabelElementBoundedLinear(b *testing.B) {
	var page strings.Builder
	if _, err := page.WriteString(`<html><body><main>`); err != nil {
		b.Fatal(err)
	}
	for index := 0; index < 4_000; index++ {
		if _, err := fmt.Fprintf(&page, `<div><span>setting %d</span><span>value %d</span></div>`, index, index); err != nil {
			b.Fatal(err)
		}
	}
	if _, err := page.WriteString(`<div><span>7 day usage</span><span>14.2% used</span></div></main></body></html>`); err != nil {
		b.Fatal(err)
	}
	doc, err := html.Parse(strings.NewReader(page.String()))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if label := findLabelElement(doc, ollamaSevenDayUsageAliases); label == nil {
			b.Fatal("usage label not found")
		}
	}
}

func TestDecodeOllamaCloudUsageSnapshotKeepsLegacyScheduleCompatible(t *testing.T) {
	nextRefresh := time.Date(2026, time.July, 23, 16, 0, 0, 123456789, time.UTC)
	snapshot := decodeOllamaCloudUsageSnapshot(map[string]any{
		OllamaCloudUsageSnapshotExtraKey: map[string]any{
			"status":          OllamaCloudUsageStatusOK,
			"last_attempt_at": nextRefresh.Add(-time.Hour).Format(time.RFC3339Nano),
			"next_refresh_at": nextRefresh.Format(time.RFC3339Nano),
		},
	})

	require.NotNil(t, snapshot)
	require.Equal(t, nextRefresh, snapshot.NextRefreshAt)
	require.Zero(t, snapshot.NextRefreshUnix)
}

func TestOllamaCloudUsageManagedExtraCannotBeImported(t *testing.T) {
	remoteExtra := map[string]any{
		OllamaCloudUsageSessionExtraKey:     "remote-ciphertext",
		OllamaCloudUsageAutoRefreshExtraKey: true,
		OllamaCloudUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
	}
	created, err := buildAccountForCreate(&CreateAccountInput{
		Name: "ollama", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://ollama.com", "api_key": "key"},
		Concurrency: 1,
	}, mergeMap(nil, remoteExtra))
	require.NoError(t, err)
	require.NotContains(t, created.Extra, OllamaCloudUsageSessionExtraKey)
	require.NotContains(t, created.Extra, OllamaCloudUsageAutoRefreshExtraKey)
	require.NotContains(t, created.Extra, OllamaCloudUsageSnapshotExtraKey)

	existing := ollamaUsageAccount(6)
	existing.Extra = map[string]any{
		OllamaCloudUsageSessionExtraKey:     "local-ciphertext",
		OllamaCloudUsageAutoRefreshExtraKey: false,
		OllamaCloudUsageSnapshotExtraKey:    map[string]any{"status": OllamaCloudUsageStatusOK},
	}
	targetExtra := mergeMap(existing.Extra, remoteExtra)
	reconcileCRSUpstreamBillingProbeExtra(existing, existing.Platform, existing.Type, mergeMap(existing.Credentials, nil), targetExtra)
	require.Equal(t, "local-ciphertext", targetExtra[OllamaCloudUsageSessionExtraKey])
	require.Equal(t, false, targetExtra[OllamaCloudUsageAutoRefreshExtraKey])
	require.Equal(t, map[string]any{"status": OllamaCloudUsageStatusOK}, targetExtra[OllamaCloudUsageSnapshotExtraKey])

	changedCredentials := mergeMap(existing.Credentials, map[string]any{"api_key": "rotated"})
	targetExtra = mergeMap(existing.Extra, remoteExtra)
	reconcileCRSUpstreamBillingProbeExtra(existing, existing.Platform, existing.Type, changedCredentials, targetExtra)
	require.NotContains(t, targetExtra, OllamaCloudUsageSessionExtraKey)
	require.NotContains(t, targetExtra, OllamaCloudUsageAutoRefreshExtraKey)
	require.NotContains(t, targetExtra, OllamaCloudUsageSnapshotExtraKey)
}

func TestAccountServiceUpdateStripsOllamaManagedExtra(t *testing.T) {
	account := ollamaUsageAccount(61)
	account.Extra = map[string]any{
		OllamaCloudUsageSessionExtraKey:     "local-ciphertext",
		OllamaCloudUsageAutoRefreshExtraKey: true,
		OllamaCloudUsageSnapshotExtraKey:    map[string]any{"status": OllamaCloudUsageStatusOK},
	}
	repo := &ollamaManagedExtraUpdateRepo{account: account}
	svc := NewAccountService(repo, nil, nil)
	requestedExtra := map[string]any{
		"note":                              "preserved",
		OllamaCloudUsageSessionExtraKey:     "forged-ciphertext",
		OllamaCloudUsageAutoRefreshExtraKey: nil,
		OllamaCloudUsageSnapshotExtraKey:    nil,
	}

	_, err := svc.Update(context.Background(), account.ID, UpdateAccountRequest{Extra: &requestedExtra})
	require.NoError(t, err)
	require.Equal(t, "preserved", repo.updated.Extra["note"])
	require.NotContains(t, repo.updated.Extra, OllamaCloudUsageSessionExtraKey)
	require.NotContains(t, repo.updated.Extra, OllamaCloudUsageAutoRefreshExtraKey)
	require.NotContains(t, repo.updated.Extra, OllamaCloudUsageSnapshotExtraKey)
	// The request map is not mutated while managed fields are stripped.
	require.Contains(t, requestedExtra, OllamaCloudUsageSessionExtraKey)
}

func TestOllamaCloudUsageSessionEncryptionFailClosedAndWriteOnlyState(t *testing.T) {
	account := ollamaUsageAccount(7)
	repo := &ollamaUsageTestRepo{upstreamBillingProbeAccountRepo: &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{7: account}}}
	settings := &upstreamBillingProbeSettingRepo{}

	ephemeral := newOllamaUsageTestService(t, repo, &ollamaUsageHTTPStub{}, settings, false)
	_, err := ephemeral.SaveSession(context.Background(), 7, "wos-session=plaintext-secret")
	require.ErrorIs(t, err, ErrOllamaCloudUsageEncryptionKey)
	require.NotContains(t, account.Extra, OllamaCloudUsageSessionExtraKey)

	svc := newOllamaUsageTestService(t, repo, &ollamaUsageHTTPStub{}, settings, true)
	_, err = svc.SaveSession(context.Background(), 7, "tracking=arbitrary-only")
	require.Error(t, err)
	require.NotContains(t, account.Extra, OllamaCloudUsageSessionExtraKey)

	state, err := svc.SaveSession(context.Background(), 7, "tracking=must-not-persist; wos-session=plaintext-secret")
	require.NoError(t, err)
	require.True(t, state.Configured)
	stored, ok := account.Extra[OllamaCloudUsageSessionExtraKey].(string)
	require.True(t, ok)
	require.Equal(t, "cipher:wos-session=plaintext-secret", stored)
	require.NotContains(t, stored, "tracking")
	raw, err := json.Marshal(state)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "plaintext-secret")
	require.NotContains(t, string(raw), "cipher:")

	account.Extra[OllamaCloudUsageSessionExtraKey] = "plaintext-secret"
	_, err = svc.Refresh(context.Background(), 7)
	require.ErrorContains(t, err, "cannot be decrypted")
}
