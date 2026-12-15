package service

// isOllamaCloudRawChatCompletionsAccount 判定账号是否以 raw CC 直转方式出站到
// Ollama Cloud：openai 平台 + APIKey + openai_responses_mode 归一化后为
// force_chat_completions，且带 Ollama Cloud usage extra 或 base_url 指向 ollama.com。
//
// 来源：W 仓库 openai_gateway_ollama_cloud_cc_reasoning.go:16-48。reasoning 归一化钩子
// （applyOllamaCloudRawChatCompletionsRequest/Response/SSELine 与
// normalizeOllamaCloudChatCompletions*）在同名文件的本地版本中，见
// openai_gateway_ollama_cloud_cc_reasoning.go。
// isOllamaCloudDeepSeekUpstream 判断本次出站是否命中 Ollama Cloud 上托管的
// DeepSeek 模型：出站 base_url 是 Ollama Cloud（GetOpenAIBaseURL，与
// clampOllamaCloudUpstreamMaxTokens 的取值一致）且映射后的出站模型是 DeepSeek 系。
// 不看 platform / account.Type / responses-mode，不读 usage extra；同一分组内
// 官方 DeepSeek 账号（api.deepseek.com）不命中，保持字节级透传。后续其它出站
// 路径复用同一判定。nil account / 空模型返回 false。
func isOllamaCloudDeepSeekUpstream(account *Account, upstreamModel string) bool {
	if account == nil {
		return false
	}
	if !isOllamaCloudOutboundBaseURL(account.GetOpenAIBaseURL()) {
		return false
	}
	return isDeepSeekModel(upstreamModel)
}
