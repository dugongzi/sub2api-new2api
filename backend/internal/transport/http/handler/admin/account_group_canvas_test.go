package admin

import (
	"context"
	"encoding/json"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

type canvasHTTPStub struct {
	service.AdminService
	query service.CanvasQuery
}

func (s *canvasHTTPStub) ReadCanvas(_ context.Context, q service.CanvasQuery) (json.RawMessage, error) {
	s.query = q
	return json.RawMessage(`{"items":[]}`), nil
}
func (s *canvasHTTPStub) SaveCanvas(context.Context, service.CanvasChanges, bool) (map[int64]string, error) {
	return nil, service.ErrCanvasConflict
}
func TestCanvasReadQueryContract(t *testing.T) {
	for _, tc := range []struct {
		path string
		want service.CanvasQuery // zero means reject before calling the store
	}{
		{"/search?q=alpha", service.CanvasQuery{Scene: "search", Q: "alpha", Limit: 12}},
		{"/search?q=alpha&kind=account&platform=openai&limit=12", service.CanvasQuery{Scene: "search", Q: "alpha", Kind: "account", Platform: "openai", Limit: 12}},
		{"/search?kind=group&platform=composite", service.CanvasQuery{Scene: "search", Kind: "group", Platform: "composite", Limit: 12}},
		{"/search?kind=groups", service.CanvasQuery{}},
		{"/search?kind=", service.CanvasQuery{}},
		{"/search?kind=account&kind=group", service.CanvasQuery{}},
		{"/navigation?kind=unknown", service.CanvasQuery{}},
		{"/candidates?source_kind=unknown&source_id=7", service.CanvasQuery{}},
		{"/candidates?source_kind=account&source_id=7", service.CanvasQuery{Scene: "candidates", Kind: "account", ID: 7, Limit: 10, BatchSize: 6}},
		{"/candidates?source_kind=group&source_id=7&batch_cursor=40&platform=openai", service.CanvasQuery{Scene: "candidates", Kind: "group", ID: 7, Platform: "openai", Limit: 10, BatchSize: 6, BatchOffset: 40, HasBatch: true}},
		{"/candidates?source_kind=group&source_id=7&batch_cursor=8&batch_size=8&page_size=5", service.CanvasQuery{Scene: "candidates", Kind: "group", ID: 7, Limit: 5, BatchSize: 8, BatchOffset: 8, HasBatch: true}},
		{"/candidates?source_kind=group&source_id=7&batch_size=0", service.CanvasQuery{}},
		{"/candidates?source_kind=group&source_id=7&page_size=51", service.CanvasQuery{}},
		{"/candidates?source_kind=group&source_id=7&batch_cursor=-1", service.CanvasQuery{}},
		{"/details/other/7", service.CanvasQuery{}},
		{"/groups/7/members?cursor=200", service.CanvasQuery{Scene: "members", Kind: "group", ID: 7, Offset: 200, Limit: 200}},
		{"/graph?platform=gemini&focus_kind=group&focus_id=17", service.CanvasQuery{Scene: "graph", Platform: "gemini", FocusKind: "group", FocusID: 17, Limit: 6}},
		{"/graph?focus_kind=account", service.CanvasQuery{}},
		{"/graph?focus_id=17", service.CanvasQuery{}},
		{"/graph?focus_kind=groups&focus_id=17", service.CanvasQuery{}},
		{"/graph?focus_kind=account&focus_id=not-a-number", service.CanvasQuery{}},
		{"/graph?scope=filtered", service.CanvasQuery{Scene: "graph", Limit: 6}},
		{"/graph?page_size=12&cursor=24", service.CanvasQuery{Scene: "graph", Offset: 24, Limit: 12}},
		{"/graph?page_size=0", service.CanvasQuery{}},
		{"/graph?page_size=51", service.CanvasQuery{}},
		{"/graph?page_size=six", service.CanvasQuery{}},
		{"/export?scope=batch&version=v1&platform=openai&cursor=20&page_size=10", service.CanvasQuery{Scene: "export", Scope: "batch", Version: "v1", Platform: "openai", Offset: 20, Limit: 10}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s := &canvasHTTPStub{}
			h := &AccountHandler{adminService: s}
			r := gin.New()
			for _, scene := range []string{"graph", "search", "export", "navigation", "candidates"} {
				r.GET("/"+scene, h.CanvasRead(scene))
			}
			r.GET("/details/:kind/:id", h.CanvasRead("details"))
			r.GET("/groups/:id/members", h.CanvasRead("members"))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if tc.want.Scene == "" {
				require.Equal(t, 400, w.Code, w.Body.String())
				require.Contains(t, w.Body.String(), "INVALID_CANVAS_REQUEST")
			} else {
				require.Equal(t, 200, w.Code, w.Body.String())
			}
			require.Equal(t, tc.want, s.query)
		})
	}
}

func TestCanvasHTTPContract(t *testing.T) {
	s := &canvasHTTPStub{}
	h := &AccountHandler{adminService: s, simpleMode: true}
	r := gin.New()
	r.GET("/navigation", h.CanvasRead("navigation"))
	r.GET("/details/:kind/:id", h.CanvasRead("details"))
	r.POST("/changes", h.CanvasSave)
	for _, tc := range []struct {
		path, method, body string
		status             int
	}{{"/navigation?kind=group&page=2&page_size=15", "GET", "", 200}, {"/details/account/-1", "GET", "", 400}, {"/changes", "POST", `{"group_versions":{"1":"old"},"operations":[{"type":"remove","group_id":1,"account_id":2}]}`, 409}} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.ServeHTTP(w, req)
		require.Equal(t, tc.status, w.Code, w.Body.String())
		if tc.status == 200 {
			require.Contains(t, w.Body.String(), `"data":{"items":[]}`)
			require.Equal(t, 15, s.query.Offset)
			require.True(t, s.query.Simple)
		}
	}
}
