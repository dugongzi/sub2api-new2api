//go:build unit

package service

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGrokMediaEditsForwardFiveSources(t *testing.T) {
	const endpoint = GrokMediaEndpointImagesEdits
	raw := []byte(`{"model":"grok-imagine-edit","images":[{"image_url":"https://example.test/1"},{"image_url":"https://example.test/2"},{"image_url":"https://example.test/3"},{"image_url":"https://example.test/4"},{"image_url":"https://example.test/5"}]}`)
	prepared, contentType, err := prepareGrokMediaForwardBody(endpoint, raw, "application/json")
	require.NoError(t, err)
	normalized, _, err := normalizeGrokMediaForwardBody(endpoint, prepared, contentType)
	require.NoError(t, err)
	images := gjson.GetBytes(normalized, "images").Array()
	require.Len(t, images, 5)
	for i, image := range images {
		require.Equal(t, fmt.Sprintf("https://example.test/%d", i+1), image.Get("url").String())
	}

	var data bytes.Buffer
	writer := multipart.NewWriter(&data)
	require.NoError(t, writer.WriteField("model", "grok-imagine-edit"))
	for i := range 5 {
		part, err := writer.CreateFormFile("image", fmt.Sprintf("input%d.png", i))
		require.NoError(t, err)
		_, err = part.Write([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, byte(i)})
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	prepared, contentType, err = prepareGrokMediaForwardBody(endpoint, data.Bytes(), writer.FormDataContentType())
	require.NoError(t, err)
	require.Equal(t, "application/json", contentType)
	require.Len(t, gjson.GetBytes(prepared, "images").Array(), 5)
}
