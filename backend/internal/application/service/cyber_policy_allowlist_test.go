package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseCyberPolicyUserAllowlist(t *testing.T) {
	ids, err := ParseCyberPolicyUserAllowlist("12, 34\n12\t56")
	require.NoError(t, err)
	require.Equal(t, map[int64]struct{}{12: {}, 34: {}, 56: {}}, ids)

	for _, invalid := range []string{"0", "-1", "12,invalid", "9223372036854775808", strings.Repeat("1", 16385)} {
		ids, err := ParseCyberPolicyUserAllowlist(invalid)
		require.Error(t, err, invalid)
		require.Nil(t, ids)
	}
	ids, err = ParseCyberPolicyUserAllowlist("")
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestCyberPolicyLogOnlyNilSettingServiceIsFailOpen(t *testing.T) {
	require.False(t, (&OpenAIGatewayService{}).CyberPolicyLogOnly(context.Background(), &APIKey{UserID: 12}))
}

func TestCyberPolicyLogOnlyAllowlistUsesPlatformUserID(t *testing.T) {
	repo := &fakeSettingRepo{vals: map[string]string{SettingKeyCyberPolicyUserAllowlist: "12"}}
	settings := &SettingService{settingRepo: repo}
	gateway := &OpenAIGatewayService{settingService: settings}
	ctx := context.Background()

	require.True(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{ID: 1, UserID: 12}))
	require.True(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{ID: 2, UserID: 12}))
	require.False(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{ID: 3, UserID: 34}))
	require.False(t, gateway.CyberPolicyLogOnly(ctx, nil))
	require.True(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{User: &User{ID: 12}}))
	require.False(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{UserID: 34, User: &User{ID: 12}}), "explicit owner takes precedence")
	require.False(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{}))

	repo.vals[SettingKeyCyberPolicyUserAllowlist] = "34"
	settings.cyberSessionBlockRuntimeCache.Store(&cachedCyberSessionBlockRuntime{}) // expire current cache
	require.False(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{ID: 1, UserID: 12}))
	require.True(t, gateway.CyberPolicyLogOnly(ctx, &APIKey{ID: 3, UserID: 34}))
}

