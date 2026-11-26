//go:build integration

package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/stretchr/testify/require"
)

// 受限管理密钥的代理候选必须只带公开字段：即便库里存了用户名和密码，
// ListOptions / SampleOptions 的 Select 投影也不得把它们读出来。
func TestProxyOptionsProjectionDropsCredentials(t *testing.T) {
	tx := testEntTx(t)
	repo := newProxyRepositoryWithSQL(tx.Client(), tx)

	created, err := tx.Client().Proxy.Create().
		SetName("proj-secret").
		SetProtocol("http").
		SetHost("192.0.2.10").
		SetPort(8080).
		SetUsername("secret-user").
		SetPassword("secret-password").
		SetStatus(service.StatusActive).
		Save(t.Context())
	require.NoError(t, err)
	require.NotZero(t, created.ID)

	items, result, err := repo.ListOptions(t.Context(), pagination.PaginationParams{Page: 1, PageSize: 50}, "proj-secret")
	require.NoError(t, err)
	require.EqualValues(t, 1, result.Total)
	require.Len(t, items, 1)
	require.Equal(t, created.ID, items[0].ID)
	require.Equal(t, "proj-secret", items[0].Name)
	require.Equal(t, "192.0.2.10", items[0].Host)
	require.Equal(t, 8080, items[0].Port)
	require.Empty(t, items[0].Username, "受限投影不得返回代理用户名")
	require.Empty(t, items[0].Password, "受限投影不得返回代理密码")

	sampled, total, err := repo.SampleOptions(t.Context(), "proj-secret")
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.NotEmpty(t, sampled)
	for _, item := range sampled {
		require.Empty(t, item.Username, "随机候选项同样不得返回代理用户名")
		require.Empty(t, item.Password, "随机候选项同样不得返回代理密码")
	}
}

func TestProxyOptionsSearchPredicateMatchesTextPortAndID(t *testing.T) {
	tx := testEntTx(t)
	repo := newProxyRepositoryWithSQL(tx.Client(), tx)

	mustCreate := func(name, host string, port int) {
		_, err := tx.Client().Proxy.Create().
			SetName(name).SetProtocol("http").SetHost(host).SetPort(port).
			SetStatus(service.StatusActive).Save(t.Context())
		require.NoError(t, err)
	}
	mustCreate("alpha-gateway", "198.51.100.1", 10001)
	mustCreate("beta-gateway", "198.51.100.2", 10002)

	for _, tc := range []struct {
		search string
		want   int
	}{
		{"alpha", 1},
		{"198.51.100.2", 1},
		{"10001", 1},   // 数字命中端口
		{"gateway", 2}, // 名称子串
		{"no-such-thing", 0},
	} {
		t.Run(tc.search, func(t *testing.T) {
			items, result, err := repo.ListOptions(t.Context(), pagination.PaginationParams{Page: 1, PageSize: 50}, tc.search)
			require.NoError(t, err)
			require.EqualValues(t, tc.want, result.Total)
			require.Len(t, items, tc.want)
		})
	}
}

// SampleOptions 只取 active 且未过期的代理，并硬性限制 50 条。
func TestProxyOptionsSampleSkipsInactiveAndExpiredAndCapsAt50(t *testing.T) {
	tx := testEntTx(t)
	repo := newProxyRepositoryWithSQL(tx.Client(), tx)

	past := time.Now().Add(-time.Hour)
	if _, err := tx.Client().Proxy.Create().SetName("inactive").SetProtocol("http").SetHost("203.0.113.1").SetPort(9001).SetStatus(service.ProxyStatusInactive).Save(t.Context()); err != nil {
		require.NoError(t, err)
	}
	if _, err := tx.Client().Proxy.Create().SetName("expired").SetProtocol("http").SetHost("203.0.113.2").SetPort(9002).SetStatus(service.StatusActive).SetExpiresAt(past).Save(t.Context()); err != nil {
		require.NoError(t, err)
	}
	for i := 0; i < 60; i++ {
		if _, err := tx.Client().Proxy.Create().SetName(fmt.Sprintf("ok-%02d", i)).SetProtocol("http").
			SetHost(fmt.Sprintf("203.0.114.%d", i%250)).SetPort(10000 + i).
			SetStatus(service.StatusActive).Save(t.Context()); err != nil {
			require.NoError(t, err)
		}
	}

	items, total, err := repo.SampleOptions(t.Context(), "")
	require.NoError(t, err)
	require.EqualValues(t, 60, total, "总数只统计 active 且未过期")
	require.Len(t, items, 50, "随机候选硬性上限 50 条")
	for _, item := range items {
		require.Equal(t, service.StatusActive, item.Status)
		require.NotContains(t, item.Name, "inactive")
		require.NotContains(t, item.Name, "expired")
	}
}
