package service

import (
	"context"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
)

// cacheStoragePrice 返回计费模型的显式缓存存储单价；计费模型未配置时依次回退到实际转发模型与请求模型。
func (s *GatewayService) cacheStoragePrice(result *ForwardResult, billingModel string) float64 {
	if result == nil || s.billingService == nil {
		return 0
	}
	for _, model := range []string{billingModel, result.UpstreamModel, result.Model} {
		if strings.TrimSpace(model) == "" {
			continue
		}
		if price := s.billingService.CacheStoragePricePerTokenHour(model); price > 0 && !math.IsInf(price, 0) {
			return price
		}
	}
	return 0
}

// cacheStorageCost 返回 result 的显式缓存存储费（USD，倍率前）。
func (s *GatewayService) cacheStorageCost(result *ForwardResult, billingModel string) float64 {
	if result == nil || result.CacheStorageTokenHours <= 0 {
		return 0
	}
	cost := result.CacheStorageTokenHours * s.cacheStoragePrice(result, billingModel)
	if math.IsNaN(cost) || math.IsInf(cost, 0) {
		return 0
	}
	return cost
}

// StableGrokAudioBillingRequestID is the durable usage_logs / dedup key for one
// voice HTTP call (TTS/STT). Prefer an upstream request id when present.
func StableGrokAudioBillingRequestID(upstreamRequestID string) string {
	upstreamRequestID = strings.TrimSpace(upstreamRequestID)
	if strings.HasPrefix(upstreamRequestID, "grok_audio:") {
		return upstreamRequestID
	}
	if upstreamRequestID == "" {
		upstreamRequestID = generateRequestID()
	}
	return "grok_audio:" + upstreamRequestID
}

// StableGrokRealtimeBillingRequestID is the durable usage_logs / dedup key for
// one realtime WebSocket session.
func StableGrokRealtimeBillingRequestID(sessionID string) string {
	sessionID = strings.TrimSpace(sessionID)
	if strings.HasPrefix(sessionID, "grok_realtime:") {
		return sessionID
	}
	if sessionID == "" {
		sessionID = generateRequestID()
	}
	return "grok_realtime:" + sessionID
}

// isCacheStorageOnlyResult 判断 result 是否只有显式缓存存储费（延长有效期）：不含 token 用量，不算一次模型请求。
func isCacheStorageOnlyResult(result *ForwardResult) bool {
	u := result.Usage
	return result.CacheStorageTokenHours > 0 && u.InputTokens == 0 && u.OutputTokens == 0 &&
		u.CacheCreationInputTokens == 0 && u.CacheReadInputTokens == 0 && u.ImageOutputTokens == 0 &&
		result.ImageCount == 0 && result.AudioUsage == nil && result.SearchCount == 0
}

// CacheStoragePriced 判断 RecordUsage 对 input.Result 采用的计费模型（含回退候选）是否配置了显式缓存存储单价。
func (s *GatewayService) CacheStoragePriced(ctx context.Context, input *RecordUsageInput) bool {
	billingModel := s.recordUsageBillingModel(ctx, input.APIKey, input.Account, input.Result, input.ChannelUsageFields)
	return s.cacheStoragePrice(input.Result, billingModel) > 0
}

// QuoteUsageCost 按与 RecordUsage 相同的倍率、计费模型与定价计算 input.Result 的应付金额（倍率后 USD），不记录也不扣费。
func (s *GatewayService) QuoteUsageCost(ctx context.Context, input *RecordUsageInput) float64 {
	user := input.User
	if user == nil {
		user = input.APIKey.User
	}
	multiplier, imageMultiplier, pricingAt := s.recordUsageMultipliers(ctx, input.APIKey, user, input.PricingAt)
	billingModel := s.recordUsageBillingModel(ctx, input.APIKey, input.Account, input.Result, input.ChannelUsageFields)
	resolved := s.resolveBillingPricing(ctx, input.APIKey, billingModel)
	var opts *recordUsageOpts
	if input.Account != nil && input.Account.Platform == PlatformGemini {
		opts = s.legacyLongContextOpts(&RecordUsageLongContextInput{LongContextThreshold: 200_000, LongContextMultiplier: 2})
	}
	cost := s.calculateRecordUsageCostWithPricing(ctx, input.Result, input.APIKey, billingModel, multiplier, imageMultiplier, pricingAt, opts, resolved)
	if cost == nil {
		return 0
	}
	return cost.ActualCost
}

