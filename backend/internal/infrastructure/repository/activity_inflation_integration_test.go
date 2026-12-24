//go:build integration

package repository

import (
	"context"
	"fmt"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	ac "github.com/DR-lin-eng/sub2api-no2api/internal/modules/activitycenter"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/payment"
	"github.com/stretchr/testify/require"
	"sync"
	"testing"
	"time"
)

type failedInflationRepo struct{ *activityCenterRepository }

func (f failedInflationRepo) CreateRecord(context.Context, *ac.Record) error {
	return fmt.Errorf("injected record failure")
}
func TestActivityInflationConcurrent(t *testing.T) {
	ctx := context.Background()
	repo, svc, id, uid := activityTestSetup(t, "custom", ac.ActivityConfig{})
	start, end := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	config := `{"inflate":{"min_value":"0","max_value":"1000","min_inflate_pct":"5","max_inflate_pct":"5","quota":{"step":"100","grant":1,"bonus_cap":"0","codes":true,"online":true}}}`
	_, err := integrationDB.Exec("UPDATE act_campaigns SET type='inflate',starts_at=$1,ends_at=$2,config_json=$3 WHERE id=$4", start, end, config, id)
	require.NoError(t, err)
	client := testEntClient(t)
	codes := NewRedeemCodeRepository(client)
	rs := service.NewRedeemService(codes, NewUserRepository(client, integrationDB), nil, nil, nil, client, nil, nil)
	rs.SetInflationResolver(svc)
	names := []string{}
	for i, value := range []float64{100, 10, 10, 80} {
		code := &service.RedeemCode{Code: fmt.Sprintf("act-%d-%d", uid, i), Type: "balance", Value: value, Status: "unused", MaxUses: 1, MaxUsesPerUser: 1}
		require.NoError(t, codes.Create(ctx, code))
		names = append(names, code.Code)
		t.Cleanup(func() { _ = codes.Delete(ctx, code.ID) })
	}
	t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM act_inflation_adjustments WHERE campaign_id=$1", id) })
	first, err := rs.Redeem(ctx, uid, names[0])
	require.NoError(t, err)
	require.Equal(t, 100., first.Value)
	var wg sync.WaitGroup
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := rs.Redeem(service.WithRechargeOptions(ctx, i == 1, false), uid, names[i]); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, 120.5, activityBalance(t, uid))
	require.Equal(t, 1, activityCount(t, "act_participation_records", id))
	_, err = rs.Redeem(ctx, uid, names[1])
	require.Error(t, err)
	_, err = rs.Redeem(ctx, uid, names[3])
	require.NoError(t, err)
	item, err := svc.GetVisibleForUser(ctx, id, uid)
	require.NoError(t, err)
	require.Equal(t, "200", item.Recharge.Total)
	require.Equal(t, int64(1), item.Recharge.Inflation.Available)
	require.NoError(t, svc.AdjustInflation(ctx, id, uid, []ac.InflationAdjustment{{UserID: uid, Chances: 2, Amount: "0", Reason: "test"}}))
	item, err = svc.GetVisibleForUser(ctx, id, uid)
	require.NoError(t, err)
	require.Equal(t, int64(3), item.Recharge.Inflation.Available)
	events, err := repo.InflationHistory(ctx, id, uid, start, end, 0)
	require.NoError(t, err)
	require.Len(t, events, 5)
	stamp := fmt.Sprintf("activity-%d", time.Now().UnixNano())
	order, err := client.PaymentOrder.Create().SetUserID(uid).SetUserEmail("example@test.com").SetUserName(stamp).SetAmount(120).SetPayAmount(100).SetBonusAmount(20).SetRechargeCode(stamp).SetOutTradeNo(stamp).SetPaymentType(payment.TypeAlipay).SetPaymentTradeNo(stamp).SetStatus(service.OrderStatusPaid).SetPaidAt(time.Now()).SetExpiresAt(end).SetClientIP("127.0.0.1").SetSrcHost("fixture.test").Save(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		if code, err := codes.GetByCode(ctx, stamp); err == nil {
			_ = codes.Delete(ctx, code.ID)
		}
		_ = client.PaymentOrder.DeleteOneID(order.ID).Exec(ctx)
	})
	ps := service.NewPaymentService(client, payment.NewRegistry(), nil, rs, nil, nil, NewUserRepository(client, integrationDB), nil, nil)
	for range 2 {
		require.NoError(t, ps.ExecuteBalanceFulfillment(ctx, order.ID))
	}
	settled, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, 125., settled.ProviderSnapshot["inflated_credit"])
	require.Equal(t, 5., settled.ProviderSnapshot["inflate_pct"])
	require.Equal(t, 325.5, activityBalance(t, uid))
	item, err = svc.GetVisibleForUser(ctx, id, uid)
	require.NoError(t, err)
	require.Equal(t, "300", item.Recharge.Total)
	require.Equal(t, "100", item.Recharge.Inflation.Online)
	require.Equal(t, int64(2), item.Recharge.Inflation.Used)
	failed := &service.RedeemCode{Code: stamp + "fail", Type: "balance", Value: 10, Status: "unused", MaxUses: 1, MaxUsesPerUser: 1}
	require.NoError(t, codes.Create(ctx, failed))
	t.Cleanup(func() { _ = codes.Delete(ctx, failed.ID) })
	rs.SetInflationResolver(ac.NewService(failedInflationRepo{repo}))
	_, err = rs.Redeem(ctx, uid, failed.Code)
	require.ErrorContains(t, err, "injected record failure")
	rs.SetInflationResolver(svc)
	require.Equal(t, 325.5, activityBalance(t, uid))
	unused, err := codes.GetByID(ctx, failed.ID)
	require.NoError(t, err)
	require.Zero(t, unused.UsedCount)
	// Expiry preserves audit while the following period excludes old principal.
	cutoff := time.Now()
	_, err = integrationDB.Exec("UPDATE act_campaigns SET ends_at=$1,status='archived' WHERE id=$2", cutoff, id)
	require.NoError(t, err)
	data, err := svc.InflationReport(ctx, id, 0, fmt.Sprint(uid), 0)
	require.NoError(t, err)
	expired := data.([]ac.InflationStats)[0]
	require.Zero(t, expired.Available)
	require.Positive(t, expired.Expired)
	_, err = integrationDB.Exec("INSERT INTO act_recharge_events VALUES($1,$2,250,250,false,$3)", -uid, uid, cutoff)
	require.NoError(t, err)
	nextStart, nextEnd := cutoff.Add(time.Hour), cutoff.Add(2*time.Hour)
	next, err := svc.Create(ctx, &ac.CreateInput{Title: "next", Type: "inflate", Status: "active", StartsAt: &nextStart, EndsAt: &nextEnd, ConfigJSON: config})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.Exec("DELETE FROM act_inflation_adjustments WHERE campaign_id=$1", next.ID)
		_, _ = integrationDB.Exec("DELETE FROM act_campaigns WHERE id=$1", next.ID)
	})
	data, err = svc.InflationReport(ctx, next.ID, 0, fmt.Sprint(uid), 0)
	require.NoError(t, err)
	period := data.([]ac.InflationStats)[0]
	require.Equal(t, "250", period.Principal)
	require.EqualValues(t, 2, period.Available)
	require.Zero(t, period.Used)
	require.NoError(t, svc.AdjustInflation(ctx, next.ID, uid, []ac.InflationAdjustment{{UserID: uid, Chances: 1, Amount: "0", Reason: "Prepare next campaign"}}))
	data, err = svc.InflationReport(ctx, next.ID, 0, fmt.Sprint(uid), 0)
	require.NoError(t, err)
	require.EqualValues(t, 3, data.([]ac.InflationStats)[0].Available)
	require.ErrorIs(t, svc.AdjustInflation(ctx, id, uid, []ac.InflationAdjustment{{UserID: uid, Chances: 1, Amount: "0", Reason: "Expired"}}), ac.ErrCampaignNotVisible)

}

