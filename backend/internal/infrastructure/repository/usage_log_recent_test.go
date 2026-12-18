package repository

import (
	"strconv"
	"testing"

	gocache "github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"
)

func TestRecentUsageBound(t *testing.T) {
	r := &usageLogRepository{bestEffortRecent: gocache.New(gocache.NoExpiration, 0)}
	for i := 0; i <= usageLogRecentMaxEntries; i++ {
		r.rememberRecentUsage(strconv.Itoa(i))
	}
	require.Equal(t, usageLogRecentMaxEntries, r.bestEffortRecent.ItemCount())
	_, exists := r.bestEffortRecent.Get("0")
	require.False(t, exists)
	_, exists = r.bestEffortRecent.Get(strconv.Itoa(usageLogRecentMaxEntries))
	require.True(t, exists)
}