// addCacheStorageToAccountStatsCost 把显式缓存存储费按官方价叠加到账号统计成本。
// 账号统计定价只覆盖 token 部分；统计成本为空时成本统计回落 total_cost，其中已含存储费。
func addCacheStorageToAccountStatsCost(usageLog *UsageLog, storageCost float64) {
	if usageLog == nil || usageLog.AccountStatsCost == nil || storageCost <= 0 {
		return
	}
	cost := *usageLog.AccountStatsCost + storageCost
	usageLog.AccountStatsCost = &cost
}

// applyUpstreamPriceFactor scales default-priced (LiteLLM/fallback) token cost
// by the upstream endpoint price multiplier. Group and channel prices set by
// the administrator are final, and non-token billing modes are untouched.
func applyUpstreamPriceFactor(cost *CostBreakdown, result *ForwardResult, resolved *ResolvedPricing) {
	factor := result.upstreamPriceFactor()
	if cost == nil || factor == 1 || isExplicitAdminPricing(resolved) {
		return
	}
	if cost.BillingMode != "" && cost.BillingMode != string(BillingModeToken) {
		return
	}
	applyCostBreakdownMultiplier(cost, factor)
}

// calculateRecordUsageCost 根据请求类型和选项计算费用。
func (s *GatewayService) calculateRecordUsageCost(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	imageMultiplier float64,
	opts *recordUsageOpts,
) *CostBreakdown {
	resolved := s.resolveBillingPricing(ctx, apiKey, billingModel)
	return s.calculateRecordUsageCostWithPricing(ctx, result, apiKey, billingModel, multiplier, imageMultiplier, time.Time{}, opts, resolved)
}

func (s *GatewayService) calculateRecordUsageCostWithPricing(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	imageMultiplier float64,
	pricingAt time.Time,
	opts *recordUsageOpts,
	resolved *ResolvedPricing,
) *CostBreakdown {
	// 图片生成：渠道定价为 token 计费时走 token 路径，否则走图片计费
	if result.ImageCount > 0 {
		if !imageCountBillingApplies(apiKey, result.ImageEndpoint) && resolved != nil && isExplicitAdminPricing(resolved) && resolved.Mode == BillingModeToken {
			return s.calculateTokenCostWithPricing(ctx, result, apiKey, billingModel, multiplier, pricingAt, opts, resolved)
		}
		return s.calculateImageCostWithPricing(ctx, result, apiKey, billingModel, imageMultiplier, pricingAt, resolved)
	}

	// Voice audio (TTS / STT / realtime) when present on the forward result.
	if result.AudioUsage != nil {
		if resolved != nil && isExplicitAdminPricing(resolved) && resolved.Mode == BillingModePerRequest && apiKey != nil && apiKey.Group != nil {
			gid := apiKey.Group.ID
			cost, err := s.billingService.CalculateCostUnified(CostInput{
				Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
				UsageUnits: result.AudioUsage.DurationOrUnits, SizeTier: result.AudioUsage.Mode,
				RateMultiplier: multiplier, Resolver: s.resolver, Resolved: resolved,
				ReasoningEffort: optionalStringValue(result.ReasoningEffort),
			})
			if err == nil {
				return cost
			}
		}
		return s.billingService.CalculateAudioCost(result.AudioUsage.Mode, result.AudioUsage.DurationOrUnits, groupAudioPriceConfigFromAPIKey(apiKey), multiplier)
	}

	// Token 计费；纯存储费不是一次模型请求，不计 token / 按次费用。
	var tokenCost *CostBreakdown
	if isCacheStorageOnlyResult(result) {
		tokenCost = &CostBreakdown{}
	} else {
		tokenCost = s.calculateTokenCostWithPricing(ctx, result, apiKey, billingModel, multiplier, pricingAt, opts, resolved)
		applyUpstreamPriceFactor(tokenCost, result, resolved)
	}
	// W backend/internal/service/gateway_usage_billing.go:1079-1091: search calls add a per-1k surcharge to token cost.
	if result.SearchCount > 0 {
		price := groupSearchPricePer1kFromAPIKey(apiKey)
		if price != nil && *price == 0 {
			logger.LegacyPrintf("service.gateway", "[Billing] search_price_per_1k explicit 0; search free group_model=%s count=%d", billingModel, result.SearchCount)
		}
		searchCost := s.billingService.CalculateSearchCost(result.SearchCount, price, multiplier)
		if searchCost != nil && (searchCost.TotalCost > 0 || searchCost.ActualCost > 0) {
			if tokenCost == nil {
				return searchCost
			}
			tokenCost.TotalCost += searchCost.TotalCost
			tokenCost.ActualCost += searchCost.ActualCost
		}
	}
	// 显式缓存存储费同为叠加 surcharge，与 token 费用使用同一计费模型与倍率。
	if storageCost := s.cacheStorageCost(result, billingModel); storageCost > 0 {
		if tokenCost == nil {
			tokenCost = &CostBreakdown{}
		}
		tokenCost.CacheCreationCost += storageCost
		tokenCost.TotalCost += storageCost
		tokenCost.ActualCost += storageCost * multiplier
	}
	return tokenCost
}

