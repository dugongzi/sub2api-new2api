package service

import (
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
)

func gpt61CompatBase(model string) string {
	if base := openai.GPT61ModelID(model); base != "" {
		return base
	}
	return openai.GPT62ModelID(model)
}

func requiresResponsesForToolCalls(model string) bool {
	return openai.ResponsesToolModelID(model) != ""
}

// isOpenAIGPT6SolOrLunaModel 识别 gpt-6-sol / gpt-6-luna 的官方 ID 与本地
// effort / compact 后缀拼写（对应 W 的 openai.IsGPT6SolOrLunaModelSpelling）。
func isOpenAIGPT6SolOrLunaModel(model string) bool {
	canonical := canonicalizeOpenAIModelAliasSpelling(model)
	for _, base := range []string{"gpt-6-sol", "gpt-6-luna"} {
		if canonical == base {
			return true
		}
		if suffix, ok := strings.CutPrefix(canonical, base+"-"); ok {
			switch suffix {
			case "none", "low", "medium", "high", "xhigh", "max", "openai-compact":
				return true
			}
		}
	}
	return false
}
