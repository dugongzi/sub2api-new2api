package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const grokTestUploadLimit = 4 << 20
const MaxAccountTestBodyBytes = 6 << 20
const grokTestResponseLimit = 12 << 20

var grokTestJobID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

// Validate both the declared MIME type and the decoded signature. Only inline
// files are accepted so an uploaded reference can never trigger a URL fetch.
func decodeGrokTestFile(raw string, audio bool) ([]byte, string, error) {
	header, data, ok := strings.Cut(raw, ",")
	invalid := errors.New("invalid or oversized media upload")
	if !ok || len(data) > base64.StdEncoding.EncodedLen(grokTestUploadLimit) {
		return nil, "", invalid
	}
	switch header {
	case "data:image/png;base64", "data:image/jpeg;base64", "data:image/webp;base64":
		if audio {
			return nil, "", invalid
		}
	case "data:audio/wav;base64":
		if !audio {
			return nil, "", invalid
		}
	default:
		return nil, "", invalid
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(data)
	if err != nil || len(decoded) == 0 || len(decoded) > grokTestUploadLimit {
		return nil, "", invalid
	}
	mime := http.DetectContentType(decoded)
	if mime == "audio/wave" {
		mime = "audio/wav"
	}
	if header != "data:"+mime+";base64" {
		return nil, "", invalid
	}
	return decoded, mime, nil
}

type grokTestClient struct {
	service      *AccountTestService
	account      *Account
	token, proxy string
}

func (p grokTestClient) request(ctx context.Context, method, target, contentType string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("invalid Grok test request")
	}
	req.Header.Set("Authorization", "Bearer "+p.token)
	req.Header.Set("Content-Type", contentType)
	resp, err := doAccountHTTPUpstream(p.service.httpUpstream, req, p.proxy, p.account)
	if err != nil {
		return nil, errors.New("could not connect to Grok for the test")
	}
	defer func() { _ = resp.Body.Close() }()
	// Provider error bodies and transport errors can contain credentials or signed URLs.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream Grok API returned HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, grokTestResponseLimit+1))
	if err != nil || len(b) > grokTestResponseLimit {
		return nil, errors.New("invalid or oversized Grok response")
	}
	return b, nil
}

