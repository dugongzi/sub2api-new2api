//go:build unit

// 偏差：W 原文件无构建标签；L service 包的测试辅助位于 unit 标签文件，故同标签。

package service

// Ported verbatim from W backend/internal/service/grok_sse_transport_config_test.go (import paths mapped to L).

import (
	"io"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/stretchr/testify/require"
)

func TestGrokSSEPrefiltersRespectConfiguredEventLimits(t *testing.T) {
	filters := []struct {
		name string
		wrap func(io.ReadCloser, *config.Config) io.ReadCloser
	}{
		{"billing_ping", func(source io.ReadCloser, cfg *config.Config) io.ReadCloser {
			return newGrokResponsesBillingPingFilterBody(source, &Account{Platform: PlatformGrok}, cfg.Gateway.MaxLineSize, cfg)
		}},
		{"client_tools", func(source io.ReadCloser, cfg *config.Config) io.ReadCloser {
			return newGrokResponsesClientToolStreamBody(source, apicompat.ResponsesClientToolMapping{}, cfg.Gateway.MaxLineSize, cfg)
		}},
	}
	for _, filter := range filters {
		t.Run(filter.name, func(t *testing.T) {
			for _, tc := range []struct {
				name    string
				gateway config.GatewayConfig
				wire    string
				limited bool
			}{
				{
					name:    "byte_limit",
					gateway: config.GatewayConfig{MaxLineSize: 1 << 20, SSEEventMaxBytes: 64},
					wire:    strings.Repeat(": "+strings.Repeat("x", 30)+"\n", 3) + "\n",
					limited: true,
				},
				{
					name:    "line_limit",
					gateway: config.GatewayConfig{MaxLineSize: 1 << 20, SSEEventMaxLines: 2},
					wire:    strings.Repeat(": keepalive\n", 3) + "\n",
					limited: true,
				},
				{
					name:    "event_larger_than_individual_line_limit",
					gateway: config.GatewayConfig{MaxLineSize: 128, SSEEventMaxBytes: 1024},
					wire:    strings.Repeat(": "+strings.Repeat("x", 30)+"\n", 8) + "\n",
				},
				{
					name:    "line_limit_above_default",
					gateway: config.GatewayConfig{MaxLineSize: 1 << 20, SSEEventMaxLines: defaultSSEEventMaxLines + 1},
					wire:    strings.Repeat(": keepalive\n", defaultSSEEventMaxLines+1) + "\n",
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					body := filter.wrap(io.NopCloser(strings.NewReader(tc.wire)), &config.Config{Gateway: tc.gateway})
					defer func() { require.NoError(t, body.Close()) }()
					output, err := io.ReadAll(body)
					if tc.limited {
						require.ErrorIs(t, err, errSSETransportLimit)
						return
					}
					require.NoError(t, err)
					require.Equal(t, tc.wire, string(output))
				})
			}
		})
	}
}
