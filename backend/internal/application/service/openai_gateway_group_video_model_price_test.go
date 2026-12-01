package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestOpenAIGatewayServiceCalculateVideoCost_GroupModelPricePrecedesChannelVideoPrice(t *testing.T) {
	const groupID int64 = 1401
	groupPrice := 0.05
	channelPrice := 0.50

	cache := newEmptyChannelCache()
	cache.pricingByGroupModel[channelModelKey{groupID: groupID, model: "grok-imagine-video"}] = &ChannelModelPricing{
		BillingMode: BillingModeVideo,
		Intervals: []PricingInterval{{
			TierLabel:       VideoBillingResolution480P,
			PerRequestPrice: &channelPrice,
		}},
	}
	cache.channelByGroupID[groupID] = &Channel{ID: groupID, Status: StatusActive}
	cache.groupPlatform[groupID] = PlatformOpenAI
	cache.loadedAt = time.Now()
	channelService := &ChannelService{}
	channelService.cache.Store(cache)

	svc := newOpenAIRecordUsageServiceForTest(
		&openAIRecordUsageLogRepoStub{},
		&openAIRecordUsageUserRepoStub{},
		&openAIRecordUsageSubRepoStub{},
		nil,
	)
	svc.resolver = NewModelPricingResolver(channelService, NewBillingService(&config.Config{}, nil))
	apiKey := &APIKey{
		GroupID: i64p(groupID),
		Group: &Group{
			ID:               groupID,
			Platform:         PlatformOpenAI,
			RateMultiplier:   1,
			VideoModelPrices: map[string]map[string]float64{VideoPriceFamilyGrokImagineVideo: {VideoBillingResolution480P: groupPrice}},
		},
	}

	cost, err := svc.calculateOpenAIVideoCost(context.Background(), "grok-imagine-video", apiKey, &OpenAIForwardResult{
		VideoCount:           1,
		VideoResolution:      VideoBillingResolution480P,
		VideoDurationSeconds: 4,
	}, 1)

	require.NoError(t, err)
	require.NotNil(t, cost)
	require.InDelta(t, groupPrice*4, cost.TotalCost, 1e-12)
	require.InDelta(t, groupPrice*4, cost.ActualCost, 1e-12)
}
