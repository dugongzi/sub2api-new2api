package service

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func oauthInputMetadataHistory(items, textBytes, metadataEvery int) []byte {
	var body strings.Builder
	_, _ = body.WriteString(`{"model":"gpt-5.5","opaque":9007199254740993,"input":[`)
	text := strings.Repeat("x", textBytes)
	for i := 0; i < items; i++ {
		if i > 0 {
			_ = body.WriteByte(',')
		}
		_, _ = body.WriteString(`{"role":"user","content":"`)
		_, _ = body.WriteString(text)
		_ = body.WriteByte('"')
		if metadataEvery > 0 && i%metadataEvery == 0 {
			_, _ = body.WriteString(`,"internal_chat_message_metadata_passthrough":{"content_item_kinds":["text"]}`)
		}
		_ = body.WriteByte('}')
	}
	_, _ = body.WriteString(`],"tail":{"keep":true}}`)
	return []byte(body.String())
}

func TestOAuthInputInternalMetadataLargeHistory(t *testing.T) {
	for _, fixture := range []struct {
		name          string
		metadataEvery int
	}{
		{name: "all", metadataEvery: 1},
		{name: "sparse", metadataEvery: 32},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			body := oauthInputMetadataHistory(128, 16<<10, fixture.metadataEvery)
			original := bytes.Clone(body)
			out, changed, err := stripOAuthInputMetadata(body)
			require.NoError(t, err)
			require.True(t, changed)
			require.Equal(t, original, body, "normalization must not mutate caller-owned history")
			require.True(t, gjson.ValidBytes(out))
			require.Equal(t, int64(128), gjson.GetBytes(out, "input.#").Int())
			require.NotContains(t, string(out), "internal_chat_message_metadata_passthrough")
			require.Equal(t, "9007199254740993", gjson.GetBytes(out, "opaque").Raw)
			require.True(t, gjson.GetBytes(out, "tail.keep").Bool())
			text := strings.Repeat("x", 16<<10)
			for _, item := range gjson.GetBytes(out, "input").Array() {
				require.Equal(t, "user", item.Get("role").String())
				require.Equal(t, text, item.Get("content").String())
			}
		})
	}
}

func TestOAuthInputInternalMetadataPreservesRawContent(t *testing.T) {
	const body = ` {"opaque":9007199254740993,"inpu\u0074":[null,42,"keep",{"type":"function_call_output","call_id":"call_keep","output":[{"type":"input_image","image_url":"https://example.com/image.png","internal_chat_message_metadata_passthrough":{"keep":true}}],"internal_chat_message_metadata_passthrou\u0067h":null},{"role":"user","content":"internal_chat_message_metadata_passthrough"}],"tail" : "unchanged" } `
	out, changed, err := stripOAuthInputMetadata([]byte(body))
	require.NoError(t, err)
	require.True(t, changed)
	require.True(t, bytes.HasPrefix(out, []byte(` {"opaque":9007199254740993,"inpu\u0074":`)))
	require.True(t, bytes.HasSuffix(out, []byte(`,"tail" : "unchanged" } `)))
	require.Equal(t, `[null,42,"keep",{"type":"function_call_output","call_id":"call_keep","output":[{"type":"input_image","image_url":"https://example.com/image.png","internal_chat_message_metadata_passthrough":{"keep":true}}]},{"role":"user","content":"internal_chat_message_metadata_passthrough"}]`, gjson.GetBytes(out, "input").Raw)
}

func TestOAuthInputInternalMetadataUnchangedHistory(t *testing.T) {
	body := oauthInputMetadataHistory(128, 16<<10, 0)
	original := bytes.Clone(body)
	out, changed, err := stripOAuthInputMetadata(body)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, original, out)
	require.Same(t, &body[0], &out[0], "unchanged history should retain the caller's buffer")
}

func BenchmarkOAuthInputInternalMetadataHistory(b *testing.B) {
	for _, fixture := range []struct {
		name          string
		items         int
		metadataEvery int
	}{
		{name: "1_item", items: 1, metadataEvery: 1},
		{name: "32_items", items: 32, metadataEvery: 1},
		{name: "128_items", items: 128, metadataEvery: 1},
		{name: "128_items_sparse", items: 128, metadataEvery: 32},
		{name: "128_items_unchanged", items: 128},
	} {
		b.Run(fixture.name, func(b *testing.B) {
			body := oauthInputMetadataHistory(fixture.items, 16<<10, fixture.metadataEvery)
			b.ReportAllocs()
			b.SetBytes(int64(len(body)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				out, changed, err := stripOAuthInputMetadata(body)
				if err != nil || changed != (fixture.metadataEvery > 0) {
					b.Fatalf("changed=%v err=%v", changed, err)
				}
				runtime.KeepAlive(out)
			}
		})
	}
}
