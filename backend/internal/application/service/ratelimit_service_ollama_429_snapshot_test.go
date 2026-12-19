//go:build unit

package service

import (
	"net/http"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestOllama429AuthoritativeSnapshot(t *testing.T) {
	for _, name := range []string{"disabled", "both", "retry", "existing", "stale", "missing", "failed", "available"} {
		t.Run(name, func(t *testing.T) {
			now := time.Now().UTC().Truncate(time.Second)
			fetched, short, long, later := now, now.Add(time.Hour), now.Add(2*time.Hour), now.Add(3*time.Hour)
			acct := ollama429Account(100, PlatformOllamaCloud)
			snap := &OllamaCloudUsageSnapshot{Status: OllamaCloudUsageStatusOK, FetchedAt: &fetched, Data: &OllamaCloudUsageData{
				FiveHour: &OllamaCloudUsageWindow{UsedPercent: 100, ResetAt: &short}, SevenDay: &OllamaCloudUsageWindow{UsedPercent: 100, ResetAt: &long}}}
			acct.Extra = map[string]any{OllamaCloudUsageSnapshotExtraKey: snap}
			headers := http.Header{}
			want := long
			switch name {
			case "retry":
				headers.Set("Retry-After", later.Format(http.TimeFormat))
				want = later
			case "existing":
				acct.RateLimitResetAt = &later
				want = later
			case "stale":
				fetched = now.Add(-31 * time.Minute)
			case "missing":
				snap.Data.FiveHour.ResetAt = nil
			case "failed":
				snap.Status = "failed"
			case "available":
				snap.Data.FiveHour.UsedPercent = 50
				snap.Data.SevenDay = nil
			}
			repo := newOllama429Repo(acct)
			scheduler := newOllama429SchedulerStub(true)
			svc, blocker := ollama429Fixture(t, repo, scheduler)
			svc.cfg = &config.Config{}
			svc.cfg.Gateway.OllamaCloudUsage429Cooldown = name != "disabled"
			svc.handle429(t.Context(), ollama429Account(acct.ID, acct.Platform), headers, nil, "")
			got := repo.currentReset(acct.ID)
			require.NotNil(t, got)
			switch name {
			case "both", "retry", "existing":
				require.Zero(t, scheduler.count())
				require.True(t, want.Equal(*got))
				rec, ok := blocker.last()
				require.True(t, ok)
				require.True(t, want.Equal(rec.until))
			default:
				require.Equal(t, 1, scheduler.count())
				require.True(t, got.Before(short))
			}
		})
	}
}
