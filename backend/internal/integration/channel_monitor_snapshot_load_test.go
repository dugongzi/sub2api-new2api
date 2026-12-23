//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type boardBenchRepo struct {
	service.ChannelMonitorRepository
	service.BoardSnapshotStore
}

func (b boardBenchRepo) ListEnabled(context.Context) ([]*service.ChannelMonitor, error) {
	return nil, nil
}
func (b boardBenchRepo) RefreshBoardHour(context.Context) error { return nil }

type boardBenchModels struct{}

func (boardBenchModels) GetByID(_ context.Context, id int64) (*service.Group, error) {
	return &service.Group{ID: id, Status: "active", Platform: "openai"}, nil
}
func (boardBenchModels) GetAvailableModelsWithError(context.Context, *int64, string) ([]string, error) {
	return []string{"m"}, nil
}

// Only run against an isolated fixture. The test holds an exclusive lock on usage_logs.
func TestBoardSnapshotLoad(t *testing.T) {
	dsn := os.Getenv("BOARD_LOAD_FIXTURE_DSN")
	if dsn == "" {
		t.Skip("requires isolated board load fixture")
	}
	db, err := pgsql.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var marker int
	if err := db.QueryRow("SELECT id FROM board_load_fixture_405").Scan(&marker); err != nil || marker != 405 || os.Getenv("BOARD_TEST_REDIS") == "" {
		t.Fatal("requires testdata/board_snapshot_load.sql and isolated Redis")
	}
	db.SetMaxOpenConns(18)
	cache := redis.NewClient(&redis.Options{Addr: os.Getenv("BOARD_TEST_REDIS")})
	defer func() { _ = cache.Close() }()
	base := repository.NewChannelMonitorRepository(nil, db, cache)
	store, ok := base.(service.BoardSnapshotStore)
	if !ok {
		t.Fatal("no store")
	}
	svc := service.NewChannelMonitorService(boardBenchRepo{base, store}, nil)
	svc.SetStatusBoardKeySecret("fixture")
	svc.SetGroupRepository(boardBenchModels{})
	svc.SetModelSource(boardBenchModels{})
	previousMode := gin.Mode()
	defer gin.SetMode(previousMode)
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.GET("/snapshot", handler.NewChannelMonitorUserHandler(svc, nil).Snapshot)
	fetch := func() (time.Duration, int, error) {
		start := time.Now()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/snapshot?days=7", nil))
		elapsed := time.Since(start)
		var result struct{ Data service.BoardView }
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result.Data.Items) != 200 {
			return elapsed, -1, fmt.Errorf("status=%d cards=%d err=%v", w.Code, len(result.Data.Items), err)
		}
		return elapsed, result.Data.Pending, nil
	}
	before, n, err := fetch()
	t.Logf("initial %v pending=%d err=%v", before, n, err)
	if err != nil {
		t.Fatal(err)
	}
	runner := service.NewChannelMonitorRunner(svc, nil)
	runner.Start()
	defer runner.Stop()
	for i := 0; n > 0 && i < 50; i++ {
		time.Sleep(time.Second)
		_, n, err = fetch()
		if err != nil {
			t.Fatal(err)
		}
	}
	if n != 0 {
		t.Fatalf("still pending: %d", n)
	}
	for _, days := range []int{7, 15, 30} {
		var v service.BoardView
		for i := 0; i < 65; i++ {
			v, err = svc.ReadBoard(context.Background(), days, 20, nil)
			if err != nil {
				t.Fatal(err)
			}
			if v.Pending == 0 {
				break
			}
			time.Sleep(time.Second)
		}
		if v.Pending != 0 || len(v.Items) != 200 || v.Items[0].Passive.SuccessCount == 0 {
			t.Fatalf("days=%d pending=%d", days, v.Pending)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", fmt.Sprintf("/snapshot?days=%d&version=%s", days, v.Version), nil))
		var unchanged struct{ Data service.BoardView }
		if err := json.Unmarshal(w.Body.Bytes(), &unchanged); err != nil || !unchanged.Data.Unchanged || len(unchanged.Data.Items) != 0 {
			t.Fatal("version check failed")
		}
		t.Logf("days=%d unchanged bytes=%d", days, w.Body.Len())
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.Exec("SET LOCAL lock_timeout='25s'; LOCK usage_logs IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}
	type result struct {
		elapsed time.Duration
		pending int
		err     error
	}
	ch := make(chan result, 100)
	for range 100 {
		go func() { d, p, e := fetch(); ch <- result{d, p, e} }()
	}
	var times []time.Duration
	for range 100 {
		v := <-ch
		if v.err != nil || v.pending != 0 {
			t.Fatalf("request: %+v", v)
		}
		times = append(times, v.elapsed)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	t.Logf("blocked logs, 100 concurrent reads: p50=%v p95=%v max=%v", times[49], times[94], times[99])
}