// channelModelPricingHasExplicitRate 判断渠道/分组定价卡片是否显式配置了单价（而非仅配置倍率）。
func channelModelPricingHasExplicitRate(chPricing *ChannelModelPricing) bool {
	if chPricing == nil {
		return false
	}
	if channelModelPricingHasTopLevelTokenRate(chPricing) || chPricing.PerRequestPrice != nil {
		return true
	}
	for i := range chPricing.Intervals {
		if intervalHasConcreteTokenRate(&chPricing.Intervals[i]) || chPricing.Intervals[i].PerRequestPrice != nil {
			return true
		}
	}
	return false
}

// hasExplicitChannelOrGroupRate 判断解析到的定价是否来自显式填写了单价（含按次价与区间单价、
// 排除纯倍率卡）的分组或渠道定价卡。用于托管模型上游对 claude-* 的门禁：只要分组/渠道显式给了
// 单价（包括带单价的 "*" 统一计价卡），计费就走该卡而不会落入全局 Claude 目录价。
func hasExplicitChannelOrGroupRate(resolved *ResolvedPricing) bool {
	if resolved == nil || (resolved.Source != PricingSourceGroup && resolved.Source != PricingSourceChannel) {
		return false
	}
	return channelModelPricingHasExplicitRate(resolved.channelPricing)
}

// compositeAliasHasExplicitChannelPrice 判断公开别名是否具备针对该模型显式配置的渠道/分组定价
// （排除裸 "*" 全局通配卡片与无单价的纯倍率卡片，避免 "*" 卡片把别名误留作计费模型）。
// 与 lookupChannelPricingNormalized 对齐：同时支持字面名、Codex 归一化名与剥 ":tag" 名。
func compositeAliasHasExplicitChannelPrice(resolved *ResolvedPricing, model string) bool {
	if !hasExplicitChannelOrGroupRate(resolved) {
		return false
	}
	chPricing := resolved.channelPricing
	targets := make([]string, 0, 3)
	appendTarget := func(name string) {
		normalized := normalizeChannelPricingModelName(name)
		if normalized == "" {
			return
		}
		for _, existing := range targets {
			if existing == normalized {
				return
			}
		}
		targets = append(targets, normalized)
	}
	appendTarget(model)
	if codexNorm := normalizeKnownOpenAICodexModel(model); codexNorm != "" {
		appendTarget(codexNorm)
	}
	if stripped, ok := normalizePricingModelNameForLookup(model); ok {
		appendTarget(stripped)
	}
	for _, pattern := range chPricing.Models {
		p := normalizeChannelPricingModelName(pattern)
		if p == "" || p == "*" {
			continue
		}
		for _, target := range targets {
			if p == target {
				return true
			}
			if strings.HasSuffix(p, "*") && strings.HasPrefix(target, strings.TrimSuffix(p, "*")) {
				return true
			}
		}
	}
	return false
}

