package service

// 本文件由 openai_gateway_service.go 纯移动拆分而来：用量记录、计费成本计算与
// Codex 用量快照。仅做代码搬迁，无任何行为变更。

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/timezone"
	"go.uber.org/zap"
)

// OpenAIRecordUsageInput input for recording usage
type OpenAIRecordUsageInput struct {
	seedanceHold       *BalanceHoldRecord
	Result             *OpenAIForwardResult
	APIKey             *APIKey
	User               *User
	Account            *Account
	Subscription       *UserSubscription
	InboundEndpoint    string
	UpstreamEndpoint   string
	UserAgent          string // 请求的 User-Agent
	IPAddress          string // 请求的客户端 IP 地址
	SessionID          string // 客户端显式会话标识（session_id / X-Session-Id 等请求头），仅用于用量行会话关联
	RequestPayloadHash string
	APIKeyService      APIKeyQuotaUpdater
	QuotaPlatform      string // user×platform quota platform resolved by the handler before async billing.
	PricingAt          time.Time
	// CyberBlocked 为 true 时把该用量行标记为 cyber（request_type=cyber），计费逻辑不变。
	CyberBlocked       bool
	NativeCompactionV2 bool
	ChannelUsageFields
}

// CyberPolicyUsageInput 是 cyber 拒绝、未走正常 RecordUsage 的请求记录用量的入参。
// 用量按上游真实 token 计费，与 WS cyber 及正常请求口径一致（InputTokens/OutputTokens
// 取自上游 response.failed 报告的 usage，即 mark.UpstreamInTok/OutTok）。
type CyberPolicyUsageInput struct {
	UpstreamModel   string
	PricingAt       time.Time
	ReasoningTokens *int
	APIKey          *APIKey
	Account         *Account
	Subscription    *UserSubscription
	RequestID       string
	Model           string
	Stream          bool
	InputTokens     int
	OutputTokens    int
	// 渠道归因与请求级 meta，使 cyber 计费行与正常 RecordUsage 行口径一致
	// （否则 cyber 行 channel_id 等为空，渠道维度统计会遗漏 cyber 命中）。
	InboundEndpoint    string
	UpstreamEndpoint   string
	UserAgent          string
	IPAddress          string
	SessionID          string
	RequestPayloadHash string
	APIKeyService      APIKeyQuotaUpdater
	NativeCompactionV2 bool
	ChannelUsageFields
}

// RecordCyberPolicyUsageLog 为被上游 cyber_policy 拒绝、未走正常 RecordUsage 的请求
// （HTTP forward 返回错误路径）记录用量并按上游真实 token 计费，使其与 WS cyber 路径、
// 与正常请求的计费口径统一（不再是 tokens=0 免费行）。token 取自上游 response.failed
// 报告的 usage（非流式直接拒通常为 0，cost 随之为 0）。复用 RecordUsage 完成成本计算、
// 扣费与用量行写入（request_type=cyber 由 CyberBlocked 置位）。仅 forward 返回错误的
// 路径由 handler 调用，避免与成功路径的正常 RecordUsage 重复。
func (s *OpenAIGatewayService) RecordCyberPolicyUsageLog(ctx context.Context, in CyberPolicyUsageInput) {
	if s == nil || in.APIKey == nil || in.APIKey.User == nil || in.Account == nil || strings.TrimSpace(in.Model) == "" {
		return
	}
	forwardInputModel := strings.TrimSpace(in.Model)
	if mapped := strings.TrimSpace(in.ChannelMappedModel); mapped != "" {
		forwardInputModel = mapped
	}
	billingModel := resolveOpenAIForwardModel(in.Account, forwardInputModel, "")
	upstreamModel := strings.TrimSpace(in.UpstreamModel)
	if upstreamModel == "" {
		upstreamModel = normalizeOpenAIModelForUpstream(in.Account, billingModel)
	}
	result := &OpenAIForwardResult{
		RequestID:     in.RequestID,
		Model:         in.Model,
		BillingModel:  billingModel,
		UpstreamModel: upstreamModel,
		Stream:        in.Stream,
		Usage: OpenAIUsage{
			InputTokens:     in.InputTokens,
			OutputTokens:    in.OutputTokens,
			ReasoningTokens: in.ReasoningTokens,
		},
	}
	if err := s.RecordUsage(ctx, &OpenAIRecordUsageInput{
		Result:             result,
		APIKey:             in.APIKey,
		User:               in.APIKey.User,
		Account:            in.Account,
		Subscription:       in.Subscription,
		PricingAt:          in.PricingAt,
		InboundEndpoint:    in.InboundEndpoint,
		UpstreamEndpoint:   in.UpstreamEndpoint,
		UserAgent:          in.UserAgent,
		IPAddress:          in.IPAddress,
		SessionID:          in.SessionID,
		RequestPayloadHash: in.RequestPayloadHash,
		APIKeyService:      in.APIKeyService,
		ChannelUsageFields: in.ChannelUsageFields,
		CyberBlocked:       true,
		NativeCompactionV2: in.NativeCompactionV2,
	}); err != nil {
		logger.LegacyPrintf("service.openai_gateway", "cyber usage record failed: request_id=%s err=%v", in.RequestID, err)
	}
}

// ResolveUserGroupRateMultiplier resolves the same cached multiplier used by OpenAI usage billing.
func (s *OpenAIGatewayService) ResolveUserGroupRateMultiplier(ctx context.Context, userID, groupID int64, groupDefaultMultiplier float64) float64 {
	if s == nil {
		return groupDefaultMultiplier
	}
	resolver := s.userGroupRateResolver
	if resolver == nil {
		resolver = newUserGroupRateResolver(nil, nil, resolveUserGroupRateCacheTTL(s.cfg), nil, "service.openai_gateway")
	}
	return resolver.Resolve(ctx, userID, groupID, groupDefaultMultiplier)
}

