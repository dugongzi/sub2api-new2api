package service

// 本文件由 openai_gateway_service.go 纯移动拆分而来：用量记录、计费成本计算与
// Codex 用量快照。仅做代码搬迁，无任何行为变更。

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
)

// isVideoUsageResult reports whether the forward result describes a video
// generation. Video handlers are the only producers of VideoCount, so the
// counter alone is authoritative. Gating on model names would misclassify
// non-Grok video models (multimodal seedance/dreamina) as image usage.
func isVideoUsageResult(result *OpenAIForwardResult) bool {
	return result != nil && result.VideoCount > 0
}

func isUsagePricingUnavailableError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrModelPricingUnavailable) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no pricing available") || strings.Contains(msg, "pricing not found")
}

// The account-level switch belongs to OpenAI accounts. Other platforms, most
// notably Grok, are governed by the group switch and their model price card.
func accountLongContextBillingEnabled(account *Account) bool {
	return account == nil || !account.IsOpenAI() || account.IsOpenAILongContextBillingEnabled()
}

func (s *OpenAIGatewayService) calculateOpenAIRecordUsageTokenCost(
	ctx context.Context,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	pricingAt time.Time,
	imageMultiplier *float64,
	tokens UsageTokens,
	serviceTier string,
	reasoningEffort string,
	longContextBillingEnabled bool,
	modelLongContextExempt bool,
	resolved *ResolvedPricing,
) (*CostBreakdown, *ResolvedPricing, error) {
	// W backend/internal/service/openai_gateway_usage.go:747-770. Keep the selected card for response-model billing.
	var group *Group
	var resolver *ModelPricingResolver
	if s.resolver != nil && apiKey != nil && apiKey.Group != nil {
		group, resolver = apiKey.Group, s.resolver
		if resolved == nil {
			resolved = resolver.Resolve(ctx, PricingInput{Model: billingModel, GroupID: &group.ID, Group: group})
		}
	}
	cost, err := s.billingService.CalculateTokenCostForRequest(TokenCostRequest{
		Ctx: ctx, Model: billingModel, Group: group, Tokens: tokens, RateMultiplier: multiplier,
		PricingAt: pricingAt, ServiceTier: serviceTier, ReasoningEffort: reasoningEffort,
		Resolver: resolver, Resolved: resolved, ImageRateMultiplier: imageMultiplier,
		LongContextBillingEnabled: &longContextBillingEnabled, DisableModelLongContextPricing: modelLongContextExempt,
	})
	return cost, resolved, err
}

