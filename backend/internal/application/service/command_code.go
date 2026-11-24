package service

import "github.com/DR-lin-eng/sub2api-no2api/internal/modules/commandcode"

// Command Code 是多模型聚合平台：同一 API Key 下按模型分流到 Anthropic Messages /
// Responses / Chat Completions 三种原生端点，积分按量计费，订阅套餐另有 5 小时 /
// 每周滚动窗口。协议细节与额度换算见 internal/modules/commandcode，本文件只保留
// 平台识别与网关侧默认值。

// DefaultCommandCodeTestModel 是管理端连接测试未指定模型时使用的模型（Chat Completions）。
const DefaultCommandCodeTestModel = "deepseek/deepseek-v4-flash"

// commandCodeExtraSuffixPurchasedCredits 记录充值积分，供阈值停调与 429 冷却判断
// 滚动窗口是否生效（有充值积分时上游跳过窗口检查）。
const commandCodeExtraSuffixPurchasedCredits = commandcode.ExtraSuffixPurchasedCredits

// IsCommandCode 报告账号是否为 Command Code 平台账号。
func (a *Account) IsCommandCode() bool {
	return a != nil && a.Platform == PlatformCommandCode
}

// commandCodeUsageSupported 报告账号能否查询 Command Code 用量：API Key 账号且推理
// 端点指向官方主机。自定义中转的 Key 不发往官方用量接口。
func (a *Account) commandCodeUsageSupported() bool {
	return a.IsCommandCode() && a.Type == AccountTypeAPIKey && commandcode.IsOfficialHost(a.GetOpenAIBaseURL())
}
