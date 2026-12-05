package handler

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
)

type httpBoardRepoStub struct {
	service.ChannelMonitorRepository
	secondPageStarted  chan struct{}
	blockSecondPage    chan struct{}
	secondPageCanceled chan struct{}
}

func (r *httpBoardRepoStub) ListStatusBoardTargets(ctx context.Context, after *service.ChannelMonitorBoardCursor, limit int) ([]*service.ChannelMonitorBoardTarget, error) {
	if after != nil {
		select {
		case <-r.secondPageStarted:
		default:
			close(r.secondPageStarted)
		}
		select {
		case <-ctx.Done():
			if r.secondPageCanceled != nil {
				close(r.secondPageCanceled)
			}
			return nil, ctx.Err()
		case <-r.blockSecondPage:
			return nil, nil
		}
	}
	targets := make([]*service.ChannelMonitorBoardTarget, limit)
	for i := range targets {
		targets[i] = &service.ChannelMonitorBoardTarget{Provider: service.MonitorProviderOpenAI, TargetType: service.ChannelMonitorBoardTargetGroup, TargetID: int64(i + 1), Name: fmt.Sprintf("Group %02d", i+1)}
	}
	return targets, nil
}

func TestChannelMonitorBoardCancelsSecondPageAfterClientDisconnect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &httpBoardRepoStub{
		secondPageStarted:  make(chan struct{}),
		blockSecondPage:    make(chan struct{}),
		secondPageCanceled: make(chan struct{}),
	}
	handler := NewChannelMonitorUserHandler(service.NewChannelMonitorService(repo, nil), nil)
	router := gin.New()
	router.GET("/board", handler.Board)
	server := httptest.NewServer(router)
	defer server.Close()
	defer close(repo.blockSecondPage) // Release the stub even if cancellation regresses.

	response, err := (&http.Client{Timeout: 5 * time.Second}).Get(server.URL + "/board?days=7")
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(response.Body)
	_ = readSSEFrame(t, reader) // meta
	_ = readSSEFrame(t, reader) // first cards batch
	select {
	case <-repo.secondPageStarted:
	case <-time.After(time.Second):
		t.Fatal("second page query did not start after first batch")
	}
	_ = response.Body.Close()
	select {
	case <-repo.secondPageCanceled:
	case <-time.After(time.Second):
		t.Fatal("client disconnect did not cancel the in-flight next-page query")
	}
}

func (r *httpBoardRepoStub) ListStatusBoardMonitors(_ context.Context, targets []*service.ChannelMonitorBoardTarget) (map[string][]*service.ChannelMonitorBoardMonitor, error) {
	result := make(map[string][]*service.ChannelMonitorBoardMonitor, len(targets))
	for _, target := range targets {
		result[target.Key()] = []*service.ChannelMonitorBoardMonitor{}
	}
	return result, nil
}

func (*httpBoardRepoStub) ListStatusBoardActiveSamples(context.Context, []service.ChannelMonitorBoardProbeRef, time.Time, time.Time, int) ([]*service.ChannelMonitorBoardActiveSample, error) {
	return nil, nil
}

func (*httpBoardRepoStub) AggregateStatusBoardPassive(context.Context, []service.ChannelMonitorBoardPassiveModels, time.Time, time.Time, int) ([]*service.ChannelMonitorBoardPassiveSample, error) {
	return nil, nil
}

func TestChannelMonitorBoardFlushesFirstBatchBeforeSecondPageCompletes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &httpBoardRepoStub{secondPageStarted: make(chan struct{}), blockSecondPage: make(chan struct{})}
	monitorService := service.NewChannelMonitorService(repo, nil)
	handler := NewChannelMonitorUserHandler(monitorService, nil)
	router := gin.New()
	router.GET("/board", handler.Board)
	server := httptest.NewServer(router)
	defer server.Close()

	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(server.URL + "/board?days=7")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		close(repo.blockSecondPage)
		_ = response.Body.Close()
	}()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("content type = %q", got)
	}
	if response.Header.Get("X-Accel-Buffering") != "no" {
		t.Fatal("reverse-proxy buffering was not disabled")
	}
	reader := bufio.NewReader(response.Body)
	meta := readSSEFrame(t, reader)
	if !strings.Contains(meta, "event: meta") {
		t.Fatalf("first flushed frame = %q, want meta", meta)
	}
	cards := readSSEFrame(t, reader)
	if !strings.Contains(cards, "event: cards") || !strings.Contains(cards, `"items"`) {
		t.Fatalf("second flushed frame = %q, want cards", cards)
	}
	select {
	case <-repo.secondPageStarted:
		// The server began the deliberately blocked second-page query only after
		// the browser-visible first batch had been flushed.
	case <-time.After(time.Second):
		t.Fatal("server did not start the second page query")
	}
}

func readSSEFrame(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	var lines []string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read SSE frame: %v", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			return strings.Join(lines, "\n")
		}
		lines = append(lines, line)
	}
}
