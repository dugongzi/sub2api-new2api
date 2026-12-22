//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/require"
)

func TestChannelRequestsAcceptResponseModelBillingSource(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		target  any
		wantErr bool
	}{
		{
			name:   "create",
			body:   `{"name":"response-model","billing_model_source":"response_model"}`,
			target: &createChannelRequest{},
		},
		{
			name:   "update",
			body:   `{"billing_model_source":"response_model"}`,
			target: &updateChannelRequest{},
		},
		{
			name:    "unknown_source_rejected",
			body:    `{"name":"invalid","billing_model_source":"response"}`,
			target:  &createChannelRequest{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			ctx.Request.Header.Set("Content-Type", "application/json")

			err := ctx.ShouldBindJSON(tt.target)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			switch request := tt.target.(type) {
			case *createChannelRequest:
				require.Equal(t, service.BillingModelSourceResponse, request.BillingModelSource)
			case *updateChannelRequest:
				require.Equal(t, service.BillingModelSourceResponse, request.BillingModelSource)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func float64Ptr(v float64) *float64 { return &v }
func intPtr(v int) *int             { return &v }

// ---------------------------------------------------------------------------
// 1. channelToResponse
// ---------------------------------------------------------------------------

func TestChannelToResponse_NilInput(t *testing.T) {
	require.Nil(t, channelToResponse(nil))
}

func TestChannelToResponse_FullChannel(t *testing.T) {
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	ch := &service.Channel{
		ID:                 42,
		Name:               "test-channel",
		Description:        "desc",
		Status:             "active",
		BillingModelSource: "upstream",
		RestrictModels:     true,
		CreatedAt:          now,
		UpdatedAt:          now.Add(time.Hour),
		GroupIDs:           []int64{1, 2, 3},
		ModelPricing: []service.ChannelModelPricing{
			{
				ID:              10,
				Platform:        "openai",
				Models:          []string{"gpt-4"},
				BillingMode:     service.BillingModeToken,
				InputPrice:      float64Ptr(0.01),
				OutputPrice:     float64Ptr(0.03),
				CacheWritePrice: float64Ptr(0.005),
				CacheReadPrice:  float64Ptr(0.002),
				PerRequestPrice: float64Ptr(0.5),
			},
		},
		ModelMapping: map[string]map[string]string{
			"anthropic": {"claude-3-haiku": "claude-haiku-3"},
		},
	}

	resp := channelToResponse(ch)
	require.NotNil(t, resp)
	require.Equal(t, int64(42), resp.ID)
	require.Equal(t, "test-channel", resp.Name)
	require.Equal(t, "desc", resp.Description)
	require.Equal(t, "active", resp.Status)
	require.Equal(t, "upstream", resp.BillingModelSource)
	require.True(t, resp.RestrictModels)
	require.Equal(t, []int64{1, 2, 3}, resp.GroupIDs)
	require.Equal(t, "2025-06-01T12:00:00Z", resp.CreatedAt)
	require.Equal(t, "2025-06-01T13:00:00Z", resp.UpdatedAt)

	// model mapping
	require.Len(t, resp.ModelMapping, 1)
	require.Equal(t, "claude-haiku-3", resp.ModelMapping["anthropic"]["claude-3-haiku"])

	// pricing
	require.Len(t, resp.ModelPricing, 1)
	p := resp.ModelPricing[0]
	require.Equal(t, int64(10), p.ID)
	require.Equal(t, "openai", p.Platform)
	require.Equal(t, []string{"gpt-4"}, p.Models)
	require.Equal(t, "token", p.BillingMode)
	require.Equal(t, float64Ptr(0.01), p.InputPrice)
	require.Equal(t, float64Ptr(0.03), p.OutputPrice)
	require.Equal(t, float64Ptr(0.005), p.CacheWritePrice)
	require.Equal(t, float64Ptr(0.002), p.CacheReadPrice)
	require.Equal(t, float64Ptr(0.5), p.PerRequestPrice)
	require.Empty(t, p.Intervals)
}

func TestChannelToResponse_EmptyDefaults(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	ch := &service.Channel{
		ID:                 1,
		Name:               "ch",
		BillingModelSource: service.BillingModelSourceChannelMapped,
		CreatedAt:          now,
		UpdatedAt:          now,
		GroupIDs:           nil,
		ModelMapping:       nil,
		ModelPricing: []service.ChannelModelPricing{
			{
				Platform:    "",
				BillingMode: "",
				Models:      []string{"m1"},
			},
		},
	}

	// handler 层 channelToResponse 现在是纯透传：BillingModelSource 的空值兜底
	// 已下放到 service 层（Create/GetByID/List/Update/ListAvailable 出口统一处理），
	// 因此这里构造 fixture 时直接传入归一化后的值。
	resp := channelToResponse(ch)
	require.Equal(t, "channel_mapped", resp.BillingModelSource)
	require.NotNil(t, resp.GroupIDs)
	require.Empty(t, resp.GroupIDs)
	require.NotNil(t, resp.ModelMapping)
	require.Empty(t, resp.ModelMapping)

	require.Len(t, resp.ModelPricing, 1)
	require.Equal(t, "anthropic", resp.ModelPricing[0].Platform)
	require.Equal(t, "token", resp.ModelPricing[0].BillingMode)
}

func TestChannelToResponse_BillingModelSourcePassthrough(t *testing.T) {
	// handler 不再兜底 BillingModelSource：空值应原样透传（由 service 层负责默认回填）。
	ch := &service.Channel{
		ID:                 1,
		Name:               "ch",
		BillingModelSource: "",
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	resp := channelToResponse(ch)
	require.Equal(t, "", resp.BillingModelSource, "handler 应纯透传，默认值由 service.normalizeBillingModelSource 负责")
}

func TestChannelToResponse_NilModels(t *testing.T) {
	now := time.Now()
	ch := &service.Channel{
		ID:        1,
		Name:      "ch",
		CreatedAt: now,
		UpdatedAt: now,
		ModelPricing: []service.ChannelModelPricing{
			{
				Models: nil,
			},
		},
	}

	resp := channelToResponse(ch)
	require.Len(t, resp.ModelPricing, 1)
	require.NotNil(t, resp.ModelPricing[0].Models)
	require.Empty(t, resp.ModelPricing[0].Models)
}

func TestChannelToResponse_WithIntervals(t *testing.T) {
	now := time.Now()
	ch := &service.Channel{
		ID:        1,
		Name:      "ch",
		CreatedAt: now,
		UpdatedAt: now,
		ModelPricing: []service.ChannelModelPricing{
			{
				Models:      []string{"m1"},
				BillingMode: service.BillingModePerRequest,
				Intervals: []service.PricingInterval{
					{
						ID:              100,
						MinTokens:       0,
						MaxTokens:       intPtr(1000),
						TierLabel:       "1K",
						InputPrice:      float64Ptr(0.01),
						OutputPrice:     float64Ptr(0.02),
						CacheWritePrice: float64Ptr(0.003),
						CacheReadPrice:  float64Ptr(0.001),
						PerRequestPrice: float64Ptr(0.1),
						SortOrder:       1,
					},
					{
						ID:        101,
						MinTokens: 1000,
						MaxTokens: nil,
						TierLabel: "unlimited",
						SortOrder: 2,
					},
				},
			},
		},
	}

	resp := channelToResponse(ch)
	require.Len(t, resp.ModelPricing, 1)
	intervals := resp.ModelPricing[0].Intervals
	require.Len(t, intervals, 2)

	iv0 := intervals[0]
	require.Equal(t, int64(100), iv0.ID)
	require.Equal(t, 0, iv0.MinTokens)
	require.Equal(t, intPtr(1000), iv0.MaxTokens)
	require.Equal(t, "1K", iv0.TierLabel)
	require.Equal(t, float64Ptr(0.01), iv0.InputPrice)
	require.Equal(t, float64Ptr(0.02), iv0.OutputPrice)
	require.Equal(t, float64Ptr(0.003), iv0.CacheWritePrice)
	require.Equal(t, float64Ptr(0.001), iv0.CacheReadPrice)
	require.Equal(t, float64Ptr(0.1), iv0.PerRequestPrice)
	require.Equal(t, 1, iv0.SortOrder)

	iv1 := intervals[1]
	require.Equal(t, int64(101), iv1.ID)
	require.Equal(t, 1000, iv1.MinTokens)
	require.Nil(t, iv1.MaxTokens)
	require.Equal(t, "unlimited", iv1.TierLabel)
	require.Equal(t, 2, iv1.SortOrder)
}

func TestChannelToResponse_MultipleEntries(t *testing.T) {
	now := time.Now()
	ch := &service.Channel{
		ID:        1,
		Name:      "multi",
		CreatedAt: now,
		UpdatedAt: now,
		ModelPricing: []service.ChannelModelPricing{
			{
				ID:          1,
				Platform:    "anthropic",
				Models:      []string{"claude-sonnet-4"},
				BillingMode: service.BillingModeToken,
				InputPrice:  float64Ptr(0.003),
				OutputPrice: float64Ptr(0.015),
			},
			{
				ID:              2,
				Platform:        "openai",
				Models:          []string{"gpt-4", "gpt-4o"},
				BillingMode:     service.BillingModePerRequest,
				PerRequestPrice: float64Ptr(1.0),
			},
			{
				ID:               3,
				Platform:         "gemini",
				Models:           []string{"gemini-2.5-pro"},
				BillingMode:      service.BillingModeImage,
				ImageOutputPrice: float64Ptr(0.05),
				PerRequestPrice:  float64Ptr(0.2),
			},
		},
	}

	resp := channelToResponse(ch)
	require.Len(t, resp.ModelPricing, 3)

	require.Equal(t, int64(1), resp.ModelPricing[0].ID)
	require.Equal(t, "anthropic", resp.ModelPricing[0].Platform)
	require.Equal(t, []string{"claude-sonnet-4"}, resp.ModelPricing[0].Models)
	require.Equal(t, "token", resp.ModelPricing[0].BillingMode)

	require.Equal(t, int64(2), resp.ModelPricing[1].ID)
	require.Equal(t, "openai", resp.ModelPricing[1].Platform)
	require.Equal(t, []string{"gpt-4", "gpt-4o"}, resp.ModelPricing[1].Models)
	require.Equal(t, "per_request", resp.ModelPricing[1].BillingMode)

	require.Equal(t, int64(3), resp.ModelPricing[2].ID)
	require.Equal(t, "gemini", resp.ModelPricing[2].Platform)
	require.Equal(t, []string{"gemini-2.5-pro"}, resp.ModelPricing[2].Models)
	require.Equal(t, "image", resp.ModelPricing[2].BillingMode)
	require.Equal(t, float64Ptr(0.05), resp.ModelPricing[2].ImageOutputPrice)
}

// ---------------------------------------------------------------------------
// 2. pricingRequestToService
// ---------------------------------------------------------------------------

func TestPricingRequestToService_Defaults(t *testing.T) {
	tests := []struct {
		name      string
		req       channelModelPricingRequest
		wantField string // which default field to check
		wantValue string
	}{
		{
			name: "empty billing mode defaults to token",
			req: channelModelPricingRequest{
				Models:      []string{"m1"},
				BillingMode: "",
			},
			wantField: "BillingMode",
			wantValue: string(service.BillingModeToken),
		},
		{
			name: "empty platform stays empty",
			req: channelModelPricingRequest{
				Models:   []string{"m1"},
				Platform: "",
			},
			wantField: "Platform",
			wantValue: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pricingRequestToService([]channelModelPricingRequest{tt.req}, true)
			require.Len(t, result, 1)
			switch tt.wantField {
			case "BillingMode":
				require.Equal(t, service.BillingMode(tt.wantValue), result[0].BillingMode)
			case "Platform":
				require.Equal(t, tt.wantValue, result[0].Platform)
			}
		})
	}
}

func TestPricingRequestToService_WithAllFields(t *testing.T) {
	reqs := []channelModelPricingRequest{
		{
			Platform:           "openai",
			Models:             []string{"gpt-4", "gpt-4o"},
			BillingMode:        "per_request",
			InputPrice:         float64Ptr(0.01),
			OutputPrice:        float64Ptr(0.03),
			CacheWritePrice:    float64Ptr(0.005),
			CacheWrite1hPrice:  float64Ptr(0.008),
			CacheWrite12hPrice: float64Ptr(0.01),
			CacheReadPrice:     float64Ptr(0.002),
			ImageOutputPrice:   float64Ptr(0.04),
			PerRequestPrice:    float64Ptr(0.5),
		},
	}

	result := pricingRequestToService(reqs, true)
	require.Len(t, result, 1)
	r := result[0]
	require.Equal(t, "openai", r.Platform)
	require.Equal(t, []string{"gpt-4", "gpt-4o"}, r.Models)
	require.Equal(t, service.BillingModePerRequest, r.BillingMode)
	require.Equal(t, float64Ptr(0.01), r.InputPrice)
	require.Equal(t, float64Ptr(0.03), r.OutputPrice)
	require.Equal(t, float64Ptr(0.005), r.CacheWritePrice)
	require.Equal(t, float64Ptr(0.008), r.CacheWrite1hPrice)
	require.Equal(t, float64Ptr(0.01), r.CacheWrite12hPrice)
	require.Equal(t, float64Ptr(0.002), r.CacheReadPrice)
	require.Equal(t, float64Ptr(0.04), r.ImageOutputPrice)
	require.Equal(t, float64Ptr(0.5), r.PerRequestPrice)
}

func TestPricingRequestToService_WithIntervals(t *testing.T) {
	reqs := []channelModelPricingRequest{
		{
			Models:      []string{"m1"},
			BillingMode: "per_request",
			Intervals: []pricingIntervalRequest{
				{
					MinTokens:          0,
					MaxTokens:          intPtr(2000),
					TierLabel:          "small",
					InputPrice:         float64Ptr(0.01),
					OutputPrice:        float64Ptr(0.02),
					CacheWritePrice:    float64Ptr(0.003),
					CacheWrite1hPrice:  float64Ptr(0.006),
					CacheWrite12hPrice: float64Ptr(0),
					CacheReadPrice:     float64Ptr(0.001),
					PerRequestPrice:    float64Ptr(0.1),
					SortOrder:          1,
				},
				{
					MinTokens: 2000,
					MaxTokens: nil,
					TierLabel: "large",
					SortOrder: 2,
				},
			},
		},
	}

	result := pricingRequestToService(reqs, true)
	require.Len(t, result, 1)
	require.Len(t, result[0].Intervals, 2)

	iv0 := result[0].Intervals[0]
	require.Equal(t, 0, iv0.MinTokens)
	require.Equal(t, intPtr(2000), iv0.MaxTokens)
	require.Equal(t, "small", iv0.TierLabel)
	require.Equal(t, float64Ptr(0.01), iv0.InputPrice)
	require.Equal(t, float64Ptr(0.02), iv0.OutputPrice)
	require.Equal(t, float64Ptr(0.003), iv0.CacheWritePrice)
	require.Equal(t, float64Ptr(0.006), iv0.CacheWrite1hPrice)
	require.Equal(t, float64Ptr(0), iv0.CacheWrite12hPrice)
	require.Equal(t, float64Ptr(0.001), iv0.CacheReadPrice)
	require.Equal(t, float64Ptr(0.1), iv0.PerRequestPrice)
	require.Equal(t, 1, iv0.SortOrder)

	iv1 := result[0].Intervals[1]
	require.Equal(t, 2000, iv1.MinTokens)
	require.Nil(t, iv1.MaxTokens)
	require.Equal(t, "large", iv1.TierLabel)
	require.Equal(t, 2, iv1.SortOrder)
}

func TestPricingRequestToService_EmptySlice(t *testing.T) {
	result := pricingRequestToService([]channelModelPricingRequest{}, true)
	require.NotNil(t, result)
	require.Empty(t, result)
}

func TestPricingRequestToService_NilPriceFields(t *testing.T) {
	reqs := []channelModelPricingRequest{
		{
			Models:      []string{"m1"},
			BillingMode: "token",
			// all price fields are nil by default
		},
	}

	result := pricingRequestToService(reqs, true)
	require.Len(t, result, 1)
	r := result[0]
	require.Nil(t, r.InputPrice)
	require.Nil(t, r.OutputPrice)
	require.Nil(t, r.CacheWritePrice)
	require.Nil(t, r.CacheReadPrice)
	require.Nil(t, r.ImageOutputPrice)
	require.Nil(t, r.PerRequestPrice)
}

// Fast/Flex 只用于渠道售价；思考等级倍率可在账号统计规则中独立配置。
func TestPricingRequestToService_ReasoningEffortMultipliersNotGatedByFlag(t *testing.T) {
	req := channelModelPricingRequest{
		Models:                     []string{"gpt-5"},
		BillingMode:                "token",
		FastMultiplier:             float64Ptr(2.5),
		FlexMultiplier:             float64Ptr(0.5),
		ReasoningEffortMultipliers: map[string]float64{"high": 1.5, "max": 3},
	}

	allowed := pricingRequestToService([]channelModelPricingRequest{req}, true)
	require.Equal(t, float64Ptr(2.5), allowed[0].FastMultiplier)
	require.Equal(t, float64Ptr(0.5), allowed[0].FlexMultiplier)
	require.Equal(t, req.ReasoningEffortMultipliers, allowed[0].ReasoningEffortMultipliers)

	dropped := pricingRequestToService([]channelModelPricingRequest{req}, false)
	require.Nil(t, dropped[0].FastMultiplier)
	require.Nil(t, dropped[0].FlexMultiplier)
	require.Equal(t, req.ReasoningEffortMultipliers, dropped[0].ReasoningEffortMultipliers)
}

// 移植自上游 W handler/admin/channel_handler_test.go:498-513。
func TestPricingRequestAndResponse_UltrafastMultiplier(t *testing.T) {
	var req channelModelPricingRequest
	require.NoError(t, json.Unmarshal([]byte(`{"models":["gpt-6-astra"],"ultrafast_multiplier":1.25}`), &req))
	pricing := pricingRequestToService([]channelModelPricingRequest{req}, true)
	require.Equal(t, float64Ptr(1.25), pricing[0].UltrafastMultiplier)
	got := pricingToResponse(&pricing[0])
	require.Equal(t, float64Ptr(1.25), got.UltrafastMultiplier)
	data, err := json.Marshal(got)
	require.NoError(t, err)
	require.Contains(t, string(data), `"ultrafast_multiplier":1.25`)

	req = channelModelPricingRequest{}
	require.NoError(t, json.Unmarshal([]byte(`{"models":["gpt-6-astra"],"ultrafast_multiplier":0}`), &req))
	require.Error(t, binding.Validator.ValidateStruct(&req))
}

func TestPricingRequestAndResponse_ReasoningEffortMultipliers(t *testing.T) {
	var req channelModelPricingRequest
	require.NoError(t, json.Unmarshal([]byte(`{"models":["custom-model"],"reasoning_effort_multipliers":{"none":0.5,"high":1.5,"max":3}}`), &req))
	pricing := pricingRequestToService([]channelModelPricingRequest{req}, true)
	got := pricingToResponse(&pricing[0])
	require.Equal(t, map[string]float64{"none": 0.5, "high": 1.5, "max": 3}, got.ReasoningEffortMultipliers)
	data, err := json.Marshal(got)
	require.NoError(t, err)
	require.Contains(t, string(data), `"reasoning_effort_multipliers":{"high":1.5,"max":3,"none":0.5}`)
	require.NotContains(t, string(data), "max_reasoning_effort_multiplier")

	req = channelModelPricingRequest{}
	require.NoError(t, json.Unmarshal([]byte(`{"models":["custom-model"],"reasoning_effort_multipliers":{}}`), &req))
	pricing = pricingRequestToService([]channelModelPricingRequest{req}, true)
	require.Empty(t, pricing[0].ReasoningEffortMultipliers)
}

func TestChannelRequests_ReasoningEffortMultipliersInRulesAndUpdate(t *testing.T) {
	var create createChannelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"name":"c","model_pricing":[{"models":["m"],"reasoning_effort_multipliers":{"low":0.8}}],"account_stats_pricing_rules":[{"pricing":[{"models":["m"],"reasoning_effort_multipliers":{"xhigh":2}}]}]}`), &create))
	require.Equal(t, map[string]float64{"low": 0.8}, create.ModelPricing[0].ReasoningEffortMultipliers)
	require.Equal(t, map[string]float64{"xhigh": 2}, pricingRequestToService(create.AccountStatsPricingRules[0].Pricing, false)[0].ReasoningEffortMultipliers)

	var update updateChannelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"model_pricing":[{"models":["m"],"reasoning_effort_multipliers":{"minimal":0.5}}]}`), &update))
	require.NotNil(t, update.ModelPricing)
	require.Equal(t, map[string]float64{"minimal": 0.5}, pricingRequestToService(*update.ModelPricing, true)[0].ReasoningEffortMultipliers)
}

