package service

import "slices"

// Command Code / Cline 的上游协议分流。
//
// 源仓库把这部分收敛在 provider_profile.go + upstream_protocol_routing.go 的
// resolveUpstreamProtocol 里，本地没有 provider profile 抽象层，因此只把
// Command Code / Cline 需要的最小判定放在本文件，不改动 Kimi / 智谱 / DeepSeek /
// MiniMax 既有的 adaptive 分支（见 openai_gateway_chat_completions.go）。
//
// Command Code 的模型端点分布（见 internal/modules/commandcode）：
//   - Claude 系模型只在 /messages（Anthropic Messages）提供，发往其他端点返回 400；
//   - GPT 同时提供 /responses 与 /chat/completions；
//   - 其余模型只保证 /chat/completions。
//
// Cline 只提供 /chat/completions，Responses 与 Anthropic 入站由网关转换。

// DefaultCommandCodeProtocolRules 是 Command Code 的内置分流表：Claude 只走
// Anthropic；GPT 同时支持 Responses 与 Chat Completions（入站同协议直通，其余入站
// 首选 Responses）；其余模型只保证 Chat Completions。
func DefaultCommandCodeProtocolRules() []OpenCodeGoProtocolRule {
	return []OpenCodeGoProtocolRule{
		{Pattern: "claude-*", Protocol: APIProtocolAnthropic},
		{Pattern: "gpt-*", Protocol: APIProtocolResponses, Protocols: []string{APIProtocolResponses, APIProtocolChatCompletions}},
	}
}

// routesByModel 报告账号是否按模型名分流上游协议（多模型聚合平台）。
// Cline 只有 Chat Completions，不走按模型分流。
func (a *Account) routesByModel() bool {
	if a == nil {
		return false
	}
	switch a.Platform {
	case PlatformOpenCodeGo, PlatformCommandCode:
		return true
	default:
		return false
	}
}

// modelRoutedProtocolRules 返回按模型分流账号的协议规则：账号显式配置的
// credentials.protocol_rules 优先（Command Code / OpenCode 共用同一字段），
// 否则用平台内置表。
func (a *Account) modelRoutedProtocolRules() []OpenCodeGoProtocolRule {
	if rules, configured := a.openCodeGoProtocolRules(); configured {
		return rules
	}
	switch a.Platform {
	case PlatformOpenCodeGo:
		return defaultOpenCodeProtocolRules(a.GetOpenCodeAccountMode())
	case PlatformCommandCode:
		return DefaultCommandCodeProtocolRules()
	default:
		return nil
	}
}

// resolveModelRoutedProtocolFor 按模型名解析按模型分流账号的上游协议：显式 pinned
// 协议直接生效；否则取该模型支持的协议集合，入站协议在其中时同协议直通（省去一次
// 协议转换），不在时走首选协议；规则未命中回落 Chat Completions。
func (a *Account) resolveModelRoutedProtocolFor(model, inbound string) string {
	if a == nil {
		return APIProtocolChatCompletions
	}
	switch proto := a.GetAPIProtocol(); proto {
	case APIProtocolChatCompletions, APIProtocolAnthropic, APIProtocolResponses:
		return proto
	}
	set, ok := matchOpenCodeGoProtocolRuleSet(model, a.modelRoutedProtocolRules())
	if !ok {
		return APIProtocolChatCompletions
	}
	if slices.Contains(set, inbound) {
		return inbound
	}
	return set[0]
}

// resolveAccountUpstreamProtocol 返回 Command Code / Cline / OpenCode 的上游协议；
// 其他平台返回空串，由各入口沿用既有判定逻辑。
func resolveAccountUpstreamProtocol(account *Account, inbound, model string) string {
	if account == nil {
		return ""
	}
	if account.routesByModel() {
		return account.resolveModelRoutedProtocolFor(model, inbound)
	}
	if account.IsCline() {
		return APIProtocolChatCompletions
	}
	return ""
}
