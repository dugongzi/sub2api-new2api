package admin

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/gin-gonic/gin"
)

func (*GrokOAuthHandler) GetCapabilities(c *gin.Context) {
	response.Success(c, gin.H{"password_auth_enabled": false})
}
