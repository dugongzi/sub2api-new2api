package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/dto"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"

	"github.com/gin-gonic/gin"
)

// ChannelMonitorUserHandler 渠道监控用户只读 handler。
type ChannelMonitorUserHandler struct {
	monitorService *service.ChannelMonitorService
	settingService *service.SettingService
	qualityService *service.AccountQualityMonitoringService
	groupLister    channelMonitorViewerGroupLister
}

// channelMonitorViewerGroupLister resolves the groups an authenticated user may
// use; it is the same owner that gates API key group binding.
type channelMonitorViewerGroupLister interface {
	GetAvailableGroups(ctx context.Context, userID int64) ([]service.Group, error)
}

// NewChannelMonitorUserHandler 创建 handler。
// settingService 用于每次请求前读取功能开关；关闭时 List/GetStatus 直接返回空/404。
func NewChannelMonitorUserHandler(
	monitorService *service.ChannelMonitorService,
	settingService *service.SettingService,
	qualityService ...*service.AccountQualityMonitoringService,
) *ChannelMonitorUserHandler {
	h := &ChannelMonitorUserHandler{
		monitorService: monitorService,
		settingService: settingService,
	}
	if len(qualityService) > 0 {
		h.qualityService = qualityService[0]
	}
	return h
}

func ProvideChannelMonitorUserHandler(
	monitorService *service.ChannelMonitorService,
	settingService *service.SettingService,
	qualityService *service.AccountQualityMonitoringService,
	apiKeyService *service.APIKeyService,
) *ChannelMonitorUserHandler {
	h := NewChannelMonitorUserHandler(monitorService, settingService, qualityService)
	if apiKeyService != nil {
		h.groupLister = apiKeyService
	}
	return h
}

func channelMonitorViewerIsAdmin(c *gin.Context) bool {
	role, ok := middleware.GetUserRoleFromContext(c)
	return ok && role == service.RoleAdmin
}

// viewerScope returns the group scope for an authenticated non-admin viewer when
// channel_monitor_user_group_scope is on; nil means unrestricted (the default).
// It fails closed when the scope is on but cannot be resolved.
func (h *ChannelMonitorUserHandler) viewerScope(c *gin.Context) (*service.ChannelMonitorViewerScope, bool) {
	if h.settingService == nil || channelMonitorViewerIsAdmin(c) {
		return nil, true
	}
	if !h.settingService.GetChannelMonitorViewerRuntime(c.Request.Context()).UserGroupScope {
		return nil, true
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not found in context")
		return nil, false
	}
	if h.groupLister == nil {
		response.Error(c, http.StatusInternalServerError, "channel monitor group authorization unavailable")
		return nil, false
	}
	groups, err := h.groupLister.GetAvailableGroups(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return nil, false
	}
	ids := make([]int64, 0, len(groups))
	for i := range groups {
		ids = append(ids, groups[i].ID)
	}
	return service.NewChannelMonitorViewerScope(ids), true
}

// PublicQualityDashboard returns a credential-free 24-hour quality snapshot.
func (h *ChannelMonitorUserHandler) PublicQualityDashboard(c *gin.Context) {
	if h == nil || h.qualityService == nil {
		response.NotFound(c, "Account quality share is not enabled")
		return
	}
	snapshot, err := h.qualityService.GetPublicQualitySnapshot(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, snapshot)
}

// PublicQualityImage serves only renderer-produced assets retained for 24h.
func (h *ChannelMonitorUserHandler) PublicQualityImage(c *gin.Context) {
	if h == nil || h.qualityService == nil {
		response.NotFound(c, "Account quality share is not enabled")
		return
	}
	format := c.Query("format")
	if format == "" {
		format = "png"
	}
	data, contentType, err := h.qualityService.GetPublicQualityImage(c.Request.Context(), c.Param("id"), format)
	if err != nil {
		response.NotFound(c, "Quality image not found")
		return
	}
	c.Header("Cache-Control", "public, max-age=300, immutable")
	c.Data(200, contentType, data)
}

// featureEnabled 返回当前渠道监控功能是否开启。
// settingService 为 nil（测试场景）视为启用。
func (h *ChannelMonitorUserHandler) featureEnabled(c *gin.Context) bool {
	if h.settingService == nil {
		return true
	}
	return h.settingService.GetChannelMonitorRuntime(c.Request.Context()).Enabled
}