func (s *AccountTestService) testGrokAPIKeyMode(c *gin.Context, a *Account, model, prompt, mode string, upload AccountImageTestOptions) error {
	if mode != "realtime" && s.httpUpstream == nil {
		return s.sendErrorAndEnd(c, "Grok test service unavailable")
	}
	token := strings.TrimSpace(a.GetCredential("api_key"))
	if token == "" {
		return s.sendErrorAndEnd(c, "Missing Grok API key")
	}
	if mode == "image" || mode == "video" {
		if eligible, _ := a.GrokMediaGenerationEligibility(); !eligible {
			return s.sendErrorAndEnd(c, "Media generation disabled for this account")
		}
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 65*time.Second)
	defer cancel()
	client := grokTestClient{service: s, account: a, token: token}
	if a.ProxyID != nil && a.Proxy != nil {
		client.proxy = a.Proxy.URL()
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-store")
	c.Header("X-Accel-Buffering", "no")
	s.sendEvent(c, TestEvent{Type: "test_start", Model: model})
	result, err := client.probe(ctx, model, strings.TrimSpace(prompt), mode, upload)
	if err != nil {
		return s.sendErrorAndEnd(c, err.Error())
	}
	s.sendEvent(c, result)
	s.sendEvent(c, TestEvent{Type: "test_complete", Success: true})
	return nil
}

func (p grokTestClient) probe(ctx context.Context, model, prompt, mode string, upload AccountImageTestOptions) (TestEvent, error) {
	var target string
	var err error
	var body []byte
	kind := "application/json"
	payload := map[string]any{}
	switch mode {
	case "image", "video":
		if model == "" || !p.account.IsModelSupported(model) || prompt == "" {
			return TestEvent{}, errors.New("choose a supported model and enter a prompt")
		}
		endpoint := GrokMediaEndpointImagesGenerations
		mappedModel := p.account.GetMappedModel(model)
		if mode == "image" && !isGrokImageGenerationModel(mappedModel) ||
			mode == "video" && !strings.HasPrefix(xai.CanonicalImagineVideoModel(mappedModel), "grok-imagine-video") {
			return TestEvent{}, errors.New("choose a model for the selected media type")
		}
		payload["model"] = mappedModel
		payload["prompt"] = prompt
		if mode == "video" {
			endpoint = GrokMediaEndpointVideosGenerations
			payload["duration"] = 6
		} else {
			payload["n"] = 1
			payload["response_format"] = "b64_json"
		}
		if upload.ImageDataURL != "" {
			if _, _, e := decodeGrokTestFile(upload.ImageDataURL, false); e != nil {
				return TestEvent{}, e
			}
			payload["image"] = map[string]string{"type": "image_url", "url": upload.ImageDataURL}
			if mode == "image" {
				endpoint = GrokMediaEndpointImagesEdits
			}
		}
		target, err = buildGrokMediaURL(p.account, p.service.cfg, endpoint, "")
	case "search":
		if prompt == "" {
			return TestEvent{}, errors.New("enter a search query")
		}
		if !p.account.IsModelSupported(xai.DefaultTextModel) {
			return TestEvent{}, errors.New("search test model is disabled for this account")
		}
		target, err = buildGrokResponsesURL(p.account, p.service.cfg, p.service.settingService)
		payload = map[string]any{"model": p.account.GetMappedModel(xai.DefaultTextModel), "input": prompt, "tools": []map[string]string{{"type": "web_search"}}, "store": false, "stream": false}
	case "tts":
		if prompt == "" {
			return TestEvent{}, errors.New("enter text to synthesize")
		}
		target, err = buildGrokVoiceURL(p.account, p.service.cfg, "tts")
		payload = map[string]any{"text": prompt, "language": "en"}
	case "stt":
		file, _, e := decodeGrokTestFile(upload.AudioDataURL, true)
		if e != nil {
			return TestEvent{}, e
		}
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		part, e := w.CreateFormFile("file", "probe.wav")
		if e == nil {
			_, e = part.Write(file)
		}
		if e != nil || w.WriteField("model", "grok-stt") != nil || w.Close() != nil {
			return TestEvent{}, errors.New("cannot create audio upload")
		}
		body = buf.Bytes()
		kind = w.FormDataContentType()
		target, err = buildGrokVoiceURL(p.account, p.service.cfg, "stt")
	case "realtime":
		if p.service.openaiGatewayService == nil {
			return TestEvent{}, errors.New("realtime service unavailable")
		}
		dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		conn, e := p.service.openaiGatewayService.OpenGrokRealtime(dialCtx, p.account, p.token, "grok-voice-latest")
		if e != nil {
			return TestEvent{}, errors.New("failed to complete Grok realtime handshake")
		}
		defer func() { _ = conn.Close() }()
		return TestEvent{Type: "status", Text: "WebSocket connected"}, nil
	default:
		return TestEvent{}, errors.New("unsupported Grok mode")
	}
	if err != nil {
		return TestEvent{}, errors.New("invalid Grok endpoint")
	}
	if body == nil {
		body, err = json.Marshal(payload)
		if err != nil {
			return TestEvent{}, errors.New("invalid Grok test input")
		}
	}
	b, err := p.request(ctx, http.MethodPost, target, kind, body)
	if err != nil {
		return TestEvent{}, err
	}
	switch mode {
	case "image":
		data := gjson.GetBytes(b, "data.0.b64_json").String()
		img, e := base64.StdEncoding.DecodeString(data)
		mime := http.DetectContentType(img)
		if e != nil || (mime != "image/png" && mime != "image/jpeg" && mime != "image/webp") {
			return TestEvent{}, errors.New("invalid Grok image result")
		}
		return TestEvent{Type: "image", ImageURL: "data:" + mime + ";base64," + data, MimeType: mime}, nil
	case "video":
		return p.waitVideo(ctx, gjson.GetBytes(b, "request_id").String())
	case "tts":
		mime := http.DetectContentType(b)
		if mime == "application/octet-stream" && len(b) > 1 && b[0] == 0xff && b[1]&0xe0 == 0xe0 {
			mime = "audio/mpeg"
		}
		if mime != "audio/mpeg" && mime != "audio/wave" && mime != "audio/ogg" && mime != "application/ogg" {
			return TestEvent{}, errors.New("invalid Grok audio result")
		}
		if mime == "application/ogg" {
			mime = "audio/ogg"
		}
		return TestEvent{Type: "audio", MimeType: mime, AudioURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)}, nil
	default:
		var text strings.Builder
		if mode == "search" {
			for _, item := range gjson.GetBytes(b, "output").Array() {
				for _, content := range item.Get("content").Array() {
					if content.Get("type").String() == "output_text" {
						_, _ = text.WriteString(content.Get("text").String())
					}
				}
			}
		} else {
			_, _ = text.WriteString(gjson.GetBytes(b, "text").String())
		}
		if text.Len() == 0 {
			return TestEvent{}, errors.New("missing Grok text result")
		}
		return TestEvent{Type: "content", Text: text.String()}, nil
	}
}

func (p grokTestClient) waitVideo(ctx context.Context, id string) (TestEvent, error) {
	if !grokTestJobID.MatchString(id) {
		return TestEvent{}, errors.New("invalid Grok video job ID")
	}
	target, err := buildGrokMediaURL(p.account, p.service.cfg, GrokMediaEndpointVideoStatus, id)
	if err != nil {
		return TestEvent{}, errors.New("invalid Grok video status URL")
	}
	for {
		b, err := p.request(ctx, http.MethodGet, target, "application/json", nil)
		if err != nil {
			return TestEvent{}, err
		}
		switch gjson.GetBytes(b, "status").String() {
		case "done", "completed":
			raw := gjson.GetBytes(b, "video.url").String()
			u, e := url.Parse(raw)
			if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
				return TestEvent{}, errors.New("invalid Grok video result")
			}
			return TestEvent{Type: "video", VideoURL: raw}, nil
		case "pending", "queued", "in_progress", "processing":
		default:
			return TestEvent{}, errors.New("failed to complete Grok video job")
		}
		select {
		case <-ctx.Done():
			return TestEvent{}, errors.New("timed out waiting for Grok video test")
		case <-time.After(2 * time.Second):
		}
	}
}