func openAIUsagePricingAt(input *OpenAIRecordUsageInput) time.Time {
	if input != nil && !input.PricingAt.IsZero() {
		return input.PricingAt
	}
	return timezone.Now()
}

// groupBillsOpenAIFastAtStandard 报告该请求是否应按 Standard 档位向用户收费：
// 分组开启 free_openai_fast、平台属于 openai/composite、账号为 OpenAI，
// 且请求实际使用的档位是 priority/fast。
func groupBillsOpenAIFastAtStandard(apiKey *APIKey, account *Account, serviceTier string) bool {
	if apiKey == nil || apiKey.Group == nil || !apiKey.Group.FreeOpenAIFast {
		return false
	}
	if account == nil || !account.IsOpenAI() {
		return false
	}
	if !groupSupportsOpenAIFast(apiKey.Group.Platform) {
		return false
	}
	switch normalizeBillingServiceTier(serviceTier) {
	case "priority", "fast":
		return true
	default:
		return false
	}
}

// openAIServiceTierBilling 描述一次请求的档位结算结果。
type openAIServiceTierBilling struct {
	Billing    *string // 计费与用量日志采用的档位
	Requested  string  // 请求发往上游时携带的档位
	Observed   string  // 上游响应回传的实际档位
	Downgraded bool    // Billing 比 Requested 更便宜
}

// resolveOpenAIBillingServiceTier 决定计费用档位：上游回传的档位只允许把请求
// 档位降得更便宜，不能抬高。与源仓库 ResolveBillingServiceTier 同语义：
// 请求档位为空时按基础价（rank 1）参与比较，因此上游明确回传更便宜的 flex
// 时同样降档。ChatGPT Codex OAuth 端点常把实际 Fast 轮次报成 default，这类
// 凭据的回传档位不可采信，保留请求档位。
func resolveOpenAIBillingServiceTier(account *Account, requested, observed *string) openAIServiceTierBilling {
	resolution := openAIServiceTierBilling{}
	if requested != nil {
		normalized := strings.ToLower(strings.TrimSpace(*requested))
		resolution.Requested = normalized
		resolution.Billing = &normalized
	}
	if observed != nil {
		resolution.Observed = strings.ToLower(strings.TrimSpace(*observed))
	}
	if observed == nil {
		return resolution
	}
	if resolution.Observed == "" || resolution.Observed == resolution.Requested {
		return resolution
	}
	if account != nil && account.IgnoresOpenAIDefaultServiceTierDowngrade() &&
		resolution.Observed == "default" {
		return resolution
	}
	observedRank, known := openAIServiceTierCostRank(resolution.Observed)
	if !known {
		return resolution
	}
	requestedRank, _ := openAIServiceTierCostRank(resolution.Requested)
	if observedRank >= requestedRank {
		return resolution
	}
	downgraded := resolution.Observed
	resolution.Billing = &downgraded
	resolution.Downgraded = true
	return resolution
}

// openAIServiceTierCostRank 按相对基础价的成本给档位排序，rank 越低越便宜；
// 未知档位按基础价处理并返回 known=false，调用方据此拒绝降档。
func openAIServiceTierCostRank(tier string) (int, bool) {
	switch normalizeBillingServiceTier(tier) {
	case "flex":
		return 0, true
	case "", "default", "standard", "auto", "scale":
		return 1, true
	case "priority", "fast":
		return 2, true
	case "ultrafast":
		return 3, true
	default:
		return 1, false
	}
}

