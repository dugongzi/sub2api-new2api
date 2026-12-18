package service

import (
	"context"
	"fmt"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/cachelimit"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	gocache "github.com/patrickmn/go-cache"
	"golang.org/x/sync/singleflight"
)

const userGroupRateCacheMaxEntries = 4096

type userGroupRateResolver struct {
	admission    cachelimit.Window
	repo         UserGroupRateRepository
	cache        *gocache.Cache
	cacheTTL     time.Duration
	sf           *singleflight.Group
	logComponent string
}

func newUserGroupRateResolver(repo UserGroupRateRepository, cache *gocache.Cache, cacheTTL time.Duration, sf *singleflight.Group, logComponent string) *userGroupRateResolver {
	if cacheTTL <= 0 {
		cacheTTL = defaultUserGroupRateCacheTTL
	}
	if cache == nil {
		cache = gocache.New(cacheTTL, time.Minute)
	}
	if logComponent == "" {
		logComponent = "service.gateway"
	}
	if sf == nil {
		sf = &singleflight.Group{}
	}

	return &userGroupRateResolver{
		repo:         repo,
		cache:        cache,
		cacheTTL:     cacheTTL,
		sf:           sf,
		logComponent: logComponent,
	}
}

// noUserRate is a negative lookup, never the default from the first caller.
type noUserRate struct{}

type rateGeneration interface {
	RateCacheGeneration() uint64
}

func (r *userGroupRateResolver) cached(key string) (any, bool) {
	if r.cache != nil {
		if value, ok := r.cache.Get(key); ok {
			switch value.(type) {
			case float64, noUserRate:
				userGroupRateCacheHitTotal.Add(1)
				return value, true
			}
		}
	}
	return nil, false
}

func resolvedRate(v any, fallback float64) float64 {
	if rate, ok := v.(float64); ok {
		return rate
	}
	return fallback
}

func (r *userGroupRateResolver) store(key string, value any) {
	r.admission.Set(r.cache, userGroupRateCacheMaxEntries, key, value, r.cacheTTL)
}

func (r *userGroupRateResolver) Resolve(ctx context.Context, userID, groupID int64, groupDefaultMultiplier float64) float64 {
	if r == nil || userID <= 0 || groupID <= 0 {
		return groupDefaultMultiplier
	}
	key := fmt.Sprintf("%d:%d", userID, groupID)
	// A late result can only populate the old generation, including singleflight.
	if gen, ok := r.repo.(rateGeneration); ok {
		key += fmt.Sprintf(":%d", gen.RateCacheGeneration())
	}
	if v, ok := r.cached(key); ok {
		return resolvedRate(v, groupDefaultMultiplier)
	}
	if r.repo == nil {
		return groupDefaultMultiplier
	}
	userGroupRateCacheMissTotal.Add(1)
	value, err, shared := r.sf.Do(key, func() (any, error) {
		if v, ok := r.cached(key); ok {
			return v, nil
		}
		userGroupRateCacheLoadTotal.Add(1)
		rate, err := r.repo.GetByUserAndGroup(ctx, userID, groupID)
		if err != nil {
			return nil, err
		}
		var result any = noUserRate{}
		if rate != nil {
			result = *rate
		}
		r.store(key, result)
		return result, nil
	})
	if shared {
		userGroupRateCacheSFSharedTotal.Add(1)
	}
	if err != nil {
		userGroupRateCacheFallbackTotal.Add(1)
		logger.LegacyPrintf(r.logComponent, "get user group rate failed, fallback to group default: user=%d group=%d err=%v", userID, groupID, err)
		return groupDefaultMultiplier
	}
	return resolvedRate(value, groupDefaultMultiplier)
}

func (k *APIKey) BillingRate(userID, groupID int64) (float64, bool) {
	if k == nil || userID <= 0 || groupID <= 0 || userID != k.UserID {
		return 0, false
	}
	for i := range k.GroupBindings {
		binding := &k.GroupBindings[i]
		if binding.GroupID == groupID && binding.BillingRateKnown {
			return binding.EffectiveRateMultiplier, true
		}
	}
	return 0, false
}

func RateForKey(ctx context.Context, key *APIKey, userID, groupID int64, fallback float64, lookup func(context.Context, int64, int64, float64) float64) float64 {
	if rate, ok := key.BillingRate(userID, groupID); ok {
		return rate
	}
	if lookup == nil {
		return fallback
	}
	return lookup(ctx, userID, groupID, fallback)
}
