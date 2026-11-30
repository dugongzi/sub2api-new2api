package handler

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
)

// Source: W 6a69dd051. L keeps the existing session-key store; this adapter
// gates that store and all post-upstream local penalties for allowlisted users.
func (h *OpenAIGatewayHandler) cyberPolicyLogOnly(c *gin.Context, apiKey *service.APIKey) bool {
	return h != nil && c != nil && c.Request != nil && h.gatewayService != nil &&
		h.gatewayService.CyberPolicyLogOnly(c.Request.Context(), apiKey)
}

// Both HTTP and WebSocket admission skip existing local session blocks for
// allowlisted users. Upstream cyber_policy responses are still recorded.
func (h *OpenAIGatewayHandler) findBlockedCyberSessionForAPIKey(c *gin.Context, apiKey *service.APIKey, body []byte) string {
	if h == nil || h.gatewayService == nil || apiKey == nil || h.cyberPolicyLogOnly(c, apiKey) {
		return ""
	}
	key := service.CyberSessionBlockKey(apiKey.ID, c, body)
	if key == "" || !h.gatewayService.IsCyberSessionBlocked(c.Request.Context(), key) {
		return ""
	}
	return key
}
