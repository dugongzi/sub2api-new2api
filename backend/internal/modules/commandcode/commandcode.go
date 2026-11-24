// Package commandcode 描述 Command Code Provider API 的只读查询协议与额度语义。
//
// Command Code 的积分与用量窗口来自 /alpha 下四个只读接口（官方 CLI /usage 同源）：
//
//	GET /alpha/whoami                          -> {user, org}；个人账户 org 为 null
//	GET /alpha/billing/credits[?orgId=]        -> {credits:{monthlyCredits, purchasedCredits, freeCredits},
//	                                               windowLimits:{limited, fiveHour, weekly}}
//	GET /alpha/billing/subscriptions[?orgId=]  -> {data:{planId, currentPeriodStart, currentPeriodEnd}}
//	GET /alpha/usage/summary[?orgId=][&since=] -> {totalCost, totalMonthlyCredits}
//
// 积分单位为美元。windowLimits 与 credits 平级；fiveHour / weekly 的 used、cap 为积分，
// resetAt 为 epoch 毫秒；limited=false（按量计费）时没有滚动窗口。月度窗口上游只给
// 剩余量（credits.monthlyCredits），上限按「本周期已用 + 剩余」还原。
//
// 本模块只做协议层工作：JSON 解码、窗口/积分换算与套餐名映射，不发请求、不访问数据库，
// 也不依赖 application/transport/infrastructure。HTTP 调用、Extra 快照持久化与冷却
// 编排由 application/service 负责。
package commandcode

import (
	"bytes"
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	apiHost = "api.commandcode.ai"

	// APIBase 是 Command Code Provider API 的基址；用量查询在 /alpha 前缀下。
	APIBase = "https://" + apiHost

	WhoamiPath        = "/alpha/whoami"
	CreditsPath       = "/alpha/billing/credits"
	SubscriptionsPath = "/alpha/billing/subscriptions"
	UsageSummaryPath  = "/alpha/usage/summary"

	// ExtraSuffixPurchasedCredits 记录充值积分，供阈值停调与 429 冷却判断滚动窗口
	// 是否生效（有充值积分时上游跳过窗口检查）。
	ExtraSuffixPurchasedCredits = "purchased_credits"

	// Currency 是积分计价的币种。
	Currency = "USD"
)

// IsOfficialHost 报告 URL 是否指向官方 Command Code API 主机。
func IsOfficialHost(target string) bool {
	parsed, err := url.Parse(strings.TrimSpace(target))
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "https") && strings.EqualFold(parsed.Hostname(), apiHost)
}

// Number 兼容数字与数字字符串。
type Number float64

// UnmarshalJSON 同时接受 JSON 数字与数字字符串；null 与空值按 0 处理。
func (n *Number) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*n = 0
		return nil
	}
	if data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return err
		}
		*n = Number(v)
		return nil
	}
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*n = Number(v)
	return nil
}

// Window 是一个滚动用量窗口：used / cap 为积分，resetAt 为 epoch 毫秒。
type Window struct {
	Used    Number `json:"used"`
	Cap     Number `json:"cap"`
	ResetAt Number `json:"resetAt"`
}

// Credits 是各类积分余额（美元）。
type Credits struct {
	MonthlyCredits   Number `json:"monthlyCredits"`
	PurchasedCredits Number `json:"purchasedCredits"`
	FreeCredits      Number `json:"freeCredits"`
}

// WindowLimits 与 credits 平级；limited=false 表示按量计费，没有滚动窗口。
type WindowLimits struct {
	Limited  bool    `json:"limited"`
	FiveHour *Window `json:"fiveHour"`
	Weekly   *Window `json:"weekly"`
}

// CreditsPayload 是 /alpha/billing/credits 的响应体。
type CreditsPayload struct {
	Credits      *Credits     `json:"credits"`
	WindowLimits WindowLimits `json:"windowLimits"`
}

// SubscriptionPayload 是 /alpha/billing/subscriptions 的响应体。
type SubscriptionPayload struct {
	Data struct {
		PlanID             string `json:"planId"`
		CurrentPeriodStart string `json:"currentPeriodStart"`
		CurrentPeriodEnd   string `json:"currentPeriodEnd"`
	} `json:"data"`
}

// SummaryPayload 是 /alpha/usage/summary 的响应体。
type SummaryPayload struct {
	TotalCost           *Number `json:"totalCost"`
	TotalMonthlyCredits *Number `json:"totalMonthlyCredits"`
}

