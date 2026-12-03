package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func testVertexAPIKeyAccount() *Account {
	return &Account{
		ID:          1,
		Platform:    PlatformGemini,
		Type:        AccountTypeServiceAccount,
		Credentials: map[string]any{"auth_mode": vertexAuthModeAPIKey, "api_key": "vk-123"},
	}
}

func testVertexProjectAccount() *Account {
	return &Account{
		ID:          2,
		Platform:    PlatformGemini,
		Type:        AccountTypeServiceAccount,
		Credentials: map[string]any{"project_id": "proj-1"},
	}
}

// Vertex API Key 账号未配置 project_id 时必须走 Express mode 全局端点，
// 而不是拼出 /v1/projects//locations/... 这种空项目地址。
func TestBuildVertexGeminiAccountURLExpressMode(t *testing.T) {
	got, err := buildVertexGeminiAccountURL(testVertexAPIKeyAccount(), "gemini-2.5-pro", "generateContent", false, "")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/publishers/google/models/gemini-2.5-pro:generateContent", got)

	streamed, err := buildVertexGeminiAccountURL(testVertexAPIKeyAccount(), "gemini-2.5-pro", "streamGenerateContent", true, "")
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/publishers/google/models/gemini-2.5-pro:streamGenerateContent?alt=sse", streamed)
}

// 引用显式缓存时必须按缓存所在区域发送，否则 Vertex 会拒绝跨区域引用。
func TestBuildVertexGeminiAccountURLUsesCachedContentLocation(t *testing.T) {
	got, err := buildVertexGeminiAccountURL(testVertexProjectAccount(), "gemini-2.5-pro", "generateContent", false, "europe-west4")
	require.NoError(t, err)
	require.Equal(t, "https://europe-west4-aiplatform.googleapis.com/v1/projects/proj-1/locations/europe-west4/publishers/google/models/gemini-2.5-pro:generateContent", got)
}

func TestIsGeminiThirdPartyAPIKey(t *testing.T) {
	thirdParty := &Account{
		Platform:    PlatformGemini,
		Type:        AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "k", "base_url": "https://gemini-proxy.example.com"},
	}
	require.True(t, thirdParty.IsGeminiThirdPartyAPIKey())

	official := &Account{
		Platform:    PlatformGemini,
		Type:        AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "k", "base_url": "https://generativelanguage.googleapis.com"},
	}
	require.False(t, official.IsGeminiThirdPartyAPIKey())

	var nilAccount *Account
	require.False(t, nilAccount.IsGeminiThirdPartyAPIKey())
}

// 引用不存在缓存是请求问题：循环内应直接放行处理，且响应体被重建以免被后续读取丢弃。
func TestCachedContentPassthroughInLoopRebuildsNotFoundBody(t *testing.T) {
	svc := &GeminiMessagesCompatService{}
	account := testVertexProjectAccount()
	raw := `{"error":{"code":403,"message":"CachedContent not found (or permission denied)","status":"PERMISSION_DENIED"}}`
	resp := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(raw)),
	}

	passthrough, rebuilt := svc.cachedContentPassthroughInLoop(context.Background(), account, resp)
	require.True(t, passthrough)
	require.NotNil(t, rebuilt)
	require.Equal(t, http.StatusForbidden, rebuilt.StatusCode)
	body, err := io.ReadAll(rebuilt.Body)
	require.NoError(t, err)
	require.Contains(t, string(body), "CachedContent not found")
}

// 普通 5xx 且未绑定缓存时不应触发透传。
func TestCachedContentPassthroughInLoopLeavesPlainServerErrorAlone(t *testing.T) {
	svc := &GeminiMessagesCompatService{}
	resp := &http.Response{
		StatusCode: http.StatusInternalServerError,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(`{"error":{"code":500}}`)),
	}
	passthrough, rebuilt := svc.cachedContentPassthroughInLoop(context.Background(), testVertexProjectAccount(), resp)
	require.False(t, passthrough)
	require.Equal(t, resp, rebuilt)
}

// 绑定缓存的 429 / 5xx 只反映持有缓存的上游账号状态：必须标记 BoundUpstreamPassthrough，
// 并用请求级 scope 表达「重试用尽也不封禁本账号」。
func TestBoundCacheUpstreamPassthroughErrorContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &GeminiMessagesCompatService{}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	failoverErr := svc.boundCacheUpstreamPassthroughError(c, testVertexProjectAccount(), http.StatusServiceUnavailable, []byte(`{"error":{"code":503}}`), "req-1")
	require.NotNil(t, failoverErr)
	require.True(t, failoverErr.BoundUpstreamPassthrough)
	require.Equal(t, http.StatusServiceUnavailable, failoverErr.StatusCode)
	// 非池模式账号不可同号重试，因此不带请求级瞬时标记（与 W 的 RequestScopedTransient: retryable 一致）。
	require.False(t, failoverErr.RetryableOnSameAccount)
	require.Equal(t, GatewayFailureScope(""), failoverErr.Scope)
}

// Gemini 拒收「以 functionResponse 开头、后面还跟着其它 part」的最后一个 turn，
// 因此工具结果后紧跟的用户文本要拆成独立的一轮 user。
func TestConvertClaudeMessagesSplitsTrailingFunctionResponseTurn(t *testing.T) {
	messages := []any{
		map[string]any{"role": "assistant", "content": []any{
			map[string]any{"type": "tool_use", "id": "toolu_1", "name": "lookup", "input": map[string]any{"q": "x"}},
		}},
		map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "tool_result", "tool_use_id": "toolu_1", "content": []any{
				map[string]any{"type": "text", "text": "result"},
			}},
			map[string]any{"type": "text", "text": "nudge"},
		}},
	}

	out, err := convertClaudeMessagesToGeminiContents(messages, map[string]string{}, false)
	require.NoError(t, err)
	require.Len(t, out, 3)

	second, ok := out[1].(map[string]any)
	require.True(t, ok)
	secondParts, ok := second["parts"].([]any)
	require.True(t, ok)
	require.Len(t, secondParts, 1)
	secondPart, ok := secondParts[0].(map[string]any)
	require.True(t, ok)
	require.Contains(t, secondPart, "functionResponse")

	last, ok := out[2].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "user", last["role"])
	lastParts, ok := last["parts"].([]any)
	require.True(t, ok)
	require.Len(t, lastParts, 1)
	lastPart, ok := lastParts[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "nudge", lastPart["text"])
}
