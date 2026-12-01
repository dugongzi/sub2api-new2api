package handler

import (
	"context"
	"mime"
	"net/http"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	middleware "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
)

// SeedanceTasks exposes Ark's native asynchronous task protocol.
func (h *OpenAIGatewayHandler) SeedanceTasks(c *gin.Context) {
	if c.Request.Method == http.MethodPost && c.GetHeader("Content-Type") != "" {
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			h.errorResponse(c, http.StatusUnsupportedMediaType, "invalid_request_error", "Seedance requires application/json")
			return
		}
	}
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key.Group == nil || (key.Group.Platform != service.PlatformOpenAI && key.Group.Platform != service.PlatformComposite) {
		h.errorResponse(c, http.StatusForbidden, "permission_error", "Seedance requires an OpenAI or composite group")
		return
	}
	endpoint := service.SeedanceEndpointCreate
	setActualUpstreamEndpoint(c, EndpointSeedanceTasks)
	taskID := ""
	if c.Request.Method != http.MethodPost {
		taskID = service.SeedanceTaskKey(c.Param("task_id"))
		endpoint = service.SeedanceEndpointStatus
		if c.Request.Method == http.MethodDelete {
			endpoint = service.SeedanceEndpointDelete
		}
	}
	h.handleGrokMedia(c, endpoint, taskID)
}

// Legacy tasks and subscriptions only carry the Redis snapshot.
func cleanupSeedanceTerminalBilling(ctx context.Context, h *OpenAIGatewayHandler, key *service.APIKey, subject middleware.AuthSubject, result *service.OpenAIForwardResult) error {
	if h == nil || h.gatewayService == nil || key == nil || result == nil || !service.IsSeedanceNonBillableTerminalStatus(result.SeedanceTaskStatus) {
		return nil
	}
	return h.gatewayService.DiscardGrokVideoPendingBilling(ctx, result.ResponseID, subject.UserID, key.ID)
}

// Seedance charges only on completed status usage. A missing Redis snapshot is
// a fail-closed cache miss rather than a guessed/default charge.
func prepareSeedanceCompletionBilling(ctx context.Context, h *OpenAIGatewayHandler, key *service.APIKey, subject middleware.AuthSubject, taskID string, result *service.OpenAIForwardResult) (*service.OpenAIForwardResult, error) {
	if h == nil || h.gatewayService == nil || key == nil || result == nil || result.Usage.OutputTokens <= 0 {
		return nil, nil
	}
	pending, err := h.gatewayService.LoadGrokVideoPendingBilling(ctx, taskID, subject.UserID, key.ID)
	if err != nil || pending == nil {
		return nil, err
	}
	claimed, err := h.gatewayService.ClaimGrokVideoBilling(ctx, taskID, subject.UserID, key.ID)
	if err != nil || !claimed {
		return nil, err
	}
	return pending.SeedanceUsage(result, taskID), nil
}
