package service

import (
	"context"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/tidwall/gjson"
)

// openAIGroupForcedServiceTier returns the trusted group's service tier for an
// OpenAI account and upstream model. Ultrafast takes precedence over Fast for
// supported models; unsupported models retain Fast behavior when both flags are set.
func openAIGroupForcedServiceTier(ctx context.Context, account *Account, model string) string {
	if ctx == nil || account == nil || account.Platform != PlatformOpenAI {
		return ""
	}
	group, _ := ctx.Value(ctxkey.Group).(*Group)
	if !IsGroupContextValid(group) || !groupSupportsOpenAIFast(group.Platform) {
		return ""
	}
	if group.ForceOpenAIUltrafast && openAIModelSupportsUltrafast(model) {
		// GPT-6.2 OAuth routes only force Ultrafast when the account has a
		// published plan entitlement or upstream model metadata grant.
		if base := openai.GPT62ModelID(model); base != "" && account.IsOpenAIOAuthLike() {
			if gpt62PlanIncludesUltrafast(account, base) {
				return OpenAIFastTierUltrafast
			}
			metadata, ok := account.GetUpstreamModelMetadata(base)
			if ok && gjson.GetBytes(metadata.CodexToolCapabilities["service_tiers"], `#(id=="ultrafast")`).Exists() {
				return OpenAIFastTierUltrafast
			}
		} else {
			return OpenAIFastTierUltrafast
		}
	}
	if group.ForceOpenAIFast {
		return OpenAIFastTierPriority
	}
	return ""
}
