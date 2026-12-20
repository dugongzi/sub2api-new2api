//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequestMaxOutputTokens(t *testing.T) {
	require.Equal(t, 1024, requestMaxOutputTokens([]byte(`{"max_tokens":1024}`)))
	require.Equal(t, 2048, requestMaxOutputTokens([]byte(`{"max_completion_tokens":2048}`)))
	require.Equal(t, 4096, requestMaxOutputTokens([]byte(`{"max_output_tokens":4096}`)))
	require.Equal(t, 512, requestMaxOutputTokens([]byte(`{"generationConfig":{"maxOutputTokens":512}}`)))
	require.Equal(t, 0, requestMaxOutputTokens([]byte(`{"max_tokens":"x"}`)))
	require.Equal(t, 0, requestMaxOutputTokens([]byte(`{}`)))
}

type countingEstimator struct {
	calls  int
	cost   float64
	priced bool
}

func (e *countingEstimator) EstimateInflightReservation(context.Context, *service.APIKey, service.InflightEstimateRequest) (float64, bool) {
	e.calls++
	return e.cost, e.priced
}

func newInflightTestGinContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	return c
}

func TestReserveInflightBalance_SkipsWhenDisabledOrSubscription(t *testing.T) {
	cfg := &config.Config{}
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	est := &countingEstimator{cost: 1, priced: true}
	apiKey := &service.APIKey{User: &service.User{ID: 1}}

	done, err := reserveInflightBalance(newInflightTestGinContext(), billing, est, apiKey, nil, tokenInflightEstimate("m", []byte(`{}`)))
	require.NoError(t, err)
	done()
	require.Equal(t, 0, est.calls, "disabled switch must not even estimate")

	cfg.Billing.InflightReservation.Enabled = true
	apiKey.Group = &service.Group{SubscriptionType: service.SubscriptionTypeSubscription}
	done, err = reserveInflightBalance(newInflightTestGinContext(), billing, est, apiKey, &service.UserSubscription{}, tokenInflightEstimate("m", []byte(`{}`)))
	require.NoError(t, err)
	done()
	require.Equal(t, 0, est.calls, "subscription mode must be unaffected")
}

