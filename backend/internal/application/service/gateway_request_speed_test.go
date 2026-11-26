//go:build unit

package service

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	"github.com/stretchr/testify/require"
)

// TestParseGatewayRequestAnthropicSpeed 锁定 Anthropic 协议才解析 speed：
// Chat Completions / Responses 里的同名字段不应被当作可计费档位。
func TestParseGatewayRequestAnthropicSpeed(t *testing.T) {
	t.Run("anthropic fast is normalized", func(t *testing.T) {
		parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(`{"model":"claude-opus-5","speed":" FAST ","messages":[{"role":"user","content":"hi"}]}`)), domain.PlatformAnthropic)
		require.NoError(t, err)
		require.Equal(t, "fast", parsed.Speed)
	})

	t.Run("missing speed is empty", func(t *testing.T) {
		parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(`{"model":"claude-opus-5","messages":[]}`)), domain.PlatformAnthropic)
		require.NoError(t, err)
		require.Empty(t, parsed.Speed)
	})

	t.Run("non anthropic protocol ignores speed", func(t *testing.T) {
		parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(`{"model":"gpt-5","speed":"fast","messages":[]}`)), "responses")
		require.NoError(t, err)
		require.Empty(t, parsed.Speed)
	})

	t.Run("body replacement clears stale speed", func(t *testing.T) {
		parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(`{"model":"claude-opus-5","speed":"fast","messages":[]}`)), domain.PlatformAnthropic)
		require.NoError(t, err)
		require.Equal(t, "fast", parsed.Speed)

		require.NoError(t, parsed.ReplaceBody([]byte(`{"model":"claude-opus-5","messages":[]}`)))
		require.Empty(t, parsed.Speed)
	})
}

// TestParseGatewayRequestThinkingEnabledModes 校验 Anthropic thinking 判定包含
// between_tools，以及 Claude 5.5 签名思考模型即使未显式声明 thinking 也视为启用。
func TestParseGatewayRequestThinkingEnabledModes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		protocol string
		body     string
		want     bool
	}{
		{name: "enabled", protocol: domain.PlatformAnthropic, body: `{"model":"claude-opus-4-6","thinking":{"type":"enabled"},"messages":[]}`, want: true},
		{name: "adaptive", protocol: domain.PlatformAnthropic, body: `{"model":"claude-opus-4-6","thinking":{"type":"adaptive"},"messages":[]}`, want: true},
		{name: "between_tools", protocol: domain.PlatformAnthropic, body: `{"model":"claude-sonnet-5-5","thinking":{"type":"between_tools"},"messages":[]}`, want: true},
		{name: "disabled", protocol: domain.PlatformAnthropic, body: `{"model":"claude-opus-4-6","thinking":{"type":"disabled"},"messages":[]}`, want: false},
		{name: "claude55 implied", protocol: domain.PlatformAnthropic, body: `{"model":"claude-sonnet-5-5","messages":[]}`, want: true},
		{name: "non anthropic protocol does not imply", protocol: "responses", body: `{"model":"claude-sonnet-5-5","messages":[]}`, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(tc.body)), tc.protocol)
			require.NoError(t, err)
			require.Equal(t, tc.want, parsed.ThinkingEnabled)
		})
	}
}

// TestObservedUpstreamResponseServiceTier 校验 observer 对 tier 的采信规则：
// terminal 优先、非 terminal 冲突则丢弃、未知档位忽略。
func TestObservedUpstreamResponseServiceTier(t *testing.T) {
	t.Run("anthropic usage.speed is observed", func(t *testing.T) {
		o := &upstreamResponseModelObserver{}
		o.ObserveAnthropic([]byte(`{"type":"message_start","message":{"model":"claude-opus-5","usage":{"speed":"fast"}}}`))
		require.Equal(t, "fast", o.ServiceTier())
	})

	t.Run("anthropic standard speed", func(t *testing.T) {
		o := &upstreamResponseModelObserver{}
		o.ObserveAnthropic([]byte(`{"model":"claude-opus-5","usage":{"speed":"standard"}}`))
		require.Equal(t, "standard", o.ServiceTier())
	})

	t.Run("non-streaming body reads top-level usage", func(t *testing.T) {
		o := &upstreamResponseModelObserver{}
		o.ObserveAnthropic([]byte(`{"model":"claude-opus-5","usage":{"speed":"fast"}}`))
		require.Equal(t, "fast", o.ServiceTier())
	})

	t.Run("unknown speed is ignored", func(t *testing.T) {
		o := &upstreamResponseModelObserver{}
		o.ObserveAnthropic([]byte(`{"model":"claude-opus-5","usage":{"speed":"turbo"}}`))
		require.Empty(t, o.ServiceTier())
	})

	t.Run("conflicting non-terminal declarations are dropped", func(t *testing.T) {
		o := &upstreamResponseModelObserver{}
		o.ObserveServiceTier("fast", false)
		o.ObserveServiceTier("standard", false)
		require.Empty(t, o.ServiceTier())
	})

	t.Run("terminal declaration wins over conflict", func(t *testing.T) {
		o := &upstreamResponseModelObserver{}
		o.ObserveServiceTier("fast", false)
		o.ObserveServiceTier("standard", false)
		o.ObserveServiceTier("default", true)
		require.Equal(t, "default", o.ServiceTier())
	})

	t.Run("openai terminal service_tier is normalized", func(t *testing.T) {
		o := &upstreamResponseModelObserver{}
		o.ObserveOpenAI([]byte(`{"type":"response.completed","response":{"model":"gpt-5.5","service_tier":"priority"}}`), "response.completed")
		require.Equal(t, OpenAIFastTierPriority, o.ServiceTier())
	})

	t.Run("nil observer is safe", func(t *testing.T) {
		var o *upstreamResponseModelObserver
		o.ObserveServiceTier("fast", false)
		require.Empty(t, o.ServiceTier())
	})
}
