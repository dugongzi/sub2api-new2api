//go:build unit

package service

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/ent/paymentauditlog"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/payment"
	"github.com/stretchr/testify/require"
)

func newPaymentRecoveryWindowOrder(t *testing.T, ctx context.Context, client *dbent.Client, status string, expiresAt, updatedAt time.Time, paidAt *time.Time) *dbent.PaymentOrder {
	t.Helper()
	user, err := client.User.Create().
		SetEmail("payment-recovery-" + strconv.FormatInt(time.Now().UnixNano(), 10) + "@example.com").
		SetPasswordHash("hash").
		SetUsername("payment-recovery-user").
		Save(ctx)
	require.NoError(t, err)

	b := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(25).
		SetPayAmount(25).
		SetFeeRate(0).
		SetRechargeCode("PAY-RECOVERY-" + strconv.FormatInt(time.Now().UnixNano(), 10)).
		SetOutTradeNo("sub2_recovery_" + strconv.FormatInt(time.Now().UnixNano(), 10)).
		SetPaymentType(payment.TypeAlipay).
		SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(status).
		SetExpiresAt(expiresAt).
		SetClientIP("127.0.0.1").
		SetSrcHost("example.com").
		SetUpdatedAt(updatedAt)
	if paidAt != nil {
		b.SetPaidAt(*paidAt)
	}
	order, err := b.Save(ctx)
	require.NoError(t, err)
	return order
}

func TestLatePaymentRecoversAfterTradeNoRefresh(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusExpired, time.Now().Add(-3*time.Hour), time.Now(), nil)

	// Reconciliation writes the upstream trade number and refreshes updated_at.
	_, err := client.PaymentOrder.UpdateOneID(order.ID).
		SetPaymentTradeNo("upstream-trade").
		SetUpdatedAt(time.Now()).
		Save(ctx)
	require.NoError(t, err)

	svc, userRepo := newLateRecoveryTestService(client, order)
	err = svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID: order.OutTradeNo,
		TradeNo: "upstream-trade",
		Amount:  order.PayAmount,
		Status:  payment.NotificationStatusSuccess,
	}, payment.TypeAlipay)
	require.NoError(t, err)
	require.Equal(t, order.Amount, userRepo.getByIDUser.Balance)

	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, stored.Status)
	require.NotNil(t, stored.PaidAt)
	count, err := client.PaymentAuditLog.Query().
		Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("ORDER_RECOVERED")).
		Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestUnpaidFailedOrderRecoversAfterReservationWindow(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusFailed, time.Now().Add(-2*time.Hour), time.Now(), nil)

	svc, userRepo := newLateRecoveryTestService(client, order)
	err := svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID: order.OutTradeNo, TradeNo: "late-failed-trade", Amount: order.PayAmount,
		Status: payment.NotificationStatusSuccess,
	}, payment.TypeAlipay)
	require.NoError(t, err)
	require.Equal(t, order.Amount, userRepo.getByIDUser.Balance)

	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, stored.Status)
	require.NotNil(t, stored.PaidAt)
}

func TestAlreadyProcessedDoesNotFulfillUnpaidFailedOrder(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusFailed, time.Now().Add(-2*time.Hour), time.Now(), nil)
	svc := &PaymentService{entClient: client}
	require.NoError(t, svc.alreadyProcessed(ctx, order))
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusFailed, stored.Status)
	require.Nil(t, stored.PaidAt)
}

func TestUnpaidFailedOrderRequiresUpstreamConfirmation(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusFailed, time.Now().Add(-24*time.Hour), time.Now(), nil)
	calls := 0
	prov := paymentConfirmTestProvider{
		paymentFulfillmentTestProvider: paymentFulfillmentTestProvider{key: payment.TypeAlipay},
		err:                            errors.New("not paid upstream"), calls: &calls,
	}
	svc := &PaymentService{entClient: client}
	err := svc.HandleVerifiedPaymentNotification(ctx, &payment.PaymentNotification{
		OrderID: order.OutTradeNo, TradeNo: "in-window-failed-trade", Amount: order.PayAmount,
		Status: payment.NotificationStatusSuccess,
	}, prov)
	require.ErrorIs(t, err, ErrPaymentUpstreamUnconfirmed)
	require.Equal(t, 1, calls)

	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Nil(t, stored.PaidAt)
	require.Equal(t, OrderStatusFailed, stored.Status)
}

func TestExpirySweepFulfillsVerifiedLatePaidOrder(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusPending, time.Now().Add(-2*time.Hour), time.Now(), nil)
	provider := &paymentOrderLifecycleQueryProvider{
		key: payment.TypeAlipay,
		resp: &payment.QueryOrderResponse{
			TradeNo: order.OutTradeNo,
			Status:  payment.ProviderStatusPaid,
			Amount:  order.PayAmount,
		},
	}
	registry := payment.NewRegistry()
	registry.Register(provider)
	svc, userRepo := newLateRecoveryTestService(client, order)
	svc.registry = registry
	svc.providersLoaded = true

	expired, err := svc.ExpireTimedOutOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 0, expired)
	require.Equal(t, order.Amount, userRepo.getByIDUser.Balance)
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, stored.Status)
	require.NotNil(t, stored.PaidAt)
}

