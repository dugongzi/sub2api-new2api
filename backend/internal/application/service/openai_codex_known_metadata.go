package service

import (
	"encoding/json"

	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/modelcatalog"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
)

func decodeCodexDescriptor(raw []byte) modelcatalog.Descriptor {
	var descriptor modelcatalog.Descriptor
	if err := json.Unmarshal(raw, &descriptor); err != nil {
		panic(err)
	}
	return descriptor
}

var codexTerraMetadata = decodeCodexDescriptor(openai.CodexGPT61TerraMetadata)
var codexGPT62Metadata = map[string]modelcatalog.Descriptor{
	"gpt-6.2-sol":   decodeCodexDescriptor(openai.CodexGPT62SolMetadata),
	"gpt-6.2-astra": decodeCodexDescriptor(openai.CodexGPT62AstraMetadata),
}

// Return a request-owned descriptor; upstream presence and administrator overrides still win.
func codexKnownModelFallback(id string) modelcatalog.Descriptor {
	fallback := modelcatalog.KnownFallback(id)
	if descriptor := codexGPT62Metadata[openai.GPT62ModelID(id)]; descriptor != nil {
		return modelcatalog.Fill(descriptor, fallback)
	}
	if openai.IsGPT61TerraModelSpelling(id) {
		return modelcatalog.Fill(codexTerraMetadata, fallback)
	}
	return fallback
}
