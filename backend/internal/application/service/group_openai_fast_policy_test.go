package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
)

func openAIFastTestGroup(platform string, force, free bool) *Group {
	return &Group{
		ID:              7,
		Platform:        platform,
		Status:          StatusActive,
		Hydrated:        true,
		ForceOpenAIFast: force,
		FreeOpenAIFast:  free,
	}
}

func TestSanitizeGroupOpenAIFastClearsUnsupportedPlatform(t *testing.T) {
	anthropic := &Group{Platform: PlatformAnthropic, ForceOpenAIFast: true, FreeOpenAIFast: true}
	sanitizeGroupOpenAIFast(anthropic)
	require.False(t, anthropic.ForceOpenAIFast)
	require.False(t, anthropic.FreeOpenAIFast)

	for _, platform := range []string{PlatformOpenAI, PlatformComposite} {
		group := &Group{Platform: platform, ForceOpenAIFast: true, FreeOpenAIFast: true}
		sanitizeGroupOpenAIFast(group)
		require.True(t, group.ForceOpenAIFast, "platform %s must keep force flag", platform)
		require.True(t, group.FreeOpenAIFast, "platform %s must keep free flag", platform)
	}
}

func TestOpenAIGroupForcesFastRequiresTrustedOpenAIGroup(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}

	require.False(t, openAIGroupForcesFast(context.Background(), account), "missing group must not force")

	ctxWithGroup := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, true, false))
	require.True(t, openAIGroupForcesFast(ctxWithGroup, account))

	ctxDisabled := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, false, false))
	require.False(t, openAIGroupForcesFast(ctxDisabled, account))

	ctxComposite := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformComposite, true, false))
	require.True(t, openAIGroupForcesFast(ctxComposite, account))

	// 非 OpenAI 账号（如 Grok）不参与 OpenAI 分组 Fast 策略。
	require.False(t, openAIGroupForcesFast(ctxWithGroup, &Account{Platform: PlatformGrok, Type: AccountTypeAPIKey}))

	// 未水合的分组不生效。
	unhydrated := openAIFastTestGroup(PlatformOpenAI, true, false)
	unhydrated.Hydrated = false
	ctxUnhydrated := context.WithValue(context.Background(), ctxkey.Group, unhydrated)
	require.False(t, openAIGroupForcesFast(ctxUnhydrated, account))
}

func TestApplyOpenAIFastPolicyToBodyForcesGroupPriority(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	ctx := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, true, false))

	updated, err := svc.applyOpenAIFastPolicyToBody(ctx, account, "gpt-5.5", []byte(`{"model":"gpt-5.5","service_tier":"flex"}`))
	require.NoError(t, err)
	require.Equal(t, OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())

	// 客户端未声明档位时，分组强制也应写入 priority。
	updated, err = svc.applyOpenAIFastPolicyToBody(ctx, account, "gpt-5.5", []byte(`{"model":"gpt-5.5"}`))
	require.NoError(t, err)
	require.Equal(t, OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())

	// 未开启分组强制时保持原样。
	ctxOff := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, false, false))
	updated, err = svc.applyOpenAIFastPolicyToBody(ctxOff, account, "gpt-5.5", []byte(`{"model":"gpt-5.5"}`))
	require.NoError(t, err)
	require.False(t, gjson.GetBytes(updated, "service_tier").Exists())
}

func TestGroupBillsOpenAIFastAtStandardMatrix(t *testing.T) {
	openAIAccount := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}

	require.True(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformOpenAI, false, true)}, openAIAccount, "priority"))
	require.True(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformComposite, false, true)}, openAIAccount, "fast"))

	// 分组未开启 free fast。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformOpenAI, false, false)}, openAIAccount, "priority"))
	// 非 Standard 之外的档位不触发。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformOpenAI, false, true)}, openAIAccount, "flex"))
	// 非 OpenAI 账号不触发。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformComposite, false, true)}, &Account{Platform: PlatformGrok, Type: AccountTypeAPIKey}, "priority"))
	// 平台不支持时不触发。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformAnthropic, false, true)}, openAIAccount, "priority"))
}

// newOpenAIFastForwardServiceForTest 构造只依赖假上游的最小 Forward 环境，
// 用于断言网关真正发给上游的 JSON body。
func newOpenAIFastForwardServiceForTest(upstream *httpUpstreamRecorder) *OpenAIGatewayService {
	cfg := &config.Config{}
	cfg.Security.URLAllowlist.Enabled = false
	return &OpenAIGatewayService{cfg: cfg, httpUpstream: upstream}
}