func (s *OpenAIGatewayService) calculateOpenAIImageCost(
	ctx context.Context,
	billingModel string,
	apiKey *APIKey,
	result *OpenAIForwardResult,
	multiplier float64,
) (*CostBreakdown, error) {
	// multimodal 是逐模型定价分组：图片必须命中分组或渠道显式配置的价格，
	// 不允许回落到 CalculateImageCost 内置的默认图片价。
	multimodal := IsMultimodal(PlatformFromAPIKey(apiKey))
	sizeTier := NormalizeImageBillingTierOrDefault(result.ImageSize)
	if multimodal {
		// 尺寸无法映射到计费档位时不能猜 2K：请求没给尺寸且上游也没回传
		// 可解析尺寸时直接报错，避免按错误档位计费。
		tier, ok := ClassifyImageBillingTier(result.ImageSize)
		if !ok {
			return nil, fmt.Errorf("image size cannot be mapped to a billing tier: model=%q size=%q", billingModel, result.ImageSize)
		}
		sizeTier = tier
	}
	resolved := s.resolveOpenAIChannelPricing(ctx, billingModel, apiKey)
	// 逐模型定价分组必须精确命中当前尺寸档位的价格：
	// 只配了 1K 却请求 2K 时不允许借用 1K 档位或其它档位的价格。
	if multimodal && !imageUnitPriceConfigured(resolved, sizeTier) {
		return nil, fmt.Errorf("image price is not configured: model=%q size=%q", billingModel, sizeTier)
	}
	var cost *CostBreakdown
	if resolved != nil && resolved.Source == PricingSourceGroup &&
		(resolved.Mode == BillingModePerRequest || resolved.Mode == BillingModeImage) {
		gid := apiKey.Group.ID
		groupCost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
			Tokens:       UsageTokens{InputTokens: result.Usage.InputTokens, OutputTokens: result.Usage.OutputTokens, ImageOutputTokens: result.Usage.ImageOutputTokens},
			RequestCount: result.ImageCount, SizeTier: sizeTier,
			RateMultiplier: multiplier, Resolver: s.resolver, Resolved: resolved,
			ReasoningEffort: optionalStringValue(result.ReasoningEffort),
		})
		if err == nil {
			cost = groupCost
		} else {
			logger.LegacyPrintf("service.openai_gateway", "Calculate image group cost failed: %v", err)
		}
	}
	groupConfig := imagePriceConfigFromAPIKey(apiKey)
	// multimodal 是逐模型定价分组：分组级 1K/2K/4K 图片价等同于兜底价，
	// 不参与计费，只能命中模型/渠道定价条目里的显式价格。
	if !multimodal {
		if cost == nil && apiKeyHasConfiguredImagePrice(apiKey, sizeTier) {
			cost = s.billingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
		}
		if cost == nil {
			if refreshed := s.apiKeyWithFreshGroupMediaPricing(ctx, apiKey); refreshed != apiKey {
				apiKey = refreshed
				groupConfig = imagePriceConfigFromAPIKey(apiKey)
				if apiKeyHasConfiguredImagePrice(apiKey, sizeTier) {
					cost = s.billingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
				}
			}
		}
	}
	if cost == nil && resolved != nil && resolved.Source == PricingSourceChannel &&
		(resolved.Mode == BillingModePerRequest || resolved.Mode == BillingModeImage) {
		gid := apiKey.Group.ID
		channelCost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx:             ctx,
			Model:           billingModel,
			GroupID:         &gid,
			Group:           apiKey.Group,
			Tokens:          UsageTokens{InputTokens: result.Usage.InputTokens, OutputTokens: result.Usage.OutputTokens, ImageOutputTokens: result.Usage.ImageOutputTokens},
			RequestCount:    result.ImageCount,
			SizeTier:        sizeTier,
			RateMultiplier:  multiplier,
			Resolver:        s.resolver,
			Resolved:        resolved,
			ReasoningEffort: optionalStringValue(result.ReasoningEffort),
		})
		if err == nil {
			cost = channelCost
		} else {
			logger.LegacyPrintf("service.openai_gateway", "Calculate image channel cost failed: %v", err)
		}
	}
	if cost == nil && !multimodal {
		cost = s.billingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
	}
	// 逐模型定价分组没有命中任何显式价格时直接报错，不做价格猜测。
	if cost == nil || (multimodal && cost.TotalCost <= 0) {
		return nil, fmt.Errorf("image price is not configured: model=%q size=%q", billingModel, sizeTier)
	}
	return cost, nil
}

