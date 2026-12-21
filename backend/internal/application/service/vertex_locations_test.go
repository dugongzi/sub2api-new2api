package service

import (
	"context"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVertexAPIHost(t *testing.T) {
	require.Equal(t, "aiplatform.googleapis.com", vertexAPIHost("global"))
	require.Equal(t, "aiplatform.us.rep.googleapis.com", vertexAPIHost("us"))
	require.Equal(t, "aiplatform.eu.rep.googleapis.com", vertexAPIHost("eu"))
	require.Equal(t, "us-central1-aiplatform.googleapis.com", vertexAPIHost("us-central1"))
}

func TestAccountVertexLocationResolvesMultiRegionPerModel(t *testing.T) {
	account := func(creds map[string]any) *Account {
		return &Account{Platform: PlatformGemini, Type: AccountTypeServiceAccount, Credentials: creds}
	}
	us := account(map[string]any{"location": "us"})
	require.Equal(t, "us", us.VertexLocation("gemini-3.7-flash"))
	require.Equal(t, "us", us.VertexLocation("publishers/google/models/gemini-3.8-flash"))
	require.Equal(t, "global", us.VertexLocation("gemini-3.1-pro-preview"))
	require.Equal(t, "global", us.VertexLocation("gemini-2.5-flash"))
	require.Equal(t, "global", us.VertexLocation(""))

	eu := account(map[string]any{"vertex_location": "eu"})
	require.Equal(t, "eu", eu.VertexLocation("gemini-3.1-flash-lite"))
	require.Equal(t, "global", eu.VertexLocation("gemini-3-pro-image"))

	regional := account(map[string]any{"location": "us-central1"})
	require.Equal(t, "us-central1", regional.VertexLocation("gemini-3.1-pro-preview"))
	require.Equal(t, "us-central1", regional.VertexLocation(""))

	global := account(map[string]any{"location": "global"})
	require.Equal(t, "global", global.VertexLocation("gemini-3.7-flash"))

	override := account(map[string]any{"location": "us", "vertex_model_locations": map[string]any{"gemini-3.7-flash": "global", "gemini-2.5-flash": "us"}})
	require.Equal(t, "global", override.VertexLocation("gemini-3.7-flash"))
	require.Equal(t, "us", override.VertexLocation("gemini-2.5-flash"))
	require.Equal(t, "us", override.VertexLocation("gemini-3.8-flash"))

	require.Equal(t, vertexDefaultLocation, account(nil).VertexLocation("gemini-3.7-flash"))

	anthropic := &Account{Platform: PlatformAnthropic, Type: AccountTypeServiceAccount, Credentials: map[string]any{"location": "us"}}
	require.Equal(t, "us", anthropic.VertexLocation("claude-sonnet-4-5@20250929"))
}

func TestBuildVertexGeminiAccountURLMultiRegion(t *testing.T) {
	account := &Account{Platform: PlatformGemini, Type: AccountTypeServiceAccount, Credentials: map[string]any{"project_id": "p1", "location": "us"}}

	got, err := buildVertexGeminiAccountURL(account, "gemini-3.7-flash", "streamGenerateContent", true, "")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.us.rep.googleapis.com/v1/projects/p1/locations/us/publishers/google/models/gemini-3.7-flash:streamGenerateContent?alt=sse", got)

	got, err = buildVertexGeminiAccountURL(account, "gemini-3.1-pro-preview", "generateContent", false, "")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/projects/p1/locations/global/publishers/google/models/gemini-3.1-pro-preview:generateContent", got)

	got, err = buildVertexGeminiAccountURL(account, "gemini-3.7-flash", "generateContent", false, "global")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/projects/p1/locations/global/publishers/google/models/gemini-3.7-flash:generateContent", got)

	global := &Account{Platform: PlatformGemini, Type: AccountTypeServiceAccount, Credentials: map[string]any{"project_id": "p1", "location": "global"}}
	got, err = buildVertexGeminiAccountURL(global, "gemini-3.7-flash", "countTokens", false, "us")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.us.rep.googleapis.com/v1/projects/p1/locations/us/publishers/google/models/gemini-3.7-flash:countTokens", got)
}

func TestBuildVertexAnthropicURLMultiRegionHost(t *testing.T) {
	got, err := buildVertexAnthropicURL("my-project", "us", "claude-sonnet-4-5@20250929", true)
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.us.rep.googleapis.com/v1/projects/my-project/locations/us/publishers/anthropic/models/claude-sonnet-4-5@20250929:streamRawPredict", got)
}

func TestGeminiCachedContentLocationInBody(t *testing.T) {
	cases := map[string]string{
		`{"cachedContent":"projects/123/locations/us/cachedContents/456","contents":[]}`:               "us",
		`{"contents":[],"cachedContent":"projects/p-1/locations/global/cachedContents/456"}`:           "global",
		`{"generateContentRequest":{"cachedContent":"projects/123/locations/eu/cachedContents/9"}}`:    "eu",
		`{"cachedContent":"cachedContents/abc","contents":[]}`:                                         "",
		`{"contents":[{"role":"user","parts":[{"text":"projects/1/locations/us/cachedContents/2"}]}]}`: "",
		`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`:                                       "",
		`{"cachedContent":"projects/123/locations/us/cachedContents/../x","contents":[]}`:              "",
	}
	for body, want := range cases {
		require.Equal(t, want, geminiCachedContentLocationInBody([]byte(body)), body)
	}
}

func TestGeminiCachedContentVertexURLsMultiRegion(t *testing.T) {
	account := &Account{Platform: PlatformGemini, Type: AccountTypeServiceAccount, Credentials: map[string]any{"project_id": "proj-1", "location": "us"}}

	model, err := GeminiCachedContentUpstreamModelResource(account, "gemini-3.7-flash")
	require.NoError(t, err)
	require.Equal(t, "projects/proj-1/locations/us/publishers/google/models/gemini-3.7-flash", model)

	collection, err := geminiCachedContentCollectionURL(account, "", "gemini-3.7-flash")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.us.rep.googleapis.com/v1/projects/proj-1/locations/us/cachedContents", collection)

	model, err = GeminiCachedContentUpstreamModelResource(account, "gemini-3.1-pro-preview")
	require.NoError(t, err)
	require.Equal(t, "projects/proj-1/locations/global/publishers/google/models/gemini-3.1-pro-preview", model)

	collection, err = geminiCachedContentCollectionURL(account, "", "gemini-3.1-pro-preview")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/projects/proj-1/locations/global/cachedContents", collection)

	resource, err := geminiCachedContentResourceURL(account, "", "projects/123/locations/us/cachedContents/456")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.us.rep.googleapis.com/v1/projects/123/locations/us/cachedContents/456", resource)

	resource, err = geminiCachedContentResourceURL(account, "", "projects/123/locations/global/cachedContents/456")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/projects/123/locations/global/cachedContents/456", resource)
}

func TestBuildVertexPublisherModelsURLMultiRegionHost(t *testing.T) {
	u, err := buildVertexPublisherModelsURL("eu", "")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.eu.rep.googleapis.com/v1beta1/publishers/google/models?pageSize=300", u)
}

func TestBuildVertexBatchPredictionJobsEndpointMultiRegionHost(t *testing.T) {
	got, err := BuildVertexBatchPredictionJobsEndpoint("", "my-project", "us")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.us.rep.googleapis.com/v1/projects/my-project/locations/us/batchPredictionJobs", got)
}

func TestVertexUpstreamPriceMultiplier(t *testing.T) {
	gemini := func(creds map[string]any) *Account {
		return &Account{Platform: PlatformGemini, Type: AccountTypeServiceAccount, Credentials: creds}
	}
	us := gemini(map[string]any{"project_id": "p1", "location": "us"})
	require.InDelta(t, 1.1, VertexUpstreamPriceMultiplier(us, "gemini-3.7-flash", ""), 1e-12)
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(us, "gemini-3.1-pro-preview", ""), 1e-12)
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(us, "gemini-3.7-flash", "global"), 1e-12)

	eu := gemini(map[string]any{"project_id": "p1", "location": "eu"})
	require.InDelta(t, 1.1, VertexUpstreamPriceMultiplier(eu, "gemini-3.5-flash-lite", ""), 1e-12)

	global := gemini(map[string]any{"project_id": "p1", "location": "global"})
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(global, "gemini-3.7-flash", ""), 1e-12)
	require.InDelta(t, 1.1, VertexUpstreamPriceMultiplier(global, "gemini-3.7-flash", "us"), 1e-12)

	regional := gemini(map[string]any{"project_id": "p1", "location": "us-central1"})
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(regional, "gemini-3.7-flash", ""), 1e-12)

	express := gemini(map[string]any{"auth_mode": "apikey", "api_key": "k", "location": "us"})
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(express, "gemini-3.7-flash", ""), 1e-12)

	aiStudio := &Account{Platform: PlatformGemini, Type: AccountTypeAPIKey, Credentials: map[string]any{"location": "us"}}
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(aiStudio, "gemini-3.7-flash", ""), 1e-12)

	anthropic := &Account{Platform: PlatformAnthropic, Type: AccountTypeServiceAccount, Credentials: map[string]any{"location": "us"}}
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(anthropic, "gemini-3.7-flash", ""), 1e-12)
	require.InDelta(t, 1.0, VertexUpstreamPriceMultiplier(nil, "gemini-3.7-flash", ""), 1e-12)
}

