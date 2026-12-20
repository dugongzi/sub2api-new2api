package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/timezone"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
)

// APIKeyRateLimitCacheData holds rate limit usage data cached in Redis.
type APIKeyRateLimitCacheData struct {
	Usage5h  float64 `json:"usage_5h"`
	Usage1d  float64 `json:"usage_1d"`
	Usage7d  float64 `json:"usage_7d"`
	Window5h int64   `json:"window_5h"` // unix timestamp, 0 = not started
	Window1d int64   `json:"window_1d"`
	Window7d int64   `json:"window_7d"`
}

// UserPlatformQuotaKey 标识一个 user×platform，用于脏集出入与批量读。
type UserPlatformQuotaKey struct {
	UserID   int64
	Platform string
}

// UserPlatformQuotaCacheEntry Redis hash 反序列化结果。
//
// SchemaVersion 用于向后兼容：
//   - 0（旧 entry，无 SchemaVersion 字段）→ 视为 cache MISS，强制 refresh
//   - 1（当前版本）→ 包含 limits 和 window_start，可免 DB 查询
//
// limit 字段为 nil 表示"无限额"（DB 中对应列为 NULL）。
const UserPlatformQuotaCacheSchemaV1 = int64(1)

type UserPlatformQuotaCacheEntry struct {
	DailyUsageUSD   float64
	WeeklyUsageUSD  float64
	MonthlyUsageUSD float64
	Version         int64
	SchemaVersion   int64

	// 以下字段仅在 SchemaVersion >= 1 时有效
	DailyLimitUSD   *float64
	WeeklyLimitUSD  *float64
	MonthlyLimitUSD *float64

	DailyWindowStart   *time.Time
	WeeklyWindowStart  *time.Time
	MonthlyWindowStart *time.Time
}

// BillingCache defines cache operations for billing service
type BillingCache interface {
	// Balance operations
	GetUserBalance(ctx context.Context, userID int64) (float64, error)
	SetUserBalance(ctx context.Context, userID int64, balance float64) error
	DeductUserBalance(ctx context.Context, userID int64, amount float64) error
	InvalidateUserBalance(ctx context.Context, userID int64) error

	// Subscription operations
	GetSubscriptionCache(ctx context.Context, userID, groupID int64) (*SubscriptionCacheData, error)
	SetSubscriptionCache(ctx context.Context, userID, groupID int64, data *SubscriptionCacheData) error
	UpdateSubscriptionUsage(ctx context.Context, userID, groupID int64, cost float64) error
	InvalidateSubscriptionCache(ctx context.Context, userID, groupID int64) error

	// API Key rate limit operations
	GetAPIKeyRateLimit(ctx context.Context, keyID int64) (*APIKeyRateLimitCacheData, error)
	SetAPIKeyRateLimit(ctx context.Context, keyID int64, data *APIKeyRateLimitCacheData) error
	UpdateAPIKeyRateLimitUsage(ctx context.Context, keyID int64, cost float64) error
	InvalidateAPIKeyRateLimit(ctx context.Context, keyID int64) error

	// user × platform quota 缓存
	GetUserPlatformQuotaCache(ctx context.Context, userID int64, platform string) (*UserPlatformQuotaCacheEntry, bool, error)
	SetUserPlatformQuotaCache(ctx context.Context, userID int64, platform string, entry *UserPlatformQuotaCacheEntry, ttl time.Duration) error
	DeleteUserPlatformQuotaCache(ctx context.Context, userID int64, platform string) error
	// IncrUserPlatformQuotaUsageCache 在缓存命中时累加用量；缓存未命中（key 不存在）静默返回 nil。
	// markDirty=true 时将该 key 的 member 写入 Redis 脏集，供 flusher 批量回写 DB。
	IncrUserPlatformQuotaUsageCache(ctx context.Context, userID int64, platform string, cost float64, ttl time.Duration, markDirty bool) error

	// 脏集读写，供 flusher 使用。
	PopDirtyUserPlatformQuotaKeys(ctx context.Context, n int) ([]UserPlatformQuotaKey, error)
	ReaddDirtyUserPlatformQuotaKeys(ctx context.Context, keys []UserPlatformQuotaKey) error
	BatchGetUserPlatformQuotaCache(ctx context.Context, keys []UserPlatformQuotaKey) ([]*UserPlatformQuotaCacheEntry, error)
}

// BillingPendingUsageReader exposes Redis-backed charges that have been
// accepted by the shared billing stream but are not persisted to PostgreSQL yet.
// BillingCacheService uses this optional interface on cache-miss paths.
type BillingPendingUsageReader interface {
	GetPendingUserBalanceCost(ctx context.Context, userID int64) (float64, error)
	GetPendingSubscriptionCost(ctx context.Context, userID, groupID int64) (float64, error)
	GetPendingAPIKeyQuotaCost(ctx context.Context, apiKeyID int64) (float64, error)
	GetPendingAPIKeyRateLimitCost(ctx context.Context, apiKeyID int64) (float64, error)
}

// BillingPendingAPIKeyUsageReader exposes a batched view of not-yet-settled
// actual cost for every API key, including keys without a configured quota.
type BillingPendingAPIKeyUsageReader interface {
	GetPendingAPIKeyUsageCosts(ctx context.Context, apiKeyIDs []int64) (map[int64]float64, error)
}

// BillingMutationVersionCache prevents a DB snapshot loaded before a queued
// billing transition from repopulating Redis after that transition completed.
// Implementations compare and write atomically in Redis.
type BillingMutationVersionCache interface {
	GetUserBalanceMutationVersion(ctx context.Context, userID int64) (int64, error)
	SetUserBalanceIfMutationVersion(ctx context.Context, userID int64, balance float64, expectedVersion int64) (bool, error)
	GetSubscriptionMutationVersion(ctx context.Context, userID, groupID int64) (int64, error)
	SetSubscriptionCacheIfMutationVersion(ctx context.Context, userID, groupID int64, data *SubscriptionCacheData, expectedVersion int64) (bool, error)
	GetAPIKeyRateLimitMutationVersion(ctx context.Context, apiKeyID int64) (int64, error)
	SetAPIKeyRateLimitIfMutationVersion(ctx context.Context, apiKeyID int64, data *APIKeyRateLimitCacheData, expectedVersion int64) (bool, error)
}

// ModelPricing 模型价格配置（per-token价格，与LiteLLM格式一致）
type ModelPricing struct {
	priceOverrides                     tokenPriceOverrides
	ReasoningEffortMultipliers         map[string]float64
	ImageCacheReadPricePerToken        float64
	InputPricePerToken                 float64  // 每token输入价格 (USD)
	InputPricePerTokenPriority         float64  // priority service tier 下每token输入价格 (USD)
	ImageInputPricePerToken            float64  // 图片输入 token 价格 (USD)，用于多模态 embedding 等图文不同价场景；为 0 时回退到 InputPricePerToken
	OutputPricePerToken                float64  // 每token输出价格 (USD)
	OutputPricePerTokenPriority        float64  // priority service tier 下每token输出价格 (USD)
	CacheCreationPricePerToken         float64  // 缓存创建每token价格 (USD)
	CacheCreationPricePerTokenPriority float64  // priority service tier 下缓存创建每token价格 (USD)
	CacheCreationPriceExplicit         bool     // 是否由渠道/区间定价显式设定（为 true 时即使 == 0 也不回退）
	CacheReadPricePerToken             float64  // 缓存读取每token价格 (USD)
	CacheReadPricePerTokenPriority     float64  // priority service tier 下缓存读取每token价格 (USD)
	FastMultiplier                     *float64 // 渠道显式 Fast/priority 倍率；nil 时沿用模型目录行为
	FlexMultiplier                     *float64 // 渠道显式 Flex 倍率；nil 时沿用默认行为
	UltrafastMultiplierOverride        *float64 // 上游 W service/billing_service.go:115：渠道显式 Ultra Fast 倍率；nil 时沿用模型默认倍率。偏差：W 模型默认倍率字段为 UltrafastMultiplier，L 沿用既有 UltrafastCostMultiplier
	CacheCreation5mPrice               float64  // 5分钟缓存创建每token价格 (USD)
	CacheCreation1hPrice               float64  // 1小时缓存创建每token价格 (USD)
	CacheCreation12hPricePerToken      *float64 // OpenAI 12h 缓存创建每token价格 (USD)；nil 表示沿用通用价
	SupportsCacheBreakdown             bool     // 是否支持详细的缓存分类
	LongContextInputThreshold          int      // 超过阈值后按整次会话提升输入价格
	LongContextThresholdInclusive      bool     // 阈值是否包含等于边界（xAI >= 200k）
	LongContextInputMultiplier         float64  // 长上下文整次会话输入倍率
	LongContextOutputMultiplier        float64  // 长上下文整次会话输出倍率
	ImageOutputPricePerToken           float64  // 图片输出 token 价格 (USD)
	ImageOutputPriceExplicit           bool     // 是否由渠道定价显式设定（为 true 时即使 == 0 也不回退）
	UltrafastCostMultiplier            float64  // 仅有官方 Ultrafast 价卡的模型使用；基于 Standard 价格
}

const (
	openAIGPT54LongContextInputThreshold   = 272000
	openAIGPT54LongContextInputMultiplier  = 2.0
	openAIGPT54LongContextOutputMultiplier = 1.5
)

func normalizeBillingServiceTier(serviceTier string) string {
	normalized := strings.ToLower(strings.TrimSpace(serviceTier))
	if normalized == "fast" {
		return "priority"
	}
	return normalized
}

func usePriorityServiceTierPricing(serviceTier string, pricing *ModelPricing) bool {
	if pricing == nil || normalizeBillingServiceTier(serviceTier) != "priority" {
		return false
	}
	if pricing.FastMultiplier != nil {
		return false
	}
	return pricing.InputPricePerTokenPriority > 0 || pricing.OutputPricePerTokenPriority > 0 ||
		pricing.CacheCreationPricePerTokenPriority > 0 || pricing.CacheReadPricePerTokenPriority > 0
}

func serviceTierCostMultiplier(serviceTier string) float64 {
	switch normalizeBillingServiceTier(serviceTier) {
	case "priority":
		return 2.0
	case "flex":
		return 0.5
	default:
		return 1.0
	}
}

// configuredServiceTierMultiplier 优先使用渠道显式配置的 Fast/Flex 倍率或官方
// Ultrafast 倍率，未配置时回落到通用档位默认值。
func configuredServiceTierMultiplier(serviceTier string, pricing *ModelPricing) float64 {
	if pricing != nil {
		// 上游 W service/billing_service.go:162-168：渠道显式 Ultra Fast 倍率优先于模型默认倍率。
		if normalizeBillingServiceTier(serviceTier) == "ultrafast" && pricing.UltrafastMultiplierOverride != nil {
			return *pricing.UltrafastMultiplierOverride
		}
		if normalizeBillingServiceTier(serviceTier) == "ultrafast" && pricing.UltrafastCostMultiplier > 0 {
			return pricing.UltrafastCostMultiplier
		}
		switch normalizeBillingServiceTier(serviceTier) {
		case "priority", "fast":
			if pricing.FastMultiplier != nil {
				return *pricing.FastMultiplier
			}
		case "flex":
			if pricing.FlexMultiplier != nil {
				return *pricing.FlexMultiplier
			}
		}
	}
	return serviceTierCostMultiplier(serviceTier)
}

// UsageTokens 使用的token数量
type UsageTokens struct {
	ImageCacheReadTokens   int
	InputTokens            int
	ImageInputTokens       int
	OutputTokens           int
	CacheCreationTokens    int
	CacheReadTokens        int
	CacheCreation5mTokens  int
	CacheCreation1hTokens  int
	CacheCreation30mTokens int
	CacheCreation12hTokens int
	ImageOutputTokens      int
}

// CostBreakdown 费用明细
type CostBreakdown struct {
	InputCost                 float64 // 文本输入费用（不含图片输入，图片输入单独记入 ImageInputCost）
	ImageInputCost            float64 // 图片输入 token 费用（如 gpt-image-2 图片编辑）
	OutputCost                float64
	ImageOutputCost           float64
	CacheCreationCost         float64
	CacheReadCost             float64
	TotalCost                 float64
	ActualCost                float64 // 应用倍率后的实际费用
	BillingMode               string  // 计费模式（"token"/"per_request"/"image"），由 CalculateCostUnified 填充
	LongContextBillingApplied bool
}

func applyCostBreakdownMultiplier(cost *CostBreakdown, multiplier float64) {
	if cost == nil || multiplier == 1 {
		return
	}
	cost.InputCost *= multiplier
	cost.ImageInputCost *= multiplier
	cost.OutputCost *= multiplier
	cost.ImageOutputCost *= multiplier
	cost.CacheCreationCost *= multiplier
	cost.CacheReadCost *= multiplier
	cost.TotalCost *= multiplier
	cost.ActualCost *= multiplier
}

func reasoningEffortBillingMultiplier(effort string, multipliers map[string]float64) float64 {
	effort = strings.ToLower(strings.TrimSpace(effort))
	if effort != "none" {
		effort = NormalizeMaxReasoningEffort(effort)
	}
	if effort == "" {
		return 1
	}
	multiplier := multipliers[effort]
	if multiplier <= 0 || math.IsNaN(multiplier) || math.IsInf(multiplier, 0) {
		return 1
	}
	return multiplier
}

func resolvedChannelTimeMultiplier(resolved *ResolvedPricing, at time.Time) float64 {
	if resolved == nil || resolved.Source != PricingSourceChannel || resolved.channelPricing == nil {
		return 1
	}
	return resolved.channelPricing.TimePricing.MultiplierAt(at)
}

// ErrModelPricingUnavailable indicates that none of the configured pricing
// sources can price the requested model.
var ErrModelPricingUnavailable = errors.New("pricing not found")

const (
	deepseekFlashOffPeakInputPrice  = 1.5e-7
	deepseekFlashOffPeakOutputPrice = 6.0e-7
	deepseekFlashOffPeakCacheRead   = 3e-9
	deepseekProOffPeakInputPrice    = 6.6e-7
	deepseekProOffPeakOutputPrice   = 1.98e-6
	deepseekProOffPeakCacheRead     = 2.2e-8
)

func isDeepSeekModel(model string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(model)), "deepseek-")
}

func isDeepSeekProModel(model string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(model)), "deepseek-v4-pro")
}

var deepseekBeijingZone = time.FixedZone("Asia/Shanghai", 8*60*60)

func (s *BillingService) deepseekPeakMultiplier(now time.Time) float64 {
	if s != nil && s.cfg != nil && len(s.cfg.Pricing.DeepSeekOffPeakDates) > 0 {
		day := now.In(deepseekBeijingZone).Format(time.DateOnly)
		for _, date := range s.cfg.Pricing.DeepSeekOffPeakDates {
			if strings.TrimSpace(date) == day {
				return 1
			}
		}
	}
	return deepseekPeakMultiplierAt(now)
}

func deepseekPeakMultiplierAt(now time.Time) float64 {
	beijing := now.In(deepseekBeijingZone)
	switch beijing.Weekday() {
	case time.Saturday, time.Sunday:
		return 1
	}
	switch hour := now.UTC().Hour(); {
	case hour >= 1 && hour < 4, hour >= 6 && hour < 10:
		return 2
	default:
		return 1
	}
}

// BillingService 计费服务
type BillingService struct {
	cnyPricingEnabled func() bool
	cfg               *config.Config
	pricingService    *PricingService
	fallbackPrices    map[string]*ModelPricing // 硬编码回退价格

	// fallbackWarnSeen 记录已打过 fallback 警告日志的(已小写化)模型名,
	// 让 "[Billing] Using fallback pricing" 每个模型每进程最多打一条,
	// 避免热路径上每请求刷屏(issue #3394)。零值即可用,无需在构造函数初始化。
	fallbackWarnSeen sync.Map
}

// NewBillingService 创建计费服务实例
func NewBillingService(cfg *config.Config, pricingService *PricingService) *BillingService {
	s := &BillingService{
		cfg:            cfg,
		pricingService: pricingService,
		fallbackPrices: make(map[string]*ModelPricing),
	}

	// 初始化硬编码回退价格（当动态价格不可用时使用）
	s.initFallbackPricing()

	return s
}

