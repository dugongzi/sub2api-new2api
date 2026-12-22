//go:build unit

package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	gocache "github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"
)

func TestInflightEstimate_AccountMappingNoDBAndBoundedMemory(t *testing.T) {
	// HeapAlloc is process-wide: unrelated background work in other service
	// tests must not be counted as memory retained by this estimate path.
	const childEnv = "SUB2API_BILLING_HEAP_TEST_CHILD"
	if os.Getenv(childEnv) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		executable, err := os.Executable()
		require.NoError(t, err)
		cmd := exec.CommandContext(ctx, executable, "-test.run=^"+regexp.QuoteMeta(t.Name())+"$", "-test.count=1")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "isolated heap test failed:\n%s", output)
		return
	}

	groupID := int64(40)
	deps := newInflightEstimateTestDeps(config.InflightReservationConfig{
		Enabled: true, DefaultMaxTokens: 1000, MaxInputTokens: 200000, MaxOutputTokens: 128000,
	})
	ttl := resolveUserGroupRateCacheTTL(deps.cfg)
	svc := &GatewayService{
		cfg:                deps.cfg,
		billingService:     deps.billing,
		resolver:           deps.resolver,
		userGroupRateCache: gocache.New(ttl, 0),
	}
	svc.userGroupRateResolver = newUserGroupRateResolver(
		nil, svc.userGroupRateCache, ttl, &svc.userGroupRateSF, "service.gateway",
	)
	snap := &inflightSnapshotCacheStub{byBucket: map[string][]Account{inflightBucketKey(groupID, PlatformAnthropic): {
		{ID: 1, Platform: PlatformAnthropic, Status: StatusActive, Schedulable: true, Credentials: map[string]any{"model_mapping": map[string]any{"acct-alias-40": "claude-sonnet-4-5"}}},
	}}}
	repo := attachInflightSnapshot(svc, snap)
	apiKey := &APIKey{User: &User{ID: 1}, GroupID: &groupID, Group: &Group{ID: groupID, Platform: PlatformAnthropic, RateMultiplier: 1}}
	ctx := context.Background()

	for i := 0; i < 100; i++ {
		_, priced := svc.EstimateInflightReservation(ctx, apiKey, InflightEstimateRequest{Model: "claude-sonnet-4-5", BodyBytes: 4000, MaxTokens: 1000})
		require.True(t, priced)
	}
	require.Zero(t, snap.reads.Load(), "priced models must never trigger account-mapping lookup")

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	const n = 20000
	for i := 0; i < n; i++ {
		_, priced := svc.EstimateInflightReservation(ctx, apiKey, InflightEstimateRequest{Model: fmt.Sprintf("rand-%d-%d", i, time.Now().UnixNano()), BodyBytes: 4000, MaxTokens: 1000})
		require.False(t, priced)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	// Keep the measured service and request reachable through the final GC so
	// a per-model cache regression cannot disappear with a dead test fixture.
	runtime.KeepAlive(svc)
	runtime.KeepAlive(apiKey)
	require.Zero(t, repo.dbCalls.Load(), "no direct DB query on the request path")
	require.Equal(t, int64(n), snap.reads.Load(), "unpriced lookups read the scheduler snapshot only")
	require.Less(t, int64(after.HeapAlloc)-int64(before.HeapAlloc), int64(8<<20), "no per-model cache growth")
}
