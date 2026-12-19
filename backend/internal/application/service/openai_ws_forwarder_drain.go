package service

import (
	"context"
	"errors"
	"sync"
	"time"
)

// A pooled read closes its socket when canceled. Keep an in-flight read
// alive for terminal usage, but never extend the original request deadline.
type openAIWSUsageDrain struct {
	parent context.Context
	ctx    context.Context
	cancel context.CancelFunc
	budget time.Duration
	stop   func() bool
	mu     sync.Mutex
	timer  *time.Timer
	closed bool
}

func newOpenAIWSUsageDrain(parent context.Context, budget time.Duration) *openAIWSUsageDrain {
	d := &openAIWSUsageDrain{parent: parent, budget: budget}
	detached := context.WithoutCancel(parent)
	if deadline, ok := parent.Deadline(); ok {
		d.ctx, d.cancel = context.WithDeadline(detached, deadline)
	} else {
		d.ctx, d.cancel = context.WithCancel(detached)
	}
	d.stop = context.AfterFunc(parent, d.start)
	return d
}

// The first signal wins, whether a downstream write failed or the client
// canceled. Later frames and additional reads never reset this timer.
func (d *openAIWSUsageDrain) start() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.closed && d.timer == nil {
		d.timer = time.AfterFunc(d.budget, d.cancel)
	}
}

func (d *openAIWSUsageDrain) close() {
	d.stop()
	d.mu.Lock()
	d.closed = true
	if d.timer != nil {
		d.timer.Stop()
	}
	d.mu.Unlock()
	d.cancel()
}

func (d *openAIWSUsageDrain) read(lease *openAIWSConnLease, firstDeadline time.Time) ([]byte, error) {
	if err := d.ctx.Err(); err != nil {
		return nil, err
	}
	ctx := d.ctx
	if !firstDeadline.IsZero() {
		remaining := time.Until(firstDeadline)
		if remaining <= 0 && !errors.Is(d.parent.Err(), context.Canceled) {
			return nil, context.DeadlineExceeded
		}
		readCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		timer := time.AfterFunc(remaining, func() {
			if !errors.Is(d.parent.Err(), context.Canceled) {
				cancel()
			}
		})
		defer timer.Stop()
		ctx = readCtx
	}
	return lease.ReadMessageWithContextTimeout(ctx, d.budget)
}