func TestApplyUpstreamPriceFactor(t *testing.T) {
	t.Parallel()
	result := &ForwardResult{UpstreamPriceMultiplier: 1.1}
	cost := &CostBreakdown{InputCost: 1, TotalCost: 1, ActualCost: 2}
	applyUpstreamPriceFactor(cost, result, nil)
	require.InDelta(t, 1.1, cost.TotalCost, 1e-12)
	require.InDelta(t, 2.2, cost.ActualCost, 1e-12)

	admin := &CostBreakdown{TotalCost: 1, ActualCost: 1}
	applyUpstreamPriceFactor(admin, result, &ResolvedPricing{Source: PricingSourceChannel})
	require.InDelta(t, 1.0, admin.TotalCost, 1e-12)

	perRequest := &CostBreakdown{TotalCost: 1, ActualCost: 1, BillingMode: string(BillingModePerRequest)}
	applyUpstreamPriceFactor(perRequest, result, nil)
	require.InDelta(t, 1.0, perRequest.TotalCost, 1e-12)

	unset := &CostBreakdown{TotalCost: 1, ActualCost: 1}
	applyUpstreamPriceFactor(unset, &ForwardResult{}, nil)
	require.InDelta(t, 1.0, unset.TotalCost, 1e-12)
}

func TestLegacyGeminiMarginalLongContextIsOptIn(t *testing.T) {
	t.Parallel()
	input := &RecordUsageLongContextInput{LongContextThreshold: 200000, LongContextMultiplier: 2}
	require.Nil(t, (&GatewayService{cfg: &config.Config{}}).legacyLongContextOpts(input))

	cfg := &config.Config{}
	cfg.Pricing.GeminiLegacyMarginalLongContext = true
	opts := (&GatewayService{cfg: cfg}).legacyLongContextOpts(input)
	require.NotNil(t, opts)
	require.Equal(t, 200000, opts.LongContextThreshold)
}

