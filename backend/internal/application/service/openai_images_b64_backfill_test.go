package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func imageFormatResponse(contentType, body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(body))}
}

func TestImagesAccountBackfillForward(t *testing.T) {
	const rawURL = "https://cdn.example/image.png"
	const png = "\x89PNG\r\n\x1a\n"
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%t", stream), func(t *testing.T) {
			body := []byte(fmt.Sprintf(`{"model":"gpt-image-2","prompt":"cat","stream":%t}`, stream))
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			up := &httpUpstreamRecorder{responses: []*http.Response{imageFormatResponse("application/json", `{"created":9007199254740993,"usage":{"input_tokens":7},"data":[{"url":"`+rawURL+`","revised_prompt":"cat"}]}`), imageFormatResponse("application/octet-stream", png)}}
			svc := newOpenAIImagesService(up)
			account := newOpenAIImagesAPIKeyAccount()
			account.Extra = map[string]any{"images_url_to_b64_json": true}
			parsed, err := svc.ParseOpenAIImagesRequest(c, body)
			require.NoError(t, err)
			result, err := svc.ForwardImages(context.Background(), c, account, body, parsed, "")
			require.NoError(t, err)
			require.Equal(t, 1, result.ImageCount)
			require.Equal(t, 7, result.Usage.InputTokens)
			payload := rec.Body.String()
			if stream {
				require.True(t, strings.HasSuffix(payload, "\n\ndata: [DONE]\n\n"))
				payload = strings.TrimSuffix(strings.TrimPrefix(payload, "data: "), "\n\ndata: [DONE]\n\n")
			}
			require.Equal(t, rawURL, gjson.Get(payload, "data.0.url").String())
			require.Equal(t, base64.StdEncoding.EncodeToString([]byte(png)), gjson.Get(payload, "data.0.b64_json").String())
			require.Equal(t, "cat", gjson.Get(payload, "data.0.revised_prompt").String())
			require.Equal(t, "9007199254740993", gjson.Get(payload, "created").Raw)
			require.Len(t, up.requests, 2)
			req := up.requests[1]
			require.Equal(t, http.MethodGet, req.Method)
			require.True(t, HTTPUpstreamPublicDestination(req.Context()))
			require.True(t, HTTPUpstreamRedirectsDisabled(req.Context()))
			require.Equal(t, account.ID, up.accountIDs[1])
			require.Empty(t, req.Header.Get("Authorization"))
			require.Empty(t, req.Header.Get("Cookie"))
		})
	}
}

func TestImagesAccountBackfillPartialAndPublicPolicy(t *testing.T) {
	const png = "\x89PNG\r\n\x1a\n"
	body := []byte(`{"metadata":{"url":"https://cdn.example/metadata"},"data":[{"url":"https://cdn.example/old","b64_json":"kept"},{"url":"https://cdn.example/text"},{"url":"https://localhost/local"},{"url":"http://cdn.example/http"},{"url":"https://other.example/image"},{"url":"data:image/png;base64,eA=="},{"url":"https://cdn.example/large"},{"url":"https://cdn.example/ok","b64_json":" "}]}`)
	large := imageFormatResponse("image/png", png)
	large.ContentLength = openAIImageMaxDownloadBytes + 1
	up := &httpUpstreamRecorder{responses: []*http.Response{imageFormatResponse("image/png", "plain text"), large, imageFormatResponse("application/octet-stream", png)}}
	svc := newOpenAIImagesService(up)
	policy := &svc.cfg.Security.URLAllowlist
	policy.Enabled = true
	policy.AllowPrivateHosts = true
	policy.AllowInsecureHTTP = true
	policy.UpstreamHosts = []string{"cdn.example"}
	actual := svc.backfillOpenAIImagesB64JSON(context.Background(), newOpenAIImagesAPIKeyAccount(), body)
	require.Len(t, up.requests, 3)
	require.Equal(t, "/text", up.requests[0].URL.Path)
	require.Equal(t, "/large", up.requests[1].URL.Path)
	require.Equal(t, "/ok", up.requests[2].URL.Path)
	require.Equal(t, "kept", gjson.GetBytes(actual, "data.0.b64_json").String())
	for i := 1; i <= 6; i++ {
		key := fmt.Sprintf("data.%d", i)
		require.JSONEq(t, gjson.GetBytes(body, key).Raw, gjson.GetBytes(actual, key).Raw)
	}
	require.Equal(t, base64.StdEncoding.EncodeToString([]byte(png)), gjson.GetBytes(actual, "data.7.b64_json").String())
	require.Equal(t, "https://cdn.example/metadata", gjson.GetBytes(actual, "metadata.url").String())
}

func TestImagesAccountBackfillFormatPrecedence(t *testing.T) {
	const rawURL = "https://cdn.example/i.png"
	for _, tc := range []struct {
		name    string
		flag    any
		format  string
		wantGET bool
	}{
		{"absent", nil, "", true}, {"false", false, "b64_json", true}, {"wrong-type", "true", "", true}, {"explicit-url", true, "url", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "https://api.example/v1/images/generations", nil)
			up := &httpUpstreamRecorder{resp: imageFormatResponse("image/png", "image")}
			svc := newOpenAIImagesService(up)
			svc.cache = &generatedImageStoreStub{}
			account := newOpenAIImagesAPIKeyAccount()
			if tc.flag != nil {
				account.Extra = map[string]any{"images_url_to_b64_json": tc.flag}
			}
			_, _, _, err := svc.handleOpenAIImagesJSONResponse(imageFormatResponse("application/json", `{"data":[{"url":"`+rawURL+`"}]}`), c, account, &OpenAIImagesRequest{ResponseFormat: tc.format})
			require.NoError(t, err)
			if tc.wantGET {
				require.Len(t, up.requests, 1)
				require.True(t, HTTPUpstreamPublicDestination(up.requests[0].Context()))
				require.False(t, gjson.Get(rec.Body.String(), "data.0.url").Exists())
				require.NotEmpty(t, gjson.Get(rec.Body.String(), "data.0.b64_json").String())
			} else {
				require.Empty(t, up.requests)
				require.Contains(t, gjson.Get(rec.Body.String(), "data.0.url").String(), "https://api.example/generated/")
				require.False(t, gjson.Get(rec.Body.String(), "data.0.b64_json").Exists())
			}
		})
	}
}
