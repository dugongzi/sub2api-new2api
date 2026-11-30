package service

import "slices"

// resolveUpstreamProtocol 决定 OpenAI 网关本次请求发往上游的协议
// （chat_completions / responses / anthropic）。只做判断，不改写请求体、不发请求。
//
// 参照 W backend/internal/service/upstream_protocol_routing.go:32，优先级相同：
//  1. 按模型分流的供应商（OpenCode、Command Code）：沿用 L 的
//     resolveModelRoutedProtocolFor（显式 api_protocol 优先，其次 protocol_rules / 内置规则）；
//  2. adaptive：供应商提供入站协议的原生端点则走同协议，否则回落 Chat Completions；
//  3. 显式 anthropic 协议 → Anthropic；
//  4. shouldForwardOpenAIResponsesViaRawChatCompletions → Chat Completions；
//  5. 其余 → Responses。
//
// 本地偏离：
//   - 第 2 级按 W 调用 provider_profile.go 的 providerSupportsProtocol（G6 合入后替换原 L 等价判定）；
//   - catalog 为 W model_protocol_catalog.go 的上游目录协议（已移植，经 resolveUpstreamProtocolFor 传入）；
//   - Cline 只有 Chat Completions，沿用 L resolveAccountUpstreamProtocol 的判定。
//
// 目前仅供 Codex manifest 补全使用（与 W completeAPIKeyCodexModelsManifestMetadata 一致）；
// 三个入站入口仍走各自既有分流，未改为调用本函数。
func resolveUpstreamProtocol(account *Account, inbound, model string, catalog []string) string {
	if account.routesByModel() {
		return account.resolveModelRoutedProtocolFor(model, inbound, catalog)
	}
	if account.IsCline() {
		return APIProtocolChatCompletions
	}
	if account.IsAdaptiveAPIProtocol() {
		if account.providerSupportsProtocol(inbound) {
			return inbound
		}
		return APIProtocolChatCompletions
	}
	if account.IsAnthropicProtocol() {
		return APIProtocolAnthropic
	}
	if shouldForwardOpenAIResponsesViaRawChatCompletions(account) {
		return APIProtocolChatCompletions
	}
	return APIProtocolResponses
}

// resolveModelRoutedProtocol 返回按模型分流账号对该模型的首选上游协议（不考虑入站协议），
// 供连接测试等没有入站协议的场景使用。参照 W upstream_protocol_routing.go:53。
func (a *Account) resolveModelRoutedProtocol(model string) string {
	return a.resolveModelRoutedProtocolFor(model, "", nil)
}

// modelProtocolSet 逐字移植自 W backend/internal/service/upstream_protocol_routing.go:79-109。
// 偏差：W opencode_go.go 将规则辅助改名为 configuredProtocolRules / matchProtocolRuleSet /
// matchProtocolRules / normalizeProtocolSet / isNativeUpstreamProtocol；L 仍为
// openCodeGoProtocolRules / matchOpenCodeGoProtocolRuleSet / matchOpenCodeGoProtocolRules /
// normalizeOpenCodeGoProtocolSet / isNativeOpenCodeGoProtocol，函数体逐行一致（仅内部辅助名不同）。
//
// modelProtocolSet 返回模型支持的上游协议集合（首项为首选），来源依次为：
//  1. 账号 protocol_rules 中命中的规则（管理员显式配置）；
//  2. 上游模型目录（catalog）：首选沿用内置规则对该模型的首选（在集合内时），否则取目录首项；
//  3. profile 内置规则——仅在账号未配置 protocol_rules 时，已配置但未命中视为有意不走内置规则；
//  4. Chat Completions，避免落入 Responses 转换链。
func (a *Account) modelProtocolSet(model string, catalog []string) []string {
	rules, configured := a.openCodeGoProtocolRules()
	if configured {
		if set, ok := matchOpenCodeGoProtocolRuleSet(model, rules); ok {
			return set
		}
	}
	profileRules := a.providerProfile().Endpoints(a.GetCredential("account_mode")).ProtocolRules
	if set := a.supportedCatalogProtocols(catalog); len(set) > 0 {
		preferred := matchOpenCodeGoProtocolRules(model, profileRules)
		if slices.Contains(set, preferred) {
			return normalizeOpenCodeGoProtocolSet(preferred, set)
		}
		return set
	}
	if !configured {
		if set, ok := matchOpenCodeGoProtocolRuleSet(model, profileRules); ok {
			return set
		}
	}
	return []string{APIProtocolChatCompletions}
}

// supportedCatalogProtocols 逐字移植自 W upstream_protocol_routing.go:111-120（isNativeUpstreamProtocol
// 对应 L isNativeOpenCodeGoProtocol）：过滤出账号接入模式确有原生端点的目录协议。
func (a *Account) supportedCatalogProtocols(catalog []string) []string {
	out := make([]string, 0, len(catalog))
	for _, protocol := range catalog {
		if isNativeOpenCodeGoProtocol(protocol) && a.providerSupportsProtocol(protocol) && !slices.Contains(out, protocol) {
			out = append(out, protocol)
		}
	}
	return out
}
