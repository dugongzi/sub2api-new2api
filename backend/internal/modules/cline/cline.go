// Package cline 描述 Cline API 的账号查询协议、双钱包额度语义与上游错误分类。
//
// Cline 的积分余额与 ClinePass 用量来自账号接口（Cline 控制台与客户端同源），账号
// API Key 可直接访问（Bearer <key>；实测带 workos: 前缀反而 401）：
//
//	GET /api/v1/users/me                     -> {id, email, ...}
//	GET /api/v1/users/{id}/balance           -> {balance, userId}
//	GET /api/v1/users/me/plan/usage-limits   -> {limits:[{type, percentUsed, resetsAt?}]}
//
// 响应包在 {success, error, data} 信封里。balance 单位为百万分之一积分（1 积分 = 1
// 美元），按 Cline 的展示精度保留 4 位小数。usage-limits 的 type 为 five_hour /
// weekly / monthly，percentUsed 为 0-100，窗口未开始时没有 resetsAt；未订阅时返回
// 404 或空列表。
//
// 同一个 API Key 下有两个互不影响的额度来源（钱包），由模型名决定扣哪一个：
//   - 积分：cline-pass/* 与 cline-free/* 以外的模型按量扣账户积分；
//   - ClinePass 订阅：cline-pass/* 模型，受 5 小时 / 7 天 / 30 天三档滚动用量上限限制；
//   - cline-free/* 免费模型不扣任何一边，只有逐模型的每日额度。
//
// 本模块只做协议层工作：路径/常量、JSON 解码、钱包归属与错误分类，不发请求、不访问
// 数据库，也不依赖 application/transport/infrastructure。
package cline

import (
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	// APIHost 是官方 Cline API 主机。
	APIHost = "api.cline.bot"
	// APIBase 是官方 Cline API 基址。
	APIBase = "https://api.cline.bot"

	UsersMePath     = "/api/v1/users/me"
	UsageLimitsPath = "/api/v1/users/me/plan/usage-limits"

	// PassModelPrefix / FreeModelPrefix 决定请求模型属于哪个钱包。
	PassModelPrefix = "cline-pass/"
	FreeModelPrefix = "cline-free/"

	// PassRateLimitKey / CreditsRateLimitKey 是两个钱包的模型级冷却键：命中后该钱包的
	// 全部模型都不再调度到该账号，另一边不受影响。
	PassRateLimitKey    = "cline:pass"
	CreditsRateLimitKey = "cline:credits"

	// Currency 是积分计价币种。
	Currency = "USD"
)

// UserBalancePath 返回指定用户的积分余额端点。
func UserBalancePath(userID string) string {
	return "/api/v1/users/" + url.PathEscape(userID) + "/balance"
}

// IsOfficialHost 报告 URL 是否指向官方 Cline API 主机。
func IsOfficialHost(target string) bool {
	parsed, err := url.Parse(strings.TrimSpace(target))
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "https") && strings.EqualFold(parsed.Hostname(), APIHost)
}

// WalletRateLimitKey 返回模型所属钱包的冷却键；免费模型不属于任何钱包，返回空串。
func WalletRateLimitKey(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	switch {
	case model == "":
		return ""
	case strings.HasPrefix(model, PassModelPrefix):
		return PassRateLimitKey
	case strings.HasPrefix(model, FreeModelPrefix):
		return ""
	default:
		return CreditsRateLimitKey
	}
}

// BalanceUSD 把上游百万分之一积分余额换算为美元，保留 4 位小数。
func BalanceUSD(micro float64) float64 {
	return math.Round(micro/100) / 10000
}

// WindowName 把 usage-limits 的 type 映射为窗口名；未知类型返回 false。
func WindowName(apiType string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(apiType)) {
	case "five_hour":
		return "5h", true
	case "weekly":
		return "weekly", true
	case "monthly":
		return "monthly", true
	default:
		return "", false
	}
}

// Tier 是一个可消费的用量窗口档位；ResetAt 为 RFC3339，空表示无重置时间。
type Tier struct {
	Window      string
	UsedPercent float64
	ResetAt     string
}

// LimitsResponse 是 usage-limits 去掉信封后的 data。
type LimitsResponse struct {
	Limits []struct {
		Type        string   `json:"type"`
		PercentUsed *float64 `json:"percentUsed"`
		ResetsAt    string   `json:"resetsAt"`
	} `json:"limits"`
}

