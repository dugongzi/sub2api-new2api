package handler

import (
	"context"
	"sync"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
)

type inflightReserveCacheStub struct {
	service.BillingCache
	mu      sync.Mutex
	balance float64
	entries map[string]float64
}

func (m *inflightReserveCacheStub) GetUserBalance(context.Context, int64) (float64, error) {
	return m.balance, nil
}

func (m *inflightReserveCacheStub) InvalidateUserBalance(context.Context, int64) error { return nil }

func (m *inflightReserveCacheStub) ReserveInflightBalance(_ context.Context, _ int64, token string, amount, balance float64, _ time.Duration) (bool, float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sum := 0.0
	for _, v := range m.entries {
		sum += v
	}
	if len(m.entries) > 0 && balance-sum < amount {
		return false, sum, nil
	}
	m.entries[token] = amount
	return true, sum + amount, nil
}

func (m *inflightReserveCacheStub) ReleaseInflightBalance(_ context.Context, _ int64, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.entries, token)
	return nil
}

func (m *inflightReserveCacheStub) amounts() []float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]float64, 0, len(m.entries))
	for _, v := range m.entries {
		out = append(out, v)
	}
	return out
}

type wsReservationUserRepo struct{ service.UserRepository }

func (*wsReservationUserRepo) DeductBalance(context.Context, int64, float64) error { return nil }
