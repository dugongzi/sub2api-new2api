package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionBulkActionValidatesBeforeServiceExecution(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/admin/subscriptions/bulk-action", NewSubscriptionHandler(nil).BulkAction)

	for _, body := range []string{
		`{"subscription_ids":[],"action":"restore"}`,
		`{"subscription_ids":[0],"action":"revoke"}`,
		`{"subscription_ids":[1],"action":"delete"}`,
		`{"subscription_ids":[1],"action":"extend","days":0}`,
		`{"subscription_ids":[1],"action":"reset_quota"}`,
	} {
		t.Run(body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/admin/subscriptions/bulk-action", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		})
	}
}