func (s *OpenAIGatewayService) calculateOpenAIVideoCost(
	ctx context.Context,
	billingModel string,
	apiKey *APIKey,
	result *OpenAIForwardResult,
	multiplier float64,
) (*CostBreakdown, error) {
	videoCount := result.VideoCount
	if videoCount <= 0 {
		videoCount = 1
	}
	tierBilling := s.MultimodalVideoRequestTierBilling(ctx, apiKey, billingModel)
	resolution := NormalizeVideoBillingResolutionOrDefault(result.VideoResolution)
	if tierBilling {
		// Per-request video pricing uses the request resolution as its price key;
		// preserve an unclassifiable value as empty so it cannot fall back to 480p.
		resolution = VideoBillingResolutionTier(result.VideoResolution)
	}
	durationSeconds := NormalizeVideoBillingDurationSecondsOrDefault(result.VideoDurationSeconds)
	resolved := s.resolveOpenAIChannelPricing(ctx, billingModel, apiKey)
	// multimodal 是逐模型定价分组：视频每秒价必须写在模型/渠道定价条目里，
	// 分组级视频价不参与计费。条目缺价时不能静默按 0 元放行，最终仍无价则返回 503。
	multimodal := IsMultimodal(PlatformFromAPIKey(apiKey))
	if multimodalVideoTokenPricing(resolved, multimodal) {
		return s.calculateMultimodalVideoTokenCost(ctx, billingModel, apiKey, result, resolved, multiplier)
	}
	// A multimodal model may explicitly use per-request video pricing. In that
	// mode duration is irrelevant and the request tier must match exactly.
	if resolved != nil && resolved.Mode == BillingModePerRequest && isExplicitAdminPricing(resolved) {
		sizeTier := VideoBillingResolutionTier(result.VideoResolution)
		if sizeTier == "" {
			return nil, fmt.Errorf("video price is not configured: model=%q resolution=%q: per-request video billing requires a supported resolution",
				billingModel, strings.TrimSpace(result.VideoResolution))
		}
		gid := apiKey.Group.ID
		cost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
			RequestCount: videoCount, SizeTier: sizeTier,
			RateMultiplier: multiplier, Resolver: s.resolver, Resolved: resolved,
			ReasoningEffort: optionalStringValue(result.ReasoningEffort),
		})
		if err != nil {
			return nil, fmt.Errorf("video price is not configured: model=%q resolution=%q: %w",
				billingModel, strings.TrimSpace(result.VideoResolution), err)
		}
		return cost, nil
	}
	videoPriceConfigured := func(resolved *ResolvedPricing) bool {
		return !multimodal || videoUnitPriceConfigured(resolved, resolution)
	}
	if resolved != nil && resolved.Source == PricingSourceGroup && resolved.Mode == BillingModeVideo && videoPriceConfigured(resolved) {
		gid := apiKey.Group.ID
		cost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
			UsageUnits: float64(videoCount * durationSeconds), SizeTier: resolution,
			RateMultiplier: multiplier, Resolver: s.resolver, Resolved: resolved,
			ReasoningEffort: optionalStringValue(result.ReasoningEffort),
		})
		if err == nil {
			return cost, nil
		}
		logger.LegacyPrintf("service.openai_gateway", "Calculate video group cost failed: %v", err)
	}
	// groupConfig 保留 Platform，让 multimodal 在 CalculateVideoCost 中明确无价，
	// 而不是因为缺少平台信息误落到 Grok 内置每秒价。
	groupConfig := videoPriceConfigFromAPIKey(apiKey)
	if !multimodal {
		if apiKeyHasConfiguredVideoPrice(apiKey, billingModel, resolution) {
			return s.billingService.CalculateVideoCost(billingModel, resolution, videoCount, durationSeconds, groupConfig, multiplier)
		}
		if refreshed := s.apiKeyWithFreshGroupMediaPricing(ctx, apiKey); refreshed != apiKey {
			apiKey = refreshed
			groupConfig = videoPriceConfigFromAPIKey(apiKey)
			if apiKeyHasConfiguredVideoPrice(apiKey, billingModel, resolution) {
				return s.billingService.CalculateVideoCost(billingModel, resolution, videoCount, durationSeconds, groupConfig, multiplier)
			}
		}
	}
	// 视频只允许按秒计费：渠道的 per_request / image 定价是按次口径，不能套到视频请求上，
	// 否则 4 秒和 8 秒会收同样的钱。命中不到按秒价时继续向下取分组视频价，
	// 最终仍无价则由 CalculateVideoCost 返回错误，绝不退化成按次收费。
	if resolved != nil && resolved.Source == PricingSourceChannel && resolved.Mode == BillingModeVideo && videoPriceConfigured(resolved) {
		gid := apiKey.Group.ID
		cost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx:             ctx,
			Model:           billingModel,
			GroupID:         &gid,
			Group:           apiKey.Group,
			RequestCount:    videoCount,
			UsageUnits:      float64(videoCount * durationSeconds),
			SizeTier:        resolution,
			RateMultiplier:  multiplier,
			Resolver:        s.resolver,
			Resolved:        resolved,
			ReasoningEffort: optionalStringValue(result.ReasoningEffort),
		})
		if err == nil {
			cost.BillingMode = string(BillingModeVideo)
			return cost, nil
		}
		logger.LegacyPrintf("service.openai_gateway", "Calculate video channel cost failed: %v", err)
	}

	if tierBilling && resolution == "" {
		return nil, fmt.Errorf("video price is not configured: model=%q resolution=%q: per-request video billing requires a supported resolution",
			billingModel, strings.TrimSpace(result.VideoResolution))
	}
	return s.billingService.CalculateVideoCost(billingModel, resolution, videoCount, durationSeconds, groupConfig, multiplier)
}

