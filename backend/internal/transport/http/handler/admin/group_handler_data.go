package admin

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
)

type CreateGroupRequest struct {
	Name                       string                        `json:"name" binding:"required"`
	Description                string                        `json:"description"`
	I18n                       service.GroupI18n             `json:"i18n"`
	Platform                   string                        `json:"platform" binding:"omitempty,group_platform"`
	RateMultiplier             float64                       `json:"rate_multiplier"`
	IsExclusive                bool                          `json:"is_exclusive"`
	SubscriptionType           string                        `json:"subscription_type" binding:"omitempty,oneof=standard subscription"`
	DailyLimitUSD              optionalLimitField            `json:"daily_limit_usd"`
	WeeklyLimitUSD             optionalLimitField            `json:"weekly_limit_usd"`
	MonthlyLimitUSD            optionalLimitField            `json:"monthly_limit_usd"`
	LongContextPricingEnabled  *bool                         `json:"long_context_pricing_enabled"`
	DeepSeekPeakPricingEnabled *bool                         `json:"deepseek_peak_pricing_enabled"`
	ModelPricing               []service.ChannelModelPricing `json:"model_pricing"`
	// 图片生成权限与计费配置（负数表示清除价格配置）
	AllowImageGeneration            bool                          `json:"allow_image_generation"`
	OpenAIForceImageTool            bool                          `json:"openai_force_image_tool"`
	AllowBatchImageGeneration       bool                          `json:"allow_batch_image_generation"`
	ImageCountBilling               bool                          `json:"image_count_billing"`
	ImageRateIndependent            bool                          `json:"image_rate_independent"`
	ImageRateMultiplier             *float64                      `json:"image_rate_multiplier"`
	BatchImageDiscountMultiplier    *float64                      `json:"batch_image_discount_multiplier"`
	BatchImageHoldMultiplier        *float64                      `json:"batch_image_hold_multiplier"`
	VideoRateIndependent            bool                          `json:"video_rate_independent"`
	VideoRateMultiplier             *float64                      `json:"video_rate_multiplier"`
	PeakRateEnabled                 bool                          `json:"peak_rate_enabled"`
	PeakStart                       string                        `json:"peak_start"`
	PeakEnd                         string                        `json:"peak_end"`
	PeakRateMultiplier              *float64                      `json:"peak_rate_multiplier"`
	ProfitControlEnabled            bool                          `json:"profit_control_enabled"`
	ProfitMinMargin                 *float64                      `json:"profit_min_margin"`
	ProfitSafetyBuffer              *float64                      `json:"profit_safety_buffer"`
	ProfitUseAccountRate            *bool                         `json:"profit_use_account_rate"`
	ImagePrice1K                    *float64                      `json:"image_price_1k"`
	ImagePrice2K                    *float64                      `json:"image_price_2k"`
	ImagePrice4K                    *float64                      `json:"image_price_4k"`
	VideoPrice480P                  *float64                      `json:"video_price_480p"`
	VideoPrice720P                  *float64                      `json:"video_price_720p"`
	VideoPrice1080P                 *float64                      `json:"video_price_1080p"`
	VideoModelPrices                map[string]map[string]float64 `json:"video_model_prices,omitempty"`
	SearchPricePer1k                *float64                      `json:"search_price_per_1k"`
	AudioRealtimePricePerMin        *float64                      `json:"audio_realtime_price_per_min"`
	AudioTtsPricePerMillionChars    *float64                      `json:"audio_tts_price_per_million_chars"`
	AudioSttPricePerHour            *float64                      `json:"audio_stt_price_per_hour"`
	WebSearchPricePerCall           *float64                      `json:"web_search_price_per_call"`
	ClaudeCodeOnly                  bool                          `json:"claude_code_only"`
	IsDistillationGroup             bool                          `json:"is_distillation_group"`
	FallbackGroupID                 *int64                        `json:"fallback_group_id"`
	FallbackGroupIDOnInvalidRequest *int64                        `json:"fallback_group_id_on_invalid_request"`
	// 模型路由配置（仅 anthropic 平台使用）
	ModelRouting        map[string][]int64 `json:"model_routing"`
	ModelRoutingEnabled bool               `json:"model_routing_enabled"`
	MCPXMLInject        *bool              `json:"mcp_xml_inject"`
	// 支持的模型系列（仅 antigravity 平台使用）
	SupportedModelScopes []string `json:"supported_model_scopes"`
	// OpenAI Messages 调度配置（仅 openai 平台使用）
	AllowMessagesDispatch       bool `json:"allow_messages_dispatch"`
	AllowLive                   bool `json:"allow_live"`
	ForceOpenAIFast             bool
	ForceOpenAIUltrafast        bool                                      `json:"force_openai_ultrafast"`
	FreeOpenAIFast              bool                                      `json:"free_openai_fast"`
	RequireOAuthOnly            bool                                      `json:"require_oauth_only"`
	RequirePrivacySet           bool                                      `json:"require_privacy_set"`
	DefaultMappedModel          string                                    `json:"default_mapped_model"`
	MessagesDispatchModelConfig service.OpenAIMessagesDispatchModelConfig `json:"messages_dispatch_model_config"`
	ModelsListConfig            service.GroupModelsListConfig             `json:"models_list_config"`
	ModelAllowlist              service.GroupModelAllowlist               `json:"model_allowlist"`
	CodexModelsManifestConfig   service.GroupCodexModelsManifestConfig    `json:"codex_models_manifest_config"`
	// 分组 RPM 上限（0 = 不限制）
	RPMLimit int `json:"rpm_limit"`
	// OpenAI/Codex 请求推理强度上限，空字符串表示不限制。
	MaxReasoningEffort          string `json:"max_reasoning_effort"`
	MaxReasoningEffortOverLimit string `json:"max_reasoning_effort_over_limit"`
	// OpenAI/Codex 推理强度精确映射。
	ReasoningEffortMappings []service.ReasoningEffortMapping `json:"reasoning_effort_mappings"`
	// 从指定分组复制账号（创建后自动绑定）
	CopyAccountsFromGroupIDs []int64 `json:"copy_accounts_from_group_ids"`
}

