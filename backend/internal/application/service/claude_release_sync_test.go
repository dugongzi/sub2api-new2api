//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type claudeReleaseFixture struct {
	GitHubReleaseClient
	latestCalls int
}

func (c *claudeReleaseFixture) FetchLatestRelease(_ context.Context, repo string) (*GitHubRelease, error) {
	c.latestCalls++
	if repo != claudeReleaseRepo {
		return nil, errors.New("unexpected repository")
	}
	return &GitHubRelease{TagName: "v99.0.5", Prerelease: true}, nil
}
func (c *claudeReleaseFixture) FetchRecentReleases(_ context.Context, repo string, limit int) ([]*GitHubRelease, error) {
	if repo != claudeReleaseRepo || limit != 30 {
		return nil, errors.New("unexpected release query")
	}
	return []*GitHubRelease{{TagName: "v99.0.2"}, {TagName: "v99.0.4", Draft: true}, {TagName: "v99.0.3"}, {TagName: "v99.0.9-beta.1"}}, nil
}

func TestClaudeReleaseSyncRequiresOptInAndPreservesHighestStableVersion(t *testing.T) {
	ctx := context.Background()
	repo := newCodexVersionSettingRepo()
	releases := &claudeReleaseFixture{}
	s := &ClaudeReleaseSync{repo: repo, releases: releases, locks: &fakeLeaderLockCache{owners: map[string]string{}}}
	require.NoError(t, s.refresh(ctx))
	require.Zero(t, releases.latestCalls)
	require.NoError(t, repo.Set(ctx, SettingKeyClaudeCodeVersionAutoSyncEnabled, "true"))
	require.NoError(t, s.refresh(ctx))
	require.Equal(t, 1, releases.latestCalls)
	value, err := repo.GetValue(ctx, SettingKeyClaudeCodeClientVersionSynced)
	require.NoError(t, err)
	require.Equal(t, "99.0.3", value)
	require.NoError(t, s.refresh(ctx))
	require.Equal(t, 1, releases.latestCalls)
	s.locks = &fakeLeaderLockCache{owners: map[string]string{}}
	require.NoError(t, repo.Set(ctx, SettingKeyClaudeCodeClientVersionSynced, "99.1.0"))
	require.NoError(t, s.refresh(ctx))
	value, err = repo.GetValue(ctx, SettingKeyClaudeCodeClientVersionSynced)
	require.NoError(t, err)
	require.Equal(t, "99.1.0", value)
}