func (h *ChannelMonitorUserHandler) publicShareAllowed(c *gin.Context) bool {
	if h.settingService == nil {
		response.NotFound(c, "Channel status share is not enabled")
		return false
	}
	rt := h.settingService.GetChannelMonitorPublicShareRuntime(c.Request.Context())
	if !rt.Enabled {
		response.NotFound(c, "Channel status share is not enabled")
		return false
	}
	if rt.RequireAuth {
		if subject, ok := middleware.GetAuthSubjectFromContext(c); !ok || subject.UserID <= 0 {
			response.Unauthorized(c, "Authentication required")
			return false
		}
	}
	return true
}

// --- Response ---

type channelMonitorUserListItem struct {
	ID                   int64                                `json:"id"`
	Name                 string                               `json:"name"`
	Provider             string                               `json:"provider"`
	MonitorMode          string                               `json:"monitor_mode"`
	GroupName            string                               `json:"group_name"`
	PrimaryModel         string                               `json:"primary_model"`
	PrimaryStatus        string                               `json:"primary_status"`
	PrimaryLatencyMs     *int                                 `json:"primary_latency_ms"`
	PrimaryPingLatencyMs *int                                 `json:"primary_ping_latency_ms"`
	Availability7d       float64                              `json:"availability_7d"`
	ExtraModels          []dto.ChannelMonitorExtraModelStatus `json:"extra_models"`
	Timeline             []channelMonitorUserTimelinePoint    `json:"timeline"`
}

// channelMonitorUserTimelinePoint 主模型最近一次检测的 timeline 点。
// 仅用于用户视图 list 响应，admin 视图不使用。
type channelMonitorUserTimelinePoint struct {
	Status        string `json:"status"`
	LatencyMs     *int   `json:"latency_ms"`
	PingLatencyMs *int   `json:"ping_latency_ms"`
	CheckedAt     string `json:"checked_at"`
}

type channelMonitorUserDetailResponse struct {
	ID          int64                         `json:"id"`
	Name        string                        `json:"name"`
	Provider    string                        `json:"provider"`
	MonitorMode string                        `json:"monitor_mode"`
	GroupName   string                        `json:"group_name"`
	Models      []channelMonitorUserModelStat `json:"models"`
}

type channelMonitorUserModelStat struct {
	Model           string  `json:"model"`
	LatestStatus    string  `json:"latest_status"`
	LatestLatencyMs *int    `json:"latest_latency_ms"`
	Availability7d  float64 `json:"availability_7d"`
	Availability15d float64 `json:"availability_15d"`
	Availability30d float64 `json:"availability_30d"`
	AvgLatency7dMs  *int    `json:"avg_latency_7d_ms"`
}

func userMonitorViewToItem(v *service.UserMonitorView) channelMonitorUserListItem {
	extras := make([]dto.ChannelMonitorExtraModelStatus, 0, len(v.ExtraModels))
	for _, e := range v.ExtraModels {
		extras = append(extras, dto.ChannelMonitorExtraModelStatus{
			Model:     e.Model,
			Status:    e.Status,
			LatencyMs: e.LatencyMs,
		})
	}
	timeline := make([]channelMonitorUserTimelinePoint, 0, len(v.Timeline))
	for _, p := range v.Timeline {
		timeline = append(timeline, channelMonitorUserTimelinePoint{
			Status:        p.Status,
			LatencyMs:     p.LatencyMs,
			PingLatencyMs: p.PingLatencyMs,
			CheckedAt:     p.CheckedAt.UTC().Format(time.RFC3339),
		})
	}
	return channelMonitorUserListItem{
		ID:                   v.ID,
		Name:                 v.Name,
		Provider:             v.Provider,
		MonitorMode:          v.MonitorMode,
		GroupName:            v.GroupName,
		PrimaryModel:         v.PrimaryModel,
		PrimaryStatus:        v.PrimaryStatus,
		PrimaryLatencyMs:     v.PrimaryLatencyMs,
		PrimaryPingLatencyMs: v.PrimaryPingLatencyMs,
		Availability7d:       v.Availability7d,
		ExtraModels:          extras,
		Timeline:             timeline,
	}
}