// UpdateGroupRequest represents update group request
type UpdateGroupRequest struct {
	Name                       string                         `json:"name"`
	Description                *string                        `json:"description"`
	I18n                       *service.GroupI18n             `json:"i18n"`
	Platform                   string                         `json:"platform" binding:"omitempty,group_platform"`
	RateMultiplier             *float64                       `json:"rate_multiplier"`
	IsExclusive                *bool                          `json:"is_exclusive"`
	Status                     string                         `json:"status" binding:"omitempty,oneof=active inactive"`
	SubscriptionType           string                         `json:"subscription_type" binding:"omitempty,oneof=standard subscription"`
	DailyLimitUSD              optionalLimitField             `json:"daily_limit_usd"`
	WeeklyLimitUSD             optionalLimitField             `json:"weekly_limit_usd"`
	MonthlyLimitUSD            optionalLimitField             `json:"monthly_limit_usd"`
	LongContextPricingEnabled  *bool                          `json:"long_context_pricing_enabled"`
	DeepSeekPeakPricingEnabled *bool                          `json:"deepseek_peak_pricing_enabled"`
	ModelPricing               *[]service.ChannelModelPricing `json:"model_pricing"`
	// 图片生成权限与计费配置（负数表示清除价格配置）
	AllowImageGeneration            *bool                         `json:"allow_image_generation"`
	OpenAIForceImageTool            *bool                         `json:"openai_force_image_tool"`
	AllowBatchImageGeneration       *bool                         `json:"allow_batch_image_generation"`
	ImageCountBilling               *bool                         `json:"image_count_billing"`
	ImageRateIndependent            *bool                         `json:"image_rate_independent"`
	ImageRateMultiplier             *float64                      `json:"image_rate_multiplier"`
	BatchImageDiscountMultiplier    *float64                      `json:"batch_image_discount_multiplier"`
	BatchImageHoldMultiplier        *float64                      `json:"batch_image_hold_multiplier"`
	VideoRateIndependent            *bool                         `json:"video_rate_independent"`
	VideoRateMultiplier             *float64                      `json:"video_rate_multiplier"`
	PeakRateEnabled                 *bool                         `json:"peak_rate_enabled"`
	PeakStart                       *string                       `json:"peak_start"`
	PeakEnd                         *string                       `json:"peak_end"`
	PeakRateMultiplier              *float64                      `json:"peak_rate_multiplier"`
	ProfitControlEnabled            *bool                         `json:"profit_control_enabled"`
	ProfitMinMargin                 *float64                      `json:"profit_min_margin"`
	ProfitSafetyBuffer              *float64                      `json:"profit_safety_buffer"`
	ProfitUseAccountRate            *bool                         `json:"profit_use_account_rate"`
	ImagePrice1K                    *float64                      `json:"image_price_1k"`
	ImagePrice2K                    *float64                      `json:"image_price_2k"`
	ImagePrice4K                    *float64                      `json:"image_price_4k"`
	VideoPrice480P                  *float64                      `json:"video_price_480p"`
	VideoPrice720P                  *float64                      `json:"video_price_720p"`
	VideoPrice1080P                 *float64                      `json:"video_price_1080p"`
	VideoModelPrices                map[string]map[string]float64 `json:"video_model_prices,omitempty"`
	SearchPricePer1k                *float64                      `json:"search_price_per_1k"`
	AudioRealtimePricePerMin        *float64                      `json:"audio_realtime_price_per_min"`
	AudioTtsPricePerMillionChars    *float64                      `json:"audio_tts_price_per_million_chars"`
	AudioSttPricePerHour            *float64                      `json:"audio_stt_price_per_hour"`
	WebSearchPricePerCall           *float64                      `json:"web_search_price_per_call"`
	ClaudeCodeOnly                  *bool                         `json:"claude_code_only"`
	IsDistillationGroup             *bool                         `json:"is_distillation_group"`
	FallbackGroupID                 *int64                        `json:"fallback_group_id"`
	FallbackGroupIDOnInvalidRequest *int64                        `json:"fallback_group_id_on_invalid_request"`
	// 模型路由配置（仅 anthropic 平台使用）
	ModelRouting        map[string][]int64 `json:"model_routing"`
	ModelRoutingEnabled *bool              `json:"model_routing_enabled"`
	MCPXMLInject        *bool              `json:"mcp_xml_inject"`
	// 支持的模型系列（仅 antigravity 平台使用）
	SupportedModelScopes *[]string `json:"supported_model_scopes"`
	// OpenAI Messages 调度配置（仅 openai 平台使用）
	AllowMessagesDispatch       *bool `json:"allow_messages_dispatch"`
	AllowLive                   *bool `json:"allow_live"`
	ForceOpenAIFast             *bool
	ForceOpenAIUltrafast        *bool                                      `json:"force_openai_ultrafast"`
	FreeOpenAIFast              *bool                                      `json:"free_openai_fast"`
	RequireOAuthOnly            *bool                                      `json:"require_oauth_only"`
	RequirePrivacySet           *bool                                      `json:"require_privacy_set"`
	DefaultMappedModel          *string                                    `json:"default_mapped_model"`
	MessagesDispatchModelConfig *service.OpenAIMessagesDispatchModelConfig `json:"messages_dispatch_model_config"`
	ModelsListConfig            *service.GroupModelsListConfig             `json:"models_list_config"`
	ModelAllowlist              *service.GroupModelAllowlist               `json:"model_allowlist"`
	CodexModelsManifestConfig   *service.GroupCodexModelsManifestConfig    `json:"codex_models_manifest_config"`
	// 分组 RPM 上限（0 = 不限制）；nil 表示未提供不改动
	RPMLimit *int `json:"rpm_limit"`
	// OpenAI/Codex 请求推理强度上限；空字符串清除，nil 不修改。
	MaxReasoningEffort          *string `json:"max_reasoning_effort"`
	MaxReasoningEffortOverLimit *string `json:"max_reasoning_effort_over_limit"`
	// nil 不修改，空数组清空，非空数组替换。
	ReasoningEffortMappings *[]service.ReasoningEffortMapping `json:"reasoning_effort_mappings"`
	// 从指定分组复制账号（同步操作：先清空当前分组的账号绑定，再绑定源分组的账号）
	CopyAccountsFromGroupIDs []int64 `json:"copy_accounts_from_group_ids"`
}

type CompositeRouteRequest struct {
	PublicModel    string `json:"public_model" binding:"required"`
	MatchType      string `json:"match_type" binding:"omitempty,oneof=exact prefix"`
	TargetPlatform string `json:"target_platform" binding:"required,concrete_platform"`
	UpstreamModel  string `json:"upstream_model"`
	Endpoint       string `json:"endpoint" binding:"omitempty,oneof=any messages count_tokens responses chat_completions embeddings decisions images videos gemini"`
	Priority       int    `json:"priority"`
	Enabled        *bool  `json:"enabled"`
	Notes          string `json:"notes"`
}

type CompositeRoutePreviewRequest struct {
	Model    string `json:"model" binding:"required"`
	Endpoint string `json:"endpoint" binding:"omitempty,oneof=any messages count_tokens responses chat_completions embeddings decisions images videos gemini"`
}
