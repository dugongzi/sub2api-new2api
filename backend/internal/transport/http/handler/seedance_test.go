//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	middleware "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/stretchr/testify/require"
)

type seedanceHandlerBillingCache struct {
	service.GatewayCache
	payload       []byte
	claimed       bool
	claimCalls    int
	claimsGranted int
	deleteCalls   int
}

func (c *seedanceHandlerBillingCache) SetGrokVideoPendingBilling(_ context.Context, _ string, payload []byte, _ time.Duration) error {
	c.payload = append([]byte(nil), payload...)
	return nil
}

func (c *seedanceHandlerBillingCache) GetGrokVideoPendingBilling(context.Context, string) ([]byte, error) {
	return append([]byte(nil), c.payload...), nil
}

func (c *seedanceHandlerBillingCache) DeleteGrokVideoPendingBilling(context.Context, string) error {
	c.deleteCalls++
	c.payload = nil
	return nil
}

func (c *seedanceHandlerBillingCache) ClaimGrokVideoBilled(context.Context, string, time.Duration) (bool, error) {
	c.claimCalls++
	if c.claimed {
		return false, nil
	}
	c.claimed = true
	c.claimsGranted++
	return true, nil
}

func (c *seedanceHandlerBillingCache) ReleaseGrokVideoBilled(context.Context, string) error {
	c.claimed = false
	return nil
}

func newSeedanceBillingHandler(cache service.GatewayCache) *OpenAIGatewayHandler {
	gateway := service.NewOpenAIGatewayService(
		nil, nil, nil, nil, nil, nil, cache, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	return &OpenAIGatewayHandler{gatewayService: gateway}
}

func TestPrepareSeedanceCompletionBillingClaimsOnceAndUsesCreateSnapshot(t *testing.T) {
	ctx := context.Background()
	cache := &seedanceHandlerBillingCache{}
	h := newSeedanceBillingHandler(cache)
	key := &service.APIKey{ID: 9}
	subject := middleware.AuthSubject{UserID: 7}
	require.NoError(t, h.gatewayService.StoreGrokVideoPendingBilling(ctx, "seedance:task-1", subject.UserID, key.ID, service.GrokVideoPendingBilling{
		Model: "doubao-seedance", BillingModel: "doubao-seedance", UpstreamModel: "ep-seedance",
		CreatedAt: time.Now().Add(-2 * time.Second).UTC().Format(time.RFC3339Nano),
	}))

	result := &service.OpenAIForwardResult{
		Usage:      service.OpenAIUsage{OutputTokens: 12345},
		ResponseID: "seedance:task-1",
	}
	billed := prepareSeedanceCompletionBilling(ctx, h, key, subject, result.ResponseID, result)
	require.NotNil(t, billed)
	require.Equal(t, "doubao-seedance", billed.Model)
	require.Equal(t, "ep-seedance", billed.UpstreamModel)
	require.Equal(t, service.StableGrokVideoBillingRequestID("seedance:task-1"), billed.RequestID)
	require.Equal(t, 12345, billed.Usage.OutputTokens)
	require.GreaterOrEqual(t, billed.Duration, time.Second)

	require.Nil(t, prepareSeedanceCompletionBilling(ctx, h, key, subject, result.ResponseID, result), "repeated polls must not claim twice")
	require.Equal(t, 2, cache.claimCalls)
	require.Equal(t, 1, cache.claimsGranted, "successful completion must claim billing exactly once")
	require.NoError(t, h.gatewayService.ReleaseGrokVideoBilling(ctx, result.ResponseID, subject.UserID, key.ID))
	require.NotNil(t, prepareSeedanceCompletionBilling(ctx, h, key, subject, result.ResponseID, result), "release must allow a retry")
}

func TestPrepareSeedanceCompletionBillingFailsClosedWhenRedisSnapshotIsMissing(t *testing.T) {
	ctx := context.Background()
	cache := &seedanceHandlerBillingCache{}
	h := newSeedanceBillingHandler(cache)
	result := &service.OpenAIForwardResult{Usage: service.OpenAIUsage{OutputTokens: 12345}, ResponseID: "seedance:missing"}
	billed := prepareSeedanceCompletionBilling(ctx, h, &service.APIKey{ID: 9}, middleware.AuthSubject{UserID: 7}, result.ResponseID, result)
	require.Nil(t, billed)
	require.Zero(t, cache.claimCalls, "missing Redis snapshot must not claim or charge")
}

func TestCleanupSeedanceTerminalBillingDeletesPendingSnapshot(t *testing.T) {
	ctx := context.Background()
	for _, status := range []string{"failed", "cancelled", "expired"} {
		t.Run(status, func(t *testing.T) {
			cache := &seedanceHandlerBillingCache{}
			h := newSeedanceBillingHandler(cache)
			key := &service.APIKey{ID: 9}
			subject := middleware.AuthSubject{UserID: 7}
			require.NoError(t, h.gatewayService.StoreGrokVideoPendingBilling(ctx, "seedance:terminal", subject.UserID, key.ID, service.GrokVideoPendingBilling{Model: "seedance"}))
			result := &service.OpenAIForwardResult{ResponseID: "seedance:terminal", SeedanceTaskStatus: status}
			require.NoError(t, cleanupSeedanceTerminalBilling(ctx, h, key, subject, result))
			require.Equal(t, 1, cache.deleteCalls)
			loaded, err := h.gatewayService.LoadGrokVideoPendingBilling(ctx, result.ResponseID, subject.UserID, key.ID)
			require.NoError(t, err)
			require.Nil(t, loaded)
		})
	}
}

func TestSeedancePendingPayloadKeepsOnlyExpectedBillingFields(t *testing.T) {
	cache := &seedanceHandlerBillingCache{}
	h := newSeedanceBillingHandler(cache)
	require.NoError(t, h.gatewayService.StoreGrokVideoPendingBilling(context.Background(), "seedance:task-2", 7, 9, service.GrokVideoPendingBilling{Model: "seedance"}))
	var payload service.GrokVideoPendingBilling
	require.NoError(t, json.Unmarshal(cache.payload, &payload))
	require.Equal(t, "seedance", payload.Model)
	require.NotEmpty(t, payload.CreatedAt)
}
