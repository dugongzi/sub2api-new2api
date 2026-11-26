//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBedrockErrorMessageClassification(t *testing.T) {
	t.Run("account blocked matches whole message ignoring case and trailing dot", func(t *testing.T) {
		require.True(t, isBedrockAccountBlockedMessage("Operation not allowed."))
		require.True(t, isBedrockAccountBlockedMessage("operation not allowed"))
	})
	t.Run("account blocked does not match a substring echoed from request content", func(t *testing.T) {
		// 400 ValidationException 会把非法字段名回显进消息；只认整句，避免请求内容触发停号。
		require.False(t, isBedrockAccountBlockedMessage("malformed field: operation not allowed in this context"))
	})
	t.Run("use case prefix is matched by handleBedrockUpstreamError", func(t *testing.T) {
		msg := "Model use case details have not been submitted for this account."
		require.NotEmpty(t, normalizeBedrockErrorMessage(msg))
	})
}

func TestBedrockContentFilterError(t *testing.T) {
	body := []byte(`{"message":"Your input was blocked by content filtering policy."}`)
	for _, status := range []int{500, 502, 503, 504} {
		require.True(t, isBedrockContentFilterError(status, body), "status %d should be a content-filter candidate", status)
	}
	for _, status := range []int{400, 401, 429} {
		require.False(t, isBedrockContentFilterError(status, body), "status %d is not a rewritten server error", status)
	}
	// 非内容过滤的 5xx 不命中。
	other := []byte(`{"message":"internal server error"}`)
	require.False(t, isBedrockContentFilterError(500, other))
}

func TestBedrockSchedulingModelKey(t *testing.T) {
	account := &Account{
		ID:       7,
		Platform: PlatformAnthropic,
		Type:     AccountTypeBedrock,
		Credentials: map[string]any{
			"model_mapping": map[string]any{"claude-client": "anthropic.claude-mapped"},
		},
	}

	// 上下文无选号模型时用本次转发的模型，并经过账号映射。
	require.Equal(t, "anthropic.claude-mapped", bedrockSchedulingModelKey(context.Background(), account, "claude-client"))

	// 上下文记录选号模型时以选号模型为准，同样经过账号映射。
	ctx := WithGatewaySchedulingModel(context.Background(), "claude-client")
	require.Equal(t, "anthropic.claude-mapped", bedrockSchedulingModelKey(ctx, account, "ignored-forward-model"))

	// 未命中映射时原样返回。
	require.Equal(t, "claude-other", bedrockSchedulingModelKey(context.Background(), account, "claude-other"))
}

func TestBedrockThrottlingCoolsOnlyRequestedModel(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := &Account{ID: 11, Platform: PlatformAnthropic, Type: AccountTypeBedrock}

	handled, disable := svc.handleBedrockUpstreamError(context.Background(), account, 429, "Too many requests", "claude-sonnet-x")
	require.True(t, handled)
	require.False(t, disable)
	require.Equal(t, 1, repo.modelRateLimitCalls)
	require.Equal(t, int64(11), repo.lastModelRateID)
	require.Equal(t, "claude-sonnet-x", repo.lastModelRateScope)
	require.Equal(t, "bedrock_throttling", repo.lastModelRateReason)

	// 模型键为空时交回通用账号级兜底，不写模型级冷却。
	handled, disable = svc.handleBedrockUpstreamError(context.Background(), account, 429, "Too many requests", "")
	require.False(t, handled)
	require.False(t, disable)
	require.Equal(t, 1, repo.modelRateLimitCalls)
}

func TestHandleBedrockUpstreamErrorDecisionTable(t *testing.T) {
	account := &Account{ID: 21, Platform: PlatformAnthropic, Type: AccountTypeBedrock}

	cases := []struct {
		name          string
		status        int
		msg           string
		modelKey      string
		wantHandled   bool
		wantDisable   bool
		wantErrorCall int
	}{
		{name: "400 blocked disables", status: 400, msg: "Operation not allowed", wantHandled: true, wantDisable: true, wantErrorCall: 1},
		{name: "400 generic returns to client without disable", status: 400, msg: "validation failed", wantHandled: true, wantDisable: false},
		{name: "404 use case missing disables", status: 404, msg: "Model use case details have not been submitted for this account.", wantHandled: true, wantDisable: true, wantErrorCall: 1},
		{name: "404 other not handled", status: 404, msg: "resource not found", wantHandled: false, wantDisable: false},
		{name: "500 not handled by bedrock path", status: 500, msg: "boom", wantHandled: false, wantDisable: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &rateLimitAccountRepoStub{}
			svc := &RateLimitService{accountRepo: repo}
			handled, disable := svc.handleBedrockUpstreamError(context.Background(), account, tc.status, tc.msg, tc.modelKey)
			require.Equal(t, tc.wantHandled, handled)
			require.Equal(t, tc.wantDisable, disable)
			require.Equal(t, tc.wantErrorCall, repo.setErrorCalls)
		})
	}
}
