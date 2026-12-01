package handler

import (
	"net/http"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
)

// compositeCodexModels projects the authenticated key's Responses routes. Filter
// each binding before merging so another group's allowlist cannot widen it.
func (h *GatewayHandler) compositeCodexModels(c *gin.Context, key *service.APIKey) {
	var groups []*service.Group
	if len(key.GroupBindings) > 0 || key.RoutingSchemeID != nil {
		for _, binding := range service.EligibleAPIKeyGroupBindings(key) {
			if binding.Group != nil && binding.Group.ID == binding.GroupID {
				groups = append(groups, binding.Group)
			}
		}
	} else if key.GroupID != nil && key.Group != nil && key.Group.ID == *key.GroupID {
		groups = append(groups, key.Group)
	}
	ctx := c.Request.Context()
	var bodies [][]byte
	for _, group := range groups {
		if group.ID <= 0 || group.Platform != service.PlatformComposite {
			continue
		}
		ids := h.compositeAvailableModels(ctx, &group.ID, service.CompositeRouteEndpointResponses, false)
		if group.CustomModelsListEnabled() {
			ids = filterModelsByCustomList(ids, nil, group.ModelsListConfig.Models)
		}
		ids = group.ModelAllowlist.FilterForListing(ids)
		if len(ids) == 0 {
			continue
		}
		manifest, err := h.gatewayService.BuildCodexModelsManifestForGroup(ctx, group, "", ids)
		if err != nil {
			writeOpenAIModelsError(c, http.StatusInternalServerError, "api_error", "Failed to build Codex models manifest")
			return
		}
		bodies = append(bodies, manifest)
	}
	c.Header("Cache-Control", "private, no-store")
	if len(bodies) == 0 {
		c.JSON(http.StatusOK, gin.H{"models": []string{}})
		return
	}
	body, err := service.MergeCodexModelsManifestBodies(bodies)
	if err != nil {
		writeOpenAIModelsError(c, http.StatusInternalServerError, "api_error", "Failed to merge Codex models manifest")
		return
	}
	c.Data(http.StatusOK, "application/json", body)
}
