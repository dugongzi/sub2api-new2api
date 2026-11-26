package service

import "strings"

func gpt61CompatBase(model string) string {
	if !strings.Contains(model, "6.1") {
		return ""
	}
	switch base := normalizeKnownOpenAICodexModel(model); base {
	case "gpt-6.1-sol", "gpt-6.1-terra":
		return base
	}
	return ""
}
func requiresResponsesForToolCalls(model string) bool { return gpt61CompatBase(model) != "" }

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
