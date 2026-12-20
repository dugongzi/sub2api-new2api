package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

type inflightReservationCacheStub struct {
	BillingCache
	mu       sync.Mutex
	balance  float64
	entries  map[string]float64
	released []time.Duration
	err      error
	reserves int
}

func (c *inflightReservationCacheStub) GetUserBalance(context.Context, int64) (float64, error) {
	return c.balance, nil
}

func (c *inflightReservationCacheStub) ReserveInflightBalance(ctx context.Context, userID int64, token string, amount, balance float64, ttl time.Duration) (bool, float64, error) {
	return c.ReserveInflightBalanceBounded(ctx, userID, token, amount, balance, ttl, config.DefaultInflightMaxPerUser)
}

func (c *inflightReservationCacheStub) ReserveInflightBalanceBounded(_ context.Context, _ int64, token string, amount, balance float64, _ time.Duration, limit int) (bool, float64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reserves++
	if c.err != nil {
		return false, 0, c.err
	}
	sum := 0.0
	for _, v := range c.entries {
		sum += v
	}
	if len(c.entries) >= limit {
		return false, sum, ErrInflightReservationLimit
	}
	if len(c.entries) > 0 && balance-sum < amount {
		return false, sum, nil
	}
	c.entries[token] = amount
	return true, sum, nil
}

func (c *inflightReservationCacheStub) ReleaseInflightBalance(ctx context.Context, id int64, token string) error {
	return c.ReleaseInflightBalanceWithGrace(ctx, id, token, 0)
}

func (c *inflightReservationCacheStub) ReleaseInflightBalanceWithGrace(_ context.Context, _ int64, token string, grace time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, token)
	c.released = append(c.released, grace)
	return nil
}

// Fixed-mode pricing is resolved before the local reservation API receives its estimate.
func reserveFixedInflight(svc *BillingCacheService, user *User, group *Group, sub *UserSubscription) (func(), error) {
	ctx := context.Background()
	d := inflightEstimateDeps{cfg: svc.cfg}
	amount, ok := d.estimate(ctx, &APIKey{User: user, Group: group}, InflightEstimateRequest{Model: "fixed-rate"})
	if !ok {
		return nil, errors.New("fixed amount unavailable")
	}
	return svc.ReserveInflightBalance(ctx, user, group, sub, amount)
}

func newInflightReservationTestService(cache *inflightReservationCacheStub, cfg config.InflightReservationConfig) *BillingCacheService {
	if cfg.Mode == "" {
		cfg.Mode = config.InflightReservationModeFixed
	}
	return &BillingCacheService{cache: cache, cfg: &config.Config{Billing: config.BillingConfig{InflightReservation: cfg}}}
}

// This checks a zero-value service configuration, independent of Viper startup defaults.
func TestReserveInflightBalanceDisabledByDefault(t *testing.T) {
	cache := &inflightReservationCacheStub{balance: 1, entries: map[string]float64{}}
	svc := newInflightReservationTestService(cache, config.InflightReservationConfig{AmountUSD: 1})
	release, err := reserveFixedInflight(svc, &User{ID: 1}, nil, nil)
	require.NoError(t, err)
	release()
	require.Zero(t, cache.reserves)

	svc = newInflightReservationTestService(cache, config.InflightReservationConfig{Enabled: true})
	_, err = reserveFixedInflight(svc, &User{ID: 1}, nil, nil)
	require.NoError(t, err)
	require.Zero(t, cache.reserves, "amount 0 keeps reservation off")
}

func TestReserveInflightBalanceRejectsOverdraftAndReleasesOnce(t *testing.T) {
	cache := &inflightReservationCacheStub{balance: 2, entries: map[string]float64{}}
	svc := newInflightReservationTestService(cache, config.InflightReservationConfig{Enabled: true, AmountUSD: 1, ReleaseGraceSeconds: 3})
	user := &User{ID: 7}

	r1, err := reserveFixedInflight(svc, user, nil, nil)
	require.NoError(t, err)
	r2, err := reserveFixedInflight(svc, user, nil, nil)
	require.NoError(t, err)
	_, err = reserveFixedInflight(svc, user, nil, nil)
	require.ErrorIs(t, err, ErrInsufficientBalance)

	r1()
	r1()
	require.Equal(t, []time.Duration{3 * time.Second}, cache.released)
	r2()
	require.Empty(t, cache.entries)
}

func TestReserveInflightBalanceCapacityAndFailOpen(t *testing.T) {
	cache := &inflightReservationCacheStub{balance: 100, entries: map[string]float64{}}
	svc := newInflightReservationTestService(cache, config.InflightReservationConfig{Enabled: true, AmountUSD: 1, MaxPerUser: 1})
	first, err := reserveFixedInflight(svc, &User{ID: 1}, nil, nil)
	require.NoError(t, err)
	_, err = reserveFixedInflight(svc, &User{ID: 1}, nil, nil)
	require.ErrorIs(t, err, ErrInflightReservationLimit)

	first()
	cache.err = errors.New("redis down")
	release, err := reserveFixedInflight(svc, &User{ID: 2}, nil, nil)
	require.NoError(t, err, "redis failure keeps current admission")
	release()
}

func TestReserveInflightBalanceSkipsSubscriptionMode(t *testing.T) {
	cache := &inflightReservationCacheStub{balance: 0, entries: map[string]float64{}}
	svc := newInflightReservationTestService(cache, config.InflightReservationConfig{Enabled: true, AmountUSD: 1})
	group := &Group{SubscriptionType: SubscriptionTypeSubscription}
	_, err := reserveFixedInflight(svc, &User{ID: 1}, group, &UserSubscription{})
	require.NoError(t, err)
	require.Zero(t, cache.reserves)
}

func TestReserveInflightBalanceConcurrent(t *testing.T) {
	cache := &inflightReservationCacheStub{balance: 5, entries: map[string]float64{}}
	svc := newInflightReservationTestService(cache, config.InflightReservationConfig{Enabled: true, AmountUSD: 1})
	var wg sync.WaitGroup
	results := make(chan error, 32)
	releases := make(chan func(), 32)
	for i := 0; i < 32; i++ {
		wg.Go(func() {
			release, err := reserveFixedInflight(svc, &User{ID: 3}, nil, nil)
			results <- err
			if err == nil {
				releases <- release
			}
		})
	}
	wg.Wait()
	close(results)
	close(releases)
	require.Len(t, releases, 5)
	for err := range results {
		if err != nil {
			require.ErrorIs(t, err, ErrInsufficientBalance)
		}
	}
	for release := range releases {
		release()
	}
	require.Empty(t, cache.entries)
	require.Len(t, cache.released, 5)
}

func TestInflightReservationGraceWaitsForBillingReference(t *testing.T) {
	cache := &inflightReservationCacheStub{balance: 2, entries: map[string]float64{}}
	svc := newInflightReservationTestService(cache, config.InflightReservationConfig{Enabled: true, ReleaseGraceSeconds: 3})
	res, err := svc.ReserveInflight(t.Context(), &User{ID: 1}, nil, nil, 1)
	require.NoError(t, err)
	require.NotNil(t, res)
	done := res.Acquire()
	res.HandlerDone()
	res.HandlerDone()
	require.Len(t, cache.entries, 1)
	require.Empty(t, cache.released)
	done()
	done()
	res.Release()
	require.Empty(t, cache.entries)
	require.Equal(t, []time.Duration{3 * time.Second}, cache.released)
}