// selectBillableModelPricing returns the model and its already-resolved pricing.
// Composite aliases skip global family fallback unless the alias has explicit
// channel pricing; unknown aliases fall back to a concrete forwarded model.
func (s *GatewayService) selectBillableModelPricing(
	ctx context.Context,
	apiKey *APIKey,
	billingModel string,
	concreteBillingModel string,
	fallbacks ...string,
) (string, *ResolvedPricing) {
	billingModel = strings.TrimSpace(billingModel)
	concreteBillingModel = strings.TrimSpace(concreteBillingModel)
	if apiKey != nil && apiKey.Group != nil && apiKey.Group.Platform == PlatformComposite &&
		concreteBillingModel != "" && billingModel != concreteBillingModel &&
		!s.hasExplicitAdminPricing(ctx, apiKey, billingModel) {
		billingModel = concreteBillingModel
	}

	resolved := s.resolveBillingPricing(ctx, apiKey, billingModel)
	if billingPricingResolvable(resolved) {
		return billingModel, resolved
	}
	for i, fallback := range fallbacks {
		fallback = strings.TrimSpace(fallback)
		if fallback == "" || fallback == billingModel || duplicateBillingFallback(fallbacks[:i], fallback) {
			continue
		}
		fallbackResolved := s.resolveBillingPricing(ctx, apiKey, fallback)
		if billingPricingResolvable(fallbackResolved) {
			return fallback, fallbackResolved
		}
	}
	return billingModel, resolved
}

func duplicateBillingFallback(previous []string, candidate string) bool {
	for _, model := range previous {
		if strings.TrimSpace(model) == candidate {
			return true
		}
	}
	return false
}

func (s *GatewayService) hasExplicitAdminPricing(ctx context.Context, apiKey *APIKey, model string) bool {
	if apiKey == nil || apiKey.Group == nil || strings.TrimSpace(model) == "" {
		return false
	}
	return hasExplicitChannelOrGroupRate(s.resolveBillingPricing(ctx, apiKey, model))
}

func (s *GatewayService) resolveBillingPricing(ctx context.Context, apiKey *APIKey, model string) *ResolvedPricing {
	model = strings.TrimSpace(model)
	if model == "" {
		return nil
	}
	if s.resolver != nil {
		var groupID *int64
		var group *Group
		if apiKey != nil && apiKey.Group != nil {
			gid := apiKey.Group.ID
			groupID = &gid
			group = apiKey.Group
		}
		return s.resolver.Resolve(ctx, PricingInput{Model: model, GroupID: groupID, Group: group})
	}
	if s.billingService == nil {
		return nil
	}
	pricing, err := s.billingService.GetModelPricing(model)
	if err != nil {
		return nil
	}
	return &ResolvedPricing{Mode: BillingModeToken, BasePricing: pricing, Source: PricingSourceFallback}
}

func billingPricingResolvable(resolved *ResolvedPricing) bool {
	if resolved == nil {
		return false
	}
	return isExplicitAdminPricing(resolved) || resolved.BasePricing != nil ||
		len(resolved.Intervals) > 0 || len(resolved.RequestTiers) > 0
}

func (s *GatewayService) calculateImageCostWithPricing(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	pricingAt time.Time,
	resolved *ResolvedPricing,
) *CostBreakdown {
	sizeTier := NormalizeImageBillingTierOrDefault(result.ImageSize)
	groupConfig := imagePriceConfigFromAPIKey(apiKey)
	if apiKeyHasConfiguredImagePrice(apiKey, sizeTier) {
		return s.billingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
	}
	if resolved != nil && (!imageCountBillingApplies(apiKey, result.ImageEndpoint) || resolved.Mode != BillingModeToken) && isExplicitAdminPricing(resolved) && s.resolver != nil && apiKey != nil && apiKey.Group != nil {
		tokens := UsageTokens{
			InputTokens:       result.Usage.InputTokens,
			OutputTokens:      result.Usage.OutputTokens,
			ImageOutputTokens: result.Usage.ImageOutputTokens,
		}
		gid := apiKey.Group.ID
		cost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx:             ctx,
			Model:           billingModel,
			GroupID:         &gid,
			Group:           apiKey.Group,
			Tokens:          tokens,
			RequestCount:    result.ImageCount,
			SizeTier:        sizeTier,
			RateMultiplier:  multiplier,
			PricingAt:       pricingAt,
			Resolver:        s.resolver,
			Resolved:        resolved,
			ReasoningEffort: optionalStringValue(result.ReasoningEffort),
		})
		if err != nil {
			logger.LegacyPrintf("service.gateway", "Calculate image token cost failed: %v", err)
			return &CostBreakdown{ActualCost: 0}
		}
		return cost
	}

	return s.billingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
}

