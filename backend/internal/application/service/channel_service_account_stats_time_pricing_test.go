//go:build unit

package service

// 移植自 W(328db26f4) service/channel_service_test.go:2526-2530 与 2574-2583。
// 偏差：W 放在 channel_service_test.go；L 的该文件尚无 net/http 与 infraerrors 导入，
// 为不改动既有测试文件的导入块，单独放在本文件，测试内容逐字保留。

import (
	"net/http"
	"testing"

	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/stretchr/testify/require"
)

func validTimePricingForTest() *ChannelTimePricing {
	return &ChannelTimePricing{Timezone: "Asia/Shanghai", Periods: []ChannelTimePricingPeriod{
		{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
	}}
}

func TestValidateAccountStatsPricingRulesRejectsTimePricing(t *testing.T) {
	rules := []AccountStatsPricingRule{{Pricing: []ChannelModelPricing{{
		BillingMode: BillingModeToken,
		TimePricing: validTimePricingForTest(),
	}}}}

	appErr := infraerrors.FromError(validateAccountStatsPricingRules(rules))
	require.Equal(t, int32(http.StatusBadRequest), appErr.Code)
	require.Equal(t, "ACCOUNT_STATS_TIME_PRICING_UNSUPPORTED", appErr.Reason)
}