// Tiers 把 usage-limits 响应解析为窗口档位；无法识别的条目跳过。
func (r LimitsResponse) Tiers() []Tier {
	var tiers []Tier
	for _, item := range r.Limits {
		window, ok := WindowName(item.Type)
		if !ok || item.PercentUsed == nil {
			continue
		}
		tiers = append(tiers, Tier{
			Window:      window,
			UsedPercent: *item.PercentUsed,
			ResetAt:     NormalizeResetAt(item.ResetsAt),
		})
	}
	return tiers
}

// NormalizeResetAt 把上游 resetsAt 归一化为 RFC3339；无法解析返回空串。
func NormalizeResetAt(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for _, format := range []string{time.RFC3339Nano, time.RFC3339} {
		if ts, err := time.Parse(format, s); err == nil {
			return ts.UTC().Format(time.RFC3339)
		}
	}
	return ""
}

// ErrorKind 是 Cline 上游错误的分类；由官方错误说明与客户端错误分类对齐。
type ErrorKind int

const (
	// ErrorNone 表示不是可识别的 Cline 限额错误。
	ErrorNone ErrorKind = iota
	// CreditsExhausted 积分不足（402 insufficient_credits）：冷却积分钱包。
	CreditsExhausted
	// SpendLimit 组织花费上限（429 SPEND_LIMIT_EXCEEDED）。
	SpendLimit
	// InferenceCap 推理额度上限（INFERENCE_CAP_ERROR），归属由请求模型所在钱包决定。
	InferenceCap
	// PassLimit ClinePass 滚动用量上限：冷却到对应窗口的重置时间。
	PassLimit
	// PassUnavailable 没有可用的 ClinePass 订阅（未订阅或组织账户）。
	PassUnavailable
	// FreeModelLimit 免费模型的每日额度：只限当前模型。
	FreeModelLimit
)

// errorEnvelope 只取结构化 error.code / error.message 与 details 中的同名子字段。
type errorEnvelope struct {
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Details struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"details"`
	} `json:"error"`
}

// ParseError 返回错误分类与命中的限额消息，后者用于解析窗口和重试时间。
func ParseError(body []byte) (ErrorKind, string) {
	var env errorEnvelope
	if err := json.Unmarshal(body, &env); err != nil || env.Error == nil {
		return ErrorNone, ""
	}
	if kind := classifyCode(env.Error.Code); kind != ErrorNone {
		return kind, ""
	}
	// 官方客户端也识别 details.code 中的组织花费上限。
	if classifyCode(env.Error.Details.Code) == SpendLimit {
		return SpendLimit, ""
	}
	for _, message := range []string{env.Error.Message, env.Error.Details.Message} {
		if strings.TrimSpace(message) == "" {
			continue
		}
		if kind := ClassifyLimitMessage(message); kind != ErrorNone {
			return kind, message
		}
	}
	return ErrorNone, ""
}

func classifyCode(code string) ErrorKind {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "insufficient_credits":
		return CreditsExhausted
	case "spend_limit_exceeded":
		return SpendLimit
	case "inference_cap_error":
		return InferenceCap
	default:
		return ErrorNone
	}
}

// ClassifyLimitMessage 按官方固定文案识别限额消息。
func ClassifyLimitMessage(message string) ErrorKind {
	text := strings.ToLower(message)
	switch {
	case strings.Contains(text, "organization accounts cannot use individual model inference subscriptions"),
		strings.Contains(text, "the user is not subscribed to required model plan"):
		return PassUnavailable
	case strings.Contains(text, "free limit reached on model"):
		return FreeModelLimit
	case passLimitPattern.MatchString(message):
		return PassLimit
	default:
		return ErrorNone
	}
}

// ErrorWallet 返回错误本身指明的钱包冷却键，用于请求模型未知的情况。
func ErrorWallet(kind ErrorKind) string {
	switch kind {
	case PassLimit, PassUnavailable, InferenceCap:
		return PassRateLimitKey
	case CreditsExhausted, SpendLimit:
		return CreditsRateLimitKey
	default:
		return ""
	}
}

var (
	// passLimitPattern 与 Cline 客户端的判定一致："you have reached your" 开头、
	// "please try again later." 结尾，中间含 "clinepass limit"。
	passLimitPattern = regexp.MustCompile(`(?is)you have reached your(.*?)clinepass limit.*?please try again later\.`)
)

// PassWindow 返回 ClinePass 超限文案所指的窗口（5h / weekly / monthly）。
func PassWindow(body []byte) string {
	match := passLimitPattern.FindSubmatch(body)
	if match == nil {
		return "5h"
	}
	window := strings.ToLower(string(match[1]))
	switch {
	case strings.Contains(window, "month"):
		return "monthly"
	case strings.Contains(window, "week"):
		return "weekly"
	default:
		return "5h"
	}
}
