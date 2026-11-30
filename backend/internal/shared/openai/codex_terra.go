package openai

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// Source: openai/codex 126a0ee92ed2c5e73cd8a8f7e37563e8527552d7.
//
//go:embed codex_gpt61_terra.json
var CodexGPT61TerraMetadata []byte

//go:embed codex_gpt62_sol.json
var CodexGPT62SolMetadata []byte

// CodexGPT61SolMetadata is the complete official descriptor from openai/codex
// b1e72963c3b71a9265a551e54beff078384efed9, codex-rs/models-manager/models.json.
//
//go:embed codex_gpt61_sol.json
var CodexGPT61SolMetadata []byte

//go:embed codex_gpt62_astra.json
var CodexGPT62AstraMetadata []byte

var codexTerraInstructions = codexInstructionsTemplate(CodexGPT61TerraMetadata)
var codexGPT62Instructions = map[string]string{
	"gpt-6.2-sol":   codexInstructionsTemplate(CodexGPT62SolMetadata),
	"gpt-6.2-astra": codexInstructionsTemplate(CodexGPT62AstraMetadata),
}

func codexInstructionsTemplate(raw []byte) string {
	var descriptor struct {
		ModelMessages struct {
			InstructionsTemplate string `json:"instructions_template"`
		} `json:"model_messages"`
	}
	if err := json.Unmarshal(raw, &descriptor); err != nil {
		panic(err)
	}
	return descriptor.ModelMessages.InstructionsTemplate
}

func IsGPT61TerraModelSpelling(model string) bool {
	model = strings.ToLower(strings.TrimSpace(model))
	if slash := strings.LastIndexByte(model, '/'); slash >= 0 {
		model = model[slash+1:]
	}
	model = strings.ReplaceAll(model, "_", "-")
	if strings.HasPrefix(model, "gpt6") {
		model = "gpt-6" + strings.TrimPrefix(model, "gpt6")
	}
	if model == "gpt-6.1-terra" {
		return true
	}
	suffix, ok := strings.CutPrefix(model, "gpt-6.1-terra-")
	if !ok {
		return false
	}
	switch suffix {
	case "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra", "openai-compact":
		return true
	}
	return false
}

// IsGPT6SolOrLunaModelSpelling recognizes official IDs and existing local effort/compact suffixes.
// 参照 W backend/internal/pkg/openai/constants.go:215。
func IsGPT6SolOrLunaModelSpelling(model string) bool {
	canonical := CanonicalizeOpenAIModelAliasSpelling(model)
	for _, base := range []string{"gpt-6-sol", "gpt-6-luna"} {
		if canonical == base {
			return true
		}
		suffix, ok := strings.CutPrefix(canonical, base+"-")
		if ok {
			switch suffix {
			case "none", "low", "medium", "high", "xhigh", "max", "openai-compact":
				return true
			}
		}
	}
	return false
}

// IsGPT61SolModelSpelling recognizes the published model and local effort/compact
// spellings. Invalid effort suffixes remain identifiable for request validation.
// 参照 W backend/internal/pkg/openai/constants.go:253。
func IsGPT61SolModelSpelling(model string) bool {
	canonical := CanonicalizeOpenAIModelAliasSpelling(model)
	if canonical == "gpt-6.1-sol" {
		return true
	}
	suffix, ok := strings.CutPrefix(canonical, "gpt-6.1-sol-")
	if !ok {
		return false
	}
	switch suffix {
	case "none", "minimal", "low", "medium", "high", "xhigh", "max", "openai-compact":
		return true
	default:
		return false
	}
}
