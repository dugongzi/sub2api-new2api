package handler

import (
	"encoding/json"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestSubscriptionListQuotaResets(t *testing.T) {
	now := time.Now()
	limit := 1.0
	sub := &service.UserSubscription{Status: service.SubscriptionStatusActive, ExpiresAt: now.Add(35 * 24 * time.Hour), DailyWindowStart: &now, WeeklyWindowStart: &now, MonthlyWindowStart: &now, Group: &service.Group{DailyLimitUSD: &limit, WeeklyLimitUSD: &limit, MonthlyLimitUSD: &limit}}
	item := subscriptionListItem(sub, "en")
	require.Equal(t, sub.DailyResetTime(), item.DailyResetsAt)
	require.Equal(t, sub.WeeklyResetTime(), item.WeeklyResetsAt)
	require.Equal(t, sub.MonthlyResetTime(), item.MonthlyResetsAt)
	data, err := json.Marshal(item)
	require.NoError(t, err)
	for _, key := range []string{"daily_resets_at", "weekly_resets_at", "monthly_resets_at"} {
		require.Contains(t, string(data), key)
	}
	sub.Group.DailyLimitUSD = nil
	require.Nil(t, subscriptionListItem(sub, "en").DailyResetsAt)
	sub.Status = service.SubscriptionStatusExpired
	data, err = json.Marshal(subscriptionListItem(sub, "en"))
	require.NoError(t, err)
	require.NotContains(t, string(data), "_resets_at")
}
