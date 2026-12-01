package handler

import (
	"context"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ip"
	"github.com/gin-gonic/gin"
)

// Source: W 6a69dd051. L keeps the existing gateway wiring while this adapter
// gates all post-upstream local penalties for allowlisted users.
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
	if c == nil || c.Request == nil {
		return ""
	}
	return findBlockedCyberSessionKey(c.Request.Context(), h.gatewayService, apiKey.ID, c, body)
}

// buildCyberSessionBlock derives the exact explicit-session key plus the
// transcript-prefix keys from the request that actually hit upstream
// cyber_policy. It must only be called after an upstream cyber mark exists.
func buildCyberSessionBlock(apiKeyID int64, c *gin.Context, body []byte) service.CyberSessionBlock {
	block := service.CyberSessionBlock{APIKeyID: apiKeyID}
	if key := service.CyberSessionExplicitBlockKey(apiKeyID, c, body); key != "" {
		block.ExplicitKey = key
		block.Keys = append(block.Keys, key)
	}
	transcriptBlocks := service.CyberSessionTranscriptBlocks(apiKeyID, body)
	for _, transcript := range transcriptBlocks {
		block.Keys = append(block.Keys, transcript.Key)
		block.TranscriptLengths = append(block.TranscriptLengths, transcript.Length)
	}
	if len(transcriptBlocks) > 0 {
		block.ScopeKey = cyberSessionScopeKey(apiKeyID, c)
	}
	return block
}

func findBlockedCyberSessionKey(ctx context.Context, gatewayService *service.OpenAIGatewayService, apiKeyID int64, c *gin.Context, body []byte) string {
	if gatewayService == nil {
		return ""
	}
	clientIP, userAgent := "", ""
	if c != nil {
		clientIP = strings.TrimSpace(ip.GetClientIP(c))
		userAgent = c.GetHeader("User-Agent")
	}
	return gatewayService.FindCyberSessionBlockedForRequest(ctx, apiKeyID, c, body, clientIP, userAgent)
}

func cyberSessionScopeKey(apiKeyID int64, c *gin.Context) string {
	if c == nil {
		return ""
	}
	return service.CyberSessionScopeKey(apiKeyID, strings.TrimSpace(ip.GetClientIP(c)), c.GetHeader("User-Agent"))
}