// Usage 是一次取数的汇总；Subscription / Summary 取数失败时为 nil，并置
// PeriodFetchFailed：此时无从判断月度窗口是否存在，不能当作没有月度窗口。
type Usage struct {
	Credits           CreditsPayload
	Subscription      *SubscriptionPayload
	Summary           *SummaryPayload
	PeriodFetchFailed bool
}

// Tier 是一个可消费的用量窗口档位；ResetAt 为空表示无重置时间。
type Tier struct {
	Window      string
	UsedPercent float64
	ResetAt     string
}

// planNames 与官方 CLI 的 planId 展示名一致；未收录的原样展示。
var planNames = map[string]string{
	"individual-go":       "Go",
	"individual-goat":     "GOAT",
	"individual-pro":      "Pro",
	"individual-pro-v1":   "Pro",
	"individual-provider": "Provider",
	"individual-max":      "Max",
	"individual-ultra":    "Ultra",
	"teams-pro":           "Teams Pro",
}

// Tiers 返回 5h / weekly（限额套餐）与月度窗口。
func (u *Usage) Tiers() []Tier {
	if u == nil {
		return nil
	}
	var tiers []Tier
	limits := u.Credits.WindowLimits
	if limits.Limited {
		for _, item := range []struct {
			window string
			limit  *Window
		}{
			{window: "5h", limit: limits.FiveHour},
			{window: "weekly", limit: limits.Weekly},
		} {
			if item.limit == nil || item.limit.Cap <= 0 {
				continue
			}
			tiers = append(tiers, Tier{
				Window:      item.window,
				UsedPercent: Percent(float64(item.limit.Used), float64(item.limit.Cap)),
				ResetAt:     MillisToRFC3339(int64(item.limit.ResetAt)),
			})
		}
	}
	if u.Summary != nil && u.Subscription != nil && u.Credits.Credits != nil {
		used := 0.0
		switch {
		case u.Summary.TotalMonthlyCredits != nil:
			used = float64(*u.Summary.TotalMonthlyCredits)
		case u.Summary.TotalCost != nil:
			used = float64(*u.Summary.TotalCost)
		}
		if limit := used + float64(u.Credits.Credits.MonthlyCredits); limit > 0 {
			tiers = append(tiers, Tier{
				Window:      "monthly",
				UsedPercent: Percent(used, limit),
				ResetAt:     NormalizeResetTime(u.Subscription.Data.CurrentPeriodEnd),
			})
		}
	}
	return tiers
}

// PlanName 返回套餐展示名；无订阅时为空串。
func (u *Usage) PlanName() string {
	if u == nil || u.Subscription == nil {
		return ""
	}
	planID := strings.TrimSpace(u.Subscription.Data.PlanID)
	if name, ok := planNames[planID]; ok {
		return name
	}
	return planID
}

// Balance 返回可用积分合计（套餐剩余 + 充值 + 赠送，美元），保留 4 位小数。
func (u *Usage) Balance() float64 {
	if u == nil || u.Credits.Credits == nil {
		return 0
	}
	c := u.Credits.Credits
	total := float64(c.MonthlyCredits + c.PurchasedCredits + c.FreeCredits)
	return math.Round(total*10000) / 10000
}

// PurchasedCredits 返回充值积分；无积分数据时为 0。
func (u *Usage) PurchasedCredits() float64 {
	if u == nil || u.Credits.Credits == nil {
		return 0
	}
	return float64(u.Credits.Credits.PurchasedCredits)
}

// Percent 计算已用百分比并保留 2 位小数；下限为 0，不裁剪上限。
func Percent(used, limit float64) float64 {
	percent := used / limit * 100
	if percent < 0 {
		percent = 0
	}
	return math.Round(percent*100) / 100
}

// MillisToRFC3339 把秒级（<1e12）或毫秒级时间戳转为 RFC3339 字符串；非正返回空串。
func MillisToRFC3339(n int64) string {
	if n <= 0 {
		return ""
	}
	var ms int64
	if n < 1_000_000_000_000 {
		ms = n * 1000
	} else {
		ms = n
	}
	return time.UnixMilli(ms).UTC().Format(time.RFC3339)
}

// NormalizeResetTime 把上游重置时间（ISO8601 字符串 / 秒级 / 毫秒级数字）归一化为
// RFC3339 字符串；无法识别或非正时间戳返回空串。
func NormalizeResetTime(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for _, format := range []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
	} {
		if ts, err := time.Parse(format, s); err == nil {
			return ts.UTC().Format(time.RFC3339)
		}
	}
	return ""
}
