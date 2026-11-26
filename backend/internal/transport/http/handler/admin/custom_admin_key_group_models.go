package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/dto"
	"github.com/gin-gonic/gin"
)

// 本地适配说明：上游版本在本文件内还调用 GroupHandler.rejectUnsupportedSimpleModeOperation
// 与 isSimpleMode，用于 simple 运行模式下的高级操作门控。本地 GroupHandler 尚未接入
// RunMode 配置（RunModeSimple 只在 config 层定义，handler 未使用），属尚未移植的能力，
// 已登记在 docs/PORT_PROGRESS.md「已知风险与技术债」。此处保留全部 scoped 权限语义，
// 仅省略 simple mode 分支，不减少受限密钥的可见字段或授权范围。

func scopedAdminGroupModelsDTO(g *service.Group) gin.H {
	return gin.H{"id": g.ID, "name": g.Name, "platform": g.Platform, "status": g.Status, "model_allowlist": g.ModelAllowlist}
}

// ScopedAdminKeyGroupModels 接管分组模型接口，禁止复用可修改费率等字段的完整处理器。
func (h *GroupHandler) ScopedAdminKeyGroupModels(c *gin.Context) {
	p := adminaccess.RestrictedFromContext(c.Request.Context())
	if p == nil {
		return
	}
	base := "/api/v1/admin/groups/:id"
	path := c.FullPath()
	fullRead := slices.Contains(p.Policy.GlobalPermissions, "groups.read")
	if c.Request.Method == http.MethodGet && (path == "/api/v1/admin/groups" || path == "/api/v1/admin/groups/all") {
		if fullRead {
			return
		}
		c.Abort()
		h.scopedAdminListGroupModels(c)
		return
	}
	candidates := path == base+"/model-allowlist-candidates"
	if !candidates && path != base {
		return
	}
	c.Abort()
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 0 || (id == 0 && !candidates) {
		response.BadRequest(c, "分组 ID 无效")
		return
	}
	if candidates && c.Request.Method == http.MethodGet && id == 0 {
		if !slices.Contains(p.Policy.GlobalPermissions, "models.defaults.read") {
			response.Error(c, 403, "默认模型读取未授权")
			return
		}
		h.GetGroupModelAllowlistCandidates(c)
		return
	}
	g, err := h.adminService.GetGroup(c.Request.Context(), id)
	if err != nil || g == nil {
		response.Error(c, 404, "分组不存在")
		return
	}
	permission := "groups.models.read"
	if c.Request.Method == http.MethodPut {
		permission = "groups.models.write"
	}
	basicRead := c.Request.Method == http.MethodGet && path == base && p.Policy.AllowsGroupConfig("groups.list.read", g.ID, g.Platform)
	allowed := basicRead || p.Policy.AllowsGroupConfig(permission, g.ID, g.Platform) || (c.Request.Method == http.MethodGet && fullRead)
	if !allowed {
		response.Error(c, 404, "分组不存在")
		return
	}
	if c.Request.Method == http.MethodGet {
		if candidates {
			if platform := strings.TrimSpace(c.Query("platform")); platform != "" && platform != g.Platform {
				response.BadRequest(c, "候选模型平台必须与分组一致")
				return
			}
			h.GetGroupModelAllowlistCandidates(c)
			return
		}
		if fullRead {
			response.Success(c, dto.GroupFromServiceAdmin(g))
		} else {
			response.Success(c, scopedAdminGroupReadDTO(g, p.Policy))
		}
		return
	}
	if c.Request.Method != http.MethodPut || candidates {
		response.Error(c, 403, "此分组操作未开放给受限管理密钥")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65536)
	var fields map[string]json.RawMessage
	if c.ShouldBindJSON(&fields) != nil || len(fields) != 1 {
		response.BadRequest(c, "仅支持单独提交 model_allowlist")
		return
	}
	raw := fields["model_allowlist"]
	var cfg *service.GroupModelAllowlist
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&cfg) != nil || cfg == nil {
		response.BadRequest(c, "模型白名单格式无效")
		return
	}
	api, ok := h.adminService.(interface {
		ScopedAdminUpdateGroupModels(context.Context, int64, service.GroupModelAllowlist) (*service.Group, error)
	})
	if !ok {
		response.Error(c, 503, "受限分组模型服务不可用")
		return
	}
	updated, err := api.ScopedAdminUpdateGroupModels(c.Request.Context(), id, *cfg)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, scopedAdminGroupModelsDTO(updated))
}

func (h *GroupHandler) scopedAdminListGroupModels(c *gin.Context) {
	api, ok := h.adminService.(interface {
		ScopedAdminListGroupModels(context.Context, pagination.PaginationParams, bool, string, string, string) ([]service.Group, int64, error)
	})
	if !ok {
		response.Error(c, 503, "受限分组模型服务不可用")
		return
	}
	page, size := response.ParsePagination(c)
	all := strings.HasSuffix(c.FullPath(), "/all")
	status := c.Query("status")
	if all {
		status = service.StatusActive
		if c.Query("include_inactive") == "true" {
			status = ""
		}
	}
	search := strings.TrimSpace(c.Query("search"))
	if len(search) > 100 {
		search = search[:100]
	}
	groups, total, err := api.ScopedAdminListGroupModels(c.Request.Context(), pagination.PaginationParams{Page: page, PageSize: size}, all, c.Query("platform"), status, search)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]gin.H, 0, len(groups))
	for i := range groups {
		out = append(out, scopedAdminGroupReadDTO(&groups[i], adminaccess.FromContext(c.Request.Context()).Policy))
	}
	if all {
		response.Success(c, out)
	} else {
		response.Paginated(c, out, total, page, size)
	}
}

// 基本分组读取不能隐式获得模型配置。
func scopedAdminGroupReadDTO(g *service.Group, policy adminaccess.Policy) gin.H {
	if policy.AllowsGroupConfig("groups.models.read", g.ID, g.Platform) {
		return scopedAdminGroupModelsDTO(g)
	}
	return gin.H{"id": g.ID, "name": g.Name, "platform": g.Platform, "status": g.Status}
}

// GetGroupModelAllowlistCandidates 返回分组可用的模型候选 ID。
// 上游把 /groups/:id/models-list-candidates 改名为 model-allowlist-candidates 并
// 由同一服务实现；本地保留旧路由给现有前端，此处复用它避免两份候选逻辑漂移。
func (h *GroupHandler) GetGroupModelAllowlistCandidates(c *gin.Context) {
	h.GetModelsListCandidates(c)
}
