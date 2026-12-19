package claude

import (
	"slices"
	"testing"
)

func TestDefaultModelsKeepActiveTestSelection(t *testing.T) {
	ids := DefaultModelIDs()
	if !slices.Contains(ids, DefaultTestModel) {
		t.Fatalf("test model %q is not selectable", DefaultTestModel)
	}
	for _, retired := range []string{"claude-opus-4-5-20251101", "claude-sonnet-4-5-20250929"} {
		if slices.Contains(ids, retired) {
			t.Errorf("unexpected default model %q", retired)
		}
	}
}