func TestConfiguredVertexCacheLocation(t *testing.T) {
	cfg := &config.Config{}
	account := &Account{Platform: PlatformGemini, Type: AccountTypeServiceAccount, Credentials: map[string]any{"project_id": "p1", "location": "global"}}
	cfg.Pricing.VertexMultiRegionPriceMultiplier = 1.25
	require.Equal(t, 1.25, GeminiCacheCreationPriceMultiplier(cfg, account, "gemini-3.7-flash", "projects/p1/locations/us/cachedContents/123"))
	require.Equal(t, 1.0, GeminiCacheCreationPriceMultiplier(cfg, account, "gemini-3.7-flash", "projects/p1/locations/global/cachedContents/123"))
	cfg.Pricing.VertexMultiRegionPriceMultiplier = 1
	require.Equal(t, 1.0, GeminiCacheCreationPriceMultiplier(cfg, account, "gemini-3.7-flash", "projects/p1/locations/us/cachedContents/123"))
}

func TestUpstreamPriceMultiplierScalesTokenCostOnly(t *testing.T) {
	pricing := &PricingService{}
	data, err := pricing.parsePricingData([]byte(`{"gemini-3.7-flash":{"litellm_provider":"gemini","input_cost_per_token":0.00000075,
		"output_cost_per_token":0.00000375,"cache_read_input_token_cost":0.000000075,"cache_storage_cost_per_token_per_hour":0.000001}}`))
	require.NoError(t, err)
	pricing.pricingData = data
	gateway := &GatewayService{billingService: NewBillingService(&config.Config{}, pricing)}
	groupID := int64(3)
	apiKey := &APIKey{GroupID: &groupID, Group: &Group{ID: groupID, Hydrated: true}}

	const (
		inputTokens  = 10000
		outputTokens = 1000
		cacheTokens  = 5000
		tokenHours   = 20000.0
	)
	baseInput := inputTokens * 0.00000075
	baseOutput := outputTokens * 0.00000375
	baseCacheRead := cacheTokens * 0.000000075
	storage := tokenHours * 0.000001

	cost := gateway.calculateRecordUsageCost(context.Background(), &ForwardResult{
		Model:                   "gemini-3.7-flash",
		Usage:                   ClaudeUsage{InputTokens: inputTokens, OutputTokens: outputTokens, CacheReadInputTokens: cacheTokens},
		CacheStorageTokenHours:  tokenHours,
		UpstreamPriceMultiplier: 1.1,
	}, apiKey, "gemini-3.7-flash", 2, 2, nil)
	require.InDelta(t, baseInput*1.1, cost.InputCost, 1e-12)
	require.InDelta(t, baseOutput*1.1, cost.OutputCost, 1e-12)
	require.InDelta(t, baseCacheRead*1.1, cost.CacheReadCost, 1e-12)
	tokenTotal := (baseInput + baseOutput + baseCacheRead) * 1.1
	require.InDelta(t, tokenTotal+storage, cost.TotalCost, 1e-12)
	require.InDelta(t, (tokenTotal+storage)*2, cost.ActualCost, 1e-12)

	unset := gateway.calculateRecordUsageCost(context.Background(), &ForwardResult{
		Model: "gemini-3.7-flash",
		Usage: ClaudeUsage{InputTokens: inputTokens, OutputTokens: outputTokens, CacheReadInputTokens: cacheTokens},
	}, apiKey, "gemini-3.7-flash", 1, 1, nil)
	require.InDelta(t, baseInput+baseOutput+baseCacheRead, unset.TotalCost, 1e-12)

	storageOnly := gateway.calculateRecordUsageCost(context.Background(), &ForwardResult{
		Model:                   "gemini-3.7-flash",
		CacheStorageTokenHours:  tokenHours,
		UpstreamPriceMultiplier: 1.1,
	}, apiKey, "gemini-3.7-flash", 1, 1, nil)
	require.InDelta(t, storage, storageOnly.TotalCost, 1e-12)
}