// OpenAI reports total input. Cache reads and writes each occupy part of that total.
// 运营 preflight SQL（B2-④，上线/放量前人工执行；是一次性运营检查，不是迁移，
// 不要放进 migrations/）。用于在放量前扫出「保存期门禁（B2-③）生效前就已存在、
// 或绕过门禁写入」的无价 ollama_cloud 账号；三条都期望 0 行，均为可直接执行的
// 完整语句，在【业务主库】accounts 表跑；命中处置与存量盘点（第 0 条）见完整
// 迁移手册（运营文档）。已定价模型集合（22 名）取自 billing_service.go
// fallbackPrices 的 ollama 条目：18 条字面名 + 家族兜底可计费的
// kimi-k2.7-code / deepseek-v4.1-flash；查询里 regexp_replace 剥 :tag 的二级
// 比对与两级查价同源。
//
//	-- 1) model_mapping 目标值必须全部有价；期望 0 行（命中先甄别家族兜底
//	--    误报，再补价或改 mapping）
//	WITH priced(model) AS (VALUES
//	  ('nemotron-3-super'),('glm-5.3'),('gpt-oss:120b'),('glm-5.3-flash'),
//	  ('kimi-k2.6'),('kimi-k3'),('deepseek-v4.1-flash'),('minimax-m2.7'),
//	  ('mistral-large-3:675b'),('glm-5.1'),('glm-5.2'),('gpt-oss:20b'),
//	  ('qwen3.5:397b'),('kimi-k2.7-code'),('nemotron-3-nano:30b'),('minimax-m3'),
//	  ('gemma4:31b'),('nemotron-3-ultra'),('deepseek-v4-flash:0731'),
//	  ('deepseek-v4-pro:0813'),('deepseek-v4-flash'),('deepseek-v4-pro'))
//	SELECT a.id, a.name, kv.key AS source_model, kv.value AS target_model
//	FROM accounts a,
//	  jsonb_each_text(COALESCE(a.credentials->'model_mapping','{}'::jsonb)) AS kv
//	WHERE a.deleted_at IS NULL AND a.platform = 'ollama_cloud'
//	  AND btrim(kv.value) <> ''
//	  AND lower(btrim(kv.value)) NOT IN (SELECT model FROM priced)
//	  AND lower(regexp_replace(btrim(kv.value), ':.*$', '')) NOT IN (SELECT model FROM priced);
//
//	-- 1b) extra.allowed_models 清单值必须全部有价（清单存 accounts.extra，不在
//	--    credentials；与 model_mapping 是同地位的两条可出站来源）；期望 0 行
//	WITH priced(model) AS (VALUES
//	  ('nemotron-3-super'),('glm-5.3'),('gpt-oss:120b'),('glm-5.3-flash'),
//	  ('kimi-k2.6'),('kimi-k3'),('deepseek-v4.1-flash'),('minimax-m2.7'),
//	  ('mistral-large-3:675b'),('glm-5.1'),('glm-5.2'),('gpt-oss:20b'),
//	  ('qwen3.5:397b'),('kimi-k2.7-code'),('nemotron-3-nano:30b'),('minimax-m3'),
//	  ('gemma4:31b'),('nemotron-3-ultra'),('deepseek-v4-flash:0731'),
//	  ('deepseek-v4-pro:0813'),('deepseek-v4-flash'),('deepseek-v4-pro'))
//	SELECT a.id, a.name, btrim(m.value) AS allowed_model
//	FROM accounts a, jsonb_array_elements_text(a.extra->'allowed_models') AS m
//	WHERE a.deleted_at IS NULL AND a.platform = 'ollama_cloud'
//	  AND jsonb_typeof(a.extra->'allowed_models') = 'array'
//	  AND btrim(m.value) <> ''
//	  AND lower(btrim(m.value)) NOT IN (SELECT model FROM priced)
//	  AND lower(regexp_replace(btrim(m.value), ':.*$', '')) NOT IN (SELECT model FROM priced);
//
//	-- 2) 空 mapping 账号必须有「有效清单」（非空字符串数组）；期望 0 行
//	--    （空 mapping + 合法清单是合规形态，不算命中；此处命中的是既无 mapping
//	--    又无有效清单的账号——运行时 deny-all，需补 allowed_models/mapping 或下线）
//	SELECT a.id, a.name, a.status, a.schedulable,
//	  CASE WHEN NOT (a.extra ? 'allowed_models') THEN 'no_allowed_models_key'
//	    WHEN jsonb_typeof(a.extra->'allowed_models') <> 'array' THEN 'allowed_models_not_array'
//	    WHEN NOT EXISTS (SELECT 1 FROM jsonb_array_elements_text(a.extra->'allowed_models')
//	                     WHERE btrim(value) <> '') THEN 'allowed_models_empty'
//	  END AS reason
//	FROM accounts a
//	WHERE a.deleted_at IS NULL AND a.platform = 'ollama_cloud'
//	  AND COALESCE(a.credentials->'model_mapping','{}'::jsonb) = '{}'::jsonb
//	  AND (NOT (a.extra ? 'allowed_models')
//	    OR jsonb_typeof(a.extra->'allowed_models') <> 'array'
//	    OR NOT EXISTS (SELECT 1 FROM jsonb_array_elements_text(a.extra->'allowed_models')
//	                   WHERE btrim(value) <> ''));
//
// 上线后观察断言：日志中 `openai_usage.pricing_missing_record_zero_cost` 出现
// 次数必须为 0（出现即回滚放量）。定价门禁已前移到上游 I/O 之前的请求期预检
// （openai_gateway_ollama_cloud_pricing_preflight.go，未定价直接 400，不发上游）；
// 记账阶段不再拒绝——这里只保留零成本落账 + 本告警作为「预检漏放」的兜底观测，
// 两者不互相遮蔽：告警出现即说明有请求绕过了预检，需要排查而不是靠记账阶段补拒。
//

func (usage OpenAIUsage) billingUsageTokens() UsageTokens {
	short, long := max(usage.CacheCreation5mTokens, 0), max(usage.CacheCreation1hTokens, 0)
	creation := usage.CacheCreationInputTokens
	if creation <= 0 {
		creation = short + long
	} else if (short > 0 || long > 0) && short < creation-long {
		// The unspecified remainder uses the base (5m) write rate. Keep the
		// actual upstream TTL counts on the usage log for reconciliation.
		short = creation - long
	}
	return UsageTokens{
		InputTokens:            max(usage.InputTokens-usage.CacheReadInputTokens-creation, 0),
		ImageInputTokens:       max(usage.ImageInputTokens-usage.ImageCacheReadTokens, 0),
		ImageCacheReadTokens:   usage.ImageCacheReadTokens,
		OutputTokens:           usage.OutputTokens,
		CacheCreationTokens:    creation,
		CacheCreation5mTokens:  short,
		CacheCreation1hTokens:  long,
		CacheCreation30mTokens: usage.CacheCreation30mInputTokens,
		CacheCreation12hTokens: usage.CacheCreation12hInputTokens,
		CacheReadTokens:        usage.CacheReadInputTokens,
		ImageOutputTokens:      usage.ImageOutputTokens,
	}
}