func TestActivityInflationOnlinePrincipalBoundary(t *testing.T) {
	ctx := context.Background()
	repo, svc, id, uid := activityTestSetup(t, "custom", ac.ActivityConfig{})
	start, end := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	config := `{"inflate":{"min_value":"100.01","max_value":"100.01","min_inflate_pct":"10","max_inflate_pct":"10","quota":{"step":"100","grant":1,"bonus_cap":"0","codes":false,"online":true}}}`
	_, err := integrationDB.Exec("UPDATE act_campaigns SET type='inflate',starts_at=$1,ends_at=$2,config_json=$3 WHERE id=$4", start, end, config, id)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM act_inflation_adjustments WHERE campaign_id=$1", id) })
	require.NoError(t, svc.AdjustInflation(ctx, id, uid, []ac.InflationAdjustment{{UserID: uid, Chances: 1, Amount: "0", Reason: "Boundary fixture"}}))
	client := testEntClient(t)
	codes := NewRedeemCodeRepository(client)
	users := NewUserRepository(client, integrationDB)
	rs := service.NewRedeemService(codes, users, nil, nil, nil, client, nil, nil)
	rs.SetInflationResolver(svc)
	stamp := fmt.Sprintf("boundary-%d", time.Now().UnixNano())
	order, err := client.PaymentOrder.Create().SetUserID(uid).SetUserEmail("boundary@fixture.invalid").SetUserName(stamp).
		SetAmount(120.02).SetPayAmount(100.01).SetBonusAmount(20.01).SetRechargeCode(stamp).SetOutTradeNo(stamp).
		SetPaymentType(payment.TypeAlipay).SetPaymentTradeNo(stamp).SetStatus(service.OrderStatusPaid).SetPaidAt(time.Now()).
		SetExpiresAt(end).SetClientIP("127.0.0.1").SetSrcHost("fixture.test").Save(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		if code, err := codes.GetByCode(ctx, stamp); err == nil {
			_ = codes.Delete(ctx, code.ID)
		}
		_ = client.PaymentOrder.DeleteOneID(order.ID).Exec(ctx)
	})
	ps := service.NewPaymentService(client, payment.NewRegistry(), nil, rs, nil, nil, users, nil, nil)
	require.NoError(t, ps.ExecuteBalanceFulfillment(ctx, order.ID))
	require.InDelta(t, 130.021, activityBalance(t, uid), 1e-8)
	stats, err := repo.InflationStats(ctx, &ac.Campaign{ID: id, StartsAt: &start, EndsAt: &end}, ac.InflationQuota{Online: true}, uid, "", 0)
	require.NoError(t, err)
	require.Len(t, stats, 1)
	require.Equal(t, "100.01", stats[0].Principal)
	require.Equal(t, "100.01", stats[0].Total)
	require.EqualValues(t, 1, stats[0].Used)
	require.Equal(t, "10.001", stats[0].Bonus)
}
