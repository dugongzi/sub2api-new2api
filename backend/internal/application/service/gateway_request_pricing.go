package service

import (
	"context"
	"time"
)

func gatewayTokenRequestBillingGroupFromContext(ctx context.Context) *Group {
	return tokenRequestBillingGroupFromContext(ctx)
}
func RequestPricingAtFromContext(ctx context.Context) time.Time {
	return OpenAIPricingAtFromContext(ctx)
}
