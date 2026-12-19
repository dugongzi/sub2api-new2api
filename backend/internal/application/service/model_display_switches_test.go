//go:build unit

package service

import (
	"encoding/json"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestAnthropicLongContextAliasesDisabled(t *testing.T) {
	svc := &GatewayService{cfg: &config.Config{}}
	svc.cfg.Gateway.AnthropicLongContextModelAliases = new(bool)
	models := []string{"x", "manual[1m]"}
	require.Equal(t, models, svc.ExpandAnthropicLongContextModels(t.Context(), nil, models))
}

func TestOpenAICreditsDecimalSnapshot(t *testing.T) {
	snap, err := creditsSnapshotFromUsage(&OpenAIQuotaUsage{Credits: json.RawMessage(`{"has_credits":true,"unlimited":false,"balance":123456789123456789.500}`)})
	require.NoError(t, err)
	require.Equal(t, "123456789123456789.500", *snap.Credits.Balance)
	for _, raw := range []string{`{}`, `{"has_credits":true,"balance":[]}`, `{"has_credits":true,"balance":"` + strings.Repeat("0", 65) + `"}`} {
		_, err := creditsSnapshotFromUsage(&OpenAIQuotaUsage{Credits: json.RawMessage(raw)})
		require.Error(t, err)
	}
}