func TestPricingToResponse_TimePricing(t *testing.T) {
	require.Nil(t, timePricingToResponse(nil))

	resp := pricingToResponse(&service.ChannelModelPricing{
		Models: []string{"m1"},
		TimePricing: &service.ChannelTimePricing{
			Timezone:     "Asia/Shanghai",
			WeekdaysOnly: true,
			Periods: []service.ChannelTimePricingPeriod{
				{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
			},
		},
	})
	require.NotNil(t, resp.TimePricing)
	require.Equal(t, "Asia/Shanghai", resp.TimePricing.Timezone)
	require.True(t, resp.TimePricing.WeekdaysOnly)
	require.Len(t, resp.TimePricing.Periods, 1)
	require.Equal(t, "09:00", resp.TimePricing.Periods[0].StartTime)
	require.Equal(t, "12:00", resp.TimePricing.Periods[0].EndTime)
	require.Equal(t, 2.0, resp.TimePricing.Periods[0].Multiplier)
}

func TestTimePricingResponseAlwaysEmitsWeekdaysOnly(t *testing.T) {
	body, err := json.Marshal(pricingToResponse(&service.ChannelModelPricing{
		Models: []string{"m1"},
		TimePricing: &service.ChannelTimePricing{
			Timezone: "Asia/Shanghai",
			Periods:  []service.ChannelTimePricingPeriod{{StartTime: "09:00", EndTime: "12:00", Multiplier: 2}},
		},
	}))
	require.NoError(t, err)

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(body, &decoded))
	tp, ok := decoded["time_pricing"].(map[string]any)
	require.True(t, ok)
	require.Contains(t, tp, "weekdays_only")
	require.Equal(t, false, tp["weekdays_only"])
}

