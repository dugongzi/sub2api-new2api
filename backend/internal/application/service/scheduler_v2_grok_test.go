//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestSchedulerV2GrokSecondPage(t *testing.T) {
	ctx := context.Background()
	const group = int64(882310)
	const model = "grok-4.6"
	now := time.Now()
	cfg := &config.Config{}
	cfg.Gateway.Grok.FreeQuotaSoftGateEnabled = true
	cfg.Gateway.Grok.FreeQuotaWindowHours = 24
	cfg.Gateway.Grok.FreeQuotaSoftGatePercent = 95
	cfg.Gateway.Grok.FreeQuotaTokenLimit = 100
	cache := newSchedulerV2CacheStub()
	cache.state = SchedulerEngineState{Engine: SchedulerEngineV2, Status: SchedulerEngineStatusActive, CandidateLimit: 3, ScanLimit: 6}
	bucket := SchedulerBucket{GroupID: group, Platform: PlatformGrok, Mode: SchedulerModeSingle}
	var full, projected []Account
	for i := 0; i < 4; i++ {
		a := grokSchedulerTeamAccounts(group, "v2-grok")[0]
		a.ID = group + int64(i)
		a.Priority = 1
		a.Credentials["team_id"] = "healthy-team"
		switch i {
		case 0:
			a.Extra = map[string]any{"subscription_tier": "free"}
			openaiGrokFreeQuotaGateCache.Store(a.ID, grokFreeQuotaGateCacheEntry{checkedAt: now, tokens: 95, known: true})
			defer openaiGrokFreeQuotaGateCache.Delete(a.ID)
		case 1:
			a.Credentials["team_id"] = "v2-cooled-team"
			markGrokTeamModelRateLimit(&a, model, now.Add(time.Minute))
		case 2:
			a.Extra = map[string]any{"grok_usage_snapshot": map[string]any{"requests": map[string]any{"remaining": 5, "limit": 100, "reset_unix": now.Add(time.Hour).Unix()}, "updated_at": now.Format(time.RFC3339)}}
		}
		full = append(full, a)
		meta := a
		meta.Credentials, meta.Extra = ProjectGrokSchedulerMetadata(&a, nil, nil)
		projected = append(projected, meta)
	}
	setSchedulerV2StubIndex(t, cache, bucket, projected)
	for i := range full {
		cache.accounts[full[i].ID] = &full[i]
	}
	snapshot := NewSchedulerSnapshotService(cache, nil, nil, nil, nil)
	rl, pauses := newRateLimitServiceForThresholdTest(t, `{"grok":90}`)
	t.Cleanup(resetAccountSchedulingThresholdsCache)
	gateway := &OpenAIGatewayService{schedulerSnapshot: snapshot, cfg: cfg, usageLogRepo: &grokQuotaUsageLogRepo{}, rateLimitService: rl, accountRepo: schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: full}}}
	acquired, released := []int64{}, []int64{}
	gateway.concurrencyService = NewConcurrencyService(schedulerTestConcurrencyCache{acquiredIDs: &acquired, releasedIDs: &released})
	scheduler := newDefaultOpenAIAccountScheduler(gateway, nil)
	req := OpenAIAccountScheduleRequest{GroupID: &bucket.GroupID, Platform: PlatformGrok, RequestedModel: model, RequiredCapability: OpenAIEndpointCapabilityChatCompletions}
	result, _, err := scheduler.Select(ctx, req)
	require.NoError(t, err)
	require.Equal(t, group+3, result.Account.ID)
	require.Equal(t, []int64{group + 3}, acquired)
	require.NotNil(t, result.ReleaseFunc)
	if result.ReleaseFunc != nil {
		result.ReleaseFunc()
	}
	require.Equal(t, acquired, released)
	require.Equal(t, 2, cache.candidateReads)
	require.Equal(t, 4, cache.candidateRowsRead)
	require.Zero(t, cache.legacyReads)
	require.Zero(t, pauses.tempCalls)
}
