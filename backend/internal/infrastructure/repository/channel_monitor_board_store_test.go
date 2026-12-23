package repository

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
	"github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/redis/go-redis/v9"
)

func TestBoardSnapshotStore(t *testing.T) {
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
	migration, err := migrations.FS.ReadFile("405_channel_monitor_board_snapshots.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		exec(strings.ReplaceAll(string(migration), "CREATE TABLE", "CREATE TEMP TABLE"))
	}
	ctx := context.Background()
	store := &channelMonitorRepository{db: db}
	if addr := os.Getenv("BOARD_TEST_REDIS"); addr != "" {
		store.rdb = redis.NewClient(&redis.Options{Addr: addr})
		defer func(c *redis.Client) { _ = c.Close() }(store.rdb)
	}
	now := time.Now().UTC().Truncate(time.Second)
	versions := map[string]string{}
	cards := map[string]service.ChannelMonitorBoardCard{}
	for i := 1; i <= 200; i++ {
		k := fmt.Sprintf("openai:group:%d", i)
		versions[k] = fmt.Sprintf("test-%d", time.Now().UnixNano())
		cards[k] = service.ChannelMonitorBoardCard{Name: k, GeneratedAt: &now, Active: []service.ChannelMonitorBoardProbe{{Timeline: make([]service.ChannelMonitorBoardActiveBucket, 60)}}, Passive: service.ChannelMonitorBoardPassive{Timeline: make([]service.ChannelMonitorBoardPassiveBucket, 60)}}
	}
	if err := store.PublishBoardCards(ctx, 7, versions, cards); err != nil {
		t.Fatal(err)
	}
	read := func(days int, n int) {
		t.Helper()
		start := time.Now()
		rows, err := store.ReadBoardCards(ctx, days, versions)
		if err != nil || len(rows) != n {
			t.Fatalf("read %d: %v", len(rows), err)
		}
		t.Logf("redis=%v cards=%d time=%s", store.rdb != nil, n, time.Since(start))
	}
	read(7, 200)
	read(30, 0)
	if store.rdb != nil {
		exec("ALTER TABLE channel_monitor_board_snapshots RENAME TO offline_snapshots")
		read(7, 200)
		exec("ALTER TABLE offline_snapshots RENAME TO channel_monitor_board_snapshots")
		_ = store.rdb.Close()
		read(7, 200)
		store.rdb = nil
	}
	read(7, 200)
	versions["openai:group:1"] = "changed"
	read(7, 199)
}
