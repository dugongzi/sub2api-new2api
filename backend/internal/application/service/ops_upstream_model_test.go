package service

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSetAndClearOpsUpstreamModel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)

	SetOpsUpstreamModel(c, "  gpt-5.6-sol  ")
	require.Equal(t, "gpt-5.6-sol", c.GetString(OpsUpstreamModelKey))

	// 空白模型不覆盖已有归因。
	SetOpsUpstreamModel(c, "   ")
	require.Equal(t, "gpt-5.6-sol", c.GetString(OpsUpstreamModelKey))

	ClearOpsUpstreamModel(c)
	require.Empty(t, c.GetString(OpsUpstreamModelKey))

	// nil context 安全。
	SetOpsUpstreamModel(nil, "x")
	ClearOpsUpstreamModel(nil)
}

func TestOpsUpstreamModelKeySharedWithHandler(t *testing.T) {
	// handler 直接引用 service.OpsUpstreamModelKey，这里锁定字面量不被误改。
	require.Equal(t, "ops_upstream_model", OpsUpstreamModelKey)
}
