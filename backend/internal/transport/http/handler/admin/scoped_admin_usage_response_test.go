package admin

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestScopedAdminUsageLogResponse_ExposesOnlyAllowlistedFields(t *testing.T) {
	upstreamRequestID := "upstream-rid-1"
	requested := "max"
	forwarded := "xhigh"
	rateMultiplier := 1.5
	accountStatsCost := 2.5
	modelChain := "a→b"
	upstreamResponseModel := "gpt-5.4-2026"
	mismatch := true
	record := &service.UsageLog{
		RequestID:                 "req_scoped",
		Model:                     "gpt-5.4",
		ReasoningEffort:           &forwarded,
		RequestedReasoningEffort:  &requested,
		UpstreamRequestID:         &upstreamRequestID,
		NativeCompactionV2:        true,
		AccountRateMultiplier:     &rateMultiplier,
		AccountStatsCost:          &accountStatsCost,
		AccountID:                 42,
		APIKeyID:                  7,
		UserID:                    9,
		ModelMappingChain:         &modelChain,
		UpstreamResponseModel:     &upstreamResponseModel,
		UpstreamModelMismatch:     &mismatch,
		LongContextBillingApplied: true,
	}

	out := scopedAdminUsageLogResponse(record)
	require.NotNil(t, out)

	// 三项持久字段必须出现在受限密钥的显式 allowlist 中。
	require.Equal(t, true, out["native_compaction_v2"])
	require.Equal(t, &upstreamRequestID, out["upstream_request_id"])
	require.NotNil(t, out["upstream_reasoning_effort"])
	expectedEffort := "xhigh"
	require.Equal(t, &expectedEffort, out["upstream_reasoning_effort"])

	// 关联资源对象仍然不可见（只保留 ID 与计费倍率快照标量）。
	require.NotContains(t, out, "account")
	require.NotContains(t, out, "user")
	require.NotContains(t, out, "api_key")
	require.NotContains(t, out, "group")
	require.NotContains(t, out, "subscription")
}

func TestScopedAdminUsageLogResponse_NilRecord(t *testing.T) {
	require.Nil(t, scopedAdminUsageLogResponse(nil))
}
