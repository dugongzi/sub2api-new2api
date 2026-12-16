package service

import (
	"errors"
	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
)

// ErrPaymentAfterRecoveryWindow is retained for transport compatibility.
// Deprecated: verified successful payments no longer have a recovery deadline.
var ErrPaymentAfterRecoveryWindow = errors.New("payment arrived after recovery window")

func paymentOrderRequiresInitialConfirmation(order *dbent.PaymentOrder) bool {
	if order == nil || order.PaidAt != nil {
		return false
	}
	switch order.Status {
	case OrderStatusPending, OrderStatusExpired, OrderStatusCancelled, OrderStatusFailed:
		return true
	default:
		return false
	}
}
