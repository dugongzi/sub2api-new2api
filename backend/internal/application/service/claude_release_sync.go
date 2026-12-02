package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/claude"
	"golang.org/x/mod/semver"
)

const claudeReleaseRepo = "anthropics/claude-code"

// ClaudeReleaseSync tracks release metadata displayed in admin settings.
type ClaudeReleaseSync struct {
	repo     SettingRepository
	releases GitHubReleaseClient
	locks    LeaderLockCache
	cancel   context.CancelFunc
	done     chan struct{}
}

func ProvideClaudeReleaseSync(repo SettingRepository, releases GitHubReleaseClient, locks LeaderLockCache) *ClaudeReleaseSync {
	ctx, cancel := context.WithCancel(context.Background())
	s := &ClaudeReleaseSync{repo: repo, releases: releases, locks: locks, cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			if err := s.refresh(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("claude_release_sync_failed", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return s
}

func (s *ClaudeReleaseSync) Stop() { s.cancel(); <-s.done }

func normalizeClaudeReleaseVersion(raw string) string {
	version := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if !claude.IsSupportedCLIVersion(version) {
		return ""
	}
	return version
}

func stableClaudeRelease(releases []*GitHubRelease) string {
	var best string
	for _, release := range releases {
		if release == nil || release.Draft || release.Prerelease {
			continue
		}
		tag := strings.TrimSpace(release.TagName)
		if !strings.HasPrefix(tag, "v") {
			continue
		}
		version := normalizeClaudeReleaseVersion(tag)
		if version != "" && (best == "" || semver.Compare("v"+version, "v"+best) > 0) {
			best = version
		}
	}
	return best
}

func (s *ClaudeReleaseSync) refresh(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	enabled, err := s.repo.GetValue(ctx, SettingKeyClaudeCodeVersionAutoSyncEnabled)
	if errors.Is(err, ErrSettingNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(enabled) != "true" {
		return nil
	}
	// Retain the lease until expiry to bound upstream checks across restarts and replicas.
	acquired, err := s.locks.TryAcquireLeaderLock(ctx, "claude_code:release_sync", "release_tracker", time.Hour)
	if err != nil || !acquired {
		return err
	}
	current, err := s.repo.GetValue(ctx, SettingKeyClaudeCodeClientVersionSynced)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return err
	}
	release, err := s.releases.FetchLatestRelease(ctx, claudeReleaseRepo)
	latest := ""
	if err == nil {
		latest = stableClaudeRelease([]*GitHubRelease{release})
	}
	if latest == "" {
		recent, err := s.releases.FetchRecentReleases(ctx, claudeReleaseRepo, 30)
		if err != nil {
			return err
		}
		latest = stableClaudeRelease(recent)
	}
	current = normalizeClaudeReleaseVersion(current)
	if latest == "" || (current != "" && semver.Compare("v"+latest, "v"+current) <= 0) {
		return nil
	}
	return s.repo.Set(ctx, SettingKeyClaudeCodeClientVersionSynced, latest)
}
