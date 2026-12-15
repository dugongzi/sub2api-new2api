package service

import (
	"context"
	"time"
)

func gatewayTokenRequestBillingGroupFromContext(ctx context.Context) *Group {
	return tokenRequestBillingGroupFromContext(ctx)
}
func gatewayTokenRequestPricingAtFromContext(ctx context.Context) (time.Time, bool) {
	return tokenRequestPricingAtFromContext(ctx)
}
func RequestPricingAtFromContext(ctx context.Context) time.Time {
	return OpenAIPricingAtFromContext(ctx)
}