func newLateRecoveryTestService(client *dbent.Client, order *dbent.PaymentOrder) (*PaymentService, *mockUserRepo) {
	userRepo := &mockUserRepo{getByIDUser: &User{ID: order.UserID, Email: order.UserEmail}}
	userRepo.updateBalanceFn = func(_ context.Context, _ int64, amount float64) error {
		userRepo.getByIDUser.Balance += amount
		return nil
	}
	repo := &paymentOrderLifecycleRedeemRepo{codesByCode: map[string]*RedeemCode{order.RechargeCode: {ID: 1, Code: order.RechargeCode, Type: RedeemTypeBalance, Value: order.Amount, Status: StatusUnused}}}
	return &PaymentService{entClient: client, redeemService: NewRedeemService(repo, userRepo, nil, nil, nil, client, nil, nil)}, userRepo
}

func TestVerifiedLateRecoveryIsIdempotentAcrossStatuses(t *testing.T) {
	for _, status := range []string{OrderStatusExpired, OrderStatusCancelled, OrderStatusFailed, OrderStatusPending} {
		t.Run(status, func(t *testing.T) {
			ctx := t.Context()
			client := newPaymentConfigServiceTestClient(t)
			order := newPaymentRecoveryWindowOrder(t, ctx, client, status, time.Now().Add(-24*time.Hour), time.Now(), nil)
			svc, userRepo := newLateRecoveryTestService(client, order)
			n := &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: "late-trade", Amount: order.PayAmount, Status: payment.NotificationStatusSuccess}
			require.NoError(t, svc.HandlePaymentNotification(ctx, n, payment.TypeAlipay))
			require.NoError(t, svc.HandlePaymentNotification(ctx, n, payment.TypeAlipay))
			require.Equal(t, order.Amount, userRepo.getByIDUser.Balance)
			stored, err := client.PaymentOrder.Get(ctx, order.ID)
			require.NoError(t, err)
			require.Equal(t, OrderStatusCompleted, stored.Status)
		})
	}
}

func TestExpiryUnknownProviderStatusRetriesForOneHour(t *testing.T) {
	for _, elapsed := range []time.Duration{10 * time.Minute, 2 * time.Hour} {
		t.Run(elapsed.String(), func(t *testing.T) {
			ctx := t.Context()
			client := newPaymentConfigServiceTestClient(t)
			order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusPending, time.Now().Add(-elapsed), time.Now(), nil)
			provider := &paymentOrderLifecycleQueryProvider{key: payment.TypeAlipay}
			registry := payment.NewRegistry()
			registry.Register(provider)
			svc := &PaymentService{entClient: client, registry: registry, providersLoaded: true}
			count, err := svc.ExpireTimedOutOrders(ctx)
			require.NoError(t, err)
			stored, err := client.PaymentOrder.Get(ctx, order.ID)
			require.NoError(t, err)
			if elapsed < time.Hour {
				require.Zero(t, count)
				require.Equal(t, OrderStatusPending, stored.Status)
			} else {
				require.Equal(t, 1, count)
				require.Equal(t, OrderStatusExpired, stored.Status)
			}
		})
	}
}

func TestLatePaymentUsesExpiresAtAfterTradeNoRefresh(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusExpired, time.Now().Add(-3*time.Hour), time.Now(), nil)

	// Reconciliation writes the upstream trade number and refreshes updated_at.
	_, err := client.PaymentOrder.UpdateOneID(order.ID).
		SetPaymentTradeNo("upstream-trade").
		SetUpdatedAt(time.Now()).
		Save(ctx)
	require.NoError(t, err)

	svc := &PaymentService{restrictLateRecovery: true, entClient: client}
	err = svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID: order.OutTradeNo,
		TradeNo: "upstream-trade",
		Amount:  order.PayAmount,
		Status:  payment.NotificationStatusSuccess,
	}, payment.TypeAlipay)
	require.ErrorIs(t, err, ErrPaymentAfterRecoveryWindow)

	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusExpired, stored.Status)
	require.Nil(t, stored.PaidAt)
	count, err := client.PaymentAuditLog.Query().
		Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("PAYMENT_AFTER_EXPIRY")).
		Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestUnpaidFailedOrderCannotBeRevivedAfterRecoveryWindow(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusFailed, time.Now().Add(-2*time.Hour), time.Now(), nil)

	svc := &PaymentService{restrictLateRecovery: true, entClient: client}
	err := svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID: order.OutTradeNo, TradeNo: "late-failed-trade", Amount: order.PayAmount,
		Status: payment.NotificationStatusSuccess,
	}, payment.TypeAlipay)
	require.ErrorIs(t, err, ErrPaymentAfterRecoveryWindow)

	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusFailed, stored.Status)
	require.Nil(t, stored.PaidAt)
}

