//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGeminiToolCallBoundary(t *testing.T) {
	t.Run("different name starts a new block", func(t *testing.T) {
		var b geminiToolCallBoundary
		b.observe(map[string]any{"name": "lookup", "args": map[string]any{"q": "a"}})
		require.True(t, b.startsNewBlock("lookup", `{"q":"a"}`, `{"q":"a"}`, map[string]any{"name": "search"}))
	})

	t.Run("same name with different id starts a new block", func(t *testing.T) {
		var b geminiToolCallBoundary
		b.observe(map[string]any{"name": "lookup", "id": "call-1", "args": map[string]any{"q": "a"}})
		require.True(t, b.startsNewBlock("lookup", `{"q":"a"}`, `{"q":"b"}`, map[string]any{"name": "lookup", "id": "call-2"}))
	})

	t.Run("same name and id keeps the block", func(t *testing.T) {
		var b geminiToolCallBoundary
		b.observe(map[string]any{"name": "lookup", "id": "call-1", "args": map[string]any{"q": "a"}})
		require.False(t, b.startsNewBlock("lookup", `{"q":"a"}`, `{"q":"ab"}`, map[string]any{"name": "lookup", "id": "call-1"}))
	})

	t.Run("anonymous native object args are independent calls", func(t *testing.T) {
		var b geminiToolCallBoundary
		b.observe(map[string]any{"name": "lookup", "args": map[string]any{"q": "a"}})
		// 对象参数代表一次完整调用，同名同参也应视为独立的新调用。
		require.True(t, b.startsNewBlock("lookup", `{"q":"a"}`, `{"q":"a"}`, map[string]any{"name": "lookup", "args": map[string]any{"q": "a"}}))
	})

	t.Run("string args accumulate without splitting", func(t *testing.T) {
		var b geminiToolCallBoundary
		b.observe(map[string]any{"name": "lookup", "args": `{"q":"a`})
		require.False(t, b.startsNewBlock("lookup", `{"q":"a`, `{"q":"ab"}`, map[string]any{"name": "lookup", "args": `{"q":"ab"}`}))
	})

	t.Run("empty seen json keeps the block", func(t *testing.T) {
		var b geminiToolCallBoundary
		require.False(t, b.startsNewBlock("lookup", `not-json`, `{"q":"a"}`, map[string]any{"name": "lookup"}))
	})
}

func TestGeminiToolCallArgsJSON(t *testing.T) {
	require.Equal(t, "{}", geminiToolCallArgsJSON(nil))
	require.Equal(t, "{}", geminiToolCallArgsJSON("  "))
	require.Equal(t, `{"q":"a"}`, geminiToolCallArgsJSON(`{"q":"a"}`))
	require.Equal(t, `{"q":"a"}`, geminiToolCallArgsJSON(map[string]any{"q": "a"}))
}
