package service

import (
	"context"
	"log/slog"
	"time"
)

// isOpenAICompatibleAccountEligibleForRequest 判断 OpenAI 兼容账号是否满足本次请求的调度条件。
// 检查内容包括：平台匹配、账号可用性、quota 自动暂停、spark 路由限制、模型支持及端点能力。
//
// 注意：对 spark 影子账号，调用方还须额外调用 parentHealthyForShadow(account, lookup)
// 检查母账号凭据可用性；该检查未内置于本函数，以避免注入 DB 依赖。
func isOpenAICompatibleAccountEligibleForRequest(ctx context.Context, account *Account, platform, requestedModel string, requireCompact bool, requiredCapability OpenAIEndpointCapability) bool {
	return openAICompatibleAccountEligibilityFailureReason(ctx, account, platform, requestedModel, requireCompact, requiredCapability) == ""
}

func openAICompatibleAccountEligibilityFailureReasonBeforeProfit(ctx context.Context, account *Account, platform string, requestedModel string, requireCompact bool, requiredCapability OpenAIEndpointCapability) string {
	platform = normalizeOpenAICompatiblePlatform(platform)
	if account == nil {
		return "account_nil"
	}
	if source, ok := CompositeRouteSourceFromContext(ctx); ok && source == CompositeRouteSourceAccount {
		if publicModel, modelOK := RequestedPublicModelFromContext(ctx); modelOK && !CompositeAccountMeetsClaimTier(ctx, account, publicModel) {
			return "account_model_not_owned"
		}
	}
	if !codexContinuationSchedulingMatches(ctx, account) {
		return "continuation_mismatch"
	}
	if !openAIPrivacyAllows(ctx, account) {
		return "privacy_required"
	}
	if !membershipAllowsModelInContext(ctx, account, requestedModel) {
		return "membership_model_restricted"
	}
	if reason := grokModelSchedulingBlockReason(account, requestedModel, time.Now()); reason != "" {
		return reason
	}
	if !account.IsOpenAICompatible() || !openAISchedulingPlatformMatchesAccount(ctx, account, platform) {
		return "platform_mismatch"
	}
	if !account.IsSchedulableForModelWithContext(ctx, requestedModel) {
		if account.IsSchedulable() {
			return "model_rate_limited"
		}
		return "not_schedulable"
	}
	if account.IsOpenAI() {
		if paused, reason := shouldAutoPauseOpenAIAccountByQuota(ctx, account); paused {
			// Debug level: this fires per-candidate on the scheduling hot path, so Info
			// would amplify into log spam once several accounts cross the threshold.
			slog.Debug("account_auto_paused_by_quota",
				"account_id", account.ID,
				"window", reason.window,
				"threshold", reason.threshold,
				"utilization", reason.utilization,
			)
			if reason.window != "" {
				return "quota_auto_pause_" + reason.window
			}
			return "quota_auto_pause"
		}
	}
	if account.IsGrok() {
		if paused, reason := shouldAutoPauseGrokAccountByQuota(account); paused {
			slog.Debug("grok_account_auto_paused_by_quota",
				"account_id", account.ID,
				"window", reason.window,
				"threshold", reason.threshold,
				"utilization", reason.utilization,
			)
			if reason.window != "" {
				return "quota_auto_pause_" + reason.window
			}
			return "quota_auto_pause"
		}
	}
	if requestedModel != "" && !openAISchedulingModelSupported(ctx, account, requestedModel, requireCompact) {
		return "model_not_supported"
	}
	if !account.SupportsOpenAIEndpointCapability(requiredCapability) {
		if account.IsGrok() && requiredCapability == OpenAIEndpointCapabilityGrokMediaGeneration {
			_, reason := account.GrokMediaGenerationEligibility()
			slog.Debug("grok_media_account_ineligible", "account_id", account.ID, "reason", reason)
		}
		return "capability_mismatch"
	}
	if requiredCapability == OpenAIEndpointCapabilityCodexVideoRead {
		scope, _ := openAIVideoSchedulingChannelFromContext(ctx)
		if reason := scope.service.OpenAIVideoCandidateVeto(ctx, scope.groupID, account, openAIRequestModelForSupport(ctx, requestedModel)); reason != "" {
			return reason
		}
	}
	if requireCompact && openAICompactSupportTier(account) == 0 {
		return "compact_unsupported"
	}
	if vetoed, reason := openAIImageSizeVetoReason(ctx, account); vetoed {
		return reason
	}
	return ""
}

func openAICompatibleAccountEligibilityFailureReason(ctx context.Context, account *Account, platform string, requestedModel string, requireCompact bool, requiredCapability OpenAIEndpointCapability) string {
	if reason := openAICompatibleAccountEligibilityFailureReasonBeforeProfit(ctx, account, platform, requestedModel, requireCompact, requiredCapability); reason != "" {
		return reason
	}
	// 分组利润控制：legacy 引擎的粘性/候选循环与 DB recheck 共用
	// 本判定，任何 fallback 都不能把利润不合格账号重新放回候选。
	if vetoed, reason := profitControlVetoReason(ctx, account); vetoed {
		return reason
	}
	return ""
}