func openAIFastForwardAccount() *Account {
	return &Account{
		ID:          610,
		Name:        "fast-forward-apikey",
		Platform:    PlatformOpenAI,
		Type:        AccountTypeAPIKey,
		Concurrency: 1,
		Credentials: map[string]any{
			"api_key":  "sk-fast-forward",
			"base_url": "https://example.com",
		},
		Extra: map[string]any{"use_responses_api": true},
	}
}

func openAIFastForwardContext(group *Group) (context.Context, *gin.Context) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/openai/v1/responses", nil)
	SetOpenAIClientTransport(c, OpenAIClientTransportHTTP)
	return context.WithValue(c.Request.Context(), ctxkey.Group, group), c
}

func openAIFastForwardUpstream() *httpUpstreamRecorder {
	return &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body: io.NopCloser(strings.NewReader(
			`{"id":"resp_fast","object":"response","model":"gpt-5.6-sol","status":"completed","output":[],"usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15}}`,
		)),
	}}
}

// 分组开启 force_openai_fast 时，客户端即使不声明档位，上游也必须收到 service_tier=priority。
func TestForwardGroupForcedFastSendsPriorityUpstream(t *testing.T) {
	upstream := openAIFastForwardUpstream()
	svc := newOpenAIFastForwardServiceForTest(upstream)
	ctx, c := openAIFastForwardContext(openAIFastTestGroup(PlatformOpenAI, true, false))

	result, err := svc.Forward(ctx, c, openAIFastForwardAccount(), []byte(
		`{"model":"gpt-5.6-sol","stream":false,"input":"hello"}`,
	))

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, OpenAIFastTierPriority, gjson.GetBytes(upstream.lastBody, "service_tier").String())
	// 计费侧必须拿到 priority，才能命中免费 Fast 的 Standard 重算。
	require.NotNil(t, result.ServiceTier)
	require.Equal(t, OpenAIFastTierPriority, *result.ServiceTier)
}

// 分组未开启时不得凭空写入 service_tier，保持客户端原始请求语义。
func TestForwardDoesNotInventServiceTierWithoutGroupForce(t *testing.T) {
	upstream := openAIFastForwardUpstream()
	svc := newOpenAIFastForwardServiceForTest(upstream)
	ctx, c := openAIFastForwardContext(openAIFastTestGroup(PlatformOpenAI, false, false))

	result, err := svc.Forward(ctx, c, openAIFastForwardAccount(), []byte(
		`{"model":"gpt-5.6-sol","stream":false,"input":"hello"}`,
	))

	require.NoError(t, err)
	require.NotNil(t, result)
	require.False(t, gjson.GetBytes(upstream.lastBody, "service_tier").Exists())
}

// WebSocket 分支：分组强制 Fast 时 response.create 帧必须先写入 priority，
// 再交由全局策略判定；其他帧类型不受影响。
func TestWSResponseCreateGroupForcedFastWritesPriority(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	ctx := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, true, false))

	updated, blocked, err := svc.applyOpenAIFastPolicyToWSResponseCreate(
		ctx, account, "gpt-5.6-sol", []byte(`{"type":"response.create","model":"gpt-5.6-sol"}`),
	)
	require.NoError(t, err)
	require.Nil(t, blocked)
	require.Equal(t, OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())

	// 非 response.create 帧不得被改写。
	frame := []byte(`{"type":"response.cancel","model":"gpt-5.6-sol"}`)
	updated, blocked, err = svc.applyOpenAIFastPolicyToWSResponseCreate(ctx, account, "gpt-5.6-sol", frame)
	require.NoError(t, err)
	require.Nil(t, blocked)
	require.Equal(t, string(frame), string(updated))
}