// videoUnitPriceConfigured 报告视频定价是否真的为当前分辨率配置了每秒价。
// 视频层级只能按分辨率命中，不像 token 区间那样有上下文回退，因此这里必须显式判断，
// 避免 multimodal 分组的空视频条目被当成 0 元价格放行。
// multimodal 没有“默认价”：只认该分辨率的显式层级价，条目级默认每秒价同样不认。
func videoUnitPriceConfigured(resolved *ResolvedPricing, resolution string) bool {
	if resolved == nil {
		return false
	}
	for _, tier := range resolved.RequestTiers {
		if tier.PerRequestPrice != nil && VideoResolutionTierMatches(tier.TierLabel, resolution) {
			return true
		}
	}
	return false
}

func (s *OpenAIGatewayService) apiKeyWithFreshGroupMediaPricing(ctx context.Context, apiKey *APIKey) *APIKey {
	if apiKey == nil || apiKey.GroupID == nil || *apiKey.GroupID <= 0 {
		return apiKey
	}
	if !groupMediaPricingLooksIncomplete(apiKey.Group) {
		return apiKey
	}
	if s == nil || s.channelService == nil || s.channelService.groupRepo == nil {
		return apiKey
	}
	group, err := s.channelService.groupRepo.GetByIDLite(ctx, *apiKey.GroupID)
	if err != nil || group == nil {
		return apiKey
	}
	clone := *apiKey
	clone.Group = group
	return &clone
}

// groupMediaPricingLooksIncomplete 判断分组对象是否可能缺失媒体计费字段（例如由不含
// 这些字段的旧快照或手工构造的上下文对象生成）。image/video 独立倍率在数据库中的
// 默认值均为 1.0，正常加载的分组不可能两个倍率同时为 0 且未开启独立倍率、全部媒体
// 价为 nil——只有这种情况才回源查库，避免对未配置覆盖价的分组每条媒体用量都多打一次 DB 查询。
func groupMediaPricingLooksIncomplete(group *Group) bool {
	if group == nil {
		return true
	}
	if group.ImageRateIndependent || group.VideoRateIndependent {
		return false
	}
	if group.ImageRateMultiplier != 0 || group.VideoRateMultiplier != 0 {
		return false
	}
	if len(group.ModelPricing) > 0 || group.LongContextPricingEnabled {
		return false
	}
	return group.ImagePrice1K == nil && group.ImagePrice2K == nil && group.ImagePrice4K == nil &&
		group.VideoPrice480P == nil && group.VideoPrice720P == nil && group.VideoPrice1080P == nil
}

func (s *OpenAIGatewayService) resolveOpenAIBillingPricing(ctx context.Context, billingModel string, apiKey *APIKey) *ResolvedPricing {
	if s.resolver == nil || apiKey == nil || apiKey.Group == nil {
		return nil
	}
	gid := apiKey.Group.ID
	return s.resolver.Resolve(ctx, PricingInput{Model: billingModel, GroupID: &gid, Group: apiKey.Group})
}

func (s *OpenAIGatewayService) resolveOpenAIChannelPricing(ctx context.Context, billingModel string, apiKey *APIKey) *ResolvedPricing {
	resolved := s.resolveOpenAIBillingPricing(ctx, billingModel, apiKey)
	if resolved == nil {
		return nil
	}
	if isExplicitAdminPricing(resolved) {
		return resolved
	}
	return nil
}

