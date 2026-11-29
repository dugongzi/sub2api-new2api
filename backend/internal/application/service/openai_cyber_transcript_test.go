package service

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCyberTranscriptBlocksRequireModelGeneratedHistory(t *testing.T) {
	first := []byte(`{"instructions":"shared","input":[{"role":"user","content":"fixed environment"},{"role":"user","content":"question one"}]}`)
	second := []byte(`{"instructions":"shared","input":[{"role":"user","content":"fixed environment"},{"role":"user","content":"question two"}]}`)
	firstBlocks := CyberSessionTranscriptBlocks(77, first)
	secondBlocks := CyberSessionTranscriptBlocks(77, second)
	require.Len(t, firstBlocks, 1)
	require.Len(t, secondBlocks, 1)
	require.NotEqual(t, firstBlocks[0].Key, secondBlocks[0].Key)

	hit := []byte(`{"messages":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"trigger"}]}`)
	continuation := []byte(`{"messages":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"different trigger"},{"role":"assistant","content":"blocked"},{"role":"user","content":"continue"}]}`)
	hitBlocks := CyberSessionTranscriptBlocks(77, hit)
	require.Equal(t, []int{3, 2}, []int{hitBlocks[0].Length, hitBlocks[1].Length})
	require.Equal(t, []string{hitBlocks[1].Key}, cyberSessionTranscriptKeysAt(77, continuation, []int{hitBlocks[1].Length}))
	require.NotEqual(t, []string{hitBlocks[0].Key}, cyberSessionTranscriptKeysAt(77, continuation, []int{hitBlocks[0].Length}))
}

func TestCyberTranscriptBlocksStringInputMatchesSingleItemHistory(t *testing.T) {
	blocks := CyberSessionTranscriptBlocks(77, []byte(`{"input":"hello"}`))
	require.Equal(t, []CyberSessionTranscriptBlock{{Key: blocks[0].Key, Length: 1}}, blocks)
	require.Equal(t, []string{blocks[0].Key}, cyberSessionTranscriptKeysAt(77, []byte(`{"input":["hello","more"]}`), []int{1}))
	require.Empty(t, CyberSessionTranscriptBlocks(77, []byte(`{"input":"  "}`)))
}

func TestCyberTranscriptKeysAtRecomputesRecordedLengthsInOrder(t *testing.T) {
	messages := make([]map[string]string, 300)
	for i := range messages {
		messages[i] = map[string]string{"role": "user", "content": "message-" + strconv.Itoa(i)}
	}
	body, err := json.Marshal(map[string]any{"messages": messages})
	require.NoError(t, err)
	prefixKey := func(length int) string {
		prefix, err := json.Marshal(map[string]any{"messages": messages[:length]})
		require.NoError(t, err)
		return CyberSessionTranscriptBlocks(77, prefix)[0].Key
	}

	require.Equal(t, []string{prefixKey(1), prefixKey(45), prefixKey(300)},
		cyberSessionTranscriptKeysAt(77, body, []int{300, 45, 1, 45, 301, 0}))
	require.Empty(t, cyberSessionTranscriptKeysAt(77, body, nil))
	require.Equal(t, CyberSessionTranscriptBlocks(77, body)[0], CyberSessionTranscriptBlock{Key: prefixKey(300), Length: 300})
}