func TestExpirySweepClosesLatePaidPendingOrderWithoutFulfillment(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusPending, time.Now().Add(-2*time.Hour), time.Now(), nil)
	provider := &paymentOrderLifecycleQueryProvider{
		key: payment.TypeAlipay,
		resp: &payment.QueryOrderResponse{
			TradeNo: order.OutTradeNo,
			Status:  payment.ProviderStatusPaid,
			Amount:  order.PayAmount,
		},
	}
	registry := payment.NewRegistry()
	registry.Register(provider)
	svc := &PaymentService{restrictLateRecovery: true, entClient: client, registry: registry, providersLoaded: true}

	expired, err := svc.ExpireTimedOutOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, expired)
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusExpired, stored.Status)
	require.Nil(t, stored.PaidAt)
}

func TestLateSuccessRecoveryOptInRequiresConfirmationAndSettlesOnce(t *testing.T) {
	ctx := t.Context()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusExpired, time.Now().Add(-3*time.Hour), time.Now(), nil)
	svc, userRepo := newLateRecoveryTestService(client, order)
	calls := 0
	provider := paymentConfirmTestProvider{paymentFulfillmentTestProvider: paymentFulfillmentTestProvider{key: payment.TypeAlipay}, calls: &calls, err: errors.New("unconfirmed")}
	notification := &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: "late-success", Amount: order.PayAmount, Status: payment.NotificationStatusSuccess}
	require.ErrorIs(t, svc.HandleVerifiedPaymentNotification(ctx, notification, provider), ErrPaymentUpstreamUnconfirmed)
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Nil(t, stored.PaidAt)
	provider.err = nil
	require.NoError(t, svc.HandleVerifiedPaymentNotification(ctx, notification, provider))
	require.NoError(t, svc.HandleVerifiedPaymentNotification(ctx, notification, provider))
	stored, err = client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, stored.Status)
	require.NotNil(t, stored.PaidAt)
	require.Equal(t, 2, calls, "the completed duplicate skips confirmation and fulfillment")
	require.Equal(t, order.Amount, userRepo.getByIDUser.Balance)

}

func TestExpiryQueryFailureDelaysOnlyWithinBoundedWindow(t *testing.T) {
	for _, age := range []time.Duration{10 * time.Minute, 2 * time.Hour} {
		t.Run(age.String(), func(t *testing.T) {
			ctx := t.Context()
			client := newPaymentConfigServiceTestClient(t)
			order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusPending, time.Now().Add(-age), time.Now(), nil)
			provider := &paymentOrderLifecycleQueryProvider{key: payment.TypeAlipay}
			registry := payment.NewRegistry()
			registry.Register(provider)
			svc := &PaymentService{restrictLateRecovery: true, entClient: client, registry: registry, providersLoaded: true}
			expired, err := svc.ExpireTimedOutOrders(ctx)
			require.NoError(t, err)
			stored, err := client.PaymentOrder.Get(ctx, order.ID)
			require.NoError(t, err)
			if age < paymentExpiryQueryRetryWindow {
				require.Zero(t, expired)
				require.Equal(t, OrderStatusPending, stored.Status)
				require.Zero(t, provider.cancelCalls)
			} else {
				require.Equal(t, 1, expired)
				require.Equal(t, OrderStatusExpired, stored.Status)
				require.Zero(t, provider.cancelCalls, "unknown upstream status must not cancel a potentially paid remote order")
			}
			require.Equal(t, 1, provider.queryCalls)
		})
	}
}

func TestPaymentRecoveryWindowStartupAndBoundary(t *testing.T) {
	for _, tc := range []struct {
		value      string
		restricted bool
	}{{"", false}, {"true", false}, {"false", true}, {" FALSE ", true}} {
		t.Run("setting-"+tc.value, func(t *testing.T) {
			t.Setenv("PAYMENT_LATE_SUCCESS_RECOVERY_ENABLED", tc.value)
			svc := NewPaymentService(nil, nil, nil, nil, nil, nil, nil, nil, nil)
			require.Equal(t, tc.restricted, svc.restrictLateRecovery)
		})
	}
	now := time.Now()
	order := &dbent.PaymentOrder{ExpiresAt: now.Add(-30 * time.Minute)}
	require.True(t, paymentOrderWithinRecoveryWindow(order, now))
	require.False(t, paymentOrderWithinRecoveryWindow(order, now.Add(time.Nanosecond)))
}

func TestPaymentRecoveryWindowConditionalUpdateRejectsStaleExpiry(t *testing.T) {
	ctx := t.Context()
	client := newPaymentConfigServiceTestClient(t)
	order := newPaymentRecoveryWindowOrder(t, ctx, client, OrderStatusPending, time.Now(), time.Now(), nil)
	svc, users := newLateRecoveryTestService(client, order)
	svc.restrictLateRecovery = true
	_, err := client.PaymentOrder.UpdateOneID(order.ID).SetExpiresAt(time.Now().Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	require.ErrorIs(t, svc.toPaid(ctx, order, "trade", order.PayAmount, payment.TypeAlipay), ErrPaymentAfterRecoveryWindow)
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Nil(t, stored.PaidAt)
	require.Zero(t, users.getByIDUser.Balance)
}
