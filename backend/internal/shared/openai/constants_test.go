package openai

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGPT62DefaultModels(t *testing.T) {
	var models []Model
	for _, m := range DefaultModels {
		if strings.HasPrefix(m.ID, "gpt-6.2") {
			models = append(models, m)
		}
	}
	require.Equal(t, []Model{
		{ID: "gpt-6.2-sol", Object: "model", Created: 1794873600, OwnedBy: "openai", Type: "model", DisplayName: "GPT-6.2 Sol"},
		{ID: "gpt-6.2-astra", Object: "model", Created: 1794873600, OwnedBy: "openai", Type: "model", DisplayName: "GPT-6.2 Astra"},
	}, models)

	ids := DefaultModelIDs()
	for i, id := range ids {
		if id == "gpt-5.6-luna" {
			require.GreaterOrEqual(t, len(ids)-i-1, 3)
			require.Equal(t, []string{"gpt-6.3-astra", "gpt-6.2-sol", "gpt-6.2-astra"}, ids[i+1:i+4])
			return
		}
	}
	t.Fatal("missing gpt-5.6-luna in default model IDs")
}

func TestDefaultModelsIncludeBareGPT56Alias(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-5.6")
}

func TestDefaultModelsIncludeGPT6Astra(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-6-astra")
}

func TestDefaultModelsIncludeGPT61Sol(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-6.1-sol")
}

func TestDefaultModelsIncludeGPT61Terra(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-6.1-terra")
}

func TestDefaultModelsIncludeGPT6SolAndLuna(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-6-sol")
	require.Contains(t, DefaultModelIDs(), "gpt-6-luna")
}

func TestDefaultModelsPreserveAccountTestDefault(t *testing.T) {
	require.NotEmpty(t, DefaultModels)
	require.Equal(t, "gpt-5.6-sol", DefaultModels[0].ID)
}

func TestDefaultModelsIncludeGPTImage25(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-image-2.5-flare")
	require.Contains(t, DefaultModelIDs(), "gpt-image-2.5-sunburst")
}

func TestDefaultModelsIncludeGPTImage26(t *testing.T) {
	require.Contains(t, DefaultModelIDs(), "gpt-image-2.6-flare")
	require.Contains(t, DefaultModelIDs(), "gpt-image-2.6-sunburst")
}