func userMonitorDetailToResponse(d *service.UserMonitorDetail) *channelMonitorUserDetailResponse {
	models := make([]channelMonitorUserModelStat, 0, len(d.Models))
	for _, m := range d.Models {
		models = append(models, channelMonitorUserModelStat{
			Model:           m.Model,
			LatestStatus:    m.LatestStatus,
			LatestLatencyMs: m.LatestLatencyMs,
			Availability7d:  m.Availability7d,
			Availability15d: m.Availability15d,
			Availability30d: m.Availability30d,
			AvgLatency7dMs:  m.AvgLatency7dMs,
		})
	}
	return &channelMonitorUserDetailResponse{
		ID:          d.ID,
		Name:        d.Name,
		Provider:    d.Provider,
		MonitorMode: d.MonitorMode,
		GroupName:   d.GroupName,
		Models:      models,
	}
}

// --- Handlers ---

// List GET /api/v1/channel-monitors
func (h *ChannelMonitorUserHandler) List(c *gin.Context) {
	if !h.featureEnabled(c) {
		response.Success(c, gin.H{"items": []channelMonitorUserListItem{}})
		return
	}
	scope, ok := h.viewerScope(c)
	if !ok {
		return
	}
	views, err := h.monitorService.ListUserViewForViewer(c.Request.Context(), scope)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]channelMonitorUserListItem, 0, len(views))
	for _, v := range views {
		items = append(items, userMonitorViewToItem(v))
	}
	response.Success(c, gin.H{"items": items})
}

// PublicList GET /api/v1/channel-status-share
func (h *ChannelMonitorUserHandler) PublicList(c *gin.Context) {
	if !h.publicShareAllowed(c) {
		return
	}
	h.listEnabledMonitors(c)
}

// Snapshot returns the currently authorized directory even during cold start.
func (h *ChannelMonitorUserHandler) Snapshot(c *gin.Context) { h.readSnapshot(c, false) }
func (h *ChannelMonitorUserHandler) PublicSnapshot(c *gin.Context) {
	if h.publicShareAllowed(c) {
		h.readSnapshot(c, true)
	}
}
func (h *ChannelMonitorUserHandler) readSnapshot(c *gin.Context, public bool) {
	c.Header("Cache-Control", "private, no-store")
	days := 7
	if raw := c.Query("days"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || (parsed != 7 && parsed != 15 && parsed != 30) {
			response.BadRequest(c, "days must be one of 7, 15, or 30")
			return
		}
		days = parsed
	}
	points := service.DefaultChannelMonitorTimelinePoints
	if h.settingService != nil {
		points = h.settingService.GetChannelMonitorTimelinePoints(c.Request.Context())
	}
	var scope *service.ChannelMonitorViewerScope
	enabled := public || h.featureEnabled(c)
	if !public && enabled {
		var ok bool
		scope, ok = h.viewerScope(c)
		if !ok {
			return
		}
	}
	if !enabled {
		response.Success(c, service.BoardView{Days: days, Status: service.MonitorStatusUnknown, Items: []service.ChannelMonitorBoardCard{}})
		return
	}
	start := time.Now()
	view, err := h.monitorService.ReadBoard(c.Request.Context(), days, points, scope)
	if err != nil {
		slog.Warn("board snapshot read failed", "error", err)
		response.Error(c, http.StatusServiceUnavailable, "Channel snapshot unavailable")
		return
	}
	if view.Version != "" && c.Query("version") == view.Version {
		view.Unchanged = true
		view.Items = []service.ChannelMonitorBoardCard{}
	}
	c.Header("Server-Timing", fmt.Sprintf("board;dur=%d", time.Since(start).Milliseconds()))
	response.Success(c, view)
}

// Board streams a single authenticated status-board snapshot as Server-Sent
// Events. Each cards event is flushed only after its bounded backend batch is
// ready; the handler never buffers the complete board response.
func (h *ChannelMonitorUserHandler) Board(c *gin.Context) {
	h.streamBoard(c, false)
}

// PublicBoard streams the separately permission-checked share view.
func (h *ChannelMonitorUserHandler) PublicBoard(c *gin.Context) {
	if !h.publicShareAllowed(c) {
		return
	}
	h.streamBoard(c, true)
}

