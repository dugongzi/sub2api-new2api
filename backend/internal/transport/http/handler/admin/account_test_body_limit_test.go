//go:build unit

package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAccountTestRequestBodyBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"oversized trailing whitespace", "{}" + strings.Repeat(" ", service.MaxAccountTestBodyBytes-1), http.StatusRequestEntityTooLarge},
		{"second JSON value", "{} {}", http.StatusBadRequest},
		{"malformed JSON", "{", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Params = gin.Params{{Key: "id", Value: "1"}}
			c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/1/test", strings.NewReader(tc.body))
			c.Request.ContentLength = -1
			(&AccountHandler{}).Test(c)
			require.Equal(t, tc.status, w.Code)
		})
	}
}