// RecordUsage records usage and deducts balance
func (s *OpenAIGatewayService) RecordUsage(ctx context.Context, input *OpenAIRecordUsageInput) error {
	if input == nil {
		return errors.New("openai usage input is nil")
	}
	result := input.Result
	if result == nil {
		return errors.New("openai usage result is nil")
	}
	apiKey := input.APIKey
	user := input.User
	account := input.Account
	subscription := input.Subscription
	// 配额平台在入口即回退到选中账号平台（含 RecordCyberPolicyUsageLog 等缺省调用方），
	// 使 usagePricingContext 的渠道定价作用域与下方 user×platform 配额扣减严格同源。
	quotaPlatform := input.QuotaPlatform
	if quotaPlatform == "" {
		quotaPlatform = PlatformFromAPIKey(apiKey)
		if quotaPlatform == PlatformComposite && account != nil {
			quotaPlatform = account.Platform
		}
	}
	ctx = usagePricingContext(ctx, apiKey, quotaPlatform)
	if s.rateLimitService != nil && account != nil && account.Platform == PlatformOpenAI {
		s.rateLimitService.ResetOpenAI403Counter(ctx, account.ID)
	}
	if !isVideoUsageResult(result) && !result.ImageBillingSizeLocked {
		ApplyOpenAIImageBillingResolution(result)
	}

	tokens := result.Usage.billingUsageTokens()

	// Get rate multiplier
	multiplier := 1.0
	if s.cfg != nil {
		multiplier = s.cfg.Default.RateMultiplier
	}
	if apiKey.GroupID != nil && apiKey.Group != nil {
		multiplier = RateForKey(ctx, apiKey, user.ID, *apiKey.GroupID, apiKey.Group.RateMultiplier, s.ResolveUserGroupRateMultiplier)
	}
	// 默认 token 倍率叠加高峰因子；开启独立生图倍率时，图片 token 与按次图片改用独立倍率。高峰因子按请求时刻现算，
	// 不并入上面的 Resolve，以免污染 user:group 倍率缓存。
	baseMultiplier := multiplier
	pricingAt := openAIUsagePricingAt(input)
	multiplier, imageMultiplier := computePeakAwareMultipliers(apiKey, baseMultiplier, pricingAt)
	videoMultiplier := resolveVideoRateMultiplier(apiKey, baseMultiplier)

	var cost *CostBreakdown
	var costResolution openAIRecordUsageCostResolution
	var err error
	concreteBillingModel := forwardResultBillingModel(result.Model, result.UpstreamModel)
	if result.BillingModel != "" {
		concreteBillingModel = strings.TrimSpace(result.BillingModel)
	}
	if apiKey != nil && apiKey.Group != nil && apiKey.Group.Platform == PlatformComposite &&
		strings.TrimSpace(result.UpstreamModel) != "" &&
		strings.EqualFold(concreteBillingModel, strings.TrimSpace(result.Model)) &&
		!strings.EqualFold(strings.TrimSpace(result.Model), strings.TrimSpace(result.UpstreamModel)) &&
		(s.billingService == nil || !s.billingService.HasIdentifiedPositiveTokenPricing(result.Model)) {
		concreteBillingModel = strings.TrimSpace(result.UpstreamModel)
	}
	billingModel := concreteBillingModel
	if input.BillingModelSource == BillingModelSourceChannelMapped && input.ChannelMappedModel != "" && input.ChannelMappedModel != input.OriginalModel {
		billingModel = input.ChannelMappedModel
	}
	if input.BillingModelSource == BillingModelSourceRequested && input.OriginalModel != "" {
		billingModel = input.OriginalModel
	}
	if apiKey != nil && apiKey.Group != nil && apiKey.Group.Platform == PlatformComposite &&
		concreteBillingModel != "" && billingModel != concreteBillingModel &&
		!compositeAliasHasExplicitChannelPrice(s.resolveOpenAIChannelPricing(ctx, billingModel, apiKey), billingModel) {
		billingModel = concreteBillingModel
	}
	billingModels := usageBillingModelCandidates(
		billingModel,
		concreteBillingModel,
		result.BillingModel,
		input.ChannelMappedModel,
		input.OriginalModel,
		result.UpstreamModel,
		result.Model,
	)
	billingModels = s.filterCNProviderBillingModelCandidates(ctx, account, apiKey, billingModels)
	isVideoUsage := isVideoUsageResult(result)
	billingAccount := account
	if account.IsShadow() {
		billingAccount, err = resolveCredentialAccount(ctx, s.accountRepo, account)
		if err != nil {
			return err
		}
	}
	tierBilling := resolveOpenAIBillingServiceTier(billingAccount, result.ServiceTier, result.Usage.ServiceTier)
	billingServiceTier := tierBilling.Billing
	if turns := result.TurnUsages; len(turns) > 0 {
		billingServiceTier = turns[len(turns)-1].ServiceTier
	}
	serviceTier := ""
	if billingServiceTier != nil {
		serviceTier = strings.TrimSpace(*billingServiceTier)
	}
	if tierBilling.Downgraded {
		logger.L().Info("billing.service_tier_downgraded",
			zap.String("component", "service.openai_gateway"),
			zap.String("request_id", result.RequestID),
			zap.String("requested_tier", tierBilling.Requested),
			zap.String("observed_tier", tierBilling.Observed),
			zap.String("billed_tier", serviceTier),
			zap.Int64("account_id", account.ID),
		)
	}
	longContextBillingEnabled := accountLongContextBillingEnabled(billingAccount)
	modelLongContextExempt := openAISubscriptionLongContextExempt(billingAccount, result)
	costResolution, err = s.calculateOpenAIRecordUsageCostWithResolution(
		ctx,
		result,
		apiKey,
		billingModels,
		multiplier,
		imageMultiplier,
		videoMultiplier,
		baseMultiplier,
		pricingAt,
		tokens,
		serviceTier,
		longContextBillingEnabled,
		modelLongContextExempt,
	)
	if costResolution.Cost != nil {
		cost = costResolution.Cost
	}
	if err != nil {
		if input.seedanceHold != nil || !isUsagePricingUnavailableError(err) {
			return err
		}
		// 定价缺失回到既有的全平台 fail-open 设计：零成本落账 + Warn 告警。
		// ollama_cloud 的请求期拒绝已前移到上游 I/O 之前的定价预检（见
		// openai_gateway_ollama_cloud_pricing_preflight.go）；记账阶段拒绝会在
		// 上游已调用、响应已写给客户端之后连 usage 记录一起丢掉，比零成本记录
		// 更难发现，故不再在此拒绝——本告警是「预检漏放」的观测依据。
		logger.L().With(
			zap.String("component", "service.openai_gateway"),
			zap.Strings("billing_models", billingModels),
			zap.String("requested_model", input.OriginalModel),
			zap.String("mapped_model", input.ChannelMappedModel),
			zap.String("upstream_model", result.UpstreamModel),
			zap.Int64("api_key_id", apiKey.ID),
			zap.Int64("account_id", account.ID),
		).Warn("openai_usage.pricing_missing_record_zero_cost", zap.Error(err))
		cost = &CostBreakdown{BillingMode: string(BillingModeToken)}
	}

	// Use the actual successful baseline candidate and its already-resolved
	// pricing source. The first candidate can be unpriced while a later candidate
	// carries an administrator-defined channel price, so first-candidate inference
	// could otherwise bypass that price.
	var adoptedResponseModel string
	var adoptedResponsePricing *ResolvedPricing
	if costResolution.Cost != nil {
		if responseModel := responseModelBillingDeclaration(
			input.BillingModelSource,
			result.UpstreamResponseModel,
			result.UpstreamResponseModelConflict,
			result.ImageCount > 0 || result.VideoCount > 0 || result.WebSearchCalls > 0 || result.GrokStandaloneSearch,
		); responseModel != "" && !strings.EqualFold(responseModel, strings.TrimSpace(costResolution.BillingModel)) {
			responsePricing := s.resolveOpenAIBillingPricing(ctx, responseModel, apiKey)
			if responseModelPricingIdentified(responsePricing, s.billingService, responseModel) {
				responseCost, usedResponsePricing, responseErr := s.calculateResultTokenCost(
					ctx, result,
					apiKey,
					responseModel,
					multiplier,
					pricingAt,
					nil,
					tokens,
					serviceTier,
					optionalStringValue(result.ReasoningEffort),
					longContextBillingEnabled,
					modelLongContextExempt,
					responsePricing,
				)
				if responseErr == nil && responseModelBillingAdoptable(
					cost,
					responseCost,
					pricingResolvedFromChannel(costResolution.Pricing),
					pricingResolvedFromChannel(usedResponsePricing),
				) {
					logResponseModelBillingApplied(
						"service.openai_gateway", account, result.RequestID,
						costResolution.BillingModel, responseModel, cost, responseCost,
					)
					cost = responseCost
					adoptedResponseModel, adoptedResponsePricing = responseModel, usedResponsePricing
				}
			}
		}
	}

	// Free Fast 只改变对用户的收费：保留 priority 档位的 TotalCost 与 service_tier
	// 用于上游账务，但用同一渠道、高峰与长上下文策略在 Standard 档位再算一次
	// ActualCost。缺少定价时保留首轮产生的零成本用量日志。
	if standardResult, free := standardFastTurns(result, apiKey, billingAccount, serviceTier); free {
		var standardResolution openAIRecordUsageCostResolution
		var standardErr error
		if adoptedResponseModel != "" {
			standardResolution.Cost, _, standardErr = s.calculateResultTokenCost(ctx, standardResult, apiKey, adoptedResponseModel, multiplier, pricingAt, nil, tokens, "", optionalStringValue(result.ReasoningEffort), longContextBillingEnabled, modelLongContextExempt, adoptedResponsePricing)
		} else {
			standardResolution, standardErr = s.calculateOpenAIRecordUsageCostWithResolution(
				ctx,
				standardResult,
				apiKey,
				billingModels,
				multiplier,
				imageMultiplier,
				videoMultiplier,
				baseMultiplier,
				pricingAt,
				tokens,
				"",
				longContextBillingEnabled,
				modelLongContextExempt,
			)
		}
		if standardErr != nil && !isUsagePricingUnavailableError(standardErr) {
			return standardErr
		}
		if standardErr == nil && cost != nil && standardResolution.Cost != nil {
			cost.ActualCost = standardResolution.Cost.ActualCost
		}
	}

	cost, err = s.addOpenAIImagesSVGCost(ctx, result, apiKey, cost, multiplier, pricingAt, longContextBillingEnabled)
	if err != nil {
		return err
	}

	// Determine billing type
	isSubscriptionBilling := subscription != nil && apiKey.Group != nil && apiKey.Group.IsSubscriptionType()
	billingType := BillingTypeBalance
	if isSubscriptionBilling {
		billingType = BillingTypeSubscription
	}

	// Create usage log
	durationMs := int(result.Duration.Milliseconds())
	accountRateMultiplier := account.BillingRateMultiplier()
	requestID := resolveUsageBillingRequestID(ctx, result.RequestID)
	if result.SeedanceTaskStatus == "succeeded" && strings.HasPrefix(result.ResponseID, "seedance:") {
		requestID = StableGrokVideoBillingRequestID(result.ResponseID)
	}

	// 确定 RequestedModel（渠道映射前的原始模型）
	requestedModel := result.Model
	if input.OriginalModel != "" {
		requestedModel = input.OriginalModel
	}
	sentModel := upstreamSentModel(result.Model, result.UpstreamModel)
	if result.UpstreamResponseModelConflict {
		logger.L().Warn("upstream_response_model_conflict",
			zap.String("platform", account.Platform),
			zap.Int64("account_id", account.ID),
			zap.String("request_id", requestID),
			zap.String("sent_model", sentModel),
			zap.String("selected_response_model", strings.TrimSpace(result.UpstreamResponseModel)),
		)
	}

	usageLog := &UsageLog{
		ReasoningTokens:          result.Usage.ReasoningTokens,
		UserID:                   user.ID,
		APIKeyID:                 apiKey.ID,
		AccountID:                account.ID,
		RequestID:                requestID,
		UpstreamRequestID:        usageUpstreamRequestIDPtr(account, result.UpstreamHeaders, result.OpenAIWSMode),
		Model:                    result.Model,
		RequestedModel:           requestedModel,
		UpstreamModel:            optionalUsageUpstreamModel(result.UpstreamModel, result.Model, requestedModel),
		UpstreamResponseModel:    optionalTrimmedStringPtr(result.UpstreamResponseModel),
		UpstreamModelMismatch:    upstreamModelMismatch(sentModel, result.UpstreamResponseModel),
		ServiceTier:              billingServiceTier,
		ReasoningEffort:          result.ReasoningEffort,
		RequestedReasoningEffort: coalesceRequestedReasoningEffort(result.RequestedReasoningEffort, result.ReasoningEffort),
		NativeCompactionV2:       input.NativeCompactionV2,
		InboundEndpoint:          optionalTrimmedStringPtr(input.InboundEndpoint),
		UpstreamEndpoint:         optionalTrimmedStringPtr(input.UpstreamEndpoint),
		InputTokens:              tokens.InputTokens,
		OutputTokens:             result.Usage.OutputTokens,
		CacheCreationTokens:      tokens.CacheCreationTokens,
		CacheCreation5mTokens:    result.Usage.CacheCreation5mTokens,
		CacheCreation1hTokens:    result.Usage.CacheCreation1hTokens,
		CacheCreation30mTokens:   result.Usage.CacheCreation30mInputTokens,
		CacheCreation12hTokens:   result.Usage.CacheCreation12hInputTokens,
		CacheReadTokens:          result.Usage.CacheReadInputTokens,
		ImageInputTokens:         result.Usage.ImageInputTokens,
		ImageOutputTokens:        result.Usage.ImageOutputTokens,
		ImageCount:               result.ImageCount,
		ImageSize:                optionalTrimmedStringPtr(result.ImageSize),
		ImageInputSize:           optionalTrimmedStringPtr(result.ImageInputSize),
		ImageOutputSize:          optionalTrimmedStringPtr(result.ImageOutputSize),
		ImageSizeSource:          optionalTrimmedStringPtr(result.ImageSizeSource),
		ImageSizeBreakdown:       result.ImageSizeBreakdown,
	}
	addOpenAIImagesSVGUsageToLog(usageLog, result)
	if isVideoUsage {
		usageLog.VideoCount = result.VideoCount
		usageLog.VideoResolution = optionalTrimmedStringPtr(NormalizeVideoBillingResolutionOrDefault(result.VideoResolution))
		videoDurationSeconds := NormalizeVideoBillingDurationSecondsOrDefault(result.VideoDurationSeconds)
		usageLog.VideoDurationSeconds = &videoDurationSeconds
	}
	if cost != nil {
		usageLog.InputCost = cost.InputCost
		usageLog.ImageInputCost = cost.ImageInputCost
		usageLog.OutputCost = cost.OutputCost
		usageLog.ImageOutputCost = cost.ImageOutputCost
		usageLog.CacheCreationCost = cost.CacheCreationCost
		usageLog.CacheReadCost = cost.CacheReadCost
		usageLog.TotalCost = cost.TotalCost
		usageLog.ActualCost = cost.ActualCost
		usageLog.LongContextBillingApplied = cost.LongContextBillingApplied
	}
	if isVideoUsage && (cost == nil || cost.BillingMode != string(BillingModeToken)) {
		usageLog.RateMultiplier = videoMultiplier
	} else if result.ImageCount > 0 && (cost == nil || cost.BillingMode != string(BillingModeToken)) {
		usageLog.RateMultiplier = imageMultiplier
	} else if !isVideoUsage && result.ImageCount > 0 && cost != nil && cost.BillingMode == string(BillingModeToken) {
		if tokenImageMultiplier := tokenImageRateMultiplier(apiKey, imageMultiplier); tokenImageMultiplier != nil {
			usageLog.RateMultiplier = *tokenImageMultiplier
		} else {
			usageLog.RateMultiplier = multiplier
		}
	} else {
		usageLog.RateMultiplier = multiplier
	}
	usageLog.AccountRateMultiplier = &accountRateMultiplier
	usageLog.BillingType = billingType
	usageLog.Stream = result.Stream
	if input.CyberBlocked {
		usageLog.RequestType = RequestTypeCyberBlocked
	}
	usageLog.OpenAIWSMode = result.OpenAIWSMode
	usageLog.DurationMs = &durationMs
	usageLog.FirstTokenMs = usageFirstTokenMs(result.FirstTokenMs, result.ImageCount)
	usageLog.OpenAITiming = result.OpenAITiming
	usageLog.CreatedAt = time.Now()
	// 设置渠道信息
	usageLog.ChannelID = optionalInt64Ptr(input.ChannelID)
	usageLog.ModelMappingChain = optionalTrimmedStringPtr(input.ModelMappingChain)
	// 设置计费模式
	if cost != nil && cost.BillingMode != "" {
		billingMode := cost.BillingMode
		usageLog.BillingMode = &billingMode
	} else if isVideoUsage {
		billingMode := string(BillingModeVideo)
		usageLog.BillingMode = &billingMode
	} else if result.ImageCount > 0 {
		billingMode := string(BillingModeImage)
		usageLog.BillingMode = &billingMode
	} else {
		billingMode := string(BillingModeToken)
		usageLog.BillingMode = &billingMode
	}
	// Keep the usage log independent of the request and its full result.
	if userAgent := input.UserAgent; userAgent != "" {
		usageLog.UserAgent = &userAgent
	}
	if ipAddress := input.IPAddress; ipAddress != "" {
		usageLog.IPAddress = &ipAddress
	}

	// 添加 SessionID（客户端显式会话标识；缺失/无效时保持 nil）
	usageLog.SessionID = optionalTrimmedStringPtr(input.SessionID)

	if apiKey.GroupID != nil {
		usageLog.GroupID = apiKey.GroupID
	}
	if subscription != nil {
		usageLog.SubscriptionID = &subscription.ID
	}

	// 计算账号统计定价费用（使用最终上游模型匹配自定义规则）
	if apiKey.GroupID != nil {
		applyAccountStatsCostWithTurns(ctx, result.TurnUsages, usageLog, s.channelService, s.billingService,
			account.ID, *apiKey.GroupID, result.UpstreamModel, result.Model,
			tokens, cost.TotalCost, pricingAt, longContextBillingEnabled && !modelLongContextExempt,
		)
	}

	keyRateLimitOnly := input.seedanceHold == nil && simpleModeKeyRateLimitOnly(s.cfg, apiKey)
	if input.seedanceHold == nil && s.cfg != nil && s.cfg.RunMode == config.RunModeSimple && !keyRateLimitOnly {
		writeUsageLogBestEffort(ctx, s.usageLogRepo, usageLog, "service.openai_gateway")
		logger.LegacyPrintf("service.openai_gateway", "[SIMPLE MODE] Usage recorded (not billed): user=%d, tokens=%d", usageLog.UserID, usageLog.TotalTokens())
		s.deferredService.ScheduleLastUsedUpdate(account.ID)
		return nil
	}

	params := &postUsageBillingParams{
		Cost:                       cost,
		AccountStatsCost:           usageLog.AccountStatsCost,
		User:                       user,
		APIKey:                     apiKey,
		Account:                    account,
		Subscription:               subscription,
		RequestPayloadHash:         resolveUsageBillingPayloadFingerprint(ctx, input.RequestPayloadHash),
		IsSubscriptionBill:         isSubscriptionBilling && !keyRateLimitOnly,
		SimpleModeKeyRateLimitOnly: keyRateLimitOnly,
		AccountRateMultiplier:      accountRateMultiplier,
		APIKeyService:              input.APIKeyService,
		Platform:                   quotaPlatform,
	}
	if input.seedanceHold != nil {
		return s.captureSeedanceUsage(ctx, input.seedanceHold, usageLog, params)
	}
	_, billingErr := applyUsageBilling(ctx, requestID, usageLog, params, s.billingDeps(), s.usageBillingRepo)

	if billingErr != nil {
		usageLog.ActualCost = 0
		writeUsageLogBestEffort(ctx, s.usageLogRepo, usageLog, "service.openai_gateway")
		return billingErr
	}
	writeUsageLogBestEffort(ctx, s.usageLogRepo, usageLog, "service.openai_gateway")

	return nil
}

