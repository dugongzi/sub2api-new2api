package service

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
// 本地偏离：L 没有 W 的 provider_profile.go（归 G6，是否映射待定），因此
//   - 第 2 级的“供应商是否提供原生端点”用 accountSupportsNativeUpstreamProtocol
//     基于 L 既有的 SupportsNativeCNResponses / defaultCNProtocolBaseURL 判定；
//   - catalog（W model_protocol_catalog.go 的上游目录协议）暂未接入，参数保留以对齐 W 签名；
//   - Cline 只有 Chat Completions，沿用 L resolveAccountUpstreamProtocol 的判定。
//
// 目前仅供 Codex manifest 补全使用（与 W completeAPIKeyCodexModelsManifestMetadata 一致）；
// 三个入站入口仍走各自既有分流，未改为调用本函数。
func resolveUpstreamProtocol(account *Account, inbound, model string, catalog []string) string {
	_ = catalog
	if account.routesByModel() {
		return account.resolveModelRoutedProtocolFor(model, inbound)
	}
	if account.IsCline() {
		return APIProtocolChatCompletions
	}
	if account.IsAdaptiveAPIProtocol() {
		if account.accountSupportsNativeUpstreamProtocol(inbound) {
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

// accountSupportsNativeUpstreamProtocol 是 W providerSupportsProtocol 的本地等价判定
// （W provider_profile.go:249）：Chat Completions 恒有；Responses 看
// SupportsNativeCNResponses；Anthropic 看是否有配置或默认的 Anthropic 端点。
func (a *Account) accountSupportsNativeUpstreamProtocol(protocol string) bool {
	if a == nil {
		return false
	}
	switch protocol {
	case APIProtocolChatCompletions:
		return true
	case APIProtocolResponses:
		return a.SupportsNativeCNResponses()
	case APIProtocolAnthropic:
		return a.GetCNProtocolBaseURL(APIProtocolAnthropic) != "" || a.defaultCNProtocolBaseURL(APIProtocolAnthropic) != ""
	default:
		return false
	}
}

// resolveModelRoutedProtocol 返回按模型分流账号对该模型的首选上游协议（不考虑入站协议），
// 供连接测试等没有入站协议的场景使用。参照 W upstream_protocol_routing.go:53。
func (a *Account) resolveModelRoutedProtocol(model string) string {
	return a.resolveModelRoutedProtocolFor(model, "")
}
