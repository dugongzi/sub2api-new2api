package openai

import (
	"fmt"
	"strings"
)

// CanonicalizeOpenAIModelAliasSpelling normalizes GPT/Codex names without stripping effort suffixes.
func CanonicalizeOpenAIModelAliasSpelling(model string) string {
	model = strings.TrimSpace(model)
	if slash := strings.LastIndexByte(model, '/'); slash >= 0 {
		model = strings.TrimSpace(model[slash+1:])
	}
	model = strings.ToLower(strings.ReplaceAll(model, "_", "-"))
	model = strings.Join(strings.Fields(model), "-")
	for strings.Contains(model, "--") {
		model = strings.ReplaceAll(model, "--", "-")
	}
	if strings.HasPrefix(model, "gpt5") {
		model = "gpt-5" + strings.TrimPrefix(model, "gpt5")
	}
	if strings.HasPrefix(model, "gpt6") {
		model = "gpt-6" + strings.TrimPrefix(model, "gpt6")
	}
	if !strings.HasPrefix(model, "gpt-") && !strings.Contains(model, "codex") {
		return ""
	}
	for _, replacement := range []struct{ from, to string }{
		{"gpt-61sol", "gpt-6.1-sol"},
		{"gpt-61terra", "gpt-6.1-terra"},
		{"gpt-62sol", "gpt-6.2-sol"},
		{"gpt-62astra", "gpt-6.2-astra"},
		{"gpt-63astra", "gpt-6.3-astra"},
		{"gpt-6.3astra", "gpt-6.3-astra"},
		{"gpt-6.1sol", "gpt-6.1-sol"},
		{"gpt-6.1terra", "gpt-6.1-terra"},
		{"gpt-6.2sol", "gpt-6.2-sol"},
		{"gpt-6.2astra", "gpt-6.2-astra"},
	} {
		model = strings.ReplaceAll(model, replacement.from, replacement.to)
	}
	return model
}

// GPT62ModelID recognizes disabled effort suffixes so request validation can reject them.
func GPT62ModelID(model string) string {
	return reasoningModelID(model, "gpt-6.2-sol", "gpt-6.2-astra")
}

func GPT61ModelID(model string) string {
	return reasoningModelID(model, "gpt-6.1-sol", "gpt-6.1-terra")
}

// ResponsesToolModelID returns the model whose tools require the Responses API.
func ResponsesToolModelID(model string) string {
	if id := GPT63ModelID(model); id != "" {
		return id
	}
	return reasoningModelID(model, "gpt-6.1-sol", "gpt-6.1-terra", "gpt-6.2-sol", "gpt-6.2-astra")
}

func ValidateGPT61ReasoningEffort(model, effort string) error {
	if err := ValidateGPT63ReasoningEffort(model, effort); err != nil {
		return err
	}
	base := GPT61ModelID(model)
	if base == "" {
		base = GPT62ModelID(model)
	}
	if base == "" {
		return nil
	}
	effort = strings.ToLower(strings.TrimSpace(effort))
	unsupported := effort == "minimal" || (effort == "none" && base != "gpt-6.1-terra")
	if unsupported {
		return fmt.Errorf("%s does not support reasoning effort %q; use low, medium, high, xhigh or max", base, effort)
	}
	return nil
}

func reasoningModelID(model string, bases ...string) string {
	model = CanonicalizeOpenAIModelAliasSpelling(model)
	for _, base := range bases {
		if model == base {
			return base
		}
		if suffix, ok := strings.CutPrefix(model, base+"-"); ok {
			switch suffix {
			case "none", "minimal", "low", "medium", "high", "xhigh", "max", "openai-compact":
				return base
			}
		}
	}
	return ""
}

func ValidateGPT62ReasoningEffort(model, effort string) error {
	switch strings.ToLower(strings.TrimSpace(effort)) {
	case "none", "minimal":
		if base := GPT62ModelID(model); base != "" {
			return fmt.Errorf("%s does not support reasoning effort %q; use low, medium, high, xhigh or max", base, effort)
		}
	}
	return nil
}