// W backend/internal/service/gateway_usage_billing.go:1271-1286.
func (usage ClaudeUsage) billingUsageTokens() UsageTokens {
	creationTokens := usage.CacheCreationInputTokens
	if creationTokens <= 0 {
		creationTokens = max(usage.CacheCreation5mTokens, 0) + max(usage.CacheCreation1hTokens, 0)
	}
	tokens := UsageTokens{
		InputTokens:           usage.InputTokens,
		OutputTokens:          usage.OutputTokens,
		CacheCreationTokens:   creationTokens,
		CacheReadTokens:       usage.CacheReadInputTokens,
		CacheCreation5mTokens: usage.CacheCreation5mTokens,
		CacheCreation1hTokens: usage.CacheCreation1hTokens,
		ImageOutputTokens:     usage.ImageOutputTokens,
	}
	return tokens
}

func (s *GatewayService) calculateTokenCostWithPricing(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	pricingAt time.Time,
	opts *recordUsageOpts,
	resolved *ResolvedPricing,
) *CostBreakdown {
	tokens := result.Usage.billingUsageTokens()

	// W backend/internal/service/gateway_usage_billing.go:1288-1323: Gemini uses the catalog ladder too.
	var group *Group
	if apiKey != nil {
		group = apiKey.Group
	}
	var cost *CostBreakdown
	var err error
	if s.cfg != nil && s.cfg.Pricing.GeminiLegacyMarginalLongContext && opts != nil && opts.LongContextThreshold > 0 && !isExplicitAdminPricing(resolved) && (group == nil || group.LongContextPricingEnabled) {
		cost, err = s.billingService.CalculateCostWithLongContext(billingModel, tokens, multiplier, opts.LongContextThreshold, opts.LongContextMultiplier)
	} else {
		cost, err = s.billingService.CalculateTokenCostForRequest(TokenCostRequest{
			Ctx: ctx, Model: billingModel, Group: group, Tokens: tokens, RateMultiplier: multiplier,
			PricingAt: pricingAt, ServiceTier: optionalStringValue(result.ServiceTier),
			ReasoningEffort: optionalStringValue(result.ReasoningEffort), Resolver: s.resolver, Resolved: resolved,
		})
	}
	if err != nil {
		logger.LegacyPrintf("service.gateway", "Calculate cost failed: %v", err)
		return &CostBreakdown{ActualCost: 0}
	}
	return cost
}

