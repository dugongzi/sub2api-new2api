package handler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	middleware "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type historyRepo struct {
	service.RedeemCodeRepository
	userID      int64
	legacyLimit int
}

func (r *historyRepo) ListByUser(_ context.Context, userID int64, limit int) ([]service.RedeemCode, error) {
	r.userID, r.legacyLimit = userID, limit
	return []service.RedeemCode{}, nil
}
func TestRedeemRecentHistoryContract(t *testing.T) {
	for _, tt := range []struct {
		name, query string
		userID      int64
		status      int
	}{
		{"recent", "", 7, 200},
		{"unknown parameters do not select another user or response shape", "?user_id=7&page=2&page_size=100", 8, 200},
		{"unauthenticated", "", 0, 401},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &historyRepo{}
			h := NewRedeemHandler(service.NewRedeemService(repo, nil, nil, nil, nil, nil, nil, nil))
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", "/api/v1/redeem/history"+tt.query, nil)
			if tt.userID != 0 {
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: tt.userID})
			}
			h.GetHistory(c)
			require.Equal(t, tt.status, w.Code)
			if tt.status != 200 {
				require.Zero(t, repo.userID)
				return
			}
			require.Equal(t, tt.userID, repo.userID)
			var body struct {
				Data json.RawMessage `json:"data"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			require.Equal(t, 25, repo.legacyLimit)
			require.JSONEq(t, "[]", string(body.Data))
		})
	}
}
