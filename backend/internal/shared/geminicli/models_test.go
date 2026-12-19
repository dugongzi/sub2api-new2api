package geminicli

import "testing"

func TestDefaultModels_ContainsImageModels(t *testing.T) {
	t.Parallel()

	byID := make(map[string]Model, len(DefaultModels))
	for _, model := range DefaultModels {
		byID[model.ID] = model
	}

	required := []string{
		"gemini-2.5-flash-image",
		"gemini-3.1-flash-image",
		"gemini-3.1-flash-lite-image",
		"gemini-4-carbon",
		"gemini-4-hydrogen",
		"gemini-4-neon",
	}

	for _, id := range required {
		if _, ok := byID[id]; !ok {
			t.Fatalf("expected curated Gemini model %q to exist", id)
		}
	}
	for _, retired := range []string{"gemini-2.5-flash", "gemini-2.5-pro", "gemini-4-argon"} {
		if _, ok := byID[retired]; ok {
			t.Errorf("unexpected default model %q", retired)
		}
	}
}
