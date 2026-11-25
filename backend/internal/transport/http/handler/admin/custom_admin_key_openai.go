package admin

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"

	"github.com/gin-gonic/gin"
)

func (h *OpenAIOAuthHandler) scopedOpenAIAllowed(c *gin.Context, id int64, action string, parent bool) bool {
	if adminaccess.RestrictedFromContext(c.Request.Context()) == nil {
		return true
	}
	_, ok := scopedAuthorizedAccount(c, h.adminService, id, action, parent)
	return ok
}

func (h *OpenAIOAuthHandler) scopedOpenAIHasPermission(c *gin.Context, id int64, action string, parent bool) bool {
	p := adminaccess.RestrictedFromContext(c.Request.Context())
	if p == nil {
		return true
	}
	if h.adminService == nil {
		return false
	}
	a, err := h.adminService.GetAccount(c.Request.Context(), id)
	if err != nil || a == nil || !p.Policy.AllowsAccount(action, scopedAccountResource(a)) {
		return false
	}
	if parent && a.IsShadow() {
		if a.ParentAccountID == nil {
			return false
		}
		source, err := h.adminService.GetAccount(c.Request.Context(), *a.ParentAccountID)
		return err == nil && source != nil && !source.IsShadow() && p.Policy.AllowsAccount(action, scopedAccountResource(source))
	}
	return true
}

func scopedOpenAIError(c *gin.Context, err error) {
	if adminaccess.RestrictedFromContext(c.Request.Context()) != nil {
		scopedAdminAccountError(c, err)
		return
	}
	response.ErrorFrom(c, err)
}

func (h *OpenAIOAuthHandler) scopedReferralDTO(c *gin.Context, e *service.OpenAIReferralEligibility) *service.OpenAIReferralEligibility {
	if e == nil || adminaccess.RestrictedFromContext(c.Request.Context()) == nil {
		return e
	}
	// 邀请资格只展示容量和流程字段，不回传上游自由文本及收件人资料。
	return &service.OpenAIReferralEligibility{ShouldShow: e.ShouldShow, RemainingSendCapacity: e.RemainingSendCapacity, RemainingRewardCapacity: e.RemainingRewardCapacity, RequiresExplicitConfirmation: e.RequiresExplicitConfirmation, OfferID: e.OfferID, ProgramID: e.ProgramID, AvailableInvites: e.AvailableInvites, FetchedAt: e.FetchedAt}
}
