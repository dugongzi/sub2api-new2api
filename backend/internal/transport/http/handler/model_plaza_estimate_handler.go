package handler

import (
	"errors"
	"net/http"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/timezone"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
)

// Estimate is read-only and uses the same feature and visibility checks as Get.
func (h *ModelPlazaHandler) Estimate(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Writer.Header().Add("Vary", "Authorization")
	if h.settingService == nil {
		response.NotFound(c, "Model plaza is not enabled")
		return
	}
	ctx := c.Request.Context()
	rt := h.settingService.GetModelPlazaRuntime(ctx)
	if !rt.Enabled {
		response.NotFound(c, "Model plaza is not enabled")
		return
	}
	subject, authed := middleware.GetAuthSubjectFromContext(c)
	if rt.RequireAuth && !authed {
		response.Unauthorized(c, "Authentication required")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var in service.PlazaEstimateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "Invalid estimate input")
		return
	}
	groups, err := h.listVisibleGroups(ctx, rt, subject.UserID, authed)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !plazaEstimateModelVisible(groups, in) {
		response.NotFound(c, "Model is not available in this group")
		return
	}
	var userRate *float64
	if authed {
		rates, err := h.apiKeyService.GetUserGroupRates(ctx, subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		if rate, ok := rates[in.GroupID]; ok {
			userRate = &rate
		}
	}
	estimate, err := h.channelService.EstimatePlazaUsage(ctx, in, userRate, timezone.Now())
	if err != nil {
		if errors.Is(err, service.ErrPlazaEstimateInvalid) {
			response.BadRequest(c, "This usage is not supported by the model pricing")
			return
		}
		if errors.Is(err, service.ErrModelPricingUnavailable) {
			response.BadRequest(c, "Model pricing is unavailable")
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, estimate)
}

func plazaEstimateModelVisible(groups []service.PlazaGroup, in service.PlazaEstimateInput) bool {
	for _, g := range groups {
		if g.ID != in.GroupID {
			continue
		}
		for _, m := range g.Models {
			if m.Name == in.Model && m.Platform == in.Platform {
				return true
			}
		}
	}
	return false
}
