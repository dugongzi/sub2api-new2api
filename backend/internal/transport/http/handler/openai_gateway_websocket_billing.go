package handler

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/google/uuid"
)

type openAIWSTurnPricing struct {
	mu sync.Mutex
	at time.Time
}

func openAIWSAttemptUsageContext(parent context.Context) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	// Relay turn numbers restart on account failover. Give every upstream proxy
	// attempt its own namespace so completed turns cannot collide after a retry.
	return context.WithValue(parent, ctxkey.UsageBillingRequestID, uuid.NewString())
}

func openAIWSTurnUsageContext(parent context.Context, turn int) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	requestID, _ := parent.Value(ctxkey.UsageBillingRequestID).(string)
	if strings.TrimSpace(requestID) == "" {
		requestID = uuid.NewString()
	}
	// The turn number is assigned by the relay, never taken from client frames.
	return context.WithValue(parent, ctxkey.UsageBillingRequestID, fmt.Sprintf("%s:turn:%d", requestID, turn))
}

func (p *openAIWSTurnPricing) freeze(at time.Time) {
	p.mu.Lock()
	p.at = at
	p.mu.Unlock()
}

// currentOr falls back to the relay-reported turn start when no BeforeTurn
// freeze happened, which is the normal case for the passthrough first turn.
func (p *openAIWSTurnPricing) currentOr(fallback time.Time) time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.at.IsZero() {
		return p.at
	}
	return fallback
}
