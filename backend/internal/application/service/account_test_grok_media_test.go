//go:build unit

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

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type grokAccountTestDialer struct {
	url     string
	headers http.Header
}

func (d *grokAccountTestDialer) Dial(_ context.Context, url string, headers http.Header, _ string) (openAIWSClientConn, int, http.Header, error) {
	d.url, d.headers = url, headers.Clone()
	return &openAIWSFakeConn{}, http.StatusSwitchingProtocols, nil, nil
}

func TestGrokAccountTestMedia(t *testing.T) {
	png := "\x89PNG\r\n\x1a\nfixture"
	wav := "RIFF\x00\x00\x00\x00WAVEfmt fixture"
	encode := base64.StdEncoding.EncodeToString
	for _, tc := range []struct{ mode, model, path, upload, result, event string }{
		{"image", "grok-imagine-image", "/images/generations", "", `{"data":[{"b64_json":"` + encode([]byte(png)) + `"}]}`, "image"},
		{"image", "grok-imagine-image", "/images/edits", "data:image/png;base64," + encode([]byte(png)), `{"data":[{"b64_json":"` + encode([]byte(png)) + `"}]}`, "image"},
		{"video", "grok-imagine-video", "/videos/generations", "data:image/png;base64," + encode([]byte(png)), `{"request_id":"mock-job"}`, "video"},
		{"tts", "", "/tts", "", "ID3mock", "audio"}, {"stt", "", "/stt", "data:audio/wav;base64," + encode([]byte(wav)), `{"text":"fixture"}`, "content"},
		{"search", "", "/responses", "", `{"output":[{"content":[{"type":"output_text","text":"fixture"}]}]}`, "content"},
		{"realtime", "", "", "", "", "status"},
	} {
		t.Run(tc.mode+tc.path, func(t *testing.T) {
			a := &Account{ID: 13, Platform: PlatformGrok, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture-secret"}}
			resp := func(b string) *http.Response {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(b))}
			}
			u := &grokMediaContentUpstreamStub{responses: []*http.Response{resp(tc.result), resp(`{"status":"done","video":{"url":"https://media.example/test.mp4"}}`)}}
			dialer := &grokAccountTestDialer{}
			svc := AccountTestService{httpUpstream: u, accountRepo: &accountTestLoggingRepo{account: a}, openaiGatewayService: &OpenAIGatewayService{openaiWSPassthroughDialer: dialer}}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			opts := AccountImageTestOptions{}
			if tc.mode == "stt" {
				opts.AudioDataURL = tc.upload
			} else {
				opts.ImageDataURL = tc.upload
			}
			c.Request = httptest.NewRequest("POST", "/test", nil).WithContext(WithAccountImageTestOptions(context.Background(), opts))
			require.NoError(t, svc.TestAccountConnection(c, 13, tc.model, "fixture prompt", tc.mode))
			require.Contains(t, rec.Body.String(), `"type":"`+tc.event+`"`)
			require.Contains(t, rec.Body.String(), `"success":true`)
			require.NotContains(t, rec.Body.String(), "fixture-secret")
			if tc.mode == "realtime" {
				require.Equal(t, "wss://api.x.ai/v1/realtime?model=grok-voice-latest", dialer.url)
				require.Equal(t, "Bearer fixture-secret", dialer.headers.Get("Authorization"))
				require.Empty(t, u.requests)
				return
			}
			wantRequests := 1
			if tc.mode == "video" {
				wantRequests++
			}
			require.Len(t, u.requests, wantRequests)
			req := u.requests[0]
			require.Equal(t, "https://api.x.ai/v1"+tc.path, req.URL.String())
			require.Equal(t, http.MethodPost, req.Method)
			require.Equal(t, "Bearer fixture-secret", req.Header.Get("Authorization"))
			if tc.mode == "stt" {
				file, _, err := req.FormFile("file")
				require.NoError(t, err)
				defer file.Close()
				data, err := io.ReadAll(file)
				require.NoError(t, err)
				require.Equal(t, wav, string(data))
				return
			}
			data, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			switch tc.mode {
			case "image", "video":
				require.Equal(t, tc.model, gjson.GetBytes(data, "model").String())
				require.Equal(t, tc.upload, gjson.GetBytes(data, "image.url").String())
			case "tts":
				require.Equal(t, "fixture prompt", gjson.GetBytes(data, "text").String())
				require.Contains(t, rec.Body.String(), `"mime_type":"audio/mpeg"`)
			case "search":
				require.Equal(t, "web_search", gjson.GetBytes(data, "tools.0.type").String())
			}
			if tc.mode == "video" {
				poll := u.requests[1]
				require.Equal(t, http.MethodGet, poll.Method)
				require.Equal(t, "https://api.x.ai/v1/videos/mock-job", poll.URL.String())
				require.Equal(t, "Bearer fixture-secret", poll.Header.Get("Authorization"))
			}
		})
	}
}

