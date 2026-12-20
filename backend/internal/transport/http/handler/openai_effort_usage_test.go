//go:build unit

package handler

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/dto"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestOpenAIResponsesUsageReportsConfigurationUpdateEffort(t *testing.T) {
	for _, tc := range []struct {
		name, model, pinned, requested, ceiling, forwarded string
	}{
		{"current turn", "gpt-6.1-sol", "medium", "high", "", "high"},
		{"Astra Max", "gpt-6.3-astra", "xhigh", "max", "", "max"},
		{"Astra capped", "gpt-6.3-astra", "low", "max", "high", "high"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const input = `[{"role":"user","content":"hello"},{"type":"configuration_update","reasoning":{"effort":%q}}]`
			body := fmt.Sprintf(`{"model":%q,"input":%s,"reasoning":{"effort":%q}}`, tc.model, fmt.Sprintf(input, tc.requested), tc.pinned)
			wire, usage := captureResponsesEffortUsage(t, tc.model, body, tc.ceiling)
			require.Equal(t, tc.pinned, gjson.GetBytes(wire, "reasoning.effort").String())
			require.JSONEq(t, fmt.Sprintf(input, tc.forwarded), gjson.GetBytes(wire, "input").Raw)
			require.NotNil(t, usage.RequestedReasoningEffort)
			require.Equal(t, tc.requested, *usage.RequestedReasoningEffort)
			require.NotNil(t, usage.ReasoningEffort)
			require.Equal(t, tc.forwarded, *usage.ReasoningEffort)
			user := dto.UsageLogFromService(usage)
			require.NotNil(t, user.ReasoningEffort)
			require.Equal(t, tc.requested, *user.ReasoningEffort)
			admin := dto.UsageLogFromServiceAdmin(usage)
			if tc.requested == tc.forwarded {
				require.Nil(t, admin.UpstreamReasoningEffort)
			} else {
				require.NotNil(t, admin.UpstreamReasoningEffort)
				require.Equal(t, tc.forwarded, *admin.UpstreamReasoningEffort)
			}
		})
	}
}

func captureResponsesEffortUsage(t *testing.T, model, body, ceiling string) ([]byte, *service.UsageLog) {
	t.Helper()
	upstream := newSolToolsCapturedUpstream(&http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(fmt.Sprintf(`{"id":"resp_effort","model":%q,"status":"completed","output":[],"usage":{"input_tokens":10,"output_tokens":1}}`, model))),
	})
	account := service.Account{
		ID: 1, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "test-key"},
	}
	usageRepo := &openAIWSUsageHandlerUsageLogRepoStub{created: make(chan *service.UsageLog, 1)}
	cfg := &config.Config{RunMode: config.RunModeSimple}
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	gateway := service.NewOpenAIGatewayService(
		&openAIWSUsageHandlerAccountRepoStub{account: account}, usageRepo, nil, nil, nil, nil, nil, cfg,
		nil, nil, service.NewBillingService(cfg, nil), nil, billing, upstream, &service.DeferredService{},
		nil, nil, nil, nil, nil, nil, nil,
	)
	h := NewOpenAIGatewayHandler(gateway, service.NewConcurrencyService(nil), billing,
		service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg), nil, nil, nil, nil, cfg)
	c, rec := newSolToolsFailoverContext(t, body)
	key := c.MustGet(string(middleware.ContextKeyAPIKey)).(*service.APIKey)
	key.Group.MaxReasoningEffort = ceiling
	h.Responses(c)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	_, _, bodies := upstream.snapshot()
	require.Len(t, bodies, 1)
	require.Len(t, usageRepo.created, 1)
	return bodies[0], <-usageRepo.created
}