func (h *ChannelMonitorUserHandler) streamBoard(c *gin.Context, public bool) {
	days := 7
	if raw := c.Query("days"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || (parsed != 7 && parsed != 15 && parsed != 30) {
			response.BadRequest(c, "days must be one of 7, 15, or 30")
			return
		}
		days = parsed
	}
	points := service.DefaultChannelMonitorTimelinePoints
	if h.settingService != nil {
		points = h.settingService.GetChannelMonitorTimelinePoints(c.Request.Context())
	}
	var scope *service.ChannelMonitorViewerScope
	enabled := public || h.featureEnabled(c)
	if !public && enabled {
		var ok bool
		scope, ok = h.viewerScope(c)
		if !ok {
			return
		}
	}
	setChannelMonitorSSEHeaders(c)

	if !enabled {
		now := time.Now().UTC()
		if err := writeChannelMonitorSSEFrame(c, service.ChannelMonitorBoardFrame{
			Event: "meta", Data: service.ChannelMonitorBoardMeta{Days: days, StartAt: now.Add(-time.Duration(days) * 24 * time.Hour), EndAt: now, TimelinePoints: points},
		}); err != nil {
			return
		}
		if err := writeChannelMonitorSSEFrame(c, service.ChannelMonitorBoardFrame{Event: "cards", Data: struct {
			Items []service.ChannelMonitorBoardCard `json:"items"`
		}{Items: []service.ChannelMonitorBoardCard{}}}); err != nil {
			return
		}
		_ = writeChannelMonitorSSEFrame(c, service.ChannelMonitorBoardFrame{Event: "done", Data: service.ChannelMonitorBoardDone{TargetCount: 0, Status: service.MonitorStatusUnknown}})
		return
	}

	err := h.monitorService.StreamStatusBoardForViewer(c.Request.Context(), days, points, scope, func(frame service.ChannelMonitorBoardFrame) error {
		return writeChannelMonitorSSEFrame(c, frame)
	})
	if err == nil || c.Request.Context().Err() != nil {
		return
	}
	slog.Warn("channel monitor status-board stream failed", "error", err)
	_ = writeChannelMonitorSSEFrame(c, service.ChannelMonitorBoardFrame{
		Event: "error",
		Data:  gin.H{"code": "CHANNEL_MONITOR_BOARD_FAILED", "message": "Status board data could not be loaded"},
	})
}

func setChannelMonitorSSEHeaders(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Header("X-Content-Type-Options", "nosniff")
}

func writeChannelMonitorSSEFrame(c *gin.Context, frame service.ChannelMonitorBoardFrame) error {
	if c.Request.Context().Err() != nil {
		return c.Request.Context().Err()
	}
	data, err := json.Marshal(frame.Data)
	if err != nil {
		return fmt.Errorf("encode channel monitor board event: %w", err)
	}
	if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", frame.Event, data); err != nil {
		return err
	}
	c.Writer.Flush()
	return c.Request.Context().Err()
}

// GetStatus GET /api/v1/channel-monitors/:id/status
func (h *ChannelMonitorUserHandler) GetStatus(c *gin.Context) {
	if !h.featureEnabled(c) {
		response.ErrorFrom(c, service.ErrChannelMonitorNotFound)
		return
	}
	scope, ok := h.viewerScope(c)
	if !ok {
		return
	}
	h.getStatus(c, scope)
}

// PublicGetStatus GET /api/v1/channel-status-share/:id/status
func (h *ChannelMonitorUserHandler) PublicGetStatus(c *gin.Context) {
	if !h.publicShareAllowed(c) {
		return
	}
	h.getStatus(c, nil)
}

func (h *ChannelMonitorUserHandler) getStatus(c *gin.Context, scope *service.ChannelMonitorViewerScope) {
	// 复用 admin.ParseChannelMonitorID 保持错误码与日志一致。
	id, ok := admin.ParseChannelMonitorID(c)
	if !ok {
		return
	}
	detail, err := h.monitorService.GetUserDetailForViewer(c.Request.Context(), id, scope)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, userMonitorDetailToResponse(detail))
}

type channelMonitorBatchStatusRequest struct {
	IDs []int64 `json:"ids" binding:"required"`
}

// GetBatchStatus POST /api/v1/channel-monitors/status/batch
func (h *ChannelMonitorUserHandler) GetBatchStatus(c *gin.Context) {
	if !h.featureEnabled(c) {
		response.Success(c, gin.H{"items": []channelMonitorUserDetailResponse{}})
		return
	}
	scope, ok := h.viewerScope(c)
	if !ok {
		return
	}
	h.getBatchStatus(c, scope)
}

// PublicGetBatchStatus POST /api/v1/channel-status-share/status/batch
func (h *ChannelMonitorUserHandler) PublicGetBatchStatus(c *gin.Context) {
	if !h.publicShareAllowed(c) {
		return
	}
	h.getBatchStatus(c, nil)
}

