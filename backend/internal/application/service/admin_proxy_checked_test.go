//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type checkedProxyLatencyCache struct {
	ProxyLatencyCache
	results map[int64]*ProxyLatencyInfo
}

func (c *checkedProxyLatencyCache) GetProxyLatencies(context.Context, []int64) (map[int64]*ProxyLatencyInfo, error) {
	return c.results, nil
}

func TestAdminProxyAttachProxyLatencySetsCheckedAt(t *testing.T) {
	checked := time.Date(2026, 11, 27, 8, 0, 0, 0, time.UTC)
	cache := &checkedProxyLatencyCache{results: map[int64]*ProxyLatencyInfo{
		9:  {Success: true, UpdatedAt: checked},
		10: {Success: false, UpdatedAt: checked.Add(time.Minute)},
		11: {Success: true},
	}}
	svc := &adminServiceImpl{proxyLatencyCache: cache}
	rows := []ProxyWithAccountCount{
		{Proxy: Proxy{ID: 9}}, {Proxy: Proxy{ID: 10}},
		{Proxy: Proxy{ID: 11}}, {Proxy: Proxy{ID: 12}},
	}
	svc.attachProxyLatency(context.Background(), rows)
	require.Equal(t, &checked, rows[0].LatencyChecked)
	require.Equal(t, &cache.results[10].UpdatedAt, rows[1].LatencyChecked)
	require.Nil(t, rows[2].LatencyChecked)
	require.Nil(t, rows[3].LatencyChecked)
}