// buildRecordUsageLog 构建使用日志并设置计费模式。
func (s *GatewayService) buildRecordUsageLog(
	ctx context.Context,
	input *recordUsageCoreInput,
	result *ForwardResult,
	apiKey *APIKey,
	user *User,
	account *Account,
	subscription *UserSubscription,
	requestedModel string,
	multiplier float64,
	imageMultiplier float64,
	accountRateMultiplier float64,
	billingType int8,
	cacheTTLOverridden bool,
	cost *CostBreakdown,
	opts *recordUsageOpts,
) *UsageLog {
	durationMs := int(result.Duration.Milliseconds())
	requestID := resolveUsageBillingRequestID(ctx, result.RequestID)
	sentModel := upstreamSentModel(result.Model, result.UpstreamModel)
	if result.UpstreamResponseModelConflict {
		slog.Warn("upstream_response_model_conflict",
			"platform", account.Platform,
			"account_id", account.ID,
			"request_id", requestID,
			"sent_model", sentModel,
			"selected_response_model", strings.TrimSpace(result.UpstreamResponseModel),
		)
	}
	usageLog := &UsageLog{
		ReasoningTokens:          result.Usage.ReasoningTokens,
		UserID:                   user.ID,
		APIKeyID:                 apiKey.ID,
		AccountID:                account.ID,
		RequestID:                requestID,
		UpstreamRequestID:        usageUpstreamRequestIDPtr(account, result.UpstreamHeaders, false),
		Model:                    result.Model,
		RequestedModel:           requestedModel,
		UpstreamModel:            optionalUsageUpstreamModel(result.UpstreamModel, result.Model, requestedModel),
		UpstreamResponseModel:    optionalTrimmedStringPtr(result.UpstreamResponseModel),
		UpstreamModelMismatch:    upstreamModelMismatch(sentModel, result.UpstreamResponseModel),
		ServiceTier:              result.ServiceTier,
		ReasoningEffort:          result.ReasoningEffort,
		RequestedReasoningEffort: coalesceRequestedReasoningEffort(result.RequestedReasoningEffort, result.ReasoningEffort),
		InboundEndpoint:          optionalTrimmedStringPtr(input.InboundEndpoint),
		UpstreamEndpoint:         optionalTrimmedStringPtr(input.UpstreamEndpoint),
		InputTokens:              result.Usage.InputTokens,
		OutputTokens:             result.Usage.OutputTokens,
		CacheCreationTokens:      result.Usage.CacheCreationInputTokens,
		CacheReadTokens:          result.Usage.CacheReadInputTokens,
		CacheCreation5mTokens:    result.Usage.CacheCreation5mTokens,
		CacheCreation1hTokens:    result.Usage.CacheCreation1hTokens,
		ImageOutputTokens:        result.Usage.ImageOutputTokens,
		RateMultiplier:           multiplier,
		AccountRateMultiplier:    &accountRateMultiplier,
		BillingType:              billingType,
		BillingMode:              resolveBillingMode(result, cost),
		Stream:                   result.Stream,
		DurationMs:               &durationMs,
		FirstTokenMs:             usageFirstTokenMs(result.FirstTokenMs, result.ImageCount),
		ImageCount:               result.ImageCount,
		ImageSize:                optionalTrimmedStringPtr(result.ImageSize),
		ImageInputSize:           optionalTrimmedStringPtr(result.ImageInputSize),
		ImageOutputSize:          optionalTrimmedStringPtr(result.ImageOutputSize),
		ImageSizeSource:          optionalTrimmedStringPtr(result.ImageSizeSource),
		ImageSizeBreakdown:       result.ImageSizeBreakdown,
		CacheTTLOverridden:       cacheTTLOverridden,
		ChannelID:                optionalInt64Ptr(input.ChannelID),
		ModelMappingChain:        optionalTrimmedStringPtr(input.ModelMappingChain),
		UserAgent:                optionalTrimmedStringPtr(input.UserAgent),
		IPAddress:                optionalTrimmedStringPtr(input.IPAddress),
		SessionID:                optionalTrimmedStringPtr(input.SessionID),
		GroupID:                  apiKey.GroupID,
		SubscriptionID:           optionalSubscriptionID(subscription),
		CreatedAt:                time.Now(),
	}
	if result.ImageCount > 0 && (cost == nil || cost.BillingMode != string(BillingModeToken)) {
		usageLog.RateMultiplier = imageMultiplier
	}
	if cost != nil {
		usageLog.InputCost = cost.InputCost
		usageLog.OutputCost = cost.OutputCost
		usageLog.ImageOutputCost = cost.ImageOutputCost
		usageLog.CacheCreationCost = cost.CacheCreationCost
		usageLog.CacheReadCost = cost.CacheReadCost
		usageLog.TotalCost = cost.TotalCost
		usageLog.ActualCost = cost.ActualCost
		usageLog.LongContextBillingApplied = cost.LongContextBillingApplied
	}

	return usageLog
}

// resolveBillingMode 根据计费结果和请求类型确定计费模式。
func resolveBillingMode(result *ForwardResult, cost *CostBreakdown) *string {
	var mode string
	switch {
	case cost != nil && cost.BillingMode != "":
		mode = cost.BillingMode
	case result.ImageCount > 0:
		mode = string(BillingModeImage)
	default:
		mode = string(BillingModeToken)
	}
	return &mode
}

func optionalSubscriptionID(subscription *UserSubscription) *int64 {
	if subscription != nil {
		return &subscription.ID
	}
	return nil
}

func usagePricingContext(ctx context.Context, apiKey *APIKey, quotaPlatform string) context.Context {
	if ctx == nil || apiKey == nil || apiKey.Group == nil || apiKey.Group.Platform != PlatformComposite {
		return ctx
	}
	if _, ok := ResolvedTargetPlatformFromContext(ctx); ok {
		return ctx
	}
	if platform := strings.TrimSpace(quotaPlatform); isConcreteRequestPlatform(platform) {
		return WithResolvedTargetPlatform(ctx, platform)
	}
	return ctx
}
