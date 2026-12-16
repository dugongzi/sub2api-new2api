//go:build unit

package service

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGatewayRecordUsage_UpstreamFields(t *testing.T) {
	usageRepo := &openAIRecordUsageBestEffortLogRepoStub{}
	svc := newGatewayRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{})
	requested, effective := "max", "high"
	err := svc.RecordUsage(context.Background(), &RecordUsageInput{
		Result: &ForwardResult{
			RequestID: "ledger-id", Model: "claude-opus-4-6", Duration: time.Second,
			Usage:                    ClaudeUsage{InputTokens: 10, OutputTokens: 5},
			UpstreamHeaders:          http.Header{"X-Trace-Id": {" provider-id "}},
			RequestedReasoningEffort: &requested, ReasoningEffort: &effective,
		},
		APIKey: &APIKey{ID: 1}, User: &User{ID: 1},
		Account: &Account{ID: 1, Extra: map[string]any{"upstream_request_id_header": "X-Trace-Id"}},
	})
	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "ledger-id", usageRepo.lastLog.RequestID)
	require.Equal(t, "provider-id", optionalStringValue(usageRepo.lastLog.UpstreamRequestID))
	require.Equal(t, requested, optionalStringValue(usageRepo.lastLog.RequestedReasoningEffort))
	require.Equal(t, effective, optionalStringValue(usageRepo.lastLog.ReasoningEffort))
}

func TestOpenAIRecordUsage_UpstreamFields(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ws       bool
		wantID   string
		wantType RequestType
	}{
		{name: "http", wantID: "provider-id", wantType: RequestTypeStream},
		{name: "websocket", ws: true, wantType: RequestTypeWSV2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			billingRepo := &openAIRecordUsageBillingRepoStub{result: &UsageBillingApplyResult{Applied: true}}
			svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
			requested, effective := " xhigh ", "high"
			err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
				Result: &OpenAIForwardResult{
					RequestID: "ledger-id", Model: "gpt-5.1", Duration: time.Second,
					Stream: true, OpenAIWSMode: tc.ws,
					UpstreamHeaders:          http.Header{"X-Trace-Id": {"provider-id"}},
					ResponseHeaders:          http.Header{"X-Trace-Id": {"client-facing-id"}},
					RequestedReasoningEffort: &requested, ReasoningEffort: &effective,
				},
				APIKey: &APIKey{ID: 1, Group: &Group{RateMultiplier: 1}}, User: &User{ID: 1},
				Account:            &Account{ID: 1, Type: AccountTypeAPIKey, Extra: map[string]any{"upstream_request_id_header": "X-Trace-Id"}},
				NativeCompactionV2: !tc.ws,
			})
			require.NoError(t, err)
			require.NotNil(t, usageRepo.lastLog)
			require.Equal(t, "ledger-id", usageRepo.lastLog.RequestID)
			if tc.ws {
				require.Nil(t, usageRepo.lastLog.UpstreamRequestID)
			} else {
				require.Equal(t, tc.wantID, optionalStringValue(usageRepo.lastLog.UpstreamRequestID))
			}
			require.Equal(t, "xhigh", optionalStringValue(usageRepo.lastLog.RequestedReasoningEffort))
			require.Equal(t, effective, optionalStringValue(usageRepo.lastLog.ReasoningEffort))
			require.Equal(t, !tc.ws, usageRepo.lastLog.NativeCompactionV2)
			require.Equal(t, tc.wantType, usageRepo.lastLog.EffectiveRequestType())
		})
	}
}