// 管理员配置的分组价/渠道价是最终价，多区域端点倍数只作用于默认模型价。
func TestUpstreamPriceMultiplierSkipsConfiguredPricing(t *testing.T) {
	pricing := &PricingService{}
	data, err := pricing.parsePricingData([]byte(`{"gemini-3.7-flash":{"litellm_provider":"gemini","input_cost_per_token":0.00000075,
		"output_cost_per_token":0.00000375,"cache_read_input_token_cost":0.000000075}}`))
	require.NoError(t, err)
	pricing.pricingData = data
	billing := NewBillingService(&config.Config{}, pricing)
	gateway := &GatewayService{billingService: billing, resolver: NewModelPricingResolver(nil, billing)}

	const (
		inputTokens  = 10000
		outputTokens = 1000
	)
	usage := ClaudeUsage{InputTokens: inputTokens, OutputTokens: outputTokens}
	groupInput, groupOutput := 0.000002, 0.000008
	groupID := int64(5)
	configured := &APIKey{GroupID: &groupID, Group: &Group{ID: groupID, Hydrated: true, ModelPricing: []ChannelModelPricing{{
		Models: []string{"gemini-3.7-flash"}, BillingMode: BillingModeToken, InputPrice: &groupInput, OutputPrice: &groupOutput,
	}}}}
	cost := gateway.calculateRecordUsageCost(context.Background(), &ForwardResult{
		Model: "gemini-3.7-flash", Usage: usage, UpstreamPriceMultiplier: 1.1,
	}, configured, "gemini-3.7-flash", 1, 1, nil)
	require.InDelta(t, inputTokens*groupInput+outputTokens*groupOutput, cost.TotalCost, 1e-12)

	defaultGroupID := int64(6)
	defaultPriced := &APIKey{GroupID: &defaultGroupID, Group: &Group{ID: defaultGroupID, Hydrated: true}}
	cost = gateway.calculateRecordUsageCost(context.Background(), &ForwardResult{
		Model: "gemini-3.7-flash", Usage: usage, UpstreamPriceMultiplier: 1.1,
	}, defaultPriced, "gemini-3.7-flash", 1, 1, nil)
	require.InDelta(t, (inputTokens*0.00000075+outputTokens*0.00000375)*1.1, cost.TotalCost, 1e-12)
}