func TestGrokAccountTestRejectsUploadsAndProtectsLogs(t *testing.T) {
	for _, input := range []string{"https://example.invalid/input", "data:image/svg+xml;base64,PHN2Zz4=", "data:image/png;base64,SUQz", "data:image/png;base64," + strings.Repeat("A", base64.StdEncoding.EncodedLen(grokTestUploadLimit)+4)} {
		_, _, err := decodeGrokTestFile(input, false)
		require.Error(t, err)
	}
	for _, tc := range []struct {
		kind     string
		disabled bool
		status   int
	}{{AccountTypeOAuth, false, 0}, {AccountTypeAPIKey, true, 0}, {AccountTypeAPIKey, false, 403}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			core, logs := observer.New(zap.WarnLevel)
			ctx := logger.IntoContext(context.Background(), zap.New(core))
			a := &Account{ID: 8, Type: tc.kind, Platform: PlatformGrok, Credentials: map[string]any{"api_key": "fake-credential"}, Extra: map[string]any{GrokMediaEligibleExtraKey: !tc.disabled}}
			u := &grokMediaContentUpstreamStub{response: &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader("upstream echo fake-credential"))}}
			s := AccountTestService{accountRepo: &accountTestLoggingRepo{account: a}, httpUpstream: u}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("POST", "/test", nil).WithContext(ctx)
			err := s.TestAccountConnection(c, 8, "grok-imagine-image", "private prompt", "image")
			require.Error(t, err)
			if tc.status == 0 {
				require.Empty(t, u.requests)
			} else {
				require.Len(t, u.requests, 1)
				require.Contains(t, w.Body.String(), "403")
			}
			for _, secret := range []string{"fake-credential", "private prompt"} {
				require.NotContains(t, w.Body.String(), secret)
				require.NotContains(t, fmt.Sprint(logs.AllUntimed()), secret)
			}
			require.Equal(t, 1, logs.FilterMessage("account_test.failed").Len())
		})
	}
}

func TestGrokAccountTestScopeBeforeUpstream(t *testing.T) {
	for _, tc := range []struct {
		name, platform, mode, model string
		upload                      AccountImageTestOptions
	}{
		{"wrong platform", PlatformOpenAI, "video", "grok-imagine-video", AccountImageTestOptions{}},
		{"remote image", PlatformGrok, "image", "grok-imagine-image", AccountImageTestOptions{ImageDataURL: "https://media.example/input.png"}},
		{"remote audio", PlatformGrok, "stt", "", AccountImageTestOptions{AudioDataURL: "https://media.example/input.wav"}},
		{"audio in video mode", PlatformGrok, "video", "grok-imagine-video", AccountImageTestOptions{AudioDataURL: "unexpected"}},
		{"video model in image mode", PlatformGrok, "image", "grok-imagine-video", AccountImageTestOptions{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &Account{ID: 1, Platform: tc.platform, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture-key"}}
			u := &grokMediaContentUpstreamStub{}
			svc := AccountTestService{accountRepo: &accountTestLoggingRepo{account: a}, httpUpstream: u}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/test", nil).WithContext(WithAccountImageTestOptions(context.Background(), tc.upload))
			require.Error(t, svc.TestAccountConnection(c, 1, tc.model, "probe", tc.mode))
			require.Empty(t, u.requests)
			require.NotContains(t, w.Body.String(), `"success":true`)
		})
	}
}

func TestGrokAccountTestUploadSizeBoundary(t *testing.T) {
	data := bytes.Repeat([]byte{0}, grokTestUploadLimit+1)
	copy(data, "\x89PNG\r\n\x1a\n")
	for _, size := range []int{grokTestUploadLimit, grokTestUploadLimit + 1} {
		raw := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data[:size])
		decoded, _, err := decodeGrokTestFile(raw, false)
		if size == grokTestUploadLimit {
			require.NoError(t, err)
			require.Len(t, decoded, size)
		} else {
			require.Error(t, err)
		}
	}
}
