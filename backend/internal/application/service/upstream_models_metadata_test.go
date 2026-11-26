package service

import (
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/modelcatalog"
	"github.com/stretchr/testify/require"
)

func TestAccountUpstreamModelMetadataSnapshotRoundTrip(t *testing.T) {
	account := &Account{ID: 1}
	require.Nil(t, account.GetUpstreamModelMetadataSnapshot())
	_, ok := account.GetUpstreamModelMetadata("m")
	require.False(t, ok)

	account.SetUpstreamModelMetadataSnapshot(UpstreamModelMetadataSnapshot{
		Source: "upstream",
		Models: map[string]UpstreamModelMetadata{
			"m":     {ContextWindow: 1_000_000},
			"short": {ContextWindow: 200_000},
		},
	})
	snapshot := account.GetUpstreamModelMetadataSnapshot()
	require.NotNil(t, snapshot)
	require.Len(t, snapshot.Models, 2)

	metadata, ok := account.GetUpstreamModelMetadata("m")
	require.True(t, ok)
	require.EqualValues(t, 1_000_000, metadata.ContextWindow)

	_, ok = account.GetUpstreamModelMetadata("missing")
	require.False(t, ok)
}

// TestAccountUpstreamModelMetadataReadsLocalCatalogSnapshot 证明本地生产写入方
// （repository 模型同步写 modelcatalog.Snapshot）产出的 extra 能被 W 版 getter
// 读出 context_window——两者 extra key 相同、条目字段名相同，多余字段被忽略。
func TestAccountUpstreamModelMetadataReadsLocalCatalogSnapshot(t *testing.T) {
	account := &Account{ID: 2, Extra: map[string]any{
		modelcatalog.ExtraKey: modelcatalog.Snapshot{
			Version: modelcatalog.Version,
			Source:  "upstream",
			Models: map[string]modelcatalog.Descriptor{
				"claude-opus-5-5": {"context_window": json.RawMessage(`1000000`)},
				"claude-sonnet-5": {"context_window": json.RawMessage(`200000`), "max_context_window": json.RawMessage(`1000000`)},
			},
		},
	}}

	metadata, ok := account.GetUpstreamModelMetadata("claude-opus-5-5")
	require.True(t, ok)
	require.EqualValues(t, 1_000_000, metadata.ContextWindow)

	// 只有 max_context_window、没有 context_window 的条目不应伪造成长上下文。
	shortContext, ok := account.GetUpstreamModelMetadata("claude-sonnet-5")
	require.True(t, ok)
	require.EqualValues(t, 200_000, shortContext.ContextWindow)
	require.EqualValues(t, 1_000_000, shortContext.MaxContextWindow)
}
