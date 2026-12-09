package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	_ "github.com/lib/pq"
)

func newStatusBoardSQLMock(t *testing.T) (*channelMonitorRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &channelMonitorRepository{db: db}, mock
}

func TestListStatusBoardTargetsUsesStableCursorAndRateRange(t *testing.T) {
	repo, mock := newStatusBoardSQLMock(t)
	mock.ExpectQuery(`(?s)WITH candidate_targets AS.*target_page AS.*ORDER BY t.provider, t.target_type, t.target_id`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), 21).
		WillReturnRows(sqlmock.NewRows([]string{"provider", "target_type", "target_id", "target_name", "rate_min", "rate_max"}).
			AddRow("openai", "channel", int64(8), "Production", 0.8, 1.2).
			AddRow("openai", "group", int64(17), "Primary", 1.0, 1.0))

	targets, err := repo.ListStatusBoardTargets(context.Background(), nil, 21)
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 || targets[0].Key() != "openai:channel:8" || targets[1].Name != "Primary" {
		t.Fatalf("targets = %#v", targets)
	}
	if targets[0].RateMin == nil || *targets[0].RateMin != 0.8 || targets[0].RateMax == nil || *targets[0].RateMax != 1.2 {
		t.Fatalf("channel default rate range = %v..%v", targets[0].RateMin, targets[0].RateMax)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListStatusBoardMonitorsDecodesOnlyNonCredentialFields(t *testing.T) {
	repo, mock := newStatusBoardSQLMock(t)
	target := &service.ChannelMonitorBoardTarget{Provider: "openai", TargetType: service.ChannelMonitorBoardTargetGroup, TargetID: 17}
	mock.ExpectQuery(`(?s)WITH targets AS.*extra_headers->>'sub2api:all_models_snapshot'`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"provider", "target_type", "target_id", "id", "name", "monitor_mode", "primary_model", "extra_models", "group_name", "all_models", "all_models_snapshot"}).
			AddRow("openai", "group", int64(17), int64(42), "Traffic", "passive", "gpt-4.1", []byte(`["manual"]`), "", true, `["catalog-a","catalog-b"]`))

	monitors, err := repo.ListStatusBoardMonitors(context.Background(), []*service.ChannelMonitorBoardTarget{target})
	if err != nil {
		t.Fatal(err)
	}
	got := monitors[target.Key()]
	if len(got) != 1 || !got[0].AllModels || got[0].ID != 42 {
		t.Fatalf("monitors = %#v", got)
	}
	if len(got[0].ExtraModels) != 1 || got[0].ExtraModels[0] != "manual" || len(got[0].AllModelsSnapshot) != 2 {
		t.Fatalf("decoded passive model metadata = %+v", got[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListStatusBoardActiveSamplesBatchesPrimaryModelsIntoTimeBuckets(t *testing.T) {
	repo, mock := newStatusBoardSQLMock(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(7 * 24 * time.Hour)
	mock.ExpectQuery(`(?s)WITH requested AS.*ROW_NUMBER\(\) OVER.*WHERE rn = 1`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), start, end, sqlmock.AnyArg(), 20).
		WillReturnRows(sqlmock.NewRows([]string{"monitor_id", "bucket", "status", "latency_ms", "checked_at"}).
			AddRow(int64(42), 19, "operational", int64(321), end.Add(-time.Minute)))

	samples, err := repo.ListStatusBoardActiveSamples(context.Background(), []service.ChannelMonitorBoardProbeRef{{MonitorID: 42, PrimaryModel: "gpt-4.1"}}, start, end, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 1 || samples[0].Bucket != 19 || samples[0].LatencyMs == nil || *samples[0].LatencyMs != 321 {
		t.Fatalf("active samples = %#v", samples)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAggregateStatusBoardPassiveUsesBatchedRequestCounts(t *testing.T) {
	repo, mock := newStatusBoardSQLMock(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(7 * 24 * time.Hour)
	target := service.ChannelMonitorBoardTarget{Provider: "openai", TargetType: service.ChannelMonitorBoardTargetChannel, TargetID: 8, Name: "Production"}
	mock.ExpectQuery(`(?s)WITH requested_models AS.*usage_agg AS.*error_agg AS.*recent_usage_agg AS.*recent_error_agg AS.*FULL OUTER JOIN`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), start, end, 20, sqlmock.AnyArg(), end.Add(-15*time.Minute)).
		WillReturnRows(sqlmock.NewRows([]string{"target_type", "target_id", "provider", "bucket", "success_count", "failure_count", "avg_ttft_ms", "ttft_sum_ms", "ttft_count", "is_recent"}).
			AddRow("channel", int64(8), "openai", 19, int64(99), int64(2), int64(120), int64(12000), int64(100), false).
			AddRow("channel", int64(8), "openai", nil, int64(14), int64(0), int64(820), int64(11480), int64(14), true))

	samples, err := repo.AggregateStatusBoardPassive(context.Background(), []service.ChannelMonitorBoardPassiveModels{{Target: target, Models: []string{"gpt-4.1", "gpt-4.1-mini"}}}, start, end, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 2 || samples[0].SuccessCount != 99 || samples[0].FailureCount != 2 || samples[0].IsRecent || samples[0].Target.Key() != target.Key() {
		t.Fatalf("passive samples = %#v", samples)
	}
	if !samples[1].IsRecent || samples[1].SuccessCount != 14 || samples[1].FailureCount != 0 {
		t.Fatalf("recent passive sample = %#v", samples[1])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// CANVAS_TEST_DSN enables a real PostgreSQL execution check of the paired
// historical/recent aggregates. The query uses only session-local test tables.
func TestAggregateStatusBoardPassivePostgresSeparatesRecentRecoveryFromHistory(t *testing.T) {
	dsn := os.Getenv("CANVAS_TEST_DSN")
	if dsn == "" {
		t.Skip("requires CANVAS_TEST_DSN")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		CREATE TEMP TABLE groups(id bigint primary key, platform text);
		CREATE TEMP TABLE channel_groups(channel_id bigint, group_id bigint);
		CREATE TEMP TABLE usage_logs(
			group_id bigint, channel_id bigint, requested_model text, model text,
			created_at timestamptz, actual_cost numeric, first_token_ms bigint,
			image_count int, video_count int
		);
		CREATE TEMP TABLE ops_error_logs(
			group_id bigint, platform text, requested_model text, model text,
			created_at timestamptz, status_code int, is_business_limited boolean,
			is_count_tokens boolean
		);
		INSERT INTO groups VALUES (10, 'openai');
	`)
	if err != nil {
		t.Fatal(err)
	}

	end := time.Now().UTC().Truncate(time.Second)
	for i := 0; i < 14; i++ {
		_, err = db.Exec(`INSERT INTO usage_logs VALUES (10, NULL, 'gpt-4.1', 'gpt-4.1', $1, 1, 820, 0, 0)`, end.Add(-10*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
	}
	// 零价分组的成功请求 actual_cost 为 0，也必须计入成功样本。
	_, err = db.Exec(`INSERT INTO usage_logs VALUES (10, NULL, 'gpt-4.1', 'gpt-4.1', $1, 0, 820, 0, 0)`, end.Add(-10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		_, err = db.Exec(`INSERT INTO ops_error_logs VALUES (10, 'openai', 'gpt-4.1', 'gpt-4.1', $1, 500, false, false)`, end.Add(-20*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
	}

	start := end.Add(-7 * 24 * time.Hour)
	target := service.ChannelMonitorBoardTarget{Provider: "openai", TargetType: service.ChannelMonitorBoardTargetGroup, TargetID: 10, Name: "recovered"}
	samples, err := (&channelMonitorRepository{db: db}).AggregateStatusBoardPassive(
		context.Background(),
		[]service.ChannelMonitorBoardPassiveModels{{Target: target, Models: []string{"gpt-4.1"}}},
		start, end, 20,
	)
	if err != nil {
		t.Fatal(err)
	}
	var historicalSuccess, historicalFailure int64
	var recent *service.ChannelMonitorBoardPassiveSample
	for _, sample := range samples {
		if sample.IsRecent {
			recent = sample
			continue
		}
		historicalSuccess += sample.SuccessCount
		historicalFailure += sample.FailureCount
	}
	if historicalSuccess != 15 || historicalFailure != 20 {
		t.Fatalf("historical traffic = %d successes/%d failures, want 15/20", historicalSuccess, historicalFailure)
	}
	if recent == nil || recent.SuccessCount != 15 || recent.FailureCount != 0 || recent.AvgTTFTMs == nil || *recent.AvgTTFTMs != 820 {
		t.Fatalf("recent traffic = %+v, want 15 recovered successes and no stale failures", recent)
	}
}
