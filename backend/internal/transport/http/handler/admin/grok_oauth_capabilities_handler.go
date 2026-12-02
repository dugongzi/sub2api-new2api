package admin

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/gin-gonic/gin"
)

func (h *GrokOAuthHandler) GetCapabilities(c *gin.Context) {
	if h == nil || h.grokOAuthService == nil {
		response.Success(c, gin.H{"password_auth_enabled": false})
		return
	}
	response.Success(c, h.grokOAuthService.GetCapabilities())
}