// ParseCodexRateLimitHeaders extracts Codex usage limits from response headers.
// Exported for use in ratelimit_service when handling OpenAI 429 responses.
func ParseCodexRateLimitHeaders(headers http.Header) *OpenAICodexUsageSnapshot {
	snapshot := &OpenAICodexUsageSnapshot{}
	hasData := false

	// Helper to parse float64 from header
	parseFloat := func(key string) *float64 {
		if v := headers.Get(key); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return &f
			}
		}
		return nil
	}

	// Helper to parse int from header
	parseInt := func(key string) *int {
		if v := headers.Get(key); v != "" {
			if i, err := strconv.Atoi(v); err == nil {
				return &i
			}
		}
		return nil
	}

	// Primary (weekly) limits
	if v := parseFloat("x-codex-primary-used-percent"); v != nil {
		snapshot.PrimaryUsedPercent = v
		hasData = true
	}
	if v := parseInt("x-codex-primary-reset-after-seconds"); v != nil {
		snapshot.PrimaryResetAfterSeconds = v
		hasData = true
	}
	if v := parseInt("x-codex-primary-window-minutes"); v != nil {
		snapshot.PrimaryWindowMinutes = v
		hasData = true
	}

	// Secondary (5h) limits
	if v := parseFloat("x-codex-secondary-used-percent"); v != nil {
		snapshot.SecondaryUsedPercent = v
		hasData = true
	}
	if v := parseInt("x-codex-secondary-reset-after-seconds"); v != nil {
		snapshot.SecondaryResetAfterSeconds = v
		hasData = true
	}
	if v := parseInt("x-codex-secondary-window-minutes"); v != nil {
		snapshot.SecondaryWindowMinutes = v
		hasData = true
	}

	// Overflow ratio
	if v := parseFloat("x-codex-primary-over-secondary-limit-percent"); v != nil {
		snapshot.PrimaryOverSecondaryPercent = v
		hasData = true
	}

	if !hasData {
		return nil
	}

	snapshot.UpdatedAt = time.Now().Format(time.RFC3339)
	return snapshot
}

func codexSnapshotBaseTime(snapshot *OpenAICodexUsageSnapshot, fallback time.Time) time.Time {
	if snapshot == nil {
		return fallback
	}
	if snapshot.UpdatedAt == "" {
		return fallback
	}
	base, err := time.Parse(time.RFC3339, snapshot.UpdatedAt)
	if err != nil {
		return fallback
	}
	return base
}

func codexResetAtRFC3339(base time.Time, resetAfterSeconds *int) *string {
	if resetAfterSeconds == nil {
		return nil
	}
	sec := *resetAfterSeconds
	if sec < 0 {
		sec = 0
	}
	resetAt := base.Add(time.Duration(sec) * time.Second).Format(time.RFC3339)
	return &resetAt
}

func buildCodexUsageExtraUpdates(snapshot *OpenAICodexUsageSnapshot, fallbackNow time.Time) map[string]any {
	if snapshot == nil {
		return nil
	}

	baseTime := codexSnapshotBaseTime(snapshot, fallbackNow)
	updates := make(map[string]any)

	// 保存原始 primary/secondary 字段，便于排查问题
	if snapshot.PrimaryUsedPercent != nil {
		updates["codex_primary_used_percent"] = *snapshot.PrimaryUsedPercent
	}
	if snapshot.PrimaryResetAfterSeconds != nil {
		updates["codex_primary_reset_after_seconds"] = *snapshot.PrimaryResetAfterSeconds
	}
	if snapshot.PrimaryWindowMinutes != nil {
		updates["codex_primary_window_minutes"] = *snapshot.PrimaryWindowMinutes
	}
	if snapshot.SecondaryUsedPercent != nil {
		updates["codex_secondary_used_percent"] = *snapshot.SecondaryUsedPercent
	}
	if snapshot.SecondaryResetAfterSeconds != nil {
		updates["codex_secondary_reset_after_seconds"] = *snapshot.SecondaryResetAfterSeconds
	}
	if snapshot.SecondaryWindowMinutes != nil {
		updates["codex_secondary_window_minutes"] = *snapshot.SecondaryWindowMinutes
	}
	if snapshot.PrimaryOverSecondaryPercent != nil {
		updates["codex_primary_over_secondary_percent"] = *snapshot.PrimaryOverSecondaryPercent
	}
	updates["codex_usage_updated_at"] = baseTime.Format(time.RFC3339)

	// 归一化到 5h/7d 规范字段
	if normalized := snapshot.Normalize(); normalized != nil {
		if normalized.Used5hPercent != nil {
			updates["codex_5h_used_percent"] = *normalized.Used5hPercent
		}
		if normalized.Reset5hSeconds != nil {
			updates["codex_5h_reset_after_seconds"] = *normalized.Reset5hSeconds
		}
		if normalized.Window5hMinutes != nil {
			updates["codex_5h_window_minutes"] = *normalized.Window5hMinutes
		}
		if normalized.Used7dPercent != nil {
			updates["codex_7d_used_percent"] = *normalized.Used7dPercent
		}
		if normalized.Reset7dSeconds != nil {
			updates["codex_7d_reset_after_seconds"] = *normalized.Reset7dSeconds
		}
		if normalized.Window7dMinutes != nil {
			updates["codex_7d_window_minutes"] = *normalized.Window7dMinutes
		}
		if reset5hAt := codexResetAtRFC3339(baseTime, normalized.Reset5hSeconds); reset5hAt != nil {
			updates["codex_5h_reset_at"] = *reset5hAt
		}
		if reset7dAt := codexResetAtRFC3339(baseTime, normalized.Reset7dSeconds); reset7dAt != nil {
			updates["codex_7d_reset_at"] = *reset7dAt
		}
	}

	return updates
}

