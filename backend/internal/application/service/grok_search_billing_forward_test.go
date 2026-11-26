//go:build unit

package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestForwardGrokResponsesPropagatesSearchCount 验证 Grok Responses 两条路径（SSE / JSON）
// 都把共享 Responses 处理器统计的原生搜索调用数回填到 OpenAIForwardResult.SearchCount。
// 修复前该字段恒为 0，search_price_per_1k 从未生效（多次搜索只按 0 收）。
func TestForwardGrokResponsesPropagatesSearchCount(t *testing.T) {
	gin.SetMode(gin.TestMode)

	output := `[{"type":"web_search_call","id":"ws1","call_id":"c1"},{"type":"x_search_call","id":"xs1","call_id":"c2"}]`
	usage := `{"input_tokens":5,"output_tokens":2,"total_tokens":7}`
	completedSSE := "data: " + `{"type":"response.completed","response":{"id":"resp_1","object":"response","model":"grok-4","status":"completed","output":` + output + `,"usage":` + usage + `}}` + "\n\n"
	jsonBody := `{"id":"resp_1","object":"response","model":"grok-4","status":"completed","output":` + output + `,"usage":` + usage + `}`

	cases := []struct {
		name        string
		streaming   bool
		upstream    string
		contentType string
		want        int
	}{
		{"stream", true, completedSSE, "text/event-stream", 2},
		{"json", false, jsonBody, "application/json", 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(fmt.Sprintf(`{"model":"grok","input":"search","stream":%t}`, tc.streaming))
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))

			account := healthyGrokOAuthGatewayTestAccount(9903, "access-token")
			repo := &mockAccountRepoForPlatform{accountsByID: map[int64]*Account{account.ID: account}}
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{tc.contentType}},
				Body:       io.NopCloser(strings.NewReader(tc.upstream)),
			}}
			svc := &OpenAIGatewayService{
				httpUpstream:      upstream,
				grokTokenProvider: NewGrokTokenProvider(repo, nil),
				accountRepo:       repo,
			}

			result, err := svc.forwardGrokResponses(context.Background(), c, account, body, "grok", tc.streaming, time.Now())
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, tc.want, result.SearchCount)
		})
	}
}
