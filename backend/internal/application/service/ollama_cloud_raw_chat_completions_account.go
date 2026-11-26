package service

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai_compat"
)

// isOllamaCloudRawChatCompletionsAccount 判定账号是否以 raw CC 直转方式出站到
// Ollama Cloud：openai 平台 + APIKey + openai_responses_mode 归一化后为
// force_chat_completions，且带 Ollama Cloud usage extra 或 base_url 指向 ollama.com。
//
// 来源：W 仓库 openai_gateway_ollama_cloud_cc_reasoning.go:16-48。P2 仅移植
// max_tokens clamp 所需的账号判定辅助函数；该文件里的 reasoning 归一化钩子
// （applyOllamaCloudRawChatCompletionsRequest/Response/SSELine 与
// normalizeOllamaCloudChatCompletions*）仍未移植，见 docs/PORT_PROGRESS.md。
func isOllamaCloudRawChatCompletionsAccount(account *Account) bool {
	if account == nil || account.Platform != PlatformOpenAI || account.Type != AccountTypeAPIKey {
		return false
	}
	mode, _ := account.Extra[openai_compat.ExtraKeyResponsesMode].(string)
	if openai_compat.NormalizeResponsesSupportMode(mode) != openai_compat.ResponsesSupportModeForceChatCompletions {
		return false
	}
	if accountHasOllamaCloudUsageExtra(account) {
		return true
	}
	if account.Credentials == nil {
		return false
	}
	baseURL, _ := account.Credentials["base_url"].(string)
	return isOllamaCloudBaseURL(baseURL)
}

func accountHasOllamaCloudUsageExtra(account *Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	for _, key := range []string{
		OllamaCloudUsageSessionExtraKey,
		OllamaCloudUsageAutoRefreshExtraKey,
		OllamaCloudUsageSnapshotExtraKey,
	} {
		if _, ok := account.Extra[key]; ok {
			return true
		}
	}
	return false
}