// updateCodexUsageSnapshot saves the Codex usage snapshot to account's Extra field
// updateCodexUsageSnapshot 把 /responses 的 x-codex-* 全局头快照写入账号 codex_* Extra。
// ⚠️ 调用方必须排除 spark 影子账号(account.IsShadow()):影子的 codex_* 仅由 QueryUsage
// (/wham/usage bengalfox 道)更新,不能被全局头口径污染(外审第7轮 P1)。本函数仅持 accountID,
// 无法在此自检影子,故守卫前置到各调用点。
func (s *OpenAIGatewayService) updateCodexUsageSnapshot(ctx context.Context, accountID int64, snapshot *OpenAICodexUsageSnapshot) {
	if snapshot == nil {
		return
	}
	if s == nil || s.accountRepo == nil {
		return
	}

	now := time.Now()
	updates := buildCodexUsageExtraUpdates(snapshot, now)
	if len(updates) == 0 {
		return
	}
	if !s.getCodexSnapshotThrottle().Allow(accountID, now) {
		return
	}
	maybeRecoverOpenAICodexQuotaModelRateLimits(ctx, s.accountRepo, accountID, updates)

	go func() {
		updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.accountRepo.UpdateExtra(updateCtx, accountID, updates); err == nil {
			notifyOpenAIAutoReset(accountID)
		}
	}()
}

func (s *OpenAIGatewayService) UpdateCodexUsageSnapshotFromHeaders(ctx context.Context, accountID int64, headers http.Header) {
	if accountID <= 0 || headers == nil {
		return
	}
	if snapshot := ParseCodexRateLimitHeaders(headers); snapshot != nil {
		s.updateCodexUsageSnapshot(ctx, accountID, snapshot)
	}
}

func accountServesHostedModels(account *Account) bool {
	return account != nil && (account.IsCNProvider() || account.IsOpenCodeGo() || account.IsOllamaCloud())
}

func dropUnpricedClaudeBillingCandidates(candidates []string, channelPriced func(model string) bool) []string {
	out := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		trimmed := strings.TrimSpace(candidate)
		if trimmed == "" {
			continue
		}
		if strings.Contains(strings.ToLower(trimmed), "claude") && !channelPriced(trimmed) {
			continue
		}
		out = append(out, candidate)
	}
	return out
}

func (s *OpenAIGatewayService) filterCNProviderBillingModelCandidates(ctx context.Context, account *Account, apiKey *APIKey, candidates []string) []string {
	if !accountServesHostedModels(account) {
		return candidates
	}
	return dropUnpricedClaudeBillingCandidates(candidates, func(model string) bool {
		return hasExplicitChannelOrGroupRate(s.resolveOpenAIChannelPricing(ctx, model, apiKey))
	})
}
