package admin

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// Defaults when the client omits a size, taken from the prototype (canvasBatchSize: 6, candidatePageSize: 10).
// The client chooses the batch size per request; maxCanvasPageSize bounds the work one read can ask for.
const (
	defaultCanvasBatchSize     = 6
	defaultCanvasCandidatePage = 10
	maxCanvasPageSize          = 50
)

// canvasSize reads an optional 1..maxCanvasPageSize size parameter.
func canvasSize(c *gin.Context, name string, fallback int) (int, bool) {
	raw, ok := c.GetQuery(name)
	if !ok {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	return n, err == nil && n >= 1 && n <= maxCanvasPageSize
}

func (h *AccountHandler) CanvasRead(scene string) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := service.CanvasQuery{Scene: scene, Platform: c.Query("platform"), Kind: c.Query("kind"), Q: c.Query("q"), FocusKind: c.Query("focus_kind"), Simple: h.simpleMode, Limit: defaultCanvasBatchSize}
		validKind := func(k string) bool { return k == "account" || k == "group" }
		invalid := func() { response.ErrorFrom(c, service.ErrCanvasInvalid) }
		var err error
		if cursor, ok := c.GetQuery("cursor"); ok {
			n, e := strconv.ParseUint(cursor, 10, 31)
			if e != nil {
				invalid()
				return
			}
			q.Offset = int(n)
		}
		switch scene {
		case "graph", "export":
			// A graph batch is page_size accounts (plus their linked groups); the cursor and batch count follow it.
			size, valid := canvasSize(c, "page_size", defaultCanvasBatchSize)
			if !valid {
				invalid()
				return
			}
			q.Limit = size
			if scene == "export" {
				q.Scope, q.Version = c.Query("scope"), c.Query("version")
				if (q.Scope != "batch" && q.Scope != "filtered") || q.Version == "" {
					invalid()
					return
				}
			}
			if q.FocusKind != "" || c.Query("focus_id") != "" {
				q.FocusID, err = strconv.ParseInt(c.Query("focus_id"), 10, 64)
				if err != nil || q.FocusID <= 0 || !validKind(q.FocusKind) {
					invalid()
					return
				}
			}
		case "navigation":
			page, e := strconv.ParseUint(c.DefaultQuery("page", "1"), 10, 31)
			size, se := strconv.ParseUint(c.DefaultQuery("page_size", "15"), 10, 8)
			if !validKind(q.Kind) || e != nil || se != nil || page == 0 || size == 0 || size > 100 || (page-1)*size > 2147483647 {
				invalid()
				return
			}
			q.Offset = int((page - 1) * size)
			q.Limit = int(size)
		case "search":
			if kinds, present := c.GetQueryArray("kind"); present && (len(kinds) != 1 || !validKind(q.Kind)) {
				invalid()
				return
			}
			n, e := strconv.Atoi(c.DefaultQuery("limit", "12"))
			if e != nil || n < 1 || n > 100 {
				invalid()
				return
			}
			q.Limit = n
		case "candidates", "details", "members", "profit", "model-routing":
			id := c.Param("id")
			q.Kind = "group"
			if scene == "candidates" {
				id = c.Query("source_id")
				q.Kind = c.Query("source_kind")
				// page_size is the candidate page; batch_size must match the drawn graph batch so its nodes are excluded.
				page, pageValid := canvasSize(c, "page_size", defaultCanvasCandidatePage)
				batch, batchValid := canvasSize(c, "batch_size", defaultCanvasBatchSize)
				if !pageValid || !batchValid {
					invalid()
					return
				}
				q.Limit, q.BatchSize = page, batch
				if cursor, ok := c.GetQuery("batch_cursor"); ok {
					n, e := strconv.ParseUint(cursor, 10, 31)
					if e != nil {
						invalid()
						return
					}
					q.BatchOffset, q.HasBatch = int(n), true
				}
			}
			if scene == "details" {
				q.Kind = c.Param("kind")
			}
			// Member rows are light; larger pages keep a big group's full order to one or two reads instead of dozens.
			if scene == "members" {
				q.Limit = 200
			}
			q.ID, err = strconv.ParseInt(id, 10, 64)
			if err != nil || q.ID <= 0 || !validKind(q.Kind) {
				invalid()
				return
			}
		}
		store, ok := h.adminService.(service.CanvasStore)
		if !ok {
			response.InternalError(c, "Canvas service unavailable")
			return
		}
		result, err := store.ReadCanvas(c.Request.Context(), q)
		if response.ErrorFrom(c, err) {
			return
		}
		response.Success(c, result)
	}
}
func (h *AccountHandler) CanvasSave(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4<<20)
	var changes service.CanvasChanges
	if err := c.ShouldBindJSON(&changes); err != nil {
		response.ErrorFrom(c, service.ErrCanvasInvalid)
		return
	}
	store, ok := h.adminService.(service.CanvasStore)
	if !ok {
		response.InternalError(c, "Canvas service unavailable")
		return
	}
	versions, err := store.SaveCanvas(c.Request.Context(), changes, h.simpleMode)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, gin.H{"group_versions": versions})
}
