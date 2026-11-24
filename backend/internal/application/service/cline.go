package service

import "github.com/DR-lin-eng/sub2api-no2api/internal/modules/cline"

// Cline 是多模型聚合平台：OpenAI 兼容的 Chat Completions 端点，只提供 Chat
// Completions（Responses 与 Anthropic 入站由网关转换）。同一个 API Key 下有两个
// 互不影响的额度来源（钱包），由模型名决定扣哪一个：cline-pass/* 走 ClinePass
// 订阅，cline-free/* 免费模型只有逐模型每日额度，其余按量扣积分。
// 协议细节、钱包归属与错误分类见 internal/modules/cline，本文件只保留平台识别。

const (
	// DefaultClineTestModel 是连接测试的默认模型（按量积分，价格低、长期在售）。
	DefaultClineTestModel = "deepseek/deepseek-v4-flash"
	// DefaultClinePassTestModel 是订阅了 ClinePass 的账号连接测试的默认模型。
	DefaultClinePassTestModel = "cline-pass/glm-5.3-flash"

	// clinePassRateLimitKey / clineCreditsRateLimitKey 是两个钱包的模型级冷却键：
	// 命中后该钱包的全部模型都不再调度到该账号，另一边不受影响。
	clinePassRateLimitKey    = cline.PassRateLimitKey
	clineCreditsRateLimitKey = cline.CreditsRateLimitKey
)

// IsCline 报告账号是否为 Cline 平台账号。
func (a *Account) IsCline() bool {
	return a != nil && a.Platform == PlatformCline
}

// clineAccountAPISupported 报告账号能否查询积分余额与 ClinePass 用量：API Key 账号且
// 推理端点指向官方主机。自定义中转的 Key 不发往官方账号接口。
func (a *Account) clineAccountAPISupported() bool {
	return a.IsCline() && a.Type == AccountTypeAPIKey && cline.IsOfficialHost(a.GetOpenAIBaseURL())
}

// clinePassSubscribed 报告最近一次用量探测是否显示账号订阅了 ClinePass（有窗口快照）。
func (a *Account) clinePassSubscribed() bool {
	if a == nil || a.Extra == nil {
		return false
	}
	for _, suffix := range []string{cnExtraSuffix5hUsed, cnExtraSuffixWeeklyUsed, cnExtraSuffixMonthlyUsed} {
		if value, ok := a.Extra[cnExtraKey(PlatformCline, suffix)]; ok && value != nil {
			return true
		}
	}
	return false
}
