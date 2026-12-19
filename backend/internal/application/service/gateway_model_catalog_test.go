package service

import (
	"context"
	"strconv"
	"testing"

	gocache "github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"
)

func TestGroupModelCatalogEmptyAndFailedReads(t *testing.T) {
	repo := &modelsListAccountRepoStub{err: context.Canceled}
	svc := &GatewayService{accountRepo: repo}
	groupID := int64(6)
	catalog, err := svc.GroupModelCatalog(t.Context(), &groupID)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, catalog)
	repo.err = nil
	catalog, err = svc.GroupModelCatalog(t.Context(), &groupID)
	require.NoError(t, err)
	require.NotNil(t, catalog)
	require.Empty(t, catalog)
	require.EqualValues(t, 2, repo.listByGroupCalls.Load())
}

func TestModelsListCacheBound(t *testing.T) {
	svc := &GatewayService{modelsListCache: gocache.New(gocache.NoExpiration, 0)}
	for i := 0; i <= modelsListCacheMaxEntries; i++ {
		svc.storeModelsListCache(strconv.Itoa(i), []string{"model"})
	}
	require.Equal(t, modelsListCacheMaxEntries, svc.modelsListCache.ItemCount())
	_, exists := svc.modelsListCache.Get("0")
	require.False(t, exists)
	_, exists = svc.modelsListCache.Get(strconv.Itoa(modelsListCacheMaxEntries))
	require.True(t, exists)
}