// 免费 Fast：上游账务仍按 priority 的 TotalCost 记录，但向用户收取 Standard 价。
func TestRecordUsageFreeOpenAIFastChargesStandard(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(
		usageRepo,
		&openAIRecordUsageUserRepoStub{},
		&openAIRecordUsageSubRepoStub{},
		nil,
	)
	svc.resolver = NewModelPricingResolver(nil, svc.billingService)
	groupID := int64(77)
	serviceTier := "priority"
	tokens := UsageTokens{InputTokens: 100, OutputTokens: 50}
	inputPrice := 0.001
	outputPrice := 0.002
	fastMultiplier := 3.0
	apiKey := &APIKey{
		ID:      1020,
		GroupID: &groupID,
		Group: &Group{
			ID: groupID, Platform: PlatformOpenAI, Status: StatusActive,
			Hydrated: true, RateMultiplier: 0.5, FreeOpenAIFast: true,
			ModelPricing: []ChannelModelPricing{{
				Platform:       PlatformOpenAI,
				Models:         []string{"gpt-5.6-sol"},
				BillingMode:    BillingModeToken,
				InputPrice:     &inputPrice,
				OutputPrice:    &outputPrice,
				FastMultiplier: &fastMultiplier,
			}},
		},
	}
	// 鉴权快照在还原分组时会建立渠道价索引，这里显式模拟同一状态。
	apiKey.Group.compileModelPricingIndex()

	err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID:   "resp_free_fast",
			ServiceTier: &serviceTier,
			Usage:       OpenAIUsage{InputTokens: tokens.InputTokens, OutputTokens: tokens.OutputTokens},
			Model:       "gpt-5.6-sol",
			Duration:    time.Second,
		},
		APIKey:  apiKey,
		User:    &User{ID: 2020},
		Account: &Account{ID: 3020, Platform: PlatformOpenAI, Type: AccountTypeOAuth},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, "priority", *usageRepo.lastLog.ServiceTier)
	require.InDelta(t, 0.5, usageRepo.lastLog.RateMultiplier, 1e-12)

	standardTotal := float64(tokens.InputTokens)*inputPrice + float64(tokens.OutputTokens)*outputPrice
	require.InDelta(t, standardTotal*fastMultiplier, usageRepo.lastLog.TotalCost, 1e-10)
	require.InDelta(t, standardTotal*0.5, usageRepo.lastLog.ActualCost, 1e-10)
}

func TestFreeFastResponseModelUsesRequestTime(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hour     int
		conflict bool
		standard float64
	}{
		{"discounted response", 9, false, 0.05},
		{"full price response", 10, false, 0.10},
		{"conflict keeps baseline", 9, true, 0.40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			users := &openAIRecordUsageUserRepoStub{}
			svc := newOpenAIRecordUsageServiceForTest(logs, users, &openAIRecordUsageSubRepoStub{}, nil)
			id := int64(77)
			base, actual, fast := 0.004, 0.001, 3.0
			channel := Channel{ID: 9, Status: StatusActive, GroupIDs: []int64{id}, ModelPricing: []ChannelModelPricing{
				{Platform: PlatformOpenAI, Models: []string{"gpt-5.5"}, BillingMode: BillingModeToken, InputPrice: &base, FastMultiplier: &fast},
				{Platform: PlatformOpenAI, Models: []string{"gpt-5.4-nano"}, BillingMode: BillingModeToken, InputPrice: &actual, FastMultiplier: &fast,
					TimePricing: &ChannelTimePricing{Timezone: "UTC", Periods: []ChannelTimePricingPeriod{
						{StartTime: "09:00", EndTime: "10:00", Multiplier: 0.5},
					}}},
			}}
			svc.channelService = &ChannelService{}
			svc.channelService.cache.Store(populateChannelCache([]Channel{channel}, map[int64]string{id: PlatformOpenAI}))
			svc.resolver = NewModelPricingResolver(svc.channelService, svc.billingService)
			tier := "priority"
			err := svc.RecordUsage(t.Context(), &OpenAIRecordUsageInput{
				PricingAt: time.Date(2026, 12, 18, tc.hour, 0, 0, 0, time.UTC),
				Result: &OpenAIForwardResult{RequestID: "free-fast", Model: "gpt-5.5", UpstreamModel: "gpt-5.5",
					UpstreamResponseModel: "gpt-5.4-nano", UpstreamResponseModelConflict: tc.conflict,
					ServiceTier: &tier, Usage: OpenAIUsage{InputTokens: 100}},
				APIKey: &APIKey{ID: 10, GroupID: &id, Group: &Group{ID: id, Platform: PlatformOpenAI,
					Status: StatusActive, Hydrated: true, RateMultiplier: 0.5, FreeOpenAIFast: true}},
				User: &User{ID: 20}, Account: &Account{ID: 30, Platform: PlatformOpenAI, Type: AccountTypeOAuth},
				ChannelUsageFields: ChannelUsageFields{ChannelID: 9, OriginalModel: "gpt-5.5", ChannelMappedModel: "gpt-5.5", BillingModelSource: BillingModelSourceResponse},
			})
			require.NoError(t, err)
			require.NotNil(t, logs.lastLog)
			require.InDelta(t, tc.standard*fast, logs.lastLog.TotalCost, 1e-10)
			require.InDelta(t, tc.standard*0.5, logs.lastLog.ActualCost, 1e-10)
			require.InDelta(t, tc.standard*0.5, users.lastAmount, 1e-10)
		})
	}
}
