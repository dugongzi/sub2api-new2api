package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateUpstreamBillingManualRate(t *testing.T) {
	for _, ok := range []map[string]any{
		{},
		{UpstreamBillingManualRateExtraKey: 0.0},
		{UpstreamBillingManualRateExtraKey: 0.8},
		{UpstreamBillingManualRateExtraKey: json.Number("1.5")},
	} {
		require.NoError(t, validateUpstreamBillingManualRate(ok), ok)
	}
	for _, bad := range []map[string]any{
		{UpstreamBillingManualRateExtraKey: "0.8"},
		{UpstreamBillingManualRateExtraKey: -1.0},
		{UpstreamBillingManualRateExtraKey: 1000.0},
		{UpstreamBillingManualRateExtraKey: nil},
	} {
		require.ErrorIs(t, validateUpstreamBillingManualRate(bad), errInvalidUpstreamBillingManualRate, bad)
	}
}