func TestRiskControlAllowlistRecordsModerationWithoutLocalPenalties(t *testing.T) {
	moderationServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[{"category_scores":{"sexual":0.99}}]}`))
	}))
	defer moderationServer.Close()

	for _, path := range []string{"keyword", "hash", "moderation"} {
		t.Run(path, func(t *testing.T) {
			cfg := defaultContentModerationConfig()
			cfg.Enabled = true
			cfg.Mode = ContentModerationModePreBlock
			cfg.AutoBanEnabled = true
			cfg.EmailOnHit = true
			cfg.BanThreshold = 1
			cfg.BaseURL = moderationServer.URL
			cfg.APIKeys = []string{"sk-test"}
			if path == "keyword" {
				cfg.BlockedKeywords = []string{"blocked prompt"}
			}
			if path == "hash" {
				cfg.PreHashCheckEnabled = true
			}
			rawConfig, err := json.Marshal(cfg)
			require.NoError(t, err)
			settings := &contentModerationTestSettingRepo{values: map[string]string{
				SettingKeyRiskControlEnabled:       "true",
				SettingKeyContentModerationConfig:  string(rawConfig),
				SettingKeyCyberPolicyUserAllowlist: "12",
			}}
			repo := &banCountArgsTestRepo{}
			hashes := &contentModerationTestHashCache{hashes: make(map[string]struct{})}
			if path == "hash" {
				hashes.hashes[(ContentModerationInput{Text: "blocked prompt"}).Hash()] = struct{}{}
			}
			svc := &ContentModerationService{
				settingRepo:  settings,
				repo:         repo,
				hashCache:    hashes,
				httpClient:   moderationServer.Client(),
				asyncQueue:   make(chan *contentModerationTask, 4),
				lifecycleCtx: context.Background(),
				keyHealth:    make(map[string]*contentModerationKeyHealth),
			}
			body := []byte(`{"messages":[{"role":"user","content":"blocked prompt"}]}`)
			decision, err := svc.Check(context.Background(), ContentModerationCheckInput{
				UserID: 12, UserEmail: "trusted@example.com", Protocol: ContentModerationProtocolOpenAIChat, Body: body,
			})
			require.NoError(t, err)
			require.True(t, decision.Allowed)
			require.False(t, decision.Blocked)

			var task *contentModerationTask
			select {
			case task = <-svc.asyncQueue:
			case <-time.After(time.Second):
				t.Fatal("expected allowlisted audit task")
			}
			if task.log != nil {
				svc.persistContentModerationLog(context.Background(), task.config, task.log, task.inputHash, task.recordHash, task.applySideEffects)
			} else {
				delay := 1
				svc.checkSync(context.Background(), task.input, svc.runtimeSnapshot.Load().config, task.content, task.inputHash, &delay, false)
			}
			logs := repo.snapshotLogs()
			require.Len(t, logs, 1)
			require.True(t, logs[0].Flagged)
			require.Equal(t, ContentModerationModeRiskControlLogOnly, logs[0].Mode)
			require.Equal(t, ContentModerationActionAllow, logs[0].Action)
			require.False(t, logs[0].AutoBanned)
			require.False(t, logs[0].EmailSent)
			require.Zero(t, logs[0].ViolationCount)
			require.Empty(t, repo.snapshotCountCalls())
			require.Empty(t, hashes.snapshotRecorded())
			require.Zero(t, svc.preBlockBlocked.Load())
		})
	}
}

func TestRiskControlAllowlistDoesNotChangeNonAllowlistedBehavior(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BlockedKeywords = []string{"blocked prompt"}
	rawConfig, err := json.Marshal(cfg)
	require.NoError(t, err)
	svc := &ContentModerationService{
		settingRepo: &contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:       "true",
			SettingKeyContentModerationConfig:  string(rawConfig),
			SettingKeyCyberPolicyUserAllowlist: "12",
		}},
		repo:         &banCountArgsTestRepo{},
		asyncQueue:   make(chan *contentModerationTask, 1),
		lifecycleCtx: context.Background(),
		keyHealth:    make(map[string]*contentModerationKeyHealth),
	}
	decision, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID: 34, Protocol: ContentModerationProtocolOpenAIChat,
		Body: []byte(`{"messages":[{"role":"user","content":"blocked prompt"}]}`),
	})
	require.NoError(t, err)
	require.False(t, decision.Allowed)
	require.True(t, decision.Blocked)
	require.Equal(t, ContentModerationActionKeywordBlock, decision.Action)
	require.EqualValues(t, 1, svc.preBlockBlocked.Load())
	select {
	case task := <-svc.asyncQueue:
		require.Equal(t, ContentModerationModePreBlock, task.log.Mode)
		require.Equal(t, ContentModerationActionKeywordBlock, task.log.Action)
	case <-time.After(time.Second):
		t.Fatal("expected non-allowlisted block audit task")
	}
}

func TestRecordCyberPolicyEventLogOnlyKeepsEvidenceWithoutPenalties(t *testing.T) {
	repo := &banCountArgsTestRepo{}
	svc := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{SettingKeyRiskControlEnabled: "true"}},
		repo, nil, nil, nil, nil, nil,
	)
	svc.RecordCyberPolicyEvent(context.Background(), CyberPolicyRecordInput{
		LogOnly: true, UserID: 12, UserEmail: "trusted@example.com", Model: "gpt-5",
		SubmittedText:   "  synthetic evidence\nsecond line  ",
		UpstreamMessage: "blocked", UpstreamBody: `{"error":{"code":"cyber_policy"}}`,
	})
	logs := repo.snapshotLogs()
	require.Len(t, logs, 1)
	require.Equal(t, ContentModerationModeCyberLogOnly, logs[0].Mode)
	require.Equal(t, ContentModerationActionCyberPolicy, logs[0].Action)
	require.True(t, logs[0].Flagged)
	require.Contains(t, logs[0].Error, "cyber_policy")
	require.Equal(t, "  synthetic evidence\nsecond line  ", logs[0].InputExcerpt)
	require.False(t, logs[0].AutoBanned)
	require.False(t, logs[0].EmailSent)
	require.Zero(t, logs[0].ViolationCount)
	require.Empty(t, repo.snapshotCountCalls())
}

type failingModerationAllowlistRepo struct {
	contentModerationTestSettingRepo
	fail bool
}

func (r *failingModerationAllowlistRepo) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	if r.fail {
		return nil, errors.New("database unavailable")
	}
	return r.contentModerationTestSettingRepo.GetMultiple(ctx, keys)
}

func TestRiskControlAllowlistSnapshotRefreshesAndRetainsLastGood(t *testing.T) {
	repo := &failingModerationAllowlistRepo{contentModerationTestSettingRepo: contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled: "true", SettingKeyCyberPolicyUserAllowlist: "12",
	}}}
	svc := &ContentModerationService{settingRepo: repo}
	_, err := svc.refreshRuntimeSnapshot(context.Background())
	require.NoError(t, err)
	repo.fail = true
	_, err = svc.refreshRuntimeSnapshot(context.Background())
	require.Error(t, err)
	require.Contains(t, svc.runtimeSnapshot.Load().allowlistedUsers, int64(12))
	repo.fail = false
	repo.values[SettingKeyCyberPolicyUserAllowlist] = "34"
	_, err = svc.refreshRuntimeSnapshot(context.Background())
	require.NoError(t, err)
	require.NotContains(t, svc.runtimeSnapshot.Load().allowlistedUsers, int64(12))
	require.Contains(t, svc.runtimeSnapshot.Load().allowlistedUsers, int64(34))
}

func TestCyberPolicyAuditConsultsTrustedOwnerAtProcessingTime(t *testing.T) {
	repo := &banCountArgsTestRepo{}
	svc := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:       "true",
			SettingKeyCyberPolicyUserAllowlist: "12",
			SettingKeyContentModerationConfig:  `{"cyber_policy_exclude_from_ban_count":false,"violation_window_hours":24}`,
		}},
		repo, nil, nil, nil, nil, nil,
	)
	for _, owner := range []int64{12, 34} {
		svc.RecordCyberPolicyEvent(t.Context(), CyberPolicyRecordInput{
			UserID: owner, Model: "gpt-5", UpstreamMessage: "cyber_policy",
		})
	}
	logs := repo.snapshotLogs()
	require.Len(t, logs, 2)
	require.Equal(t, ContentModerationModeCyberLogOnly, logs[0].Mode)
	require.Equal(t, ContentModerationActionCyberPolicy, logs[0].Action)
	require.True(t, logs[0].Flagged)
	require.Zero(t, logs[0].ViolationCount)
	require.False(t, logs[0].AutoBanned)
	require.False(t, logs[0].EmailSent)
	require.Equal(t, "post_upstream", logs[1].Mode)
	require.Positive(t, logs[1].ViolationCount)
	require.Len(t, repo.snapshotCountCalls(), 1)
}

func TestCyberPolicyLogOnlyPersistenceIgnoresPenaltyFlags(t *testing.T) {
	repo := &banCountArgsTestRepo{}
	hashes := &contentModerationTestHashCache{hashes: make(map[string]struct{})}
	svc := &ContentModerationService{repo: repo, hashCache: hashes}
	id := int64(12)
	entry := &ContentModerationLog{UserID: &id, Flagged: true, Mode: ContentModerationModeCyberLogOnly}
	svc.persistContentModerationLog(t.Context(), defaultContentModerationConfig(), entry, "test", true, true)
	require.Len(t, repo.snapshotLogs(), 1)
	require.Zero(t, entry.ViolationCount)
	require.Empty(t, repo.snapshotCountCalls())
	require.Empty(t, hashes.snapshotRecorded())
}