func (h *ChannelMonitorUserHandler) listEnabledMonitors(c *gin.Context) {
	views, err := h.monitorService.ListUserView(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]channelMonitorUserListItem, 0, len(views))
	for _, v := range views {
		items = append(items, userMonitorViewToItem(v))
	}
	response.Success(c, gin.H{"items": items})
}

type channelMonitorUserRankingItem struct {
	Rank         int      `json:"rank"`
	UserID       *int64   `json:"user_id,omitempty"`
	DisplayLabel string   `json:"display_label"`
	IsSelf       bool     `json:"is_self"`
	RequestCount int64    `json:"request_count"`
	SuccessCount int64    `json:"success_count"`
	FailureCount int64    `json:"failure_count"`
	SuccessRate  *float64 `json:"success_rate"`
	AvgTTFTMs    *int     `json:"avg_ttft_ms"`
}

type channelMonitorUserRankingResponse struct {
	Enabled bool                            `json:"enabled"`
	Window  string                          `json:"window"`
	Items   []channelMonitorUserRankingItem `json:"items"`
}

// GetUserRanking GET /api/v1/channel-monitors/:id/user-ranking?window=1h|24h
func (h *ChannelMonitorUserHandler) GetUserRanking(c *gin.Context) {
	if !h.featureEnabled(c) {
		response.ErrorFrom(c, service.ErrChannelMonitorNotFound)
		return
	}
	id, ok := admin.ParseChannelMonitorID(c)
	if !ok {
		return
	}
	isAdmin := channelMonitorViewerIsAdmin(c)
	var viewerID int64
	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok {
		viewerID = subject.UserID
	}
	scope, ok := h.viewerScope(c)
	if !ok {
		return
	}
	ranking, err := h.monitorService.GetUserRanking(c.Request.Context(), id, c.Query("window"), viewerID, isAdmin, scope)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]channelMonitorUserRankingItem, 0, len(ranking.Items))
	for _, item := range ranking.Items {
		items = append(items, channelMonitorUserRankingItem{
			Rank:         item.Rank,
			UserID:       item.UserID,
			DisplayLabel: item.DisplayLabel,
			IsSelf:       item.IsSelf,
			RequestCount: item.RequestCount,
			SuccessCount: item.SuccessCount,
			FailureCount: item.FailureCount,
			SuccessRate:  item.SuccessRate,
			AvgTTFTMs:    item.AvgTTFTMs,
		})
	}
	response.Success(c, channelMonitorUserRankingResponse{Enabled: ranking.Enabled, Window: ranking.Window, Items: items})
}

func (h *ChannelMonitorUserHandler) getBatchStatus(c *gin.Context, scope *service.ChannelMonitorViewerScope) {
	var req channelMonitorBatchStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if _, ok := extractMaxBytesError(err); ok {
			response.RequestEntityTooLarge(c, "Request body too large")
			return
		}
		response.BadRequest(c, "ids is required")
		return
	}
	ids := make([]int64, 0, len(req.IDs))
	seen := make(map[int64]struct{}, len(req.IDs))
	for _, id := range req.IDs {
		if id <= 0 {
			response.BadRequest(c, "ids must contain positive integers")
			return
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 || len(ids) > 200 {
		response.Error(c, http.StatusBadRequest, "ids must contain between 1 and 200 unique IDs")
		return
	}

	details, err := h.monitorService.GetUserDetailsForViewer(c.Request.Context(), ids, scope)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]*channelMonitorUserDetailResponse, 0, len(details))
	for _, detail := range details {
		items = append(items, userMonitorDetailToResponse(detail))
	}
	response.Success(c, gin.H{"items": items})
}

// GroupActive returns private, user-scoped group timelines without exposing board target IDs publicly.
func (h *ChannelMonitorUserHandler) GroupActive(keys *APIKeyHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		subject, ok := middleware.GetAuthSubjectFromContext(c)
		if !ok || subject.UserID <= 0 {
			response.Unauthorized(c, "User not authenticated")
			return
		}
		if !h.featureEnabled(c) {
			response.Success(c, gin.H{})
			return
		}
		ctx := c.Request.Context()
		groups, err := keys.apiKeyService.GetAvailableGroups(ctx, subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		points := service.DefaultChannelMonitorTimelinePoints
		if h.settingService != nil {
			points = h.settingService.GetChannelMonitorTimelinePoints(ctx)
		}
		lines, err := h.monitorService.GroupActiveTimelines(ctx, groups, points)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, lines)
	}
}
