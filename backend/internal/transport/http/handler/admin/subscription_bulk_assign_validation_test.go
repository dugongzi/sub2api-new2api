package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// W backend/internal/handler/admin/subscription_bulk_action_test.go:199-212.
func TestSubscriptionBulkAssign_RejectsInvalidUserIDsBeforeExecution(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	const path = "/api/v1/admin/subscriptions/bulk-assign"
	router.POST(path, NewSubscriptionHandler(nil).BulkAssign)
	tooMany := make([]int64, 101)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	for _, tc := range []struct {
		name string
		ids  []int64
	}{
		{"empty", []int64{}}, {"zero", []int64{1, 0}},
		{"negative", []int64{1, -1}}, {"over limit", tooMany},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(BulkAssignSubscriptionRequest{UserIDs: tc.ids, GroupID: 1, ValidityDays: 30})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		})
	}
}