func TestPricingRequestToService_TimePricing(t *testing.T) {
	require.Nil(t, timePricingRequestToService(nil))

	result := pricingRequestToService([]channelModelPricingRequest{
		{
			Models: []string{"m1"},
			TimePricing: &channelTimePricingRequest{
				Timezone:     "Asia/Shanghai",
				WeekdaysOnly: true,
				Periods: []channelTimePricingPeriodRequest{
					{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
				},
			},
		},
	}, true)
	require.Len(t, result, 1)
	require.NotNil(t, result[0].TimePricing)
	require.Equal(t, "Asia/Shanghai", result[0].TimePricing.Timezone)
	require.True(t, result[0].TimePricing.WeekdaysOnly)
	require.Equal(t, []service.ChannelTimePricingPeriod{
		{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
	}, result[0].TimePricing.Periods)
}

// ---------------------------------------------------------------------------
// 3. SyncPricingModels handler
// ---------------------------------------------------------------------------

func setupSyncPricingModelsRouter(pricingSvc *service.PricingService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := &ChannelHandler{pricingService: pricingSvc}
	router.GET("/channels/pricing/sync-models", h.SyncPricingModels)
	return router
}

func TestSyncPricingModels_MissingPlatform(t *testing.T) {
	svc := service.NewPricingService(nil, nil)
	router := setupSyncPricingModelsRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/channels/pricing/sync-models", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSyncPricingModels_UnsupportedPlatform(t *testing.T) {
	svc := service.NewPricingService(nil, nil)
	router := setupSyncPricingModelsRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/channels/pricing/sync-models?platform=unknown", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSyncPricingModels_ValidPlatform_EmptyService(t *testing.T) {
	svc := service.NewPricingService(nil, nil)
	router := setupSyncPricingModelsRouter(svc)

	for _, platform := range []string{"anthropic", "openai", "gemini", "antigravity"} {
		req := httptest.NewRequest(http.MethodGet, "/channels/pricing/sync-models?platform="+platform, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, "platform=%s", platform)

		var body struct {
			Data struct {
				Models []string `json:"models"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.NotNil(t, body.Data.Models, "models must not be null for platform=%s", platform)
	}
}

// C24：ollama_cloud 故意不进 platformToLiteLLMProvider（LiteLLM 目录无 ollama
// 条目，加映射只会返回空列表 = 静默空池），必须保持 400 UNSUPPORTED_PLATFORM；
// 其余平台不受影响。
func TestSyncPricingModels_OllamaCloudUnsupported(t *testing.T) {
	svc := service.NewPricingService(nil, nil)
	router := setupSyncPricingModelsRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/channels/pricing/sync-models?platform="+service.PlatformOllamaCloud, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
	var body struct {
		Code   int    `json:"code"`
		Reason string `json:"reason"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, http.StatusBadRequest, body.Code)
	require.Equal(t, "UNSUPPORTED_PLATFORM", body.Reason)

	// 非回归：其它平台照常 200。
	for _, platform := range []string{"anthropic", "openai", service.PlatformOpenCodeGo} {
		req := httptest.NewRequest(http.MethodGet, "/channels/pricing/sync-models?platform="+platform, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code, "platform=%s", platform)
	}
}

func setupModelDefaultPricingRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := &ChannelHandler{billingService: service.NewBillingService(nil, nil)}
	router.GET("/channels/model-pricing", h.GetModelDefaultPricing)
	return router
}

func TestGetModelDefaultPricing_ReturnsFable51CacheTTLs(t *testing.T) {
	router := setupModelDefaultPricingRouter()
	req := httptest.NewRequest(http.MethodGet, "/channels/model-pricing?model=claude-fable-5-1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Data struct {
			Found                      bool               `json:"found"`
			CacheWritePrice            float64            `json:"cache_write_price"`
			CacheWrite1hPrice          *float64           `json:"cache_write_1h_price"`
			ReasoningEffortMultipliers map[string]float64 `json:"reasoning_effort_multipliers"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.True(t, body.Data.Found)
	require.InDelta(t, 12.5e-6, body.Data.CacheWritePrice, 1e-12)
	require.NotNil(t, body.Data.CacheWrite1hPrice)
	require.InDelta(t, 20e-6, *body.Data.CacheWrite1hPrice, 1e-12)
	require.Empty(t, body.Data.ReasoningEffortMultipliers)
}

func TestGetModelDefaultPricing_OmitsUnsupportedCache1hPrice(t *testing.T) {
	router := setupModelDefaultPricingRouter()
	req := httptest.NewRequest(http.MethodGet, "/channels/model-pricing?model=claude-sonnet-4", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Data struct {
			Found             bool     `json:"found"`
			CacheWrite1hPrice *float64 `json:"cache_write_1h_price"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.True(t, body.Data.Found)
	require.Nil(t, body.Data.CacheWrite1hPrice)
}

type emptyChannelListRepo struct{ service.ChannelRepository }

func (emptyChannelListRepo) List(context.Context, pagination.PaginationParams, string, string) ([]service.Channel, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}

func TestChannelListAdvertisesPricingSyncPlatforms(t *testing.T) {
	h := NewChannelHandler(service.NewChannelService(emptyChannelListRepo{}, nil, nil, nil), nil, nil)
	router := gin.New()
	router.GET("/channels", h.List)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/channels?page=1&page_size=5", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var envelope struct {
		Data struct {
			Items              []json.RawMessage
			Total, Page, Pages int
			PageSize           int      `json:"page_size"`
			Platforms          []string `json:"pricing_sync_platforms"`
		}
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
	data := envelope.Data
	require.NotNil(t, data.Items)
	require.Zero(t, data.Total)
	require.Equal(t, 1, data.Page)
	require.Equal(t, 5, data.PageSize)
	require.Equal(t, 1, data.Pages)
	require.Equal(t, []string{"anthropic", "antigravity", "deepseek", "gemini", "grok", "kimi", "minimax", "openai", "opencode_go", "typesafe", "zhipu"}, data.Platforms)
}

func TestGetModelDefaultPricing_IncludesCacheWrite12hAnd1hPricesWhenAvailable(t *testing.T) {
	router := setupModelDefaultPricingRouter()

	t.Run("gpt-5.6-sol includes cache_write_12h_price", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/channels/model-pricing?model=gpt-5.6-sol", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var resp struct {
			Data struct {
				Found              bool     `json:"found"`
				InputPrice         float64  `json:"input_price"`
				CacheWrite12hPrice *float64 `json:"cache_write_12h_price"`
				CacheWrite1hPrice  *float64 `json:"cache_write_1h_price"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.True(t, resp.Data.Found)
		require.NotNil(t, resp.Data.CacheWrite12hPrice)
		require.InDelta(t, resp.Data.InputPrice*2.5, *resp.Data.CacheWrite12hPrice, 1e-12)
		require.Nil(t, resp.Data.CacheWrite1hPrice)
	})

	t.Run("claude-sonnet-4 omits unset cache_write_12h_price", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/channels/model-pricing?model=claude-sonnet-4", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var resp struct {
			Data struct {
				Found              bool     `json:"found"`
				CacheWrite12hPrice *float64 `json:"cache_write_12h_price"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.True(t, resp.Data.Found)
		require.Nil(t, resp.Data.CacheWrite12hPrice)
	})
}
