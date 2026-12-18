//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestFrontendAssetSettings(t *testing.T) {
	repo := &settingPublicRepoStub{values: map[string]string{}}
	cfg := &config.Config{}
	service := NewSettingService(repo, cfg)
	defaults := service.parseSettings(repo.values)
	require.False(t, defaults.FrontendAssets.Enabled)
	require.Equal(t, "local", defaults.FrontendAssets.ChinaOrigin)
	require.Equal(t, "local", defaults.FrontendAssets.GlobalOrigin)
	require.Equal(t, "local", defaults.FrontendAssets.UnknownRegion)
	require.Len(t, defaults.FrontendAssetOrigins, 0)
	cfg.Server.FrontendAssetOrigins = []string{"https://Static.Example.COM/", "https://static.example.com"}
	cfgDoc := domain.FrontendAssets{Enabled: true, ChinaOrigin: "https://STATIC.example.com/", GlobalOrigin: "local", UnknownRegion: "cn"}
	require.NoError(t, service.writeFrontendAssets(repo.values, cfgDoc))
	saved := service.parseSettings(repo.values)
	require.Len(t, saved.FrontendAssetOrigins, 1)
	require.True(t, saved.FrontendAssets.Enabled)
	require.Equal(t, "https://static.example.com", saved.FrontendAssets.ChinaOrigin)
	require.Equal(t, "local", saved.FrontendAssets.GlobalOrigin)
	raw, err := service.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	require.Equal(t, saved.FrontendAssets, raw.(*PublicSettingsInjectionPayload).FrontendAssetSettings())
	encoded, err := json.Marshal(raw)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "frontend_asset")
	require.NotContains(t, string(encoded), "static.example.com")
	cfg.Server.FrontendAssetOrigins = nil
	require.False(t, service.parseSettings(repo.values).FrontendAssets.Enabled)
	for _, value := range []string{`{"enabled":true,"china_origin":"https://unknown.example.com"}`, `{"enabled":true,"unknown_region":"auto"}`, "{bad json"} {
		repo.values[domain.SettingKeyFrontendAssets] = value
		require.Equal(t, defaultFrontendAssets(), service.parseSettings(repo.values).FrontendAssets)
	}
}
