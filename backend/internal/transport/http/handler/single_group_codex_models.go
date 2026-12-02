package handler

import (
	"net/http"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/claude"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
)

func canReadSingleGroupCodexCatalog(c *gin.Context, key *service.APIKey) bool {
	group := key.Group
	if key.GroupID == nil || group.ID <= 0 || *key.GroupID != group.ID || !group.IsActive() {
		return false
	}
	if key.User == nil || key.UserID <= 0 || key.User.ID != key.UserID {
		return false
	}
	if !group.IsSubscriptionType() && !key.User.CanBindGroup(group.ID, group.IsExclusive) {
		return false
	}
	if forced, ok := middleware2.GetForcePlatformFromContext(c); ok && forced != "" && forced != group.Platform {
		return false
	}
	switch group.Platform {
	case service.PlatformAnthropic, service.PlatformGemini, service.PlatformAntigravity, service.PlatformGrok,
		service.PlatformKimi, service.PlatformZhipu, service.PlatformDeepseek, service.PlatformMiniMax,
		service.PlatformOpenCodeGo, service.PlatformTypeSafe, service.PlatformMultimodal:
	default:
		return false
	}
	if len(key.GroupBindings) == 0 {
		return key.RoutingSchemeID == nil
	}
	if len(key.GroupBindings) != 1 {
		return false
	}
	eligible := service.EligibleAPIKeyGroupBindings(key)
	// Authentication selects Group from the eligible binding. Use that same policy object.
	return len(eligible) == 1 && eligible[0].GroupID == group.ID && eligible[0].Group == group
}

func (h *GatewayHandler) singleGroupCodexModels(c *gin.Context, group *service.Group) {
	ctx := c.Request.Context()
	ids := h.singleGroupListingIDs(ctx, &group.ID, group.Platform, group)
	if len(ids) == 0 && !group.ModelAllowlistEnabled() && !group.CustomModelsListEnabled() {
		// Mirror the unfiltered legacy /models fallback (distinct from allowlist expansion).
		switch group.Platform {
		case service.PlatformAnthropic, service.PlatformAntigravity, service.PlatformOpenCodeGo:
			for _, model := range claude.DefaultModels {
				ids = append(ids, model.ID)
			}
		default:
			ids = defaultModelIDsForPlatform(group.Platform)
		}
	}
	ids = service.FilterCodexModelIDsForGroup(ids, group)
	c.Header("Cache-Control", "private, no-store")
	if len(ids) == 0 {
		c.JSON(http.StatusOK, gin.H{"models": []string{}})
		return
	}
	body, err := h.gatewayService.BuildCodexModelsManifestForGroup(ctx, group, group.Platform, ids)
	if err != nil {
		writeOpenAIModelsError(c, http.StatusInternalServerError, "api_error", "Failed to build Codex models manifest")
		return
	}
	c.Data(http.StatusOK, "application/json", body)
}
