package antigravity

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCleanJSONSchema_AllOfRequiredOrder(t *testing.T) {
	for range 64 {
		schema := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":  map[string]any{"type": "string"},
				"mode":  map[string]any{"type": "string"},
				"start": map[string]any{"type": "integer"},
				"end":   map[string]any{"type": "integer"},
				"limit": map[string]any{"type": "integer"},
			},
			"required": []any{"path", "mode"},
			"allOf": []any{
				map[string]any{"required": []any{"start", "path", "limit"}},
				map[string]any{"required": []any{"limit", "end"}},
			},
		}

		require.Equal(t, []any{"path", "mode", "end", "limit", "start"}, CleanJSONSchema(schema)["required"])
	}
}
