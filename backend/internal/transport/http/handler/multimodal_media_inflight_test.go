//go:build unit

package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// multimodal 端点按字符串值复用 grokMediaInflightEstimate：图片按张数、视频按视频口径、Seedance 按 token、查询不预留。
func TestMultimodalMediaEndpointMapsToGrokMediaInflightEstimate(t *testing.T) {
	info := service.GrokMediaRequestInfo{N: 3, Resolution: "720p", DurationSeconds: 6}
	body := []byte(`{"model":"m"}`)

	for _, endpoint := range []service.MultimodalMediaEndpoint{
		service.MultimodalMediaEndpointImagesGenerations, service.MultimodalMediaEndpointImagesEdits,
	} {
		req := grokMediaInflightEstimate(service.GrokMediaEndpoint(endpoint), "m", info, body)
		require.Equal(t, service.InflightEstimateImage, req.Kind, endpoint)
		require.Equal(t, 3, req.Units, endpoint)
		require.Equal(t, "m", req.Model, endpoint)
	}
	for _, endpoint := range []service.MultimodalMediaEndpoint{
		service.MultimodalMediaEndpointVideosGenerations, service.MultimodalMediaEndpointVideosEdits,
		service.MultimodalMediaEndpointVideosExtensions,
	} {
		req := grokMediaInflightEstimate(service.GrokMediaEndpoint(endpoint), "m", info, body)
		require.Equal(t, service.InflightEstimateVideo, req.Kind, endpoint)
		require.Equal(t, 1, req.Units, endpoint)
		require.Equal(t, "720p", req.VideoResolution, endpoint)
		require.Equal(t, 6, req.VideoDurationSeconds, endpoint)
	}
	for _, endpoint := range []service.MultimodalMediaEndpoint{
		service.MultimodalMediaEndpointVideoStatus, service.MultimodalMediaEndpointVideoContent,
	} {
		require.Equal(t, service.InflightEstimateRequest{}, grokMediaInflightEstimate(service.GrokMediaEndpoint(endpoint), "m", info, body), endpoint)
	}
}

// 照 W gateway_inflight_reservation_test.go 的 TestWebSearch_RejectsWhenInflightExceedsBalance：
// 本仓库独有的 multimodal 图片生成按图片口径预留，超过余额时拒绝且不残留预留。
func TestSeedanceUsesTokenInflightEstimate(t *testing.T) {
	req := grokMediaInflightEstimate(service.SeedanceEndpointCreate, "seedance-model", service.GrokMediaRequestInfo{Resolution: "720p", DurationSeconds: 6}, []byte(`{"model":"seedance-model","max_tokens":321}`))
	require.Equal(t, service.InflightEstimateToken, req.Kind)
	require.Equal(t, "seedance-model", req.Model)
	require.Equal(t, 321, req.MaxTokens)
	require.Zero(t, req.VideoDurationSeconds)
	require.Empty(t, req.VideoResolution)
}

func TestMultimodalImages_RejectsWhenInflightExceedsBalance(t *testing.T) {
	cache := newHandlerInflightCache(1.5)
	cfg := &config.Config{}
	cfg.Billing.InflightReservation = config.InflightReservationConfig{Enabled: true, TTLSeconds: 60}
	billingCache := service.NewBillingCacheService(cache, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billingCache.Stop)
	billing := service.NewBillingService(cfg, nil)
	gw := service.NewOpenAIGatewayService(
		nil, nil, nil, nil, nil, nil, nil, cfg, nil, nil, billing,
		nil, nil, nil, nil, nil, nil, service.NewModelPricingResolver(nil, billing), nil, nil, nil, nil,
	)
	h := &OpenAIGatewayHandler{
		gatewayService:      gw,
		billingCacheService: billingCache,
		apiKeyService:       &service.APIKeyService{},
		concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(&concurrencyCacheMock{
			acquireUserSlotFn: func(context.Context, int64, int, string) (bool, error) { return true, nil },
		}), SSEPingFormatNone, time.Second),
	}

	groupID := int64(3)
	perImage := 1.0
	apiKey := &service.APIKey{
		ID: 9, UserID: 42, User: &service.User{ID: 42, Balance: 1.5}, GroupID: &groupID,
		Group: &service.Group{
			ID: groupID, Platform: service.PlatformMultimodal, RateMultiplier: 1, AllowImageGeneration: true,
			ImagePrice1K: &perImage, ImagePrice2K: &perImage, ImagePrice4K: &perImage,
		},
	}

	// Another in-flight request of this user already holds $1.
	held, err := billingCache.ReserveInflight(context.Background(), apiKey.User, apiKey.Group, nil, 1.0)
	require.NoError(t, err)
	defer held.HandlerDone()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewBufferString(`{"model":"mm-image","prompt":"a cat","n":1}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(string(middleware2.ContextKeyAPIKey), apiKey)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: apiKey.UserID, Concurrency: 1})

	h.MultimodalImages(c)

	require.NotEqual(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "balance")
	require.Equal(t, 1, cache.count(), "rejected request must not leave a reservation behind")
}
