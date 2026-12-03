package service

import (
	"bytes"
	"context"
	"strings"
	"time"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const AccountExtraImagesURLToB64JSON = "images_url_to_b64_json"

// Backfill only data[] items. A failed download leaves the upstream item intact.
func (s *OpenAIGatewayService) backfillOpenAIImagesB64JSON(ctx context.Context, account *Account, body []byte) []byte {
	if s.httpUpstream == nil || !containsGeneratedImageURLField(body) || !gjson.ValidBytes(body) {
		return body
	}
	items := gjson.GetBytes(body, "data")
	if !items.IsArray() {
		return body
	}
	ctx, cancel := context.WithTimeout(WithAccountEgressContext(ctx, account, s.cfg), time.Minute)
	defer cancel()
	remaining := resolveUpstreamResponseReadLimit(s.cfg) - int64(len(body))
	var out bytes.Buffer
	last := 0
	items.ForEach(func(_, item gjson.Result) bool {
		if ctx.Err() != nil || remaining <= 0 {
			return false
		}
		rawURL := item.Get("url")
		if !item.IsObject() || rawURL.Type != gjson.String || strings.TrimSpace(item.Get("b64_json").String()) != "" {
			return true
		}
		select {
		case generatedImageDownloadSlots <- struct{}{}:
		case <-ctx.Done():
			return false
		}
		encoded, err := s.fetchGeneratedImageBase64(ctx, rawURL.Str, true)
		<-generatedImageDownloadSlots
		if err != nil || int64(len(encoded)) > remaining {
			return true
		}
		updated, err := sjson.Set(item.Raw, "b64_json", encoded)
		growth := int64(len(updated) - len(item.Raw))
		if err != nil || growth > remaining {
			return true
		}
		remaining -= growth
		_, _ = out.Write(body[last:item.Index])
		_, _ = out.WriteString(updated)
		last = item.Index + len(item.Raw)
		return true
	})
	if last == 0 {
		return body
	}
	_, _ = out.Write(body[last:])
	return out.Bytes()
}