func TestReserveInflightBalance_UnpricedFailOpenByDefaultFailClosedOptIn(t *testing.T) {
	cache := newHandlerInflightCache(10)
	cfg := &config.Config{}
	cfg.Billing.InflightReservation = config.InflightReservationConfig{Enabled: true, TTLSeconds: 60}
	billing := service.NewBillingCacheService(cache, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	apiKey := &service.APIKey{User: &service.User{ID: 1}}
	est := &countingEstimator{priced: false}

	done, err := reserveInflightBalance(newInflightTestGinContext(), billing, est, apiKey, nil, tokenInflightEstimate("unknown", nil))
	require.NoError(t, err)
	done()

	cfg.Billing.InflightReservation.FailClosedOnUnpriced = true
	_, err = reserveInflightBalance(newInflightTestGinContext(), billing, est, apiKey, nil, tokenInflightEstimate("unknown", nil))
	require.ErrorIs(t, err, service.ErrInsufficientBalance)
}

// handlerInflightCache 与 W 同文件逐字一致，L 已定义在 upstream_sync_fixture_test.go，此处不重复声明。

func TestWrapUsageRecordTaskContext_HandsReservationToBillingTask(t *testing.T) {
	cache := newHandlerInflightCache(1)
	cfg := &config.Config{}
	cfg.Billing.InflightReservation = config.InflightReservationConfig{Enabled: true, TTLSeconds: 60}
	billing := service.NewBillingCacheService(cache, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	apiKey := &service.APIKey{User: &service.User{ID: 5}}

	c := newInflightTestGinContext()
	done, err := reserveInflightBalance(c, billing, &countingEstimator{cost: 0.9, priced: true}, apiKey, nil, tokenInflightEstimate("m", nil))
	require.NoError(t, err)
	require.Equal(t, 1, cache.count())

	ran := false
	task, abandon := wrapUsageRecordTaskContext(c.Request.Context(), func(context.Context) { ran = true })
	done() // handler returns; billing still pending
	require.Equal(t, 1, cache.count(), "reservation held until the billing task finishes")
	task(context.Background())
	require.True(t, ran)
	require.Equal(t, 0, cache.count())
	abandon() // idempotent with the task's own done

	// Dropped task: the submitter abandons it and the reservation is released.
	c2 := newInflightTestGinContext()
	done2, err := reserveInflightBalance(c2, billing, &countingEstimator{cost: 0.9, priced: true}, apiKey, nil, tokenInflightEstimate("m", nil))
	require.NoError(t, err)
	_, abandon2 := wrapUsageRecordTaskContext(c2.Request.Context(), func(context.Context) {})
	done2()
	require.Equal(t, 1, cache.count())
	abandon2()
	require.Equal(t, 0, cache.count())
}

// W 的 TestWebSearch_RejectsWhenInflightExceedsBalance 未移植：L 的 GatewayHandler 没有独立 web_search 端点（WebSearch）。

func TestInflightReservationCapacityError(t *testing.T) {
	status, code, _, retry := billingErrorDetails(service.ErrInflightReservationLimit)
	require.Equal(t, http.StatusTooManyRequests, status)
	require.Equal(t, "rate_limit_exceeded", code)
	require.Equal(t, 1, retry)
}

func TestGrokMediaInflightEstimate(t *testing.T) {
	info := service.GrokMediaRequestInfo{N: 2, Resolution: "720p", DurationSeconds: 8}
	body := make([]byte, 12)
	for _, endpoint := range []service.GrokMediaEndpoint{service.GrokMediaEndpointImagesGenerations, service.GrokMediaEndpointImagesEdits} {
		require.Equal(t, service.InflightEstimateRequest{Model: "img", BodyBytes: 12, Kind: service.InflightEstimateImage, Units: 2},
			grokMediaInflightEstimate(endpoint, "img", info, body))
	}
	for _, endpoint := range []service.GrokMediaEndpoint{service.GrokMediaEndpointVideosGenerations, service.GrokMediaEndpointVideosEdits, service.GrokMediaEndpointVideosExtensions} {
		require.Equal(t, service.InflightEstimateRequest{Model: "vid", BodyBytes: 12, Kind: service.InflightEstimateVideo, Units: 1, VideoResolution: "720p", VideoDurationSeconds: 8},
			grokMediaInflightEstimate(endpoint, "vid", info, body))
	}
	for _, endpoint := range []service.GrokMediaEndpoint{service.GrokMediaEndpointVideoStatus, service.GrokMediaEndpointVideoContent} {
		require.Zero(t, grokMediaInflightEstimate(endpoint, "vid", info, body))
	}
}

func TestInflightReservationCanceledHandlerKeepsOutstandingUsage(t *testing.T) {
	cache := newHandlerInflightCache(10)
	cfg := &config.Config{}
	cfg.Billing.InflightReservation = config.InflightReservationConfig{Enabled: true, TTLSeconds: 60}
	billing := service.NewBillingCacheService(cache, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	key := &service.APIKey{User: &service.User{ID: 42}}
	est := &countingEstimator{cost: 6, priced: true}
	req := tokenInflightEstimate("m", []byte(`{"max_output_tokens":64}`))
	client, cancel := context.WithCancel(t.Context())
	defer cancel()
	ctx, done, err := reserveInflightBalanceCtx(client, billing, est, key, nil, req)
	require.NoError(t, err)
	require.Equal(t, 6.0, service.InflightReservationFromContext(ctx).Amount())
	task, abandon := wrapUsageRecordTaskContext(ctx, func(context.Context) {})
	defer abandon()
	cancel()
	done()
	done()
	require.Equal(t, 1, cache.count())
	_, rejected, err := reserveInflightBalanceCtx(t.Context(), billing, est, key, nil, req)
	require.ErrorIs(t, err, service.ErrInsufficientBalance)
	rejected()
	require.Equal(t, 1, cache.count())
	task(t.Context())
	require.Zero(t, cache.count())
	_, release, err := reserveInflightBalanceCtx(t.Context(), billing, est, key, nil, req)
	require.NoError(t, err)
	release()
	require.Zero(t, cache.count())
}

func TestReserveInflightBalanceModes(t *testing.T) {
	cache := newHandlerInflightCache(10)
	cfg := &config.Config{}
	cfg.Billing.InflightReservation = config.InflightReservationConfig{
		Enabled: true, Mode: "model", AmountUSD: 3, MaxReservationUSD: 2, TTLSeconds: 60,
	}
	billing := service.NewBillingCacheService(cache, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	key := &service.APIKey{User: &service.User{ID: 1}}
	for _, strict := range []bool{false, true} {
		cfg.Billing.InflightReservation.FailClosedOnUnpriced = strict
		for _, tc := range []struct {
			priced bool
			cost   float64
			want   float64
		}{{false, 0, 2}, {true, 0, 0}, {true, 1, 1}} {
			est := &countingEstimator{priced: tc.priced, cost: tc.cost}
			ctx, done, err := reserveInflightBalanceCtx(t.Context(), billing, est, key, nil, tokenInflightEstimate("m", nil))
			require.NoError(t, err)
			require.Equal(t, tc.want, service.InflightReservationFromContext(ctx).Amount())
			done()
			require.Zero(t, cache.count())
		}
	}
}
