package admin

import (
	"encoding/json"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"strings"
)

// Changing a script source is reserved for an interactive full administrator.
// Preserve the previous document on partial changes and unrelated/stale saves.
func (h *SettingHandler) prepareFrontendAssetChange(c *gin.Context, previous *service.SystemSettings, req *UpdateSettingsRequest, fields map[string]json.RawMessage, omitted service.OmittedSettingKeys) bool {
	const key = domain.SettingKeyFrontendAssets
	raw, present := fields[key]
	req.FrontendAssets = previous.FrontendAssets
	if !present || strings.TrimSpace(string(raw)) == "null" {
		omitted[key] = struct{}{}
		return true
	}
	if err := json.Unmarshal(raw, &req.FrontendAssets); err != nil {
		response.BadRequest(c, "Invalid frontend asset settings")
		return false
	}
	next, err := h.settingService.NormalizeFrontendAssets(req.FrontendAssets)
	if err != nil {
		response.BadRequest(c, err.Error())
		return false
	}
	req.FrontendAssets = next
	if next == previous.FrontendAssets {
		omitted[key] = struct{}{}
		return true
	}
	role, _ := middleware.GetUserRoleFromContext(c)
	subject, authenticated := middleware.GetAuthSubjectFromContext(c)
	if _, machine := middleware.MachineCredentialReason(c); machine || !authenticated || subject.UserID <= 0 || role != service.RoleAdmin {
		response.Forbidden(c, "Full administrator session required to change frontend asset delivery")
		return false
	}
	if !previous.StepUpEnabled {
		return true
	}
	if h.totpService == nil || h.userService == nil {
		middleware.AbortWithError(c, 503, "STEP_UP_UNAVAILABLE", "Step-up verification service unavailable")
		return false
	}
	return middleware.EnforceStepUpAlways(c, h.totpService, h.userService)
}
