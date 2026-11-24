package service

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/cline"
)

// Cline 上游错误的响应式处理。错误分类与文案判定见 internal/modules/cline
// （对齐官方错误说明 https://docs.cline.bot/api/errors 与 Cline 客户端错误分类）。
//
// 作用范围：积分与 ClinePass 是同一个 Key 下互不影响的两个钱包，一边超限只冷却该边的
// 全部模型（模型级冷却键，见 clineWalletRateLimitKey），不停整个账号；钱包按请求模型
// 判定——cline-pass/* 请求只会被订阅额度拒绝，其余付费模型只会被积分拒绝。

const (
	clinePassLimitReason       = "cline_pass_limit"
	clinePassUnavailableReason = "cline_pass_unavailable"
	clineSpendLimitReason      = "cline_spend_limit"
	clineInferenceCapReason    = "cline_inference_cap"
	clineFreeModelLimitReason  = "cline_free_model_limit"
	clineCreditsReason         = "cline_credits_exhausted"

	// clineLimitRecheck 是无法得知重置时间时的冷却：到期后由下一次请求重新确认
	// （管理员可能调高上限、订阅可能续费、滚动窗口逐步释放）。
	clineLimitRecheck = time.Hour
	// ClinePass 7 天 / 30 天窗口没有用量快照时的冷却：窗口滚动释放，时间点无从得知，
	// 冷却较长但远短于窗口，由下一次请求或用量探测重新确认。
	clinePassWeeklyRecheck  = 6 * time.Hour
	clinePassMonthlyRecheck = 24 * time.Hour
	// clinePassMaxCooldown 限制按快照重置时间冷却的上限（最长的 30 天窗口）。
	clinePassMaxCooldown = 31 * 24 * time.Hour
	// clineFreeModelMaxCooldown 是从免费模型文案解析出的重置时长上限（每日额度）。
	clineFreeModelMaxCooldown = 25 * time.Hour
)

// clinePassLimitCooldown 冷却到用量快照中该窗口的重置时间；没有可用快照时按窗口估计。
func clinePassLimitCooldown(account *Account, window string, now time.Time) time.Duration {
	if account != nil && account.Extra != nil {
		resetKey := map[string]string{
			"5h":      cnExtraSuffix5hReset,
			"weekly":  cnExtraSuffixWeeklyReset,
			"monthly": cnExtraSuffixMonthlyReset,
		}[window]
		if resetAt := parseSchedulingResetAt(account.Extra[cnExtraKey(PlatformCline, resetKey)]); resetAt != nil {
			if wait := resetAt.Sub(now); wait > 0 && wait <= clinePassMaxCooldown {
				return wait
			}
		}
	}
	switch window {
	case "monthly":
		return clinePassMonthlyRecheck
	case "weekly":
		return clinePassWeeklyRecheck
	default:
		return clineLimitRecheck
	}
}

// clineFreeModelResetAfter 解析 "try again in 3h 20m"；无法解析或超出上限时返回 0。
func clineFreeModelResetAfter(body []byte) time.Duration {
	text := string(body)
	loc := clineTryAgainPattern.FindStringIndex(text)
	if loc == nil {
		return 0
	}
	after := parseOpenCodeGoUsageLimitResetDuration("resets in " + text[loc[1]:])
	if after <= 0 || after > clineFreeModelMaxCooldown {
		return 0
	}
	return after
}

// handleClineError 处理已识别的 Cline 上游错误：冷却对应钱包（或免费模型本身），不停
// 整个账号。handled=false 时由调用方继续走默认逻辑。
func (s *RateLimitService) handleClineError(
	ctx context.Context,
	account *Account,
	statusCode int,
	responseBody []byte,
	upstreamMsg string,
) bool {
	kind, limitMessage := cline.ParseError(responseBody)
	if kind == cline.ErrorNone && statusCode == http.StatusPaymentRequired {
		// 402 只会来自积分不足（ClinePass 超限走 429 等其他状态码）。
		kind = cline.CreditsExhausted
	}
	if kind == cline.ErrorNone {
		return false
	}
	now := time.Now()
	modelKey := modelRateLimitKeyForUpstreamModelNotFound(ctx, account, tempUnschedulableModel(ctx, nil))

	scope := modelKey
	if kind != cline.FreeModelLimit {
		if scope = cline.WalletRateLimitKey(modelKey); scope == "" {
			scope = cline.ErrorWallet(kind)
		}
	}
	if scope == "" {
		return false
	}

	var cooldown time.Duration
	var reason string
	switch kind {
	case cline.CreditsExhausted:
		cooldown, reason = s.cnBalanceCooldownDuration(), clineCreditsReason
	case cline.SpendLimit:
		cooldown, reason = clineLimitRecheck, clineSpendLimitReason
	case cline.InferenceCap:
		cooldown, reason = clineLimitRecheck, clineInferenceCapReason
		if scope == clinePassRateLimitKey {
			cooldown = clinePassLimitCooldown(account, "5h", now)
		}
	case cline.PassLimit:
		cooldown, reason = clinePassLimitCooldown(account, cline.PassWindow([]byte(limitMessage)), now), clinePassLimitReason
	case cline.PassUnavailable:
		cooldown, reason = clineLimitRecheck, clinePassUnavailableReason
	case cline.FreeModelLimit:
		cooldown, reason = clineFreeModelResetAfter([]byte(limitMessage)), clineFreeModelLimitReason
		if cooldown <= 0 {
			cooldown = clineLimitRecheck
		}
	}
	until := now.Add(cooldown)
	if msg := strings.TrimSpace(upstreamMsg); msg != "" {
		reason += ": " + msg
	}

	setAccountModelRateLimitSnapshot(account, scope, until, reason, now)
	if err := s.accountRepo.SetModelRateLimit(ctx, account.ID, scope, until, reason); err != nil {
		slog.Warn("cline_limit_set_failed", "account_id", account.ID, "scope", scope, "error", err)
		return false
	}
	slog.Info("cline_limit", "account_id", account.ID, "scope", scope, "model", modelKey,
		"status_code", statusCode, "until", until.UTC())
	return true
}

// clineTryAgainPattern 匹配免费模型的 "try again in …" 重置时长文案。
var clineTryAgainPattern = regexp.MustCompile(`(?i)\btry\s+again\s+in\s+`)
