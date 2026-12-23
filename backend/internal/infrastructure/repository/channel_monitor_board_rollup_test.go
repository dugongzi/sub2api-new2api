package repository

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
	"github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/redis/go-redis/v9"
)

func TestStatusBoardRollupAndSnapshot(t *testing.T) {
	dsn := os.Getenv("CANVAS_TEST_DSN")
	if dsn == "" {
		t.Skip("requires CANVAS_TEST_DSN")
	}
	db, err := pgsql.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	migration, err := migrations.FS.ReadFile("404_channel_monitor_board_hourly.sql")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		exec(strings.ReplaceAll(string(migration), "CREATE TABLE", "CREATE TEMP TABLE"))
	}
	exec(`CREATE TEMP TABLE channel_monitor_board_snapshots(generated_at timestamptz);
CREATE TEMP TABLE groups(id bigint primary key,platform text);
CREATE TEMP TABLE channel_monitors(enabled boolean,monitor_mode text);
CREATE TEMP TABLE channel_groups(channel_id bigint,group_id bigint);
CREATE TEMP TABLE usage_logs(group_id bigint,channel_id bigint,requested_model text,model text,created_at timestamptz,first_token_ms bigint,image_count int,video_count int);
CREATE TEMP TABLE ops_error_logs(group_id bigint,requested_model text,model text,created_at timestamptz,status_code int,is_business_limited boolean,is_count_tokens boolean,upstream_status_code int,error_message text,error_body text);
INSERT INTO groups VALUES(10,'openai');
INSERT INTO channel_groups VALUES(8,10);
INSERT INTO channel_monitors VALUES(true,'passive')`)
	ctx := context.Background()
	hour := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour)
	end := hour.Add(90 * time.Minute)
	exec(`INSERT INTO usage_logs VALUES (10,8,'M','x',$1,100,0,0),(10,8,'','m',$1,900,1,0),(10,8,'m','m',$2,300,0,0)`, hour, end.Add(-time.Minute))
	exec(`INSERT INTO ops_error_logs VALUES (10,'m','m',$1,503,false,false,NULL,NULL,NULL)`, hour)
	repo := &channelMonitorRepository{db: db}
	targets := []service.ChannelMonitorBoardPassiveModels{}
	for _, target := range []service.ChannelMonitorBoardTarget{{Provider: "openai", TargetType: "group", TargetID: 10}, {Provider: "openai", TargetType: "channel", TargetID: 8}} {
		targets = append(targets, service.ChannelMonitorBoardPassiveModels{Target: target, Models: []string{"m"}})
	}
	read := func(points int) []*service.ChannelMonitorBoardPassiveSample {
		t.Helper()
		rows, err := repo.AggregateStatusBoardPassive(ctx, targets, end.Add(-4*time.Hour), end, points)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	baseline, split := read(1), read(4)
	if len(baseline) != 4 || baseline[0].SuccessCount != 3 || baseline[0].FailureCount != 1 || baseline[0].TTFTSumMs != 400 || baseline[0].TTFTCount != 2 {
		t.Fatalf("invalid baseline: %+v", baseline)
	}
	if err := repo.RefreshBoardHour(ctx); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(baseline, read(1)) || !reflect.DeepEqual(split, read(4)) {
		t.Fatal("history changed after backfill")
	}
	exec("DELETE FROM usage_logs WHERE created_at=$1", hour)
	if !reflect.DeepEqual(baseline, read(1)) || reflect.DeepEqual(split, read(4)) {
		t.Fatal("expected full hour reuse and raw split hour")
	}
	exec("UPDATE channel_monitor_board_hours SET refreshed_at=now()-interval '1 day'")
	if err := repo.RefreshBoardHour(ctx); err != nil {
		t.Fatal(err)
	}
	if read(1)[0].SuccessCount != 1 {
		t.Fatal("rollup did not reconcile deleted rows")
	}
	if addr := os.Getenv("BOARD_TEST_REDIS"); addr != "" {
		repo.rdb = redis.NewClient(&redis.Options{Addr: addr})
		defer func() { _ = repo.rdb.Close() }()
		exec("CREATE TEMP TABLE channel_monitor_histories(id bigint,monitor_id bigint,model text,status text,latency_ms int,checked_at timestamptz)")
		exec("INSERT INTO channel_monitor_histories VALUES (1,42,'m','operational',123,$1)", hour)
		active := func() []*service.ChannelMonitorBoardActiveSample {
			t.Helper()
			rows, err := repo.ListStatusBoardActiveSamples(ctx, []service.ChannelMonitorBoardProbeRef{{MonitorID: 42, PrimaryModel: "m"}}, end.Add(-4*time.Hour), end, 1)
			if err != nil {
				t.Fatal(err)
			}
			return rows
		}
		probes := active()
		exec("DELETE FROM channel_monitor_histories")
		if len(probes) != 1 || !reflect.DeepEqual(probes, active()) {
			t.Fatal("active probe snapshot miss")
		}
		targets[0].Target.Name = t.Name() + time.Now().String()
		snapshot := read(1)
		exec("DELETE FROM usage_logs")
		if !reflect.DeepEqual(snapshot, read(1)) {
			t.Fatal("Redis snapshot miss")
		}
		targets[0].Models = []string{"other"}
		if reflect.DeepEqual(snapshot, read(1)) {
			t.Fatal("snapshot crossed model visibility")
		}
		_ = repo.rdb.Close()
		if read(1)[0].SuccessCount != 0 {
			t.Fatal("Redis outage fallback failed")
		}
	}
}