// initFallbackPricing 初始化硬编码回退价格（当动态价格不可用时使用）
// 价格单位：USD per token（与LiteLLM格式一致）
func (s *BillingService) initFallbackPricing() {
	s.initQwen3InputFallbackPricing()
	s.initGeminiArgonFallbackPricing()
	s.initGrok47FastFallbackPricing()
	// Claude 4.5 Opus
	s.fallbackPrices["claude-opus-4.5"] = &ModelPricing{
		InputPricePerToken:         5e-6,    // $5 per MTok
		OutputPricePerToken:        25e-6,   // $25 per MTok
		CacheCreationPricePerToken: 6.25e-6, // $6.25 per MTok
		CacheReadPricePerToken:     0.5e-6,  // $0.50 per MTok
		SupportsCacheBreakdown:     false,
	}

	// Claude 4 Sonnet
	s.fallbackPrices["claude-sonnet-4"] = &ModelPricing{
		InputPricePerToken:         3e-6,    // $3 per MTok
		OutputPricePerToken:        15e-6,   // $15 per MTok
		CacheCreationPricePerToken: 3.75e-6, // $3.75 per MTok
		CacheReadPricePerToken:     0.3e-6,  // $0.30 per MTok
		SupportsCacheBreakdown:     false,
	}

	// Claude 3.5 Sonnet
	s.fallbackPrices["claude-3-5-sonnet"] = &ModelPricing{
		InputPricePerToken:         3e-6,    // $3 per MTok
		OutputPricePerToken:        15e-6,   // $15 per MTok
		CacheCreationPricePerToken: 3.75e-6, // $3.75 per MTok
		CacheReadPricePerToken:     0.3e-6,  // $0.30 per MTok
		SupportsCacheBreakdown:     false,
	}

	// Claude 3.5 Haiku
	s.fallbackPrices["claude-3-5-haiku"] = &ModelPricing{
		InputPricePerToken:         1e-6,    // $1 per MTok
		OutputPricePerToken:        5e-6,    // $5 per MTok
		CacheCreationPricePerToken: 1.25e-6, // $1.25 per MTok
		CacheReadPricePerToken:     0.1e-6,  // $0.10 per MTok
		SupportsCacheBreakdown:     false,
	}

	// Claude 3 Opus
	s.fallbackPrices["claude-3-opus"] = &ModelPricing{
		InputPricePerToken:         15e-6,    // $15 per MTok
		OutputPricePerToken:        75e-6,    // $75 per MTok
		CacheCreationPricePerToken: 18.75e-6, // $18.75 per MTok
		CacheReadPricePerToken:     1.5e-6,   // $1.50 per MTok
		SupportsCacheBreakdown:     false,
	}

	// Claude 3 Haiku
	s.fallbackPrices["claude-3-haiku"] = &ModelPricing{
		InputPricePerToken:         0.25e-6, // $0.25 per MTok
		OutputPricePerToken:        1.25e-6, // $1.25 per MTok
		CacheCreationPricePerToken: 0.3e-6,  // $0.30 per MTok
		CacheReadPricePerToken:     0.03e-6, // $0.03 per MTok
		SupportsCacheBreakdown:     false,
	}

	// Claude 4.6 Opus (与4.5同价)
	s.fallbackPrices["claude-opus-4.6"] = s.fallbackPrices["claude-opus-4.5"]

	// Claude 4.7 Opus (暂与4.6同价，待官方定价更新)
	s.fallbackPrices["claude-opus-4.7"] = s.fallbackPrices["claude-opus-4.6"]

	// Claude 4.8 Opus / Claude Opus 5（官方同价：$5 输入 / $25 输出 per MTok）。
	// 缺少这两条时 getFallbackPricing 会掉到 claude-3-opus（$15/$75），造成 3 倍超收。
	s.fallbackPrices["claude-opus-4.8"] = s.fallbackPrices["claude-opus-4.7"]
	s.fallbackPrices["claude-opus-5"] = s.fallbackPrices["claude-opus-4.8"]

	s.initClaude5FallbackPricing()
	s.fallbackPrices["gemini-3.5-flash-lite"] = &ModelPricing{
		InputPricePerToken:     0.3e-6,
		OutputPricePerToken:    2.5e-6,
		CacheReadPricePerToken: 0.03e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["gpt-6-cyber"] = &ModelPricing{
		InputPricePerToken:                 20e-6,
		InputPricePerTokenPriority:         40e-6,
		OutputPricePerToken:                100e-6,
		OutputPricePerTokenPriority:        200e-6,
		CacheCreationPricePerToken:         25e-6,
		CacheCreationPricePerTokenPriority: 50e-6,
		CacheReadPricePerToken:             2e-6,
		CacheReadPricePerTokenPriority:     4e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	s.fallbackPrices["gpt-6-rosalind"] = &ModelPricing{
		InputPricePerToken:                 10e-6,
		InputPricePerTokenPriority:         20e-6,
		OutputPricePerToken:                50e-6,
		OutputPricePerTokenPriority:        100e-6,
		CacheCreationPricePerToken:         12.5e-6,
		CacheCreationPricePerTokenPriority: 25e-6,
		CacheReadPricePerToken:             1e-6,
		CacheReadPricePerTokenPriority:     2e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	s.initClaude55FallbackPricing()
	s.initClaude52FallbackPricing()

	// Gemini 3.1 Pro
	s.fallbackPrices["gemini-3.1-pro"] = &ModelPricing{
		InputPricePerToken:         2e-6,   // $2 per MTok
		OutputPricePerToken:        12e-6,  // $12 per MTok
		CacheCreationPricePerToken: 2e-6,   // $2 per MTok
		CacheReadPricePerToken:     0.2e-6, // $0.20 per MTok
		SupportsCacheBreakdown:     false,
	}

	// Gemini 3.6 Flash (Google AI pricing: $1.50 input / $7.50 output /
	// $0.15 cached input per MTok). Antigravity's -high/-low/-medium/-tiered
	// aliases are matched below so unavailable remote pricing never records
	// token-bearing requests at $0.
	s.fallbackPrices["gemini-3.6-flash"] = &ModelPricing{
		InputPricePerToken:     1.5e-6,
		OutputPricePerToken:    7.5e-6,
		CacheReadPricePerToken: 0.15e-6,
		SupportsCacheBreakdown: false,
	}

	// Gemini 3.7 Flash non-promotional rates ($1.50/$7.50/$0.15 per MTok).
	s.fallbackPrices["gemini-3.7-flash"] = &ModelPricing{
		InputPricePerToken: 1.5e-6, OutputPricePerToken: 7.5e-6,
		CacheReadPricePerToken: 0.15e-6, SupportsCacheBreakdown: false,
	}

	// Gemini 3.8 Flash non-promotional rates ($1.50/$7.50/$0.15 per MTok).
	s.fallbackPrices["gemini-3.8-flash"] = &ModelPricing{
		InputPricePerToken: 1.5e-6, OutputPricePerToken: 7.5e-6,
		CacheReadPricePerToken: 0.15e-6, SupportsCacheBreakdown: false,
	}

	// OpenAI GPT-5.4（业务指定价格）
	s.fallbackPrices["gpt-5.4"] = &ModelPricing{
		InputPricePerToken:             2.5e-6,  // $2.5 per MTok
		InputPricePerTokenPriority:     5e-6,    // $5 per MTok
		OutputPricePerToken:            15e-6,   // $15 per MTok
		OutputPricePerTokenPriority:    30e-6,   // $30 per MTok
		CacheCreationPricePerToken:     2.5e-6,  // $2.5 per MTok
		CacheReadPricePerToken:         0.25e-6, // $0.25 per MTok
		CacheReadPricePerTokenPriority: 0.5e-6,  // $0.5 per MTok
		SupportsCacheBreakdown:         false,
		LongContextInputThreshold:      openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:     openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:    openAIGPT54LongContextOutputMultiplier,
	}
	// GPT-5.5 / GPT-5.5 Pro 暂无独立定价，回退到 GPT-5.4。
	s.fallbackPrices["gpt-5.5"] = s.fallbackPrices["gpt-5.4"]
	s.fallbackPrices["gpt-5.5-pro"] = s.fallbackPrices["gpt-5.4"]

	// OpenAI GPT-6 Astra 官方价格（USD/token）。Fast 为 Standard 的 2 倍，
	// Flex 为 Standard 的 0.5 倍；超过 272K 输入后整次请求输入/缓存 2 倍、输出 1.5 倍。
	s.fallbackPrices["gpt-6-astra"] = &ModelPricing{
		InputPricePerToken:                 10e-6,
		InputPricePerTokenPriority:         20e-6,
		OutputPricePerToken:                50e-6,
		OutputPricePerTokenPriority:        100e-6,
		CacheCreationPricePerToken:         12.5e-6,
		CacheCreationPricePerTokenPriority: 25e-6,
		CacheReadPricePerToken:             1e-6,
		CacheReadPricePerTokenPriority:     2e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	// GPT-6.3 Astra shares the static token rates of 6.2 Astra ($8/$40 per 1M).
	// Request-specific tier policies are applied to a copy after resolving the model.
	s.fallbackPrices["gpt-6.3-astra"] = &ModelPricing{
		InputPricePerToken: 8e-6, InputPricePerTokenPriority: 16e-6,
		OutputPricePerToken: 40e-6, OutputPricePerTokenPriority: 80e-6,
		CacheReadPricePerToken: 0.4e-6, CacheReadPricePerTokenPriority: 0.8e-6,
		CacheCreationPricePerToken: 10e-6, CacheCreationPricePerTokenPriority: 20e-6,
		LongContextInputThreshold:   openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:  openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier: openAIGPT54LongContextOutputMultiplier,
	}
	s.fallbackPrices["gpt-6.1-sol"] = &ModelPricing{
		InputPricePerToken:                 2e-6,
		InputPricePerTokenPriority:         4e-6,
		OutputPricePerToken:                10e-6,
		OutputPricePerTokenPriority:        20e-6,
		CacheCreationPricePerToken:         2.5e-6,
		CacheCreationPricePerTokenPriority: 5e-6,
		CacheReadPricePerToken:             0.1e-6,
		CacheReadPricePerTokenPriority:     0.2e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	s.fallbackPrices["gpt-6.1-terra"] = &ModelPricing{
		InputPricePerToken:                 1e-6,
		InputPricePerTokenPriority:         2e-6,
		OutputPricePerToken:                5e-6,
		OutputPricePerTokenPriority:        10e-6,
		CacheCreationPricePerToken:         1.25e-6,
		CacheCreationPricePerTokenPriority: 2.5e-6,
		CacheReadPricePerToken:             0.05e-6,
		CacheReadPricePerTokenPriority:     0.1e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	s.fallbackPrices["gpt-6-sol"] = &ModelPricing{
		InputPricePerToken:                 2e-6,
		InputPricePerTokenPriority:         4e-6,
		OutputPricePerToken:                10e-6,
		OutputPricePerTokenPriority:        20e-6,
		CacheCreationPricePerToken:         2.5e-6,
		CacheCreationPricePerTokenPriority: 5e-6,
		CacheReadPricePerToken:             0.2e-6,
		CacheReadPricePerTokenPriority:     0.4e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	s.fallbackPrices["gpt-6-luna"] = &ModelPricing{
		InputPricePerToken:                 0.1e-6,
		InputPricePerTokenPriority:         0.2e-6,
		OutputPricePerToken:                0.5e-6,
		OutputPricePerTokenPriority:        1e-6,
		CacheCreationPricePerToken:         0.125e-6,
		CacheCreationPricePerTokenPriority: 0.25e-6,
		CacheReadPricePerToken:             0.01e-6,
		CacheReadPricePerTokenPriority:     0.02e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}

	// OpenAI GPT-5.6 官方价格（USD/token）。缓存写入为输入价的 1.25 倍。
	// Sol 标准价（每百万 token）为输入 5、输出 30、缓存读取 0.50、缓存写入 6.25。
	s.fallbackPrices["gpt-5.6-sol"] = &ModelPricing{
		InputPricePerToken:                 5e-6,
		InputPricePerTokenPriority:         10e-6,
		OutputPricePerToken:                30e-6,
		OutputPricePerTokenPriority:        60e-6,
		CacheCreationPricePerToken:         6.25e-6,
		CacheCreationPricePerTokenPriority: 12.5e-6,
		CacheReadPricePerToken:             0.5e-6,
		CacheReadPricePerTokenPriority:     1e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	s.fallbackPrices["gpt-5.6-terra"] = &ModelPricing{
		InputPricePerToken:                 2e-6,
		InputPricePerTokenPriority:         4e-6,
		OutputPricePerToken:                12e-6,
		OutputPricePerTokenPriority:        24e-6,
		CacheCreationPricePerToken:         2.5e-6,
		CacheCreationPricePerTokenPriority: 5e-6,
		CacheReadPricePerToken:             0.2e-6,
		CacheReadPricePerTokenPriority:     0.4e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}
	s.fallbackPrices["gpt-5.6-luna"] = &ModelPricing{
		InputPricePerToken:                 0.2e-6,
		InputPricePerTokenPriority:         0.4e-6,
		OutputPricePerToken:                1.2e-6,
		OutputPricePerTokenPriority:        2.4e-6,
		CacheCreationPricePerToken:         0.25e-6,
		CacheCreationPricePerTokenPriority: 0.5e-6,
		CacheReadPricePerToken:             0.02e-6,
		CacheReadPricePerTokenPriority:     0.04e-6,
		LongContextInputThreshold:          openAIGPT54LongContextInputThreshold,
		LongContextInputMultiplier:         openAIGPT54LongContextInputMultiplier,
		LongContextOutputMultiplier:        openAIGPT54LongContextOutputMultiplier,
	}

	s.fallbackPrices["gpt-5.4-mini"] = &ModelPricing{
		InputPricePerToken:     7.5e-7,
		OutputPricePerToken:    4.5e-6,
		CacheReadPricePerToken: 7.5e-8,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["gpt-5.4-nano"] = &ModelPricing{
		InputPricePerToken:     2e-7,
		OutputPricePerToken:    1.25e-6,
		CacheReadPricePerToken: 2e-8,
		SupportsCacheBreakdown: false,
	}
	// OpenAI GPT-5.2（本地兜底）
	s.fallbackPrices["gpt-5.2"] = &ModelPricing{
		InputPricePerToken:             1.75e-6,
		InputPricePerTokenPriority:     3.5e-6,
		OutputPricePerToken:            14e-6,
		OutputPricePerTokenPriority:    28e-6,
		CacheCreationPricePerToken:     1.75e-6,
		CacheReadPricePerToken:         0.175e-6,
		CacheReadPricePerTokenPriority: 0.35e-6,
		SupportsCacheBreakdown:         false,
	}
	// Codex 族兜底统一按 GPT-5.3 Codex 价格计费
	s.fallbackPrices["gpt-5.3-codex"] = &ModelPricing{
		InputPricePerToken:             1.5e-6, // $1.5 per MTok
		InputPricePerTokenPriority:     3e-6,   // $3 per MTok
		OutputPricePerToken:            12e-6,  // $12 per MTok
		OutputPricePerTokenPriority:    24e-6,  // $24 per MTok
		CacheCreationPricePerToken:     1.5e-6, // $1.5 per MTok
		CacheReadPricePerToken:         0.15e-6,
		CacheReadPricePerTokenPriority: 0.3e-6,
		SupportsCacheBreakdown:         false,
	}

	// ============================================================
	// 国产 LLM 兜底定价（数据源：各家官方定价页/USD 口径）
	// 顺序：DeepSeek → 智谱 GLM → 月之暗面 Kimi → MiniMax
	// 覆盖逻辑见同文件 getFallbackPricing()
	// ============================================================

	// ---- DeepSeek V4 系列 ----
	// 2026-09-10 官方 Flash 低谷价为 $0.15/$0.60/$0.003 per MTok；
	// 2026-09-14 04:00 UTC 起 Pro 请求由上游按 Flash 价计费。
	s.fallbackPrices["deepseek-v4-pro"] = &ModelPricing{
		InputPricePerToken:     deepseekProOffPeakInputPrice,
		OutputPricePerToken:    deepseekProOffPeakOutputPrice,
		CacheReadPricePerToken: deepseekProOffPeakCacheRead,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["deepseek-v4-flash"] = &ModelPricing{
		InputPricePerToken:     deepseekFlashOffPeakInputPrice,
		OutputPricePerToken:    deepseekFlashOffPeakOutputPrice,
		CacheReadPricePerToken: deepseekFlashOffPeakCacheRead,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["deepseek-v4-flash-vision-exp"] = &ModelPricing{
		InputPricePerToken:     deepseekFlashOffPeakInputPrice,
		OutputPricePerToken:    deepseekFlashOffPeakOutputPrice,
		CacheReadPricePerToken: deepseekFlashOffPeakCacheRead,
		SupportsCacheBreakdown: false,
	}

	// TypeSafe Jev bills input tokens only: $0.042 per million tokens.
	s.fallbackPrices["jev-latest"] = &ModelPricing{
		InputPricePerToken:  0.042 / 1_000_000,
		OutputPricePerToken: 0,
	}

	// ---- 智谱 GLM（Z.AI）----
	// Source: https://docs.z.ai/guides/overview/pricing (USD per 1M tokens)
	// 注意：CacheReadPricePerToken 即"缓存命中"价格，CacheCreationPricePerToken 留空（智谱未公开写入价，按 0 处理）。
	// GLM-4.6 与 GLM-4.5 在 z.ai 国际版上定价一致；GLM-4.5 国内按 ¥0.8/¥2，汇率换算后约 $0.112/$0.28，与国际版 $0.6/$2.2 不同，本分支采用国际版 USD 口径与现有 Claude/GPT 一致。
	// GLM-5.3 / GLM-5.2 与 GLM-5.1 在 z.ai 上同价。
	s.fallbackPrices["glm-5.3-flash"] = &ModelPricing{
		InputPricePerToken:     0.15e-6,
		OutputPricePerToken:    0.5e-6,
		CacheReadPricePerToken: 0.03e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-5.3-flashx"] = &ModelPricing{
		InputPricePerToken:     0.37e-6,
		OutputPricePerToken:    1.25e-6,
		CacheReadPricePerToken: 0.075e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-5.3"] = &ModelPricing{
		InputPricePerToken:     1.4e-6,
		OutputPricePerToken:    4.4e-6,
		CacheReadPricePerToken: 0.26e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-5.2"] = &ModelPricing{
		InputPricePerToken:     1.4e-6,
		OutputPricePerToken:    4.4e-6,
		CacheReadPricePerToken: 0.26e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-5.1"] = &ModelPricing{
		InputPricePerToken:     1.4e-6, // $1.40 per MTok
		OutputPricePerToken:    4.4e-6, // $4.40 per MTok
		CacheReadPricePerToken: 0.26e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-5"] = &ModelPricing{
		InputPricePerToken:     1e-6, // $1.00 per MTok
		OutputPricePerToken:    3.2e-6,
		CacheReadPricePerToken: 0.2e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-5-turbo"] = &ModelPricing{
		InputPricePerToken:     1.2e-6,
		OutputPricePerToken:    4e-6,
		CacheReadPricePerToken: 0.24e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.7"] = &ModelPricing{
		InputPricePerToken:     0.6e-6, // $0.60 per MTok
		OutputPricePerToken:    2.2e-6,
		CacheReadPricePerToken: 0.11e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.7-flashx"] = &ModelPricing{
		InputPricePerToken:     0.07e-6, // $0.07 per MTok
		OutputPricePerToken:    0.4e-6,
		CacheReadPricePerToken: 0.01e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.6"] = &ModelPricing{
		InputPricePerToken:     0.6e-6, // $0.60 per MTok
		OutputPricePerToken:    2.2e-6,
		CacheReadPricePerToken: 0.11e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.5"] = &ModelPricing{
		InputPricePerToken:     0.6e-6, // $0.60 per MTok
		OutputPricePerToken:    2.2e-6,
		CacheReadPricePerToken: 0.11e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.5-x"] = &ModelPricing{
		InputPricePerToken:     2.2e-6, // $2.20 per MTok
		OutputPricePerToken:    8.9e-6,
		CacheReadPricePerToken: 0.45e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.5-air"] = &ModelPricing{
		InputPricePerToken:     0.2e-6, // $0.20 per MTok
		OutputPricePerToken:    1.1e-6,
		CacheReadPricePerToken: 0.03e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.5-airx"] = &ModelPricing{
		InputPricePerToken:     1.1e-6,
		OutputPricePerToken:    4.5e-6,
		CacheReadPricePerToken: 0.22e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4-32b-0414-128k"] = &ModelPricing{
		InputPricePerToken:     0.1e-6, // $0.10 per MTok
		OutputPricePerToken:    0.1e-6,
		SupportsCacheBreakdown: false,
	}
	// GLM-4.5-Flash / GLM-4.7-Flash 在 z.ai 上为 Free，保留 zero-cost entry 防止未知 alias 误计费。
	s.fallbackPrices["glm-4.5-flash"] = &ModelPricing{
		InputPricePerToken:     0,
		OutputPricePerToken:    0,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["glm-4.7-flash"] = &ModelPricing{
		InputPricePerToken:     0,
		OutputPricePerToken:    0,
		SupportsCacheBreakdown: false,
	}

	// ---- 月之暗面 Kimi（K 系列）----
	// Source: https://platform.moonshot.cn/docs/pricing/overview (元/百万 tokens 口径)
	//       交叉验证：https://www.tmtpost.com/7961404.html (USD 口径)
	// Moonshot V1 (¥2/¥5/¥10 多 tier) 公开页未直接标注 USD 价，本分支不覆盖，避免误计价。
	// K2-0905 / K2-0711 官方页面未保留定价，不覆盖。
	// Kimi K3 国际站 USD 价目：https://platform.kimi.ai/docs/pricing/chat-k3.md
	// Kimi Code bare aliases（k3 / k3-256k）官方无按 token 价目；复用 API Platform
	// kimi-k3 档位作代理计费 fallback（同 kimi-for-coding 对 K2.6 的处理口径）。
	s.fallbackPrices["kimi-k3.1-pro"] = &ModelPricing{
		InputPricePerToken:         2e-6,
		OutputPricePerToken:        10e-6,
		CacheCreationPricePerToken: 2e-6,
		CacheCreation5mPrice:       2e-6,
		CacheCreation1hPrice:       4e-6,
		CacheReadPricePerToken:     0.20e-6,
		SupportsCacheBreakdown:     true,
	}
	s.fallbackPrices["kimi-k3.1-pro-highspeed"] = &ModelPricing{
		InputPricePerToken:         4e-6,
		OutputPricePerToken:        20e-6,
		CacheCreationPricePerToken: 4e-6,
		CacheCreation5mPrice:       4e-6,
		CacheCreation1hPrice:       8e-6,
		CacheReadPricePerToken:     0.20e-6,
		SupportsCacheBreakdown:     true,
	}
	s.fallbackPrices["kimi-k3"] = &ModelPricing{
		InputPricePerToken:         3e-6,  // $3.00 per MTok (cache miss)
		OutputPricePerToken:        15e-6, // $15.00 per MTok
		CacheCreationPricePerToken: 3e-6,  // $3.00 per MTok (5m write)
		CacheCreation5mPrice:       3e-6,
		CacheCreation1hPrice:       6e-6,    // $6.00 per MTok (1h write)
		CacheReadPricePerToken:     0.30e-6, // $0.30 per MTok (cache hit)
		SupportsCacheBreakdown:     true,
	}
	s.fallbackPrices["kimi-k2.7-code"] = &ModelPricing{
		InputPricePerToken:     0.95e-6,
		OutputPricePerToken:    4e-6,
		CacheReadPricePerToken: 0.19e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["kimi-k2.7-code-highspeed"] = &ModelPricing{
		InputPricePerToken:     1.90e-6,
		OutputPricePerToken:    8e-6,
		CacheReadPricePerToken: 0.38e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["kimi-k2.6"] = &ModelPricing{
		InputPricePerToken:     0.95e-6, // $0.95 per MTok (cache miss)
		OutputPricePerToken:    4e-6,    // $4.00 per MTok
		CacheReadPricePerToken: 0.16e-6, // $0.16 per MTok (cache hit)
		SupportsCacheBreakdown: false,
	}
	// kimi-for-coding 走 Kimi Coding endpoint，按当前 K2.6 coding 档位兜底计费。
	s.fallbackPrices["kimi-for-coding"] = &ModelPricing{
		InputPricePerToken:     0.95e-6,
		OutputPricePerToken:    4e-6,
		CacheReadPricePerToken: 0.16e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["kimi-k2.5"] = &ModelPricing{
		InputPricePerToken:     0.60e-6, // $0.60 per MTok
		OutputPricePerToken:    3e-6,    // $3.00 per MTok
		CacheReadPricePerToken: 0.098e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["kimi-k2-thinking"] = &ModelPricing{
		InputPricePerToken:     0.56e-6, // ¥4/百万 ≈ $0.56
		OutputPricePerToken:    2.24e-6, // ¥16/百万
		CacheReadPricePerToken: 0.14e-6, // ¥1/百万
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["kimi-k2"] = &ModelPricing{
		InputPricePerToken:     0.56e-6, // ¥4/百万
		OutputPricePerToken:    2.24e-6, // ¥16/百万
		CacheReadPricePerToken: 0.14e-6, // ¥1/百万
		SupportsCacheBreakdown: false,
	}

	// ---- MiniMax M 系列 ----
	// Source: https://platform.minimax.io/docs/guides/pricing-paygo
	s.fallbackPrices["minimax-m4"] = &ModelPricing{
		InputPricePerToken:     0.80e-6,
		OutputPricePerToken:    3.10e-6,
		CacheReadPricePerToken: 0.05e-6,
	}

	// M3 uses the whole-request ladder above 512K, with a separate priority rate.
	s.fallbackPrices["minimax-m3.1-flash"] = &ModelPricing{
		InputPricePerToken:     0.15e-6,
		OutputPricePerToken:    0.60e-6,
		CacheReadPricePerToken: 0.015e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["minimax-m3"] = &ModelPricing{
		InputPricePerToken:             0.30e-6,
		InputPricePerTokenPriority:     0.45e-6,
		OutputPricePerToken:            1.20e-6,
		OutputPricePerTokenPriority:    1.80e-6,
		CacheReadPricePerToken:         0.06e-6,
		CacheReadPricePerTokenPriority: 0.09e-6,
		SupportsCacheBreakdown:         false,
		LongContextInputThreshold:      minimaxM3LongContextInputThreshold,
		LongContextInputMultiplier:     2,
		LongContextOutputMultiplier:    2,
	}
	s.fallbackPrices["minimax-m2.7"] = &ModelPricing{
		InputPricePerToken:     0.30e-6, // $0.30 per MTok
		OutputPricePerToken:    1.20e-6,
		CacheReadPricePerToken: 0.06e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["minimax-m2.7-highspeed"] = &ModelPricing{
		InputPricePerToken:     0.60e-6,
		OutputPricePerToken:    2.40e-6,
		CacheReadPricePerToken: 0.06e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["minimax-m2.5"] = &ModelPricing{
		InputPricePerToken:     0.30e-6,
		OutputPricePerToken:    1.20e-6,
		CacheReadPricePerToken: 0.03e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["minimax-m2.1"] = &ModelPricing{
		InputPricePerToken:     0.30e-6,
		OutputPricePerToken:    1.20e-6,
		CacheReadPricePerToken: 0.03e-6,
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["minimax-m2"] = &ModelPricing{
		InputPricePerToken:     0.30e-6,
		OutputPricePerToken:    1.20e-6,
		CacheReadPricePerToken: 0.03e-6,
		SupportsCacheBreakdown: false,
	}

	// ---- 火山方舟 豆包 Embedding（多模态向量化）----
	// doubao-embedding-vision 图文向量化：上游 usage 回传 prompt_tokens_details.{text_tokens,image_tokens}，
	// 按量付费官方价 文本 ¥0.7/MTok、图片 ¥1.8/MTok；汇率口径 ÷7.14（与本表其他国产模型一致，¥1≈$0.14）。
	// embedding 无 output，OutputPricePerToken 置 0。
	s.fallbackPrices["doubao-embedding-vision"] = &ModelPricing{
		InputPricePerToken:      0.098e-6, // ¥0.7/MTok ≈ $0.098（文本输入）
		ImageInputPricePerToken: 0.252e-6, // ¥1.8/MTok ≈ $0.252（图片输入）
		OutputPricePerToken:     0,
		SupportsCacheBreakdown:  false,
	}

	// ---- Ollama Cloud 托管模型（ollama 独占，别家无同名条目）----
	// Source: https://ollama.com/pricing（官方定价页，2026-09-12 检索）。
	// 与别家同名的 ollama 模型（glm-5.3 / kimi-k3 / minimax-m3 / deepseek-v4-pro
	// 等）复用上方既有同名条目，不在此重复。键名用 /v1/models 的 API id 形态；
	// 家族匹配规则见 getFallbackPricing 的 Ollama 分支。Ollama 无 priority tier
	// 公布价，*Priority 字段一律不填；未列出的 ollama 模型名保持 nil（白名单
	// 语义，getFallbackPricing 末尾 return nil），显式拒绝而非误配。
	// gpt-oss 两档（120b / 20b）价差约 4 倍，匹配必须按完整 tag 前缀分开，
	// 禁止裸 "gpt-oss" 前缀（见 getFallbackPricing）。
	s.fallbackPrices["gpt-oss:120b"] = &ModelPricing{
		InputPricePerToken:     0.15e-6,  // $0.15 per MTok
		OutputPricePerToken:    0.60e-6,  // $0.60 per MTok
		CacheReadPricePerToken: 0.014e-6, // $0.014 per MTok (cache hit)
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["gpt-oss:20b"] = &ModelPricing{
		InputPricePerToken:     0.07e-6,  // $0.07 per MTok
		OutputPricePerToken:    0.30e-6,  // $0.30 per MTok
		CacheReadPricePerToken: 0.035e-6, // $0.035 per MTok (cache hit)
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["gemma4:31b"] = &ModelPricing{
		InputPricePerToken:     0.14e-6, // $0.14 per MTok
		OutputPricePerToken:    0.40e-6, // $0.40 per MTok
		CacheReadPricePerToken: 0.05e-6, // $0.05 per MTok (cache hit)
		SupportsCacheBreakdown: false,
	}
	// mistral-large-3 / qwen3.5 / nemotron-3-nano 官方未公布 cached-input 档
	// （定价页标注 "-"，非 0）。CacheReadPricePerToken 为 0 的语义是把缓存输入
	// 按免费计（computeTokenBreakdown 直接乘该字段），为不低估成本，保守取输入价。
	s.fallbackPrices["mistral-large-3:675b"] = &ModelPricing{
		InputPricePerToken:     0.50e-6, // $0.50 per MTok
		OutputPricePerToken:    1.50e-6, // $1.50 per MTok
		CacheReadPricePerToken: 0.50e-6, // cached-input 未公布，保守按输入价
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["qwen3.5:397b"] = &ModelPricing{
		InputPricePerToken:     0.60e-6, // $0.60 per MTok
		OutputPricePerToken:    3.60e-6, // $3.60 per MTok
		CacheReadPricePerToken: 0.60e-6, // cached-input 未公布，保守按输入价
		SupportsCacheBreakdown: false,
	}
	// nemotron 三款价差约 12 倍（输出 $0.24 vs $3.00 per MTok），逐款精确匹配，
	// 禁止裸 "nemotron" 兜底前缀（见 getFallbackPricing）。
	s.fallbackPrices["nemotron-3-super"] = &ModelPricing{
		InputPricePerToken:     0.015e-6, // $0.015 per MTok
		OutputPricePerToken:    0.60e-6,  // $0.60 per MTok
		CacheReadPricePerToken: 0.015e-6, // $0.015 per MTok (cache hit)
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["nemotron-3-nano:30b"] = &ModelPricing{
		InputPricePerToken:     0.06e-6, // $0.06 per MTok
		OutputPricePerToken:    0.24e-6, // $0.24 per MTok
		CacheReadPricePerToken: 0.06e-6, // cached-input 未公布，保守按输入价
		SupportsCacheBreakdown: false,
	}
	s.fallbackPrices["nemotron-3-ultra"] = &ModelPricing{
		InputPricePerToken:     0.10e-6, // $0.10 per MTok
		OutputPricePerToken:    3.00e-6, // $3.00 per MTok
		CacheReadPricePerToken: 0.10e-6, // $0.10 per MTok (cache hit)
		SupportsCacheBreakdown: false,
	}

	// xAI Grok 4.5: $2 input / $0.30 cached input / $6 output below 200k.
	s.fallbackPrices["grok-4.5"] = &ModelPricing{
		InputPricePerToken:            2e-6,
		OutputPricePerToken:           6e-6,
		CacheReadPricePerToken:        0.3e-6,
		SupportsCacheBreakdown:        false,
		LongContextInputThreshold:     200000,
		LongContextThresholdInclusive: true,
		LongContextInputMultiplier:    2,
		LongContextOutputMultiplier:   2,
	}

	// xAI Grok 4.6: $2 input / $0.50 cached input / $6 output below
	// 200k prompt tokens; at 200k and above all token prices are doubled.
	s.fallbackPrices["grok-4.6"] = &ModelPricing{
		InputPricePerToken:            2e-6,
		OutputPricePerToken:           6e-6,
		CacheReadPricePerToken:        0.5e-6,
		SupportsCacheBreakdown:        false,
		LongContextInputThreshold:     200000,
		LongContextThresholdInclusive: true,
		LongContextInputMultiplier:    2,
		LongContextOutputMultiplier:   2,
	}

	// xAI Grok 4.3: $1.25 input / $0.20 cached / $2.50 output below 200k.
	s.fallbackPrices["grok-4.3"] = &ModelPricing{
		InputPricePerToken:            1.25e-6,
		OutputPricePerToken:           2.5e-6,
		CacheReadPricePerToken:        0.2e-6,
		SupportsCacheBreakdown:        false,
		LongContextInputThreshold:     200000,
		LongContextThresholdInclusive: true,
		LongContextInputMultiplier:    2,
		LongContextOutputMultiplier:   2,
	}
	// xAI Grok Build 0.1 (official docs: $1 input / $0.20 cached input /
	// $2 output per MTok). Composer is available only through Grok Build and
	// has no standalone public API rate card, so its aliases use this coding
	// model rate instead of silently billing at zero.
	s.fallbackPrices["grok-build-0.1"] = &ModelPricing{
		InputPricePerToken:            1e-6,
		OutputPricePerToken:           2e-6,
		CacheReadPricePerToken:        0.2e-6,
		SupportsCacheBreakdown:        false,
		LongContextInputThreshold:     200000,
		LongContextThresholdInclusive: true,
		LongContextInputMultiplier:    2,
		LongContextOutputMultiplier:   2,
	}
}

// getFallbackPricing 根据模型系列获取回退价格
func (s *BillingService) getFallbackPricing(model string) *ModelPricing {
	if isGPTImage26Model(model) {
		p := openAIGPTImage25FallbackPricing
		return &ModelPricing{InputPricePerToken: p.InputCostPerToken, CacheReadPricePerToken: p.CacheReadInputTokenCost, ImageInputPricePerToken: p.InputCostPerImageToken, ImageCacheReadPricePerToken: p.CacheReadInputImageTokenCost, ImageOutputPricePerToken: p.OutputCostPerImageToken}
	}

	modelLower := normalizeAntigravityClaudeTierAlias(strings.ToLower(model))
	if id := qwen3InputPricingID(modelLower); id != "" {
		return s.fallbackPrices[id]
	}
	if id := grok47FastPricingID(modelLower); id != "" {
		return s.fallbackPrices[id]
	}
	if modelLower == "jev-latest" {
		return s.fallbackPrices["jev-latest"]
	}

	if id := claude55PricingID(modelLower); id != "" {
		return s.fallbackPrices[id]
	}
	if id := claude5PricingID(modelLower); id != "" {
		return s.fallbackPrices[id]
	}
	switch canonicalizeOpenAIModelAliasSpelling(modelLower) {
	case "gpt-6-cyber":
		return s.fallbackPrices["gpt-6-cyber"]
	case "gpt-6-rosalind":
		return s.fallbackPrices["gpt-6-rosalind"]
	}
	if containsModelFamily(modelLower, "gemini-3.5-flash-lite") || containsModelFamily(modelLower, "gemini-3-5-flash-lite") {
		return s.fallbackPrices["gemini-3.5-flash-lite"]
	}
	if id := claude52PricingID(modelLower); id != "" {
		return s.fallbackPrices[id]
	}

	// Fable 5.1 必须先于 Fable 5 判断，避免 "fable-5" 前缀误匹配。
	if strings.Contains(modelLower, "fable-5-1") || strings.Contains(modelLower, "fable-5.1") ||
		strings.Contains(modelLower, "fable5.1") || strings.Contains(modelLower, "fable51") {
		return s.fallbackPrices["claude-fable-5-1"]
	}
	if strings.Contains(modelLower, "fable-5") || strings.Contains(modelLower, "fable5") {
		return s.fallbackPrices["claude-fable-5"]
	}

	// 按模型系列匹配
	if strings.Contains(modelLower, "opus") {
		// "opus-5" 必须先判：不能用裸 "5" 匹配，否则 claude-opus-4-5 会被误判。
		if containsModelFamily(modelLower, "opus-5") || containsModelFamily(modelLower, "opus5") {
			return s.fallbackPrices["claude-opus-5"]
		}
		if strings.Contains(modelLower, "4.8") || strings.Contains(modelLower, "4-8") {
			return s.fallbackPrices["claude-opus-4.8"]
		}
		if strings.Contains(modelLower, "4.7") || strings.Contains(modelLower, "4-7") {
			return s.fallbackPrices["claude-opus-4.7"]
		}
		if strings.Contains(modelLower, "4.6") || strings.Contains(modelLower, "4-6") {
			return s.fallbackPrices["claude-opus-4.6"]
		}
		if strings.Contains(modelLower, "4.5") || strings.Contains(modelLower, "4-5") {
			return s.fallbackPrices["claude-opus-4.5"]
		}
		return s.fallbackPrices["claude-3-opus"]
	}
	if strings.Contains(modelLower, "sonnet") {
		if strings.Contains(modelLower, "4") && !strings.Contains(modelLower, "3") {
			return s.fallbackPrices["claude-sonnet-4"]
		}
		return s.fallbackPrices["claude-3-5-sonnet"]
	}
	if strings.Contains(modelLower, "haiku") {
		if strings.Contains(modelLower, "3-5") || strings.Contains(modelLower, "3.5") {
			return s.fallbackPrices["claude-3-5-haiku"]
		}
		return s.fallbackPrices["claude-3-haiku"]
	}
	// Claude 未知型号统一回退到 Sonnet，避免计费中断。
	if strings.Contains(modelLower, "claude") {
		return s.fallbackPrices["claude-sonnet-4"]
	}
	if strings.Contains(modelLower, "gemini-3.1-pro") || strings.Contains(modelLower, "gemini-3-1-pro") {
		return s.fallbackPrices["gemini-3.1-pro"]
	}
	if strings.Contains(modelLower, "gemini-3.6-flash") || strings.Contains(modelLower, "gemini-3-6-flash") {
		return s.fallbackPrices["gemini-3.6-flash"]
	}
	if strings.Contains(modelLower, "gemini-3.7-flash") || strings.Contains(modelLower, "gemini-3-7-flash") {
		return s.fallbackPrices["gemini-3.7-flash"]
	}
	if strings.Contains(modelLower, "gemini-3.8-flash") || strings.Contains(modelLower, "gemini-3-8-flash") {
		return s.fallbackPrices["gemini-3.8-flash"]
	}

	for _, name := range []string{"gemini-4-neon", "gemini-4-hydrogen"} {
		if containsModelFamily(modelLower, name) {
			return s.fallbackPrices[name]
		}
	}
	if strings.Contains(modelLower, "gemini-4-carbon") {
		return s.fallbackPrices["gemini-4-carbon"]
	}
	if strings.Contains(modelLower, "gemini-4-argon-cyber") {
		return s.fallbackPrices["gemini-4-argon-cyber-permissive"]
	}
	if strings.Contains(modelLower, "gemini-4-argon") {
		return s.fallbackPrices["gemini-4-argon"]
	}
	if strings.Contains(modelLower, "deepseek-v4-flash-vision-exp") {
		return s.fallbackPrices["deepseek-v4-flash-vision-exp"]
	}
	if strings.Contains(modelLower, "deepseek-v4-flash") {
		return s.fallbackPrices["deepseek-v4-flash"]
	}
	if strings.Contains(modelLower, "deepseek-v4-pro") {
		return s.fallbackPrices["deepseek-v4-pro"]
	}
	if strings.HasPrefix(modelLower, "deepseek-") {
		return s.fallbackPrices["deepseek-v4-flash"]
	}

	// ---- 国产 LLM 兜底匹配 ----
	// 匹配策略：长 key 优先（具体模型 → 系列 / 厂商），未知型号不回退以避免误计价。
	// 与 DeepSeek 一样采用"白名单"语义：未在本表命中的国产模型 alias 一律不返回兜底价。

	// 智谱 GLM（z.ai 公开 SKU：glm-5.2 / glm-5.1 / glm-5 / glm-5-turbo / glm-4.7 / glm-4.6 / glm-4.5 等）
	// 匹配顺序：先判别最高 tier，再依次降级。
	if strings.Contains(modelLower, "glm-5.3-flashx") || strings.Contains(modelLower, "glm-5.3flashx") {
		return s.fallbackPrices["glm-5.3-flashx"]
	}
	if strings.Contains(modelLower, "glm-5.3-flash") || strings.Contains(modelLower, "glm-5.3flash") {
		return s.fallbackPrices["glm-5.3-flash"]
	}
	if strings.Contains(modelLower, "glm-5.3") || strings.Contains(modelLower, "glm-5.4") {
		return s.fallbackPrices["glm-5.3"]
	}
	if strings.Contains(modelLower, "glm-5.2") {
		return s.fallbackPrices["glm-5.2"]
	}
	if strings.Contains(modelLower, "glm-5.1") {
		return s.fallbackPrices["glm-5.1"]
	}
	if strings.Contains(modelLower, "glm-5-turbo") || strings.Contains(modelLower, "glm-5turbo") {
		return s.fallbackPrices["glm-5-turbo"]
	}
	if strings.Contains(modelLower, "glm-5") {
		return s.fallbackPrices["glm-5"]
	}
	if strings.Contains(modelLower, "glm-4.7-flashx") {
		return s.fallbackPrices["glm-4.7-flashx"]
	}
	if strings.Contains(modelLower, "glm-4.7-flash") {
		return s.fallbackPrices["glm-4.7-flash"]
	}
	if strings.Contains(modelLower, "glm-4.7") {
		return s.fallbackPrices["glm-4.7"]
	}
	if strings.Contains(modelLower, "glm-4.6") {
		return s.fallbackPrices["glm-4.6"]
	}
	if strings.Contains(modelLower, "glm-4.5-flash") {
		return s.fallbackPrices["glm-4.5-flash"]
	}
	if strings.Contains(modelLower, "glm-4.5-x") || strings.Contains(modelLower, "glm-4.5x") {
		return s.fallbackPrices["glm-4.5-x"]
	}
	if strings.Contains(modelLower, "glm-4.5-airx") || strings.Contains(modelLower, "glm-4.5airx") {
		return s.fallbackPrices["glm-4.5-airx"]
	}
	if strings.Contains(modelLower, "glm-4.5-air") || strings.Contains(modelLower, "glm-4.5air") {
		return s.fallbackPrices["glm-4.5-air"]
	}
	if strings.Contains(modelLower, "glm-4.5") {
		return s.fallbackPrices["glm-4.5"]
	}
	if strings.Contains(modelLower, "glm-4-32b") {
		return s.fallbackPrices["glm-4-32b-0414-128k"]
	}

	// 月之暗面 Kimi（kimi-k3 / k3 / k3-256k / kimi-k2.6 / kimi-for-coding / kimi-k2.5 / kimi-k2-thinking / kimi-k2）
	// K2-0905 / K2-0711 官方未保留定价，不进入 fallback。
	// K3 规则置于 K2 前：API Platform 仅官方 kimi-k3（及 / 路径后缀）；
	// Code bare aliases 仅精确 k3 / k3-256k 或 /k3|/k3-256k 后缀，避免 kimi-k30 等未知型号误命中。
	// 注意：kimi-k3[1m] 是 Claude Code 上下文选择语法，不是 Kimi API 模型 ID，不进入 fallback。
	if strings.Contains(modelLower, "kimi-for-coding") {
		return s.fallbackPrices["kimi-for-coding"]
	}
	if strings.Contains(modelLower, "k3.1-pro-highspeed") || strings.Contains(modelLower, "k3-1-pro-highspeed") {
		return s.fallbackPrices["kimi-k3.1-pro-highspeed"]
	}
	if strings.Contains(modelLower, "k3.1-pro") || strings.Contains(modelLower, "k3-1-pro") {
		return s.fallbackPrices["kimi-k3.1-pro"]
	}
	if modelLower == "kimi-k3" || strings.HasSuffix(modelLower, "/kimi-k3") ||
		modelLower == "k3" || modelLower == "k3-256k" ||
		strings.HasSuffix(modelLower, "/k3") || strings.HasSuffix(modelLower, "/k3-256k") {
		return s.fallbackPrices["kimi-k3"]
	}
	if strings.Contains(modelLower, "kimi-k2.7-code-highspeed") || strings.Contains(modelLower, "kimi-k2-7-code-highspeed") {
		return s.fallbackPrices["kimi-k2.7-code-highspeed"]
	}
	if strings.Contains(modelLower, "kimi-k2.7-code") || strings.Contains(modelLower, "kimi-k2-7-code") {
		return s.fallbackPrices["kimi-k2.7-code"]
	}
	if strings.Contains(modelLower, "kimi-k2.6") || strings.Contains(modelLower, "kimi-k2-6") {
		return s.fallbackPrices["kimi-k2.6"]
	}
	if strings.Contains(modelLower, "kimi-k2.5") || strings.Contains(modelLower, "kimi-k2-5") {
		return s.fallbackPrices["kimi-k2.5"]
	}
	if strings.Contains(modelLower, "kimi-k2-thinking") || strings.Contains(modelLower, "kimi-k2-thinking-") {
		return s.fallbackPrices["kimi-k2-thinking"]
	}
	if strings.Contains(modelLower, "kimi-k2") || strings.Contains(modelLower, "kimi/k2") {
		return s.fallbackPrices["kimi-k2"]
	}

	// MiniMax M 系列（M4 / M3 / M2.7 / M2.5 / M2.1 / M2；含 highspeed 变体）
	if lastOpenAIModelSegment(modelLower) == "minimax-m4" {
		return s.fallbackPrices["minimax-m4"]
	}
	if strings.Contains(modelLower, "minimax-m3.1-flash") || strings.Contains(modelLower, "minimax-m3-1-flash") {
		return s.fallbackPrices["minimax-m3.1-flash"]
	}
	if strings.Contains(modelLower, "minimax-m3") {
		return s.fallbackPrices["minimax-m3"]
	}
	if strings.Contains(modelLower, "minimax-m2.7-highspeed") || strings.Contains(modelLower, "minimax-m2-7-highspeed") {
		return s.fallbackPrices["minimax-m2.7-highspeed"]
	}
	if strings.Contains(modelLower, "minimax-m2.7") || strings.Contains(modelLower, "minimax-m2-7") {
		return s.fallbackPrices["minimax-m2.7"]
	}
	if strings.Contains(modelLower, "minimax-m2.5") || strings.Contains(modelLower, "minimax-m2-5") {
		return s.fallbackPrices["minimax-m2.5"]
	}
	if strings.Contains(modelLower, "minimax-m2.1") || strings.Contains(modelLower, "minimax-m2-1") {
		return s.fallbackPrices["minimax-m2.1"]
	}
	if strings.Contains(modelLower, "minimax-m2") || strings.Contains(modelLower, "minimax-m-2") {
		return s.fallbackPrices["minimax-m2"]
	}

	// ---- Ollama Cloud 托管模型（ollama 独占，Source: https://ollama.com/pricing）----
	// gpt-oss 两档（120b/20b）价差约 4 倍，必须按完整 tag 前缀分开匹配，禁止裸
	// "gpt-oss" 前缀；nemotron 三款价差约 12 倍，逐款精确匹配，禁止裸 "nemotron"
	// 兜底。前缀/子串规则天然覆盖 "-cloud" 变体（真实请求形态，见
	// openai_gateway_ollama_cloud_max_tokens_test.go）与其它 tag 后缀。未列出的
	// ollama 模型名沿用白名单语义：落到函数末尾 return nil（拒绝计费）。
	if strings.HasPrefix(modelLower, "gpt-oss:120b") {
		return s.fallbackPrices["gpt-oss:120b"]
	}
	if strings.HasPrefix(modelLower, "gpt-oss:20b") {
		return s.fallbackPrices["gpt-oss:20b"]
	}
	if strings.Contains(modelLower, "gemma4") {
		return s.fallbackPrices["gemma4:31b"]
	}
	if strings.Contains(modelLower, "mistral-large-3") {
		return s.fallbackPrices["mistral-large-3:675b"]
	}
	if strings.HasPrefix(modelLower, "qwen3.5:397b") {
		return s.fallbackPrices["qwen3.5:397b"]
	}
	if strings.Contains(modelLower, "nemotron-3-super") {
		return s.fallbackPrices["nemotron-3-super"]
	}
	if strings.Contains(modelLower, "nemotron-3-nano") {
		return s.fallbackPrices["nemotron-3-nano:30b"]
	}
	if strings.Contains(modelLower, "nemotron-3-ultra") {
		return s.fallbackPrices["nemotron-3-ultra"]
	}

	// 火山方舟 豆包 Embedding（多模态向量化）。
	// most-specific-first：放在未来任何 doubao-embedding / doubao 宽匹配之前。
	// 覆盖带版本后缀的别名（如 doubao-embedding-vision-251215）。
	if strings.Contains(modelLower, "doubao-embedding-vision") {
		return s.fallbackPrices["doubao-embedding-vision"]
	}

	// OpenAI（GPT-5 / Codex 族）：仅匹配已知型号，避免未知 OpenAI 型号误计价。
	if normalized := normalizeKnownOpenAICodexModel(modelLower); normalized != "" {
		switch normalized {
		case "gpt-6.2-astra", "gpt-6.3-astra", "gpt-6.3-astra-healthcare":
			return s.fallbackPrices["gpt-6.3-astra"]
		case "gpt-6-astra":
			return s.fallbackPrices["gpt-6-astra"]
		case "gpt-6.1-sol", "gpt-6.2-sol":
			return s.fallbackPrices["gpt-6.1-sol"]
		case "gpt-6.1-terra":
			return s.fallbackPrices["gpt-6.1-terra"]
		case "gpt-6-sol":
			return s.fallbackPrices["gpt-6-sol"]
		case "gpt-6-luna":
			return s.fallbackPrices["gpt-6-luna"]
		case "gpt-5.6-sol":
			return s.fallbackPrices["gpt-5.6-sol"]
		case "gpt-5.6-terra":
			return s.fallbackPrices["gpt-5.6-terra"]
		case "gpt-5.6-luna":
			return s.fallbackPrices["gpt-5.6-luna"]
		case "gpt-5.5-pro":
			return s.fallbackPrices["gpt-5.5-pro"]
		case "gpt-5.5":
			return s.fallbackPrices["gpt-5.5"]
		case "gpt-5.4-mini":
			return s.fallbackPrices["gpt-5.4-mini"]
		case "gpt-5.4-nano":
			return s.fallbackPrices["gpt-5.4-nano"]
		case "gpt-5.4":
			return s.fallbackPrices["gpt-5.4"]
		case "gpt-5.2":
			return s.fallbackPrices["gpt-5.2"]
		case "gpt-5.3-codex", "gpt-5.3-codex-spark":
			return s.fallbackPrices["gpt-5.3-codex"]
		}
	}

	switch modelLower {
	case "grok", "grok-latest", "grok-4.5", "grok-4.5-latest":
		return s.fallbackPrices["grok-4.5"]
	case "grok-4.6", "grok-4.6-latest":
		return s.fallbackPrices["grok-4.6"]
	case "grok-4.3",
		"grok-4.20-0309-reasoning",
		"grok-4.20-0309-non-reasoning",
		"grok-4.20-multi-agent-0309",
		"grok-4.20-reasoning",
		"grok-4.20-non-reasoning":
		return s.fallbackPrices["grok-4.3"]
	case "grok-build", "grok-build-latest", "grok-build-0.1", "grok-composer", "grok-composer-2.5-fast", "composer-2.5":
		return s.fallbackPrices["grok-build-0.1"]
	}

	if pricing := s.grokUnknownTextFamilyFallback(modelLower); pricing != nil {
		return pricing
	}

	return nil
}

func (s *BillingService) grokUnknownTextFamilyFallback(model string) *ModelPricing {
	if s == nil || !isGrokUnknownTextFamilyModel(model) {
		return nil
	}
	return s.fallbackPrices["grok-4.5"]
}

func isGrokUnknownTextFamilyModel(model string) bool {
	native := strings.ToLower(strings.TrimSpace(xai.StripGrokProviderPrefix(model)))
	if isGrokMediaFamilyModel(native) {
		return false
	}
	switch {
	case native == "grok", native == "grok-latest":
		return true
	case strings.HasPrefix(native, "grok-build"),
		strings.HasPrefix(native, "grok-composer"),
		strings.HasPrefix(native, "composer-"):
		return true
	case len(native) > len("grok-") && strings.HasPrefix(native, "grok-"):
		rest := native[len("grok-"):]
		return rest[0] >= '0' && rest[0] <= '9'
	default:
		return false
	}
}

// Per-unit media IDs must not inherit a token card merely because they carry
// a numeric Grok version. Vision chat models remain token-billed.
func isGrokMediaFamilyModel(native string) bool {
	for _, marker := range []string{"imagine", "image", "video", "audio", "speech", "tts", "transcribe", "realtime"} {
		if strings.Contains(native, marker) {
			return true
		}
	}
	return false
}

// HasIdentifiedTokenPricing reports whether an externally supplied model name
// is deterministically present in a token price source. Unlike GetModelPricing,
// it rejects broad family fallbacks such as an arbitrary name containing
// "haiku" or "opus".
func (s *BillingService) HasIdentifiedTokenPricing(model string) bool {
	if s == nil {
		return false
	}
	model = strings.ToLower(strings.TrimSpace(model))
	if model == "" {
		return false
	}
	if s.pricingService != nil {
		pricing := s.pricingService.GetIdentifiedModelPricing(model)
		if pricing != nil && !pricing.TokenPricingAbsent {
			return true
		}
	}
	if id := grok47FastPricingID(model); id != "" {
		model = id
	}
	pricing, ok := s.fallbackPrices[model]
	return ok && pricing != nil
}

// HasIdentifiedPositiveTokenPricing 判断模型是否在价格表中能被确定性识别且具备正 token 单价。
// 用于区分「真实标准模型名（如 claude-sonnet-4-5）」与「未识别公开别名（如 haiku-pro）或
// LiteLLM 中的 $0 实验占位条目（如 gemini-flash-experimental）」。
func (s *BillingService) HasIdentifiedPositiveTokenPricing(model string) bool {
	if s == nil {
		return false
	}
	model = strings.ToLower(strings.TrimSpace(model))
	if model == "" {
		return false
	}
	if s.pricingService != nil {
		if pricing := s.pricingService.GetIdentifiedModelPricing(model); pricing != nil && !pricing.TokenPricingAbsent {
			return pricing.InputCostPerToken > 0 || pricing.OutputCostPerToken > 0
		}
	}
	pricing, ok := s.fallbackPrices[model]
	return ok && pricing != nil && (pricing.InputPricePerToken > 0 || pricing.OutputPricePerToken > 0)
}

// GetModelPricing 获取模型价格配置
func (s *BillingService) GetModelPricing(model string) (*ModelPricing, error) {
	return s.getModelPricingAt(model, timezone.Now())
}

// CacheStoragePricePerTokenHour 返回模型的显式上下文缓存存储单价（每 token 每小时，USD）。
// 优先级：价格表（override_file 等）按确定性识别配置的值 > 内置型号价 > 内置 Pro/Flash 系列兜底价；
// 均未命中返回 0。
func (s *BillingService) CacheStoragePricePerTokenHour(model string) float64 {
	if s != nil && s.pricingService != nil {
		if pricing := s.pricingService.GetIdentifiedModelPricing(model); pricing != nil && pricing.CacheStorageCostPerTokenPerHour > 0 {
			return pricing.CacheStorageCostPerTokenPerHour
		}
	}
	return builtinGeminiCacheStoragePrice(model)
}

// 两级查价：字面名完整跑一遍查找链（LiteLLM → fallback），未命中且名含
// ":tag" 时用剥 tag 名重查一次（pricingAt 原样传递）。字面优先：bedrock
// canonical key（如 us.anthropic.claude-sonnet-4-5-20250929-v1:0）本身含 ":0"，
// 字面命中时绝不剥；剥 tag 仅是 miss 后的第二级，见
// normalizePricingModelNameForLookup。
//
// 第二级只接受确定性命中（目录精确识别 + 回退价表精确键），不走按子串猜系列的
// 兜底：剥掉 tag 的名字（如 gpt-oss:latest → gpt-oss）会被家族/OpenAI 末端
// catch-all 猜成无关模型的价格，并让计费门禁误判为已定价。
func (s *BillingService) getModelPricingAt(model string, pricingAt time.Time) (*ModelPricing, error) {
	if stripped, ok := normalizePricingModelNameForLookup(model); ok {
		// 带 ":tag" 模型：先做字面确定性识别（保证 "foo:0" 与 bedrock "...-v1:0" 优先于剥后名），
		// 再做剥 ":tag" 正价确定性识别（防止第一轮家族/OpenAI catch-all 在生产目录含 gpt-5.4 时把
		// "gpt-4o-mini:free" / "claude-haiku-4-5:latest" 短路成错价，同时避免目录中的 $0 家族基名占位
		// 遮蔽 "gpt-oss:120b-cloud" 的内置正价），最后回退字面完整链。
		if pricing, err := s.getModelPricingAtOnce(model, pricingAt, true); err == nil {
			return pricing, nil
		}
		retry, retryErr := s.getModelPricingAtOnce(stripped, pricingAt, true)
		if retryErr == nil && (retry.InputPricePerToken > 0 || retry.OutputPricePerToken > 0) {
			return retry, nil
		}
		if pricing, err := s.getModelPricingAtOnce(model, pricingAt, false); err == nil {
			return pricing, nil
		}
		if retryErr == nil {
			return retry, nil
		}
		return nil, ErrModelPricingUnavailable
	}
	return s.getModelPricingAtOnce(model, pricingAt, false)
}

// getModelPricingAtOnce 跑一遍查找链；identifiedOnly 时只接受确定性命中。
func (s *BillingService) getModelPricingAtOnce(model string, pricingAt time.Time, identifiedOnly bool) (*ModelPricing, error) {
	// 标准化模型名称（转小写）
	model = strings.ToLower(model)
	if !identifiedOnly || cnyOfficialPrices[model] != nil {
		if cny := s.cnyOfficialPricing(model); cny != nil {
			return cny, nil
		}
	}

	// 1. 优先从动态价格服务获取
	if s.pricingService != nil {
		var litellmPricing *LiteLLMModelPricing
		if identifiedOnly {
			litellmPricing = s.pricingService.GetIdentifiedModelPricing(model)
		} else {
			litellmPricing = s.pricingService.GetModelPricing(model)
		}
		// 仅有图片价、无 token 价的条目（如 LiteLLM 的 imagen 类模型）不能用于
		// token 计费：直接返回会把 token 流量按 $0 计费。跳过后走 fallback，
		// 无 fallback 则 fail-closed（ErrModelPricingUnavailable）。
		// 图片计费路径（getDefaultImagePrice / getImageUnitPrice）直接读
		// PricingService，不受影响。
		if litellmPricing != nil && litellmPricing.TokenPricingAbsent {
			litellmPricing = nil
		}
		if litellmPricing != nil {
			// 启用 5m/1h 分类计费的条件：
			// 1. 存在 1h 价格
			// 2. 1h 价格 > 5m 价格（防止 LiteLLM 数据错误导致少收费）
			price5m := litellmPricing.CacheCreationInputTokenCost
			price1h := litellmPricing.CacheCreationInputTokenCostAbove1hr
			enableBreakdown := price1h > 0 && price1h > price5m
			return s.applyModelSpecificPricingPolicyEx(model, &ModelPricing{
				priceOverrides:                     litellmPricing.priceOverrides,
				InputPricePerToken:                 litellmPricing.InputCostPerToken,
				InputPricePerTokenPriority:         litellmPricing.InputCostPerTokenPriority,
				OutputPricePerToken:                litellmPricing.OutputCostPerToken,
				OutputPricePerTokenPriority:        litellmPricing.OutputCostPerTokenPriority,
				CacheCreationPricePerToken:         litellmPricing.CacheCreationInputTokenCost,
				CacheCreationPricePerTokenPriority: litellmPricing.CacheCreationInputTokenCostPriority,
				CacheReadPricePerToken:             litellmPricing.CacheReadInputTokenCost,
				CacheReadPricePerTokenPriority:     litellmPricing.CacheReadInputTokenCostPriority,
				CacheCreation5mPrice:               price5m,
				CacheCreation1hPrice:               price1h,
				SupportsCacheBreakdown:             enableBreakdown,
				LongContextInputThreshold:          litellmPricing.LongContextInputTokenThreshold,
				LongContextThresholdInclusive:      grok47FastPricingID(model) != "" && litellmPricing.LongContextInputTokenThreshold == 200000,
				LongContextInputMultiplier:         litellmPricing.LongContextInputCostMultiplier,
				LongContextOutputMultiplier:        litellmPricing.LongContextOutputCostMultiplier,
				ImageInputPricePerToken:            litellmPricing.InputCostPerImageToken,
				ImageCacheReadPricePerToken:        litellmPricing.CacheReadInputImageTokenCost,
				ImageOutputPricePerToken:           litellmPricing.OutputCostPerImageToken,
			}, true, pricingAt), nil
		}
	}

	// 2. 使用硬编码回退价格
	var fallback *ModelPricing
	if identifiedOnly {
		fallback = s.fallbackPrices[model]
	} else {
		fallback = s.getFallbackPricing(model)
	}
	if fallback != nil {
		// 按模型名去重:每个模型每进程最多打一条 warn,避免热路径每请求刷屏（issue #3394）。
		// model 在函数入口已 ToLower,故 GLM-5.2 / glm-5.2 视为同一条目。
		if _, seen := s.fallbackWarnSeen.LoadOrStore(model, struct{}{}); !seen {
			log.Printf("[Billing] Using fallback pricing for model: %s", model)
		}
		return s.applyModelSpecificPricingPolicyEx(model, fallback, true, pricingAt), nil
	}

	return nil, fmt.Errorf("%w for model: %s", ErrModelPricingUnavailable, model)
}

// GetModelPricingWithChannel 获取模型定价，渠道配置的价格覆盖默认值
// 渠道存在时，未配置的图片输出价格归零（不回退到 LiteLLM）
func (s *BillingService) GetModelPricingWithChannel(model string, channelPricing *ChannelModelPricing) (*ModelPricing, error) {
	pricing, err := s.GetModelPricing(model)
	if err != nil {
		return nil, err
	}
	if channelPricing == nil {
		return pricing, nil
	}
	// 防止修改 fallbackPrices 中的共享指针
	cloned := *pricing
	pricing = &cloned
	applyChannelTokenPriceOverrides(pricing, channelPricing)
	pricing.FastMultiplier = channelPricing.FastMultiplier
	pricing.FlexMultiplier = channelPricing.FlexMultiplier
	// 上游 W service/billing_service.go:1637
	pricing.UltrafastMultiplierOverride = channelPricing.UltrafastMultiplier
	if channelPricing.CacheReadPrice != nil {
		pricing.ImageCacheReadPricePerToken = *channelPricing.CacheReadPrice
	}
	applyChannelImagePriceOverrides(channelPricing, pricing)
	return pricing, nil
}

// channelTierOverridePrice 在渠道覆盖 Standard 价时保留模型目录里显式的
// Fast/Priority 比例。目录没有档位价时返回 0，由通用档位倍率兜底。
func channelTierOverridePrice(baseStandard, baseTier, channelStandard float64) float64 {
	if baseStandard > 0 && baseTier > 0 {
		return channelStandard * (baseTier / baseStandard)
	}
	return 0
}

func applyChannelTokenPriceOverrides(pricing *ModelPricing, channelPricing *ChannelModelPricing) {
	if pricing == nil || channelPricing == nil {
		return
	}
	pricing.ReasoningEffortMultipliers = maps.Clone(channelPricing.ReasoningEffortMultipliers)
	if channelPricing.InputPrice != nil {
		priority := channelTierOverridePrice(pricing.InputPricePerToken, pricing.InputPricePerTokenPriority, *channelPricing.InputPrice)
		pricing.InputPricePerToken = *channelPricing.InputPrice
		pricing.InputPricePerTokenPriority = priority
	}
	if channelPricing.OutputPrice != nil {
		priority := channelTierOverridePrice(pricing.OutputPricePerToken, pricing.OutputPricePerTokenPriority, *channelPricing.OutputPrice)
		pricing.OutputPricePerToken = *channelPricing.OutputPrice
		pricing.OutputPricePerTokenPriority = priority
	}
	if channelPricing.CacheWritePrice != nil {
		priority := channelTierOverridePrice(pricing.CacheCreationPricePerToken, pricing.CacheCreationPricePerTokenPriority, *channelPricing.CacheWritePrice)
		pricing.CacheCreationPricePerToken = *channelPricing.CacheWritePrice
		pricing.CacheCreationPricePerTokenPriority = priority
		pricing.CacheCreationPriceExplicit = true
		pricing.CacheCreation5mPrice = *channelPricing.CacheWritePrice
		if channelPricing.CacheWrite1hPrice == nil {
			// 保持存量配置的既有行为：只配 flat 写价时同时作为 1h 价。
			pricing.CacheCreation1hPrice = *channelPricing.CacheWritePrice
		}
	}
	if channelPricing.CacheWrite1hPrice != nil {
		if pricing.CacheCreation5mPrice <= 0 {
			pricing.CacheCreation5mPrice = pricing.CacheCreationPricePerToken
		}
		pricing.CacheCreation1hPrice = *channelPricing.CacheWrite1hPrice
		pricing.SupportsCacheBreakdown = true
	}
	if channelPricing.CacheWrite12hPrice != nil {
		pricing.CacheCreation12hPricePerToken = channelPricing.CacheWrite12hPrice
	} else if channelPricing.CacheWritePrice != nil {
		// 存量 flat 操作价保持 flat，直到显式配置 12h。
		pricing.CacheCreation12hPricePerToken = nil
	}
	if channelPricing.CacheReadPrice != nil {
		priority := channelTierOverridePrice(pricing.CacheReadPricePerToken, pricing.CacheReadPricePerTokenPriority, *channelPricing.CacheReadPrice)
		pricing.CacheReadPricePerToken = *channelPricing.CacheReadPrice
		pricing.CacheReadPricePerTokenPriority = priority
	}
}

// --- 统一计费入口 ---

// CostInput 统一计费输入
type CostInput struct {
	Ctx                       context.Context
	Model                     string
	GroupID                   *int64 // 用于渠道定价查找
	Group                     *Group
	Tokens                    UsageTokens
	RequestCount              int     // 按次计费时使用
	UsageUnits                float64 // 音频、视频等连续计量单位
	SizeTier                  string  // 按次/图片模式的层级标签（"1K","2K","4K","HD" 等）
	RateMultiplier            float64
	PricingAt                 time.Time // channel time-pricing instant
	ImageRateMultiplier       *float64  // token 计费时可选：图片输入/输出费用使用的独立倍率
	ServiceTier               string    // "priority","flex","" 等
	ReasoningEffort           string
	Resolver                  *ModelPricingResolver // 定价解析器
	Resolved                  *ResolvedPricing      // 可选：预解析的定价结果（避免重复 Resolve 调用）
	LongContextBillingEnabled *bool
	// Exempts the model surcharge while preserving custom pricing intervals.
	DisableModelLongContextPricing bool
}

// CalculateCostUnified 统一计费入口，支持三种计费模式。
// 使用 ModelPricingResolver 解析定价，然后根据 BillingMode 分发计算。
func (s *BillingService) CalculateCostUnified(input CostInput) (*CostBreakdown, error) {
	if input.Resolver == nil {
		// W backend/internal/service/billing_service.go:1721-1734 uses request-time catalog pricing and applies reasoning effort.
		applyLongContextBilling := true
		if input.LongContextBillingEnabled != nil {
			applyLongContextBilling = *input.LongContextBillingEnabled
		}
		pricing, err := s.getModelPricingAt(input.Model, input.PricingAt)
		if err != nil {
			return nil, err
		}
		breakdown := s.computeTokenBreakdown(
			pricing, input.Tokens, input.RateMultiplier, input.ImageRateMultiplier, input.ServiceTier,
			applyLongContextBilling && !input.DisableModelLongContextPricing,
		)
		applyCostBreakdownMultiplier(breakdown, reasoningEffortBillingMultiplier(input.ReasoningEffort, pricing.ReasoningEffortMultipliers))
		return breakdown, nil
	}

	// 优先使用预解析结果，避免重复 Resolve 调用
	resolved := input.Resolved
	if resolved == nil {
		resolved = input.Resolver.Resolve(input.Ctx, PricingInput{
			Model:   input.Model,
			GroupID: input.GroupID,
			Group:   input.Group,
		})
	}

	// 保存时强制 > 0；若仍有负数泄漏（缓存/迁移残留），按 0 处理避免按 1x 误扣。
	if input.RateMultiplier < 0 {
		input.RateMultiplier = 0
	}

	var breakdown *CostBreakdown
	var err error
	switch resolved.Mode {
	case BillingModePerRequest, BillingModeImage, BillingModeVideo:
		breakdown, err = s.calculatePerRequestCost(resolved, input)
		if err == nil && resolved.channelPricing != nil {
			applyCostBreakdownMultiplier(breakdown, reasoningEffortBillingMultiplier(input.ReasoningEffort, resolved.channelPricing.ReasoningEffortMultipliers))
		}
	default: // BillingModeToken
		breakdown, err = s.calculateTokenCost(resolved, input)
	}
	if err == nil && breakdown != nil {
		breakdown.BillingMode = string(resolved.Mode)
		if breakdown.BillingMode == "" {
			breakdown.BillingMode = string(BillingModeToken)
		}
	}
	return breakdown, err
}

// calculateTokenCost 按 token 区间计费
func (s *BillingService) calculateTokenCost(resolved *ResolvedPricing, input CostInput) (*CostBreakdown, error) {
	totalContext := input.Tokens.InputTokens + input.Tokens.CacheCreationTokens + input.Tokens.CacheReadTokens

	pricing := input.Resolver.GetIntervalPricing(resolved, totalContext)
	if pricing == nil {
		return nil, fmt.Errorf("no pricing available for model: %s: %w", input.Model, ErrModelPricingUnavailable)
	}

	pricingAt := input.PricingAt
	if pricingAt.IsZero() {
		pricingAt = timezone.Now()
	}
	forceDefaultRates := resolved.Source == PricingSourceLiteLLM || resolved.Source == PricingSourceFallback
	pricing = s.applyModelSpecificPricingPolicyEx(input.Model, pricing, forceDefaultRates, pricingAt)
	if forceDefaultRates && isDeepSeekModel(input.Model) && !resolved.deepSeekPeakPricingDisabled {
		if multiplier := s.deepseekPeakMultiplier(pricingAt); multiplier > 1 {
			cloned := *pricing
			if !cloned.priceOverrides.Input {
				cloned.InputPricePerToken *= multiplier
			}
			if !cloned.priceOverrides.Output {
				cloned.OutputPricePerToken *= multiplier
			}
			if !cloned.priceOverrides.CacheRead {
				cloned.CacheReadPricePerToken *= multiplier
			}
			pricing = &cloned
		}
	}

	// 长上下文定价仅在无区间定价时应用（区间定价已包含上下文分层）
	applyLongCtx := len(resolved.Intervals) == 0 && !resolved.longContextPricingDisabled && !input.DisableModelLongContextPricing
	if input.LongContextBillingEnabled != nil {
		applyLongCtx = applyLongCtx && *input.LongContextBillingEnabled
	}

	breakdown := s.computeTokenBreakdown(pricing, input.Tokens, input.RateMultiplier, input.ImageRateMultiplier, input.ServiceTier, applyLongCtx)
	applyCostBreakdownMultiplier(breakdown, resolvedChannelTimeMultiplier(resolved, input.PricingAt))
	applyCostBreakdownMultiplier(breakdown, reasoningEffortBillingMultiplier(input.ReasoningEffort, pricing.ReasoningEffortMultipliers))
	return breakdown, nil
}

// computeTokenBreakdown 是 token 计费的核心逻辑，由 calculateTokenCost 和 calculateCostInternal 共用。
// applyLongCtx 控制是否检查长上下文定价（区间定价已自含上下文分层，不需要额外应用）。
func (s *BillingService) computeTokenBreakdown(
	pricing *ModelPricing, tokens UsageTokens,
	rateMultiplier float64, imageRateMultiplier *float64, serviceTier string,
	applyLongCtx bool,
) *CostBreakdown {
	// 保存时强制 > 0；若仍有负数泄漏，按 0 处理避免按 1x 误扣。
	if rateMultiplier < 0 {
		rateMultiplier = 0
	}
	effectiveImageRateMultiplier := rateMultiplier
	if imageRateMultiplier != nil {
		effectiveImageRateMultiplier = *imageRateMultiplier
		if effectiveImageRateMultiplier < 0 {
			effectiveImageRateMultiplier = 0
		}
	}

	inputPrice := pricing.InputPricePerToken
	outputPrice := pricing.OutputPricePerToken
	cacheReadPrice := pricing.CacheReadPricePerToken
	cacheCreationPrice := pricing.CacheCreationPricePerToken
	cacheCreationPricing := pricing
	cacheCreationMultiplier := 1.0
	tierMultiplier := 1.0

	if usePriorityServiceTierPricing(serviceTier, pricing) {
		if pricing.InputPricePerTokenPriority > 0 {
			inputPrice = pricing.InputPricePerTokenPriority
		}
		if pricing.OutputPricePerTokenPriority > 0 {
			outputPrice = pricing.OutputPricePerTokenPriority
		}
		if pricing.CacheReadPricePerTokenPriority > 0 {
			cacheReadPrice = pricing.CacheReadPricePerTokenPriority
		}
		if pricing.CacheCreationPricePerTokenPriority > 0 {
			cacheCreationPrice = pricing.CacheCreationPricePerTokenPriority
		}
		if pricing.CacheCreation12hPricePerToken != nil {
			// Free short writes and free ordinary input have no usable catalog ratio.
			ratio := configuredServiceTierMultiplier(serviceTier, pricing)
			if pricing.CacheCreationPricePerToken > 0 {
				ratio = cacheCreationPrice / pricing.CacheCreationPricePerToken
			} else if pricing.InputPricePerToken > 0 {
				ratio = inputPrice / pricing.InputPricePerToken
			}
			cloned := *pricing
			price := *pricing.CacheCreation12hPricePerToken * ratio
			cloned.CacheCreation12hPricePerToken = &price
			cacheCreationPricing = &cloned
		}
	} else {
		tierMultiplier = configuredServiceTierMultiplier(serviceTier, pricing)
	}

	longContextPricingEligible := applyLongCtx && s.shouldApplySessionLongContextPricing(tokens, pricing)
	var baselineCost *CostBreakdown
	if longContextPricingEligible {
		baselineCost = s.computeTokenBreakdown(pricing, tokens, rateMultiplier, imageRateMultiplier, serviceTier, false)
		// 倍率 ≤0 表示该项未配置（目录/覆写条目可能只写了 input 或 output 一侧），
		// 按 1 计而不是乘 0：乘 0 会把超阈值请求的对应分项算成免费。
		longCtxInputMultiplier := longContextMultiplierOrOne(pricing.LongContextInputMultiplier)
		inputPrice *= longCtxInputMultiplier
		outputPrice *= longContextMultiplierOrOne(pricing.LongContextOutputMultiplier)
		// 缓存读取本质上是输入侧的复用，应与 input 一同应用长上下文倍率；
		// 否则 cache hit 越多，少计的费用越多（见 #2293）。
		cacheReadPrice *= longCtxInputMultiplier
		// 缓存创建（cache_write）也是输入侧操作，三档价格（标准 / 5m / 1h）
		// 都通过 computeCacheCreationCost 直接读取 pricing.*，不会经过这里
		// 的倍率修改，因此显式向下传一个倍率，避免长上下文场景下被漏乘。
		cacheCreationMultiplier = longCtxInputMultiplier
	}

	bd := &CostBreakdown{}
	// 分离图片输入 token 与文本输入 token（多模态 embedding、图片编辑等图文不同价场景）。
	// InputCost 仅计文本输入，图片输入费用单独记入 ImageInputCost，便于对账；总额不变。
	// ImageInputTokens 为 0 时（绝大多数 chat/vision 流量）走原始单价路径，行为不变。
	if tokens.ImageInputTokens > 0 {
		imageInputTokens := tokens.ImageInputTokens
		textInputTokens := tokens.InputTokens - imageInputTokens
		if textInputTokens < 0 {
			textInputTokens = 0
			imageInputTokens = tokens.InputTokens
		}
		imageInputPrice := pricing.ImageInputPricePerToken
		if imageInputPrice == 0 {
			// 未配置图片输入档时回退到文本 input 价（已含 priority / 长上下文调整）
			imageInputPrice = inputPrice
		}
		bd.InputCost = float64(textInputTokens) * inputPrice
		bd.ImageInputCost = float64(imageInputTokens) * imageInputPrice
	} else {
		bd.InputCost = float64(tokens.InputTokens) * inputPrice
	}

	// 分离图片输出 token 与文本输出 token
	textOutputTokens := tokens.OutputTokens - tokens.ImageOutputTokens
	if textOutputTokens < 0 {
		textOutputTokens = 0
	}
	bd.OutputCost = float64(textOutputTokens) * outputPrice

	// 图片输出 token 费用（独立费率）
	if tokens.ImageOutputTokens > 0 {
		imgPrice := pricing.ImageOutputPricePerToken
		if imgPrice == 0 && !pricing.ImageOutputPriceExplicit {
			imgPrice = outputPrice
		}
		bd.ImageOutputCost = float64(tokens.ImageOutputTokens) * imgPrice
	}

	// 缓存创建费用
	bd.CacheCreationCost = s.computeCacheCreationCost(cacheCreationPricing, tokens, cacheCreationPrice, cacheCreationMultiplier)

	imageCached := min(max(tokens.ImageCacheReadTokens, 0), max(tokens.CacheReadTokens, 0))
	imageCachePrice := pricing.ImageCacheReadPricePerToken
	if imageCachePrice == 0 {
		imageCachePrice = cacheReadPrice
	}
	imageCacheCost := float64(imageCached) * imageCachePrice
	bd.CacheReadCost = float64(tokens.CacheReadTokens-imageCached)*cacheReadPrice + imageCacheCost

	if tierMultiplier != 1.0 {
		bd.InputCost *= tierMultiplier
		bd.ImageInputCost *= tierMultiplier
		bd.OutputCost *= tierMultiplier
		bd.ImageOutputCost *= tierMultiplier
		bd.CacheCreationCost *= tierMultiplier
		bd.CacheReadCost *= tierMultiplier
		imageCacheCost *= tierMultiplier
	}

	bd.TotalCost = bd.InputCost + bd.ImageInputCost + bd.OutputCost + bd.ImageOutputCost +
		bd.CacheCreationCost + bd.CacheReadCost
	nonImageCost := bd.InputCost + bd.OutputCost + bd.CacheCreationCost + bd.CacheReadCost - imageCacheCost
	imageCost := bd.ImageInputCost + bd.ImageOutputCost + imageCacheCost
	bd.ActualCost = nonImageCost*rateMultiplier + imageCost*effectiveImageRateMultiplier
	bd.LongContextBillingApplied = baselineCost != nil && bd.ActualCost > baselineCost.ActualCost

	return bd
}

// longContextMultiplierOrOne 把未配置（≤0）的长上下文倍率归一为 1。
func longContextMultiplierOrOne(m float64) float64 {
	if m <= 0 {
		return 1
	}
	return m
}

// computeCacheCreationCost 计算缓存创建费用（OpenAI 30m/12h、Anthropic 5m/1h 或聚合价）。
// multiplier 用于长上下文等场景下的整体价格缩放（普通调用传 1.0 即可）。
func (s *BillingService) computeCacheCreationCost(pricing *ModelPricing, tokens UsageTokens, price, multiplier float64) float64 {
	if cost, ok := openAICacheCreationTTLCost(tokens, price, pricing.CacheCreation12hPricePerToken); ok {
		return cost * multiplier
	}
	if pricing.SupportsCacheBreakdown && (pricing.CacheCreation5mPrice > 0 || pricing.CacheCreation1hPrice > 0) {
		cacheCreation5mTokens, cacheCreation1hTokens := allocateCacheCreationBillingTokens(tokens)
		return float64(cacheCreation5mTokens)*pricing.CacheCreation5mPrice*multiplier +
			float64(cacheCreation1hTokens)*pricing.CacheCreation1hPrice*multiplier
	}
	return float64(tokens.CacheCreationTokens) * price * multiplier
}

// An unclassified remainder is charged at the base 5m write rate. Cap
// contradictory details first and leave the reported counters intact for logs.
func allocateCacheCreationBillingTokens(tokens UsageTokens) (int, int) {
	short, long := normalizeCacheCreationBreakdown(tokens)
	if tokens.CacheCreationTokens > 0 {
		short = tokens.CacheCreationTokens - long
	}
	return short, long
}

// openAICacheCreationTTLCost 计算 OpenAI 30m/12h 缓存写入费用。
// 两个桶互斥且穷尽：只有 30m + 12h == 聚合值时才使用明细，否则回退聚合价。
func openAICacheCreationTTLCost(tokens UsageTokens, shortPrice float64, longPrice *float64) (float64, bool) {
	a, b := tokens.CacheCreation30mTokens, tokens.CacheCreation12hTokens
	if tokens.CacheCreationTokens <= 0 || a < 0 || b < 0 || a > tokens.CacheCreationTokens || b != tokens.CacheCreationTokens-a {
		return 0, false
	}
	p := shortPrice
	if longPrice != nil {
		p = *longPrice
	}
	return float64(a)*shortPrice + float64(b)*p, true
}

// normalizeCacheCreationBreakdown caps contradictory 5m/1h details at the
// reported aggregate while retaining their ratio as closely as integer tokens
// allow. Providers occasionally send stale TTL details during a window switch;
// never bill more cache-write tokens than the aggregate usage.
func normalizeCacheCreationBreakdown(tokens UsageTokens) (int, int) {
	fiveMinutes := tokens.CacheCreation5mTokens
	oneHour := tokens.CacheCreation1hTokens
	aggregate := tokens.CacheCreationTokens
	if fiveMinutes < 0 {
		fiveMinutes = 0
	}
	if oneHour < 0 {
		oneHour = 0
	}
	if aggregate <= 0 || (fiveMinutes <= aggregate && oneHour <= aggregate-fiveMinutes) {
		return fiveMinutes, oneHour
	}

	detailTotal := float64(fiveMinutes) + float64(oneHour)
	normalizedFiveMinutes := math.Round(float64(aggregate) * float64(fiveMinutes) / detailTotal)
	if normalizedFiveMinutes >= float64(aggregate) {
		return aggregate, 0
	}
	fiveMinutes = int(normalizedFiveMinutes)
	return fiveMinutes, aggregate - fiveMinutes
}

// calculatePerRequestCost 按次/图片计费
func (s *BillingService) calculatePerRequestCost(resolved *ResolvedPricing, input CostInput) (*CostBreakdown, error) {
	units := input.UsageUnits
	if units <= 0 {
		count := input.RequestCount
		if count <= 0 {
			count = 1
		}
		units = float64(count)
	}

	var unitPrice float64

	if input.SizeTier != "" {
		unitPrice = input.Resolver.GetRequestTierPrice(resolved, input.SizeTier)
	}

	// 视频层级按分辨率命中、图片层级按尺寸命中，都不能按 token 上下文回退：
	// 回退会永远命中 min_tokens=0 的第一档，导致 2K 误用 1K、720p 误用 480p 的价格。
	if unitPrice == 0 && input.SizeTier == "" && resolved.Mode != BillingModeVideo {
		totalContext := input.Tokens.InputTokens + input.Tokens.CacheCreationTokens + input.Tokens.CacheReadTokens
		unitPrice = input.Resolver.GetRequestTierPriceByContext(resolved, totalContext)
	}

	// 渠道按次定价的纯 token 区间（没有任何尺寸档位标签）允许按上下文命中：
	// 这类配置本来就没有尺寸档位可选，不存在跨档位取价。
	// 仅限渠道来源且非多模态分组；分组定价（含多模态强规范分组）不走这条路径，
	// 图片/视频仍必须精确命中档位，缺档位直接报缺价。
	if unitPrice == 0 && resolved.Mode != BillingModeVideo &&
		channelContextTierAllowed(resolved, input.Group) {
		totalContext := input.Tokens.InputTokens + input.Tokens.CacheCreationTokens + input.Tokens.CacheReadTokens
		unitPrice = input.Resolver.GetRequestTierPriceByContext(resolved, totalContext)
	}

	// 回退到默认按次价格
	if unitPrice == 0 {
		multimodal := false
		if input.Group != nil {
			multimodal = IsMultimodal(input.Group.Platform)
		} else if resolved.channelPricing != nil {
			multimodal = IsMultimodal(resolved.channelPricing.Platform)
		}
		// multimodal 是逐模型定价分组，没有“默认价”：
		// 图片必须精确命中尺寸档位、视频必须精确命中分辨率档位，
		// 缺档位直接报缺价，不能按条目默认价或任何其它档位放行。
		if multimodal {
			return nil, fmt.Errorf("no price configured for tier %q: model=%s mode=%s", input.SizeTier, input.Model, resolved.Mode)
		}
		unitPrice = resolved.DefaultPerRequestPrice
	}

	totalCost := unitPrice * units
	actualCost := totalCost * input.RateMultiplier

	return &CostBreakdown{
		TotalCost:  totalCost,
		ActualCost: actualCost,
	}, nil
}

// channelContextTierAllowed 报告该定价是否属于“渠道来源、非多模态、且按次区间没有尺寸档位标签”的配置。
// 只有这种渠道按次定价才允许按 token 上下文命中区间价；分组定价保持强规范，不参与回退。
func channelContextTierAllowed(resolved *ResolvedPricing, group *Group) bool {
	if resolved == nil || resolved.channelPricing == nil || resolved.Source != PricingSourceChannel {
		return false
	}
	if group != nil && IsMultimodal(group.Platform) {
		return false
	}
	if IsMultimodal(resolved.channelPricing.Platform) {
		return false
	}
	return !requestTiersHaveLabels(resolved.RequestTiers)
}

// requestTiersHaveLabels 报告按次定价条目是否带有尺寸/分辨率档位标签。
// 带标签的条目必须精确命中档位，不能按 token 上下文回退到其它档位；
// 无标签条目通常表示纯 token 区间按次定价，允许按上下文命中。
func requestTiersHaveLabels(tiers []PricingInterval) bool {
	for _, tier := range tiers {
		if strings.TrimSpace(tier.TierLabel) != "" {
			return true
		}
	}
	return false
}

// CalculateCost 计算使用费用
func (s *BillingService) CalculateCost(model string, tokens UsageTokens, rateMultiplier float64) (*CostBreakdown, error) {
	return s.calculateCostInternal(model, tokens, rateMultiplier, "", nil)
}

func (s *BillingService) CalculateCostWithServiceTier(model string, tokens UsageTokens, rateMultiplier float64, serviceTier string) (*CostBreakdown, error) {
	return s.calculateCostInternal(model, tokens, rateMultiplier, serviceTier, nil)
}

func (s *BillingService) calculateCostInternal(model string, tokens UsageTokens, rateMultiplier float64, serviceTier string, channelPricing *ChannelModelPricing) (*CostBreakdown, error) {
	return s.calculateCostInternalWithPolicy(model, tokens, rateMultiplier, nil, serviceTier, channelPricing, true)
}

func (s *BillingService) calculateCostInternalWithPolicy(
	model string,
	tokens UsageTokens,
	rateMultiplier float64,
	imageRateMultiplier *float64,
	serviceTier string,
	channelPricing *ChannelModelPricing,
	longContextBillingEnabled bool,
) (*CostBreakdown, error) {
	var pricing *ModelPricing
	var err error
	if channelPricing != nil {
		pricing, err = s.GetModelPricingWithChannel(model, channelPricing)
	} else {
		pricing, err = s.GetModelPricing(model)
	}
	if err != nil {
		return nil, err
	}

	return s.computeTokenBreakdown(pricing, tokens, rateMultiplier, imageRateMultiplier, serviceTier, longContextBillingEnabled), nil
}

// DeepSeek Pro retains its Pro card at every date; peak pricing is applied separately.
func (s *BillingService) applyModelSpecificPricingPolicyEx(model string, pricing *ModelPricing, forceDeepSeekRates bool, pricingAt time.Time) *ModelPricing {
	if pricing == nil {
		return nil
	}
	if forceDeepSeekRates && isDeepSeekModel(model) {
		cloned := *pricing
		input, output, cacheRead := deepseekFlashOffPeakInputPrice, deepseekFlashOffPeakOutputPrice, deepseekFlashOffPeakCacheRead
		if isDeepSeekProModel(model) {
			input, output, cacheRead = deepseekProOffPeakInputPrice, deepseekProOffPeakOutputPrice, deepseekProOffPeakCacheRead
		}
		if cny := s.CNYOfficialPricing(model); cny != nil {
			input, output, cacheRead = cny.InputPricePerToken, cny.OutputPricePerToken, cny.CacheReadPricePerToken
		}
		if !cloned.priceOverrides.Input {
			cloned.InputPricePerToken = input
		}
		if !cloned.priceOverrides.Output {
			cloned.OutputPricePerToken = output
		}
		if !cloned.priceOverrides.CacheRead {
			cloned.CacheReadPricePerToken = cacheRead
		}
		pricing = &cloned
	}
	pricing = applyHaiku55DefaultPolicy(model, pricing, forceDeepSeekRates)
	pricing = applyOpenAIUltrafastPricingPolicy(model, pricing)
	normalized := normalizeKnownOpenAICodexModel(model)
	isGPT6 := isOpenAIGPT6Model(normalized)
	isGPT56 := isOpenAIGPT56Model(normalized)
	usesLegacyLongContextPricing := usesOpenAILegacyLongContextPricing(normalized)
	if !isGPT6 && !isGPT56 && !usesLegacyLongContextPricing {
		return pricing
	}
	needsLongContextPolicy := (isGPT6 || isGPT56 || usesLegacyLongContextPricing) &&
		(pricing.LongContextInputThreshold <= 0 || pricing.LongContextInputMultiplier <= 0 || pricing.LongContextOutputMultiplier <= 0)
	needsCacheCreationPolicy := (isGPT6 || isGPT56) && !pricing.CacheCreationPriceExplicit && (pricing.CacheCreationPricePerToken <= 0 ||
		(pricing.InputPricePerTokenPriority > 0 && pricing.CacheCreationPricePerTokenPriority <= 0))
	// OpenAI 高价缓存写入模型的 12h 默认价为输入价的 2.5 倍；
	// 渠道显式配置 12h 时不覆盖，渠道仅配 flat 价时由 GetModelPricingWithChannel 保持 flat。
	needsCacheCreation12hPolicy := (isGPT6 || isGPT56) && pricing.CacheCreation12hPricePerToken == nil &&
		(forceDeepSeekRates || !pricing.CacheCreationPriceExplicit)
	needsUltrafastPricingPolicy := openAIModelSupportsUltrafast(normalized)
	if !needsLongContextPolicy && !needsCacheCreationPolicy && !needsCacheCreation12hPolicy && !needsUltrafastPricingPolicy {
		return pricing
	}
	cloned := *pricing
	// W backend/internal/service/billing_service.go:2152-2154 uses PricingAt for GPT-6.2 Ultrafast pricing.
	if needsUltrafastPricingPolicy {
		cloned.UltrafastCostMultiplier = openAIUltrafastMultiplier(normalized, pricingAt)
	}
	if (isGPT6 || isGPT56) && !cloned.CacheCreationPriceExplicit {
		if cloned.CacheCreationPricePerToken <= 0 {
			cloned.CacheCreationPricePerToken = cloned.InputPricePerToken * 1.25
		}
		if cloned.CacheCreationPricePerTokenPriority <= 0 {
			cloned.CacheCreationPricePerTokenPriority = cloned.InputPricePerTokenPriority * 1.25
		}
	}
	if needsCacheCreation12hPolicy {
		price := cloned.InputPricePerToken * 2.5
		cloned.CacheCreation12hPricePerToken = &price
	}
	if isGPT6 || isGPT56 || usesLegacyLongContextPricing {
		if cloned.LongContextInputThreshold <= 0 {
			cloned.LongContextInputThreshold = openAIGPT54LongContextInputThreshold
		}
		if cloned.LongContextInputMultiplier <= 0 {
			cloned.LongContextInputMultiplier = openAIGPT54LongContextInputMultiplier
		}
		if cloned.LongContextOutputMultiplier <= 0 {
			cloned.LongContextOutputMultiplier = openAIGPT54LongContextOutputMultiplier
		}
	}
	return &cloned
}

func (s *BillingService) shouldApplySessionLongContextPricing(tokens UsageTokens, pricing *ModelPricing) bool {
	if pricing == nil || pricing.LongContextInputThreshold <= 0 {
		return false
	}
	if pricing.LongContextInputMultiplier <= 1 && pricing.LongContextOutputMultiplier <= 1 {
		return false
	}
	totalInputTokens := tokens.InputTokens + tokens.CacheCreationTokens + tokens.CacheReadTokens
	if pricing.LongContextThresholdInclusive {
		return totalInputTokens >= pricing.LongContextInputThreshold
	}
	return totalInputTokens > pricing.LongContextInputThreshold
}

func usesOpenAILegacyLongContextPricing(normalized string) bool {
	return normalized == "gpt-5.4" || normalized == "gpt-5.5" || normalized == "gpt-5.5-pro"
}

// CalculateCostWithConfig 使用配置中的默认倍率计算费用
func (s *BillingService) CalculateCostWithConfig(model string, tokens UsageTokens) (*CostBreakdown, error) {
	multiplier := s.cfg.Default.RateMultiplier
	if multiplier <= 0 {
		multiplier = 1.0
	}
	return s.CalculateCost(model, tokens, multiplier)
}

// CalculateCostWithLongContext 计算费用，支持长上下文双倍计费
// threshold: 阈值（如 200000），超过此值的部分按 extraMultiplier 倍计费
// extraMultiplier: 超出部分的倍率（如 2.0 表示双倍）
//
// 示例：缓存 210k + 输入 10k = 220k，阈值 200k，倍率 2.0
// 拆分为：范围内 (200k, 0) + 范围外 (10k, 10k)
// 范围内正常计费，范围外 × 2 计费
func (s *BillingService) CalculateCostWithLongContext(model string, tokens UsageTokens, rateMultiplier float64, threshold int, extraMultiplier float64) (*CostBreakdown, error) {
	// 未启用长上下文计费，直接走正常计费
	if threshold <= 0 || extraMultiplier <= 1 {
		return s.CalculateCost(model, tokens, rateMultiplier)
	}

	// 计算总输入 token（缓存读取 + 新输入）
	total := tokens.CacheReadTokens + tokens.InputTokens
	if total <= threshold {
		return s.CalculateCost(model, tokens, rateMultiplier)
	}

	// 拆分成范围内和范围外
	var inRangeCacheTokens, inRangeInputTokens int
	var outRangeCacheTokens, outRangeInputTokens int

	if tokens.CacheReadTokens >= threshold {
		// 缓存已超过阈值：范围内只有缓存，范围外是超出的缓存+全部输入
		inRangeCacheTokens = threshold
		inRangeInputTokens = 0
		outRangeCacheTokens = tokens.CacheReadTokens - threshold
		outRangeInputTokens = tokens.InputTokens
	} else {
		// 缓存未超过阈值：范围内是全部缓存+部分输入，范围外是剩余输入
		inRangeCacheTokens = tokens.CacheReadTokens
		inRangeInputTokens = threshold - tokens.CacheReadTokens
		outRangeCacheTokens = 0
		outRangeInputTokens = tokens.InputTokens - inRangeInputTokens
	}

	// 范围内部分：正常计费
	inRangeTokens := UsageTokens{
		InputTokens:            inRangeInputTokens,
		OutputTokens:           tokens.OutputTokens, // 输出只算一次
		CacheCreationTokens:    tokens.CacheCreationTokens,
		CacheReadTokens:        inRangeCacheTokens,
		CacheCreation5mTokens:  tokens.CacheCreation5mTokens,
		CacheCreation1hTokens:  tokens.CacheCreation1hTokens,
		CacheCreation30mTokens: tokens.CacheCreation30mTokens,
		CacheCreation12hTokens: tokens.CacheCreation12hTokens,
		ImageOutputTokens:      tokens.ImageOutputTokens,
	}
	// Each segment already has its marginal rate. Applying the catalog ladder again would double-charge it.
	inRangeCost, err := s.calculateCostInternalWithPolicy(model, inRangeTokens, rateMultiplier, nil, "", nil, false)
	if err != nil {
		return nil, err
	}

	// 范围外部分：× extraMultiplier 计费
	outRangeTokens := UsageTokens{
		InputTokens:     outRangeInputTokens,
		CacheReadTokens: outRangeCacheTokens,
	}
	outRangeCost, err := s.calculateCostInternalWithPolicy(model, outRangeTokens, rateMultiplier*extraMultiplier, nil, "", nil, false)
	if err != nil {
		return inRangeCost, fmt.Errorf("out-range cost: %w", err)
	}

	// 合并成本
	return &CostBreakdown{
		InputCost:                 inRangeCost.InputCost + outRangeCost.InputCost,
		ImageInputCost:            inRangeCost.ImageInputCost + outRangeCost.ImageInputCost,
		OutputCost:                inRangeCost.OutputCost,
		ImageOutputCost:           inRangeCost.ImageOutputCost,
		CacheCreationCost:         inRangeCost.CacheCreationCost,
		CacheReadCost:             inRangeCost.CacheReadCost + outRangeCost.CacheReadCost,
		TotalCost:                 inRangeCost.TotalCost + outRangeCost.TotalCost,
		ActualCost:                inRangeCost.ActualCost + outRangeCost.ActualCost,
		LongContextBillingApplied: outRangeCost.ActualCost > 0,
	}, nil
}

// ListSupportedModels 列出所有支持的模型（现在总是返回true，因为有模糊匹配）
func (s *BillingService) ListSupportedModels() []string {
	models := make([]string, 0)
	// 返回回退价格支持的模型系列
	for model := range s.fallbackPrices {
		models = append(models, model)
	}
	return models
}

// IsModelSupported 检查模型是否支持（现在总是返回true，因为有模糊匹配回退）
func (s *BillingService) IsModelSupported(model string) bool {
	// 所有Claude模型都有回退价格支持
	modelLower := strings.ToLower(model)
	return strings.Contains(modelLower, "claude") ||
		strings.Contains(modelLower, "opus") ||
		strings.Contains(modelLower, "sonnet") ||
		strings.Contains(modelLower, "haiku")
}

// GetEstimatedCost 估算费用（用于前端展示）
func (s *BillingService) GetEstimatedCost(model string, estimatedInputTokens, estimatedOutputTokens int) (float64, error) {
	tokens := UsageTokens{
		InputTokens:  estimatedInputTokens,
		OutputTokens: estimatedOutputTokens,
	}

	breakdown, err := s.CalculateCostWithConfig(model, tokens)
	if err != nil {
		return 0, err
	}

	return breakdown.ActualCost, nil
}

// GetPricingServiceStatus 获取价格服务状态
func (s *BillingService) GetPricingServiceStatus() map[string]any {
	if s.pricingService != nil {
		return s.pricingService.GetStatus()
	}
	return map[string]any{
		"model_count":  len(s.fallbackPrices),
		"last_updated": "using fallback",
		"local_hash":   "N/A",
	}
}

// ForceUpdatePricing 强制更新价格数据
func (s *BillingService) ForceUpdatePricing() error {
	if s.pricingService != nil {
		return s.pricingService.ForceUpdate()
	}
	return fmt.Errorf("pricing service not initialized")
}

// ImagePriceConfig 图片计费配置
type ImagePriceConfig struct {
	Price1K *float64 // 1K 尺寸价格（nil 表示使用默认值）
	Price2K *float64 // 2K 尺寸价格（nil 表示使用默认值）
	Price4K *float64 // 4K 尺寸价格（nil 表示使用默认值）
}

// VideoPriceConfig 视频生成计费配置。所有价格均为**每秒**单价（USD/s），与 xAI 官方计费口径一致。
// Grok 平台缺价时回落到内置每秒价；multimodal 平台没有内置价，缺价直接报错。
type VideoPriceConfig struct {
	Platform   string   // 所属分组平台；multimodal 没有内置每秒价，缺价必须报错
	Price480P  *float64 // 480p 每秒价格（nil 表示使用默认值）
	Price720P  *float64 // 720p 每秒价格（nil 表示使用默认值）
	Price1080P *float64 // 1080p 每秒价格（nil 表示使用默认值）
	// ModelPrices is optional per-model-family override: family → resolution → USD/s.
	// When set for a model, it wins over Price* flat columns for that model only.
	ModelPrices map[string]map[string]float64
}

const (
	defaultImageGenerationPrice = 0.134

	defaultGrokImagineImagePrice1K        = 0.02
	defaultGrokImagineImagePrice2K        = 0.02
	defaultGrokImagineImageQualityPrice1K = 0.05
	defaultGrokImagineImageQualityPrice2K = 0.07

	// 视频默认价为 xAI 官方**每秒**输出价格（USD/s），总价 = 每秒价 × 时长（秒）。
	defaultGrokImagineVideoPrice480P    = 0.05
	defaultGrokImagineVideoPrice720P    = 0.07
	defaultGrokImagineVideo15Price480P  = 0.08
	defaultGrokImagineVideo15Price720P  = 0.14
	defaultGrokImagineVideo15Price1080P = 0.25

	// Codex alpha/search 网页搜索单次默认价：OpenAI 官方 web search 定价 $10/1000 次。
	defaultWebSearchPricePerCall = 0.01

	// xAI server-side web/X search and code execution are $5/1000 calls.
	defaultSearchPricePer1k = 5.0

	// Generic realtime defaults to think-fast-1.0; think-fast-2.0 can be
	// configured independently through per-model group/channel pricing.
	defaultAudioRealtimePricePerMin     = 0.05
	defaultAudioTTSPricePerMillionChars = 15.0
	defaultAudioSTTPricePerHour         = 0.10
)

// CalculateWebSearchCost 计算 Codex alpha/search 网页搜索按次费用。
// callCount: 搜索调用次数（每次请求为 1）
// groupPrice: 分组配置的单次价格（nil 表示使用默认价 0.01；0 表示免费）
// rateMultiplier: 分组费率倍数
func (s *BillingService) CalculateWebSearchCost(callCount int, groupPrice *float64, rateMultiplier float64) *CostBreakdown {
	if callCount <= 0 {
		return &CostBreakdown{}
	}
	unitPrice := defaultWebSearchPricePerCall
	if groupPrice != nil && *groupPrice >= 0 {
		unitPrice = *groupPrice
	}
	totalCost := unitPrice * float64(callCount)

	// 应用倍率（保存时强制 > 0；负数按 0 处理避免按 1x 误扣）
	if rateMultiplier < 0 {
		rateMultiplier = 0
	}
	return &CostBreakdown{
		TotalCost:   totalCost,
		ActualCost:  totalCost * rateMultiplier,
		BillingMode: string(BillingModePerRequest),
	}
}

// CalculateSearchCost bills search/tool invocations (e.g. web_search) per 1k calls.
// groupPricePer1k: nil → defaultSearchPricePer1k; explicit 0 → free; >0 → that rate.
func (s *BillingService) CalculateSearchCost(numCalls int, groupPricePer1k *float64, rateMultiplier float64) *CostBreakdown {
	if numCalls <= 0 {
		return &CostBreakdown{}
	}
	pricePer1k := defaultSearchPricePer1k
	if groupPricePer1k != nil {
		if *groupPricePer1k < 0 {
			return &CostBreakdown{}
		}
		pricePer1k = *groupPricePer1k
	}
	if pricePer1k == 0 {
		return &CostBreakdown{}
	}
	if rateMultiplier < 0 {
		rateMultiplier = 0
	}
	unit := pricePer1k / 1000.0
	total := unit * float64(numCalls)
	return &CostBreakdown{
		TotalCost:   total,
		ActualCost:  total * rateMultiplier,
		BillingMode: string(BillingModePerRequest),
	}
}

type audioPriceConfig struct {
	RealtimePerMin *float64
	TTSPerMChars   *float64
	STTPerHour     *float64
}

// CalculateAudioCost supports realtime (per min), tts (per M chars), stt (per hr).
// Missing group prices use defaults; explicit 0 means free for that mode.
func (s *BillingService) CalculateAudioCost(mode string, durationOrUnits float64, groupConfig *audioPriceConfig, rateMultiplier float64) *CostBreakdown {
	if durationOrUnits <= 0 {
		return &CostBreakdown{}
	}
	var unitPrice float64
	switch strings.ToLower(mode) {
	case "realtime":
		unitPrice = defaultAudioRealtimePricePerMin
		if groupConfig != nil && groupConfig.RealtimePerMin != nil {
			unitPrice = *groupConfig.RealtimePerMin
		}
	case "tts":
		unitPrice = defaultAudioTTSPricePerMillionChars
		if groupConfig != nil && groupConfig.TTSPerMChars != nil {
			unitPrice = *groupConfig.TTSPerMChars
		}
	case "stt":
		unitPrice = defaultAudioSTTPricePerHour
		if groupConfig != nil && groupConfig.STTPerHour != nil {
			unitPrice = *groupConfig.STTPerHour
		}
	default:
		return &CostBreakdown{}
	}
	if unitPrice <= 0 {
		return &CostBreakdown{}
	}
	if rateMultiplier < 0 {
		rateMultiplier = 0
	}
	total := unitPrice * durationOrUnits
	return &CostBreakdown{
		TotalCost:   total,
		ActualCost:  total * rateMultiplier,
		BillingMode: string(BillingModePerRequest),
	}
}

// CalculateImageCost 计算图片生成费用
// model: 请求的模型名称（用于获取 LiteLLM 默认价格）
// imageSize: 图片尺寸 "1K", "2K", "4K"
// imageCount: 生成的图片数量
// groupConfig: 分组配置的价格（可能为 nil，表示使用默认值）
// rateMultiplier: 费率倍数
func (s *BillingService) CalculateImageCost(model string, imageSize string, imageCount int, groupConfig *ImagePriceConfig, rateMultiplier float64) *CostBreakdown {
	if imageCount <= 0 {
		return &CostBreakdown{}
	}
	imageSize = NormalizeImageBillingTierOrDefault(imageSize)

	// 获取单价
	unitPrice := s.getImageUnitPrice(model, imageSize, groupConfig)

	// 计算总费用
	totalCost := unitPrice * float64(imageCount)

	// 应用倍率（保存时强制 > 0；负数按 0 处理避免按 1x 误扣）
	if rateMultiplier < 0 {
		rateMultiplier = 0
	}
	actualCost := totalCost * rateMultiplier

	return &CostBreakdown{
		TotalCost:   totalCost,
		ActualCost:  actualCost,
		BillingMode: string(BillingModeImage),
	}
}

// CalculateVideoCost 计算视频生成费用（按秒计费，与 xAI 口径一致）。
// model: 请求的模型名称（用于获取默认价格）
// resolution: 视频分辨率 "480p", "720p", "1080p"
// videoCount: 生成的视频数量
// durationSeconds: 单个视频时长（秒），<=0 时按上游默认时长计
// groupConfig: 分组配置的每秒价格（可能为 nil，表示使用默认值）
// rateMultiplier: 费率倍数
//
// 视频单价只能来自分组视频价或模型内置每秒价。两者都缺失时返回错误，
// 不允许回落到图片价格或用任何硬编码金额猜测视频单价。
func (s *BillingService) CalculateVideoCost(model string, resolution string, videoCount int, durationSeconds int, groupConfig *VideoPriceConfig, rateMultiplier float64) (*CostBreakdown, error) {
	if videoCount <= 0 {
		return &CostBreakdown{}, nil
	}
	resolution = NormalizeVideoBillingResolutionOrDefault(resolution)
	durationSeconds = NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds)

	perSecondPrice, ok := s.getVideoUnitPrice(model, resolution, groupConfig)
	if !ok {
		return nil, fmt.Errorf("video price is not configured: model=%q resolution=%q", model, resolution)
	}
	totalCost := perSecondPrice * float64(durationSeconds) * float64(videoCount)

	if rateMultiplier < 0 {
		rateMultiplier = 0
	}
	actualCost := totalCost * rateMultiplier

	return &CostBreakdown{
		TotalCost:   totalCost,
		ActualCost:  actualCost,
		BillingMode: string(BillingModeVideo),
	}, nil
}

// getImageUnitPrice 获取图片单价
func (s *BillingService) getImageUnitPrice(model string, imageSize string, groupConfig *ImagePriceConfig) float64 {
	// 优先使用分组配置的价格
	if groupConfig != nil {
		switch imageSize {
		case "1K":
			if groupConfig.Price1K != nil {
				return *groupConfig.Price1K
			}
		case "2K":
			if groupConfig.Price2K != nil {
				return *groupConfig.Price2K
			}
		case "4K":
			if groupConfig.Price4K != nil {
				return *groupConfig.Price4K
			}
		}
	}

	// 回退到 LiteLLM 默认价格
	return s.getDefaultImagePrice(model, imageSize)
}

func (s *BillingService) getVideoUnitPrice(model string, resolution string, groupConfig *VideoPriceConfig) (float64, bool) {
	if groupConfig != nil {
		// 逐模型价（groups.video_model_prices）优先于分组级每秒价：
		// multimodal 是逐模型定价分组，它的唯一价格来源就是这张表。
		if price := LookupVideoModelPrice(groupConfig.ModelPrices, model, resolution); price != nil {
			return *price, true
		}
		// multimodal 是逐模型定价分组：分组级视频价不参与计费，也绝不继承 Grok 的
		// 内置每秒价，否则 seedance 等模型会被按 Grok 价静默计费。
		if IsMultimodal(groupConfig.Platform) {
			return 0, false
		}
		switch resolution {
		case VideoBillingResolution480P:
			if groupConfig.Price480P != nil {
				return *groupConfig.Price480P, true
			}
		case VideoBillingResolution720P:
			if groupConfig.Price720P != nil {
				return *groupConfig.Price720P, true
			}
		case VideoBillingResolution1080P:
			if groupConfig.Price1080P != nil {
				return *groupConfig.Price1080P, true
			}
		}
	}

	return getDefaultGrokImagineVideoPrice(model, resolution)
}

// getDefaultImagePrice 获取 LiteLLM 默认图片价格
func (s *BillingService) getDefaultImagePrice(model string, imageSize string) float64 {
	if price, ok := getDefaultGrokImagineImagePrice(model, imageSize); ok {
		return price
	}

	basePrice := 0.0

	// 从 PricingService 获取 output_cost_per_image
	if s.pricingService != nil {
		pricing := s.pricingService.GetModelPricing(model)
		if pricing != nil && pricing.OutputCostPerImage > 0 {
			basePrice = pricing.OutputCostPerImage
		}
	}

	// 如果没有找到价格，使用硬编码默认值（$0.134，来自 gemini-3-pro-image-preview）
	if basePrice <= 0 {
		basePrice = defaultImageGenerationPrice
	}

	// 2K 尺寸 1.5 倍，4K 尺寸翻倍
	if imageSize == "2K" {
		return basePrice * 1.5
	}
	if imageSize == "4K" {
		return basePrice * 2
	}

	return basePrice
}

func getDefaultGrokImagineImagePrice(model string, imageSize string) (float64, bool) {
	model = strings.ToLower(strings.TrimSpace(model))
	switch model {
	case "grok-imagine-image-quality":
		return getGrokImagineImageTierPrice(
			imageSize,
			defaultGrokImagineImageQualityPrice1K,
			defaultGrokImagineImageQualityPrice2K,
		), true
	case "grok-imagine", "grok-imagine-image", "grok-imagine-edit":
		return getGrokImagineImageTierPrice(
			imageSize,
			defaultGrokImagineImagePrice1K,
			defaultGrokImagineImagePrice2K,
		), true
	default:
		return 0, false
	}
}

func getGrokImagineImageTierPrice(imageSize string, price1K float64, price2K float64) float64 {
	switch NormalizeImageBillingTierOrDefault(imageSize) {
	case ImageBillingSize1K:
		return price1K
	case ImageBillingSize2K, ImageBillingSize4K:
		return price2K
	default:
		return price2K
	}
}

func getDefaultGrokImagineVideoPrice(model string, resolution string) (float64, bool) {
	model = strings.ToLower(strings.TrimSpace(model))
	switch {
	case strings.HasPrefix(model, "grok-imagine-video-1.5"):
		switch NormalizeVideoBillingResolutionOrDefault(resolution) {
		case VideoBillingResolution480P:
			return defaultGrokImagineVideo15Price480P, true
		case VideoBillingResolution720P:
			return defaultGrokImagineVideo15Price720P, true
		case VideoBillingResolution1080P:
			return defaultGrokImagineVideo15Price1080P, true
		default:
			return defaultGrokImagineVideo15Price480P, true
		}
	case strings.HasPrefix(model, "grok-imagine-video"):
		switch NormalizeVideoBillingResolutionOrDefault(resolution) {
		case VideoBillingResolution480P:
			return defaultGrokImagineVideoPrice480P, true
		case VideoBillingResolution720P, VideoBillingResolution1080P:
			return defaultGrokImagineVideoPrice720P, true
		default:
			return defaultGrokImagineVideoPrice480P, true
		}
	default:
		return 0, false
	}
}

const minimaxM3LongContextInputThreshold = 512_000