type openAIRecordUsageCostResolution struct {
	Cost         *CostBreakdown
	BillingModel string
	Pricing      *ResolvedPricing
}

func (s *OpenAIGatewayService) calculateOpenAIRecordUsageCostWithResolution(
	ctx context.Context,
	result *OpenAIForwardResult,
	apiKey *APIKey,
	billingModels []string,
	multiplier float64,
	imageMultiplier float64,
	videoMultiplier float64,
	webSearchMultiplier float64,
	pricingAt time.Time,
	tokens UsageTokens,
	serviceTier string,
	longContextBillingEnabled bool,
	modelLongContextExempt bool,
) (openAIRecordUsageCostResolution, error) {
	billingModel := firstUsageBillingModel(billingModels)
	if result != nil && result.GrokStandaloneSearch {
		return openAIRecordUsageCostResolution{
			Cost:         s.billingService.CalculateSearchCost(1, groupSearchPricePer1kFromAPIKey(apiKey), webSearchMultiplier),
			BillingModel: billingModel,
		}, nil
	}
	if result != nil && result.WebSearchCalls > 0 {
		// Codex alpha/search 网页搜索按次计费：上游不返回 usage/token 字段，单价只取
		// 分组覆盖价（nil 时默认 0.01 = 官方 $10/1000 次），不参与渠道级模型定价。
		// 倍率与 image/video 按次口径一致：使用不含高峰因子的基础倍率
		//（用户专属 > 分组 rate_multiplier > 系统默认），与分组表单的价格预览承诺一致。
		return openAIRecordUsageCostResolution{
			Cost:         s.billingService.CalculateWebSearchCost(result.WebSearchCalls, webSearchPricePerCallFromAPIKey(apiKey), webSearchMultiplier),
			BillingModel: billingModel,
		}, nil
	}
	if isVideoUsageResult(result) {
		if resolved := s.resolveOpenAIChannelPricing(ctx, billingModel, apiKey); resolved == nil || resolved.Mode != BillingModeToken {
			cost, err := s.calculateOpenAIVideoCost(ctx, billingModel, apiKey, result, videoMultiplier)
			if err != nil {
				return openAIRecordUsageCostResolution{}, fmt.Errorf("calculate video cost for model %s: %w", billingModel, err)
			}
			return openAIRecordUsageCostResolution{
				Cost:         cost,
				BillingModel: billingModel,
			}, nil
		}
	}
	if result != nil && result.AudioUsage != nil {
		if resolved := s.resolveOpenAIChannelPricing(ctx, billingModel, apiKey); resolved != nil && resolved.Mode == BillingModePerRequest && apiKey != nil && apiKey.Group != nil {
			gid := apiKey.Group.ID
			cost, err := s.billingService.CalculateCostUnified(CostInput{
				Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
				UsageUnits: result.AudioUsage.DurationOrUnits, SizeTier: result.AudioUsage.Mode,
				RateMultiplier: webSearchMultiplier, Resolver: s.resolver, Resolved: resolved,
				ReasoningEffort: optionalStringValue(result.ReasoningEffort),
			})
			if err != nil {
				return openAIRecordUsageCostResolution{}, fmt.Errorf("calculate audio cost for model %s: %w", billingModel, err)
			}
			return openAIRecordUsageCostResolution{Cost: cost, BillingModel: billingModel, Pricing: resolved}, nil
		}
		return openAIRecordUsageCostResolution{
			Cost:         s.billingService.CalculateAudioCost(result.AudioUsage.Mode, result.AudioUsage.DurationOrUnits, groupAudioPriceConfigFromAPIKey(apiKey), webSearchMultiplier),
			BillingModel: billingModel,
		}, nil
	}
	if result != nil && result.ImageCount > 0 {
		// 渠道定价为 token 计费时走 token 路径，否则走图片计费
		if resolved := s.resolveOpenAIChannelPricing(ctx, billingModel, apiKey); imageCountBillingApplies(apiKey, result.ImageEndpoint) || resolved == nil || resolved.Mode != BillingModeToken {
			cost, err := s.calculateOpenAIImageCost(ctx, billingModel, apiKey, result, imageMultiplier)
			if err != nil {
				return openAIRecordUsageCostResolution{}, fmt.Errorf("calculate image cost for model %s: %w", billingModel, err)
			}
			return openAIRecordUsageCostResolution{
				Cost:         cost,
				BillingModel: billingModel,
			}, nil
		}
	}
	if (len(billingModels) == 0 || billingModel == "") && (result == nil || result.SearchCount <= 0) {
		return openAIRecordUsageCostResolution{}, fmt.Errorf("%w: openai usage billing model is empty", ErrModelPricingUnavailable)
	}
	var lastErr error
	var tokenCost *CostBreakdown
	var tokenPricing *ResolvedPricing
	tokenBillingModel := ""
	var tokenImageMultiplier *float64
	reasoningEffort := ""
	if result != nil {
		reasoningEffort = optionalStringValue(result.ReasoningEffort)
	}
	if result != nil && result.ImageCount > 0 && !isVideoUsageResult(result) {
		tokenImageMultiplier = tokenImageRateMultiplier(apiKey, imageMultiplier)
	}
	for _, candidate := range billingModels {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		cost, resolved, err := s.calculateResultTokenCost(
			ctx, result,
			apiKey,
			candidate,
			multiplier,
			pricingAt,
			tokenImageMultiplier,
			tokens,
			serviceTier,
			reasoningEffort,
			longContextBillingEnabled,
			modelLongContextExempt,
			nil,
		)
		if err == nil {
			tokenCost = cost
			tokenPricing = resolved
			tokenBillingModel = candidate
			break
		}
		lastErr = err
	}

	// W backend/internal/service/openai_gateway_usage.go:671-713: search calls are additive, but cannot replace a failed token price.
	var searchCost *CostBreakdown
	if result != nil && result.SearchCount > 0 {
		price := groupSearchPricePer1kFromAPIKey(apiKey)
		if price != nil && *price == 0 {
			logger.L().Info("openai_usage.search_price_per_1k_explicit_free",
				zap.Int("search_count", result.SearchCount),
				zap.String("model", billingModel),
				zap.Int64("api_key_id", apiKey.ID),
				zap.Any("group_id", apiKey.GroupID),
			)
		}
		searchCost = s.billingService.CalculateSearchCost(result.SearchCount, price, webSearchMultiplier)
	}
	tokenBillingAttempted := len(billingModels) > 0 && billingModel != ""
	if tokenCost == nil {
		if tokenBillingAttempted {
			if lastErr == nil {
				lastErr = fmt.Errorf("%w: no non-empty billing model candidates", ErrModelPricingUnavailable)
			}
			return openAIRecordUsageCostResolution{}, fmt.Errorf("calculate OpenAI usage cost failed for billing models %s: %w", strings.Join(billingModels, ","), lastErr)
		}
		// Search-only requests without a billable model may still charge the search calls.
		if searchCost != nil {
			return openAIRecordUsageCostResolution{Cost: searchCost, BillingModel: billingModel}, nil
		}
		if lastErr == nil {
			lastErr = fmt.Errorf("%w: openai usage billing model is empty", ErrModelPricingUnavailable)
		}
		return openAIRecordUsageCostResolution{}, fmt.Errorf("calculate OpenAI usage cost failed for billing models %s: %w", strings.Join(billingModels, ","), lastErr)
	}
	if searchCost != nil && (searchCost.TotalCost > 0 || searchCost.ActualCost > 0) {
		tokenCost.TotalCost += searchCost.TotalCost
		tokenCost.ActualCost += searchCost.ActualCost
	}
	return openAIRecordUsageCostResolution{
		Cost:         tokenCost,
		BillingModel: tokenBillingModel,
		Pricing:      tokenPricing,
	}, nil
}
