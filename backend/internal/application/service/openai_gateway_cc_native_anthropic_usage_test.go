//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestForwardChatCompletionsViaNativeAnthropic_RecordsEndpointAndForcesUsage 锁定两处 W 行为：
//  1. 进入该函数即记录实际上游端点 /v1/messages（供 ops/用量归因，错误路径也有效）；
//  2. 上游声明了 usage 时，即便客户端未开 stream_options.include_usage 也要把 usage 回传，
//     否则客户端看不到计费口径的 token 数。
func TestForwardChatCompletionsViaNativeAnthropic_RecordsEndpointAndForcesUsage(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4-5","messages":[{"role":"user","content":"hi"}],"stream":true}`)
	upstream := chatMetaStreamUpstream()
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := svc.forwardChatCompletionsViaNativeAnthropic(context.Background(), c, nativeAnthropicTestAccount(), body, "")
	require.NoError(t, err)

	require.Equal(t, "/v1/messages", GetActualOpenAIUpstreamEndpoint(c),
		"native Anthropic CC path must record the real upstream endpoint")
	require.Contains(t, rec.Body.String(), `"usage"`,
		"usage must be forwarded because the upstream declared it, even without stream_options.include_usage")
}

func TestAnthropicChatStreamHasUsage(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		want    bool
	}{
		{"message_start with usage object", `{"type":"message_start","message":{"usage":{"input_tokens":5,"output_tokens":0}}}`, true},
		{"message_start without usage", `{"type":"message_start","message":{}}`, false},
		{"message_delta with usage", `{"type":"message_delta","usage":{"output_tokens":2}}`, true},
		{"message_delta without usage", `{"type":"message_delta","delta":{}}`, false},
		{"other event", `{"type":"content_block_delta"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var event apicompat.AnthropicStreamEvent
			require.NoError(t, json.Unmarshal([]byte(tc.payload), &event))
			require.Equal(t, tc.want, anthropicChatStreamHasUsage(&event, tc.payload))
		})
	}
}
