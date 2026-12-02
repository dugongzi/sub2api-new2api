package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/dto"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type balanceUpdateStub struct {
	service.AdminService
	user  service.User
	calls int
}

func (s *balanceUpdateStub) UpdateUserBalance(_ context.Context, userID int64, amount float64, operation, notes string) (*service.User, error) {
	s.calls++
	s.user.ID = userID
	s.user.Balance += amount
	return &s.user, nil
}

func TestUpdateBalanceResponseProjection(t *testing.T) {
	restricted := &adminaccess.Principal{KeyID: "balance-key", Policy: adminaccess.Policy{GlobalPermissions: []string{"users.balance.write", "users.read", "users.balance.read"}}}
	full := &adminaccess.Principal{KeyID: "balance-key", Policy: adminaccess.Policy{FullAccess: true}}
	for _, tc := range []struct {
		name          string
		first, replay *adminaccess.Principal
		replayStatus  int
	}{
		{"restricted", restricted, restricted, http.StatusOK},
		{"admin", nil, nil, http.StatusOK},
		{"full_key", full, full, http.StatusOK},
		{"key_restricted_before_replay", full, restricted, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			previous := service.DefaultIdempotencyCoordinator()
			service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(newMemoryIdempotencyRepoStub(), service.DefaultIdempotencyConfig()))
			t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previous) })
			stub := &balanceUpdateStub{user: service.User{Balance: 10, Email: "fixture@example.invalid", Notes: "admin note"}}
			handler := &UserHandler{adminService: stub}
			router := gin.New()
			router.Use(func(c *gin.Context) { c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 77}) })
			router.POST("/users/:id/balance", handler.UpdateBalance)
			for i, principal := range []*adminaccess.Principal{tc.first, tc.replay} {
				req := httptest.NewRequest(http.MethodPost, "/users/42/balance", strings.NewReader(`{"balance":5,"operation":"add"}`))
				if principal != nil {
					req = req.WithContext(adminaccess.WithPrincipal(req.Context(), principal))
				}
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", "update-balance-fixture")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				require.Equal(t, 1, stub.calls)
				require.Equal(t, 15.0, stub.user.Balance)
				wantStatus := http.StatusOK
				if i == 1 {
					wantStatus = tc.replayStatus
				}
				require.Equal(t, wantStatus, rec.Code, rec.Body.String())
				if wantStatus == http.StatusConflict {
					// A policy change invalidates replay of the full user response.
					require.NotContains(t, rec.Header(), "X-Idempotency-Replayed")
					require.JSONEq(t, `{"code":409,"reason":"IDEMPOTENCY_KEY_CONFLICT","message":"idempotency key reused with different payload"}`, rec.Body.String())
					continue
				}
				require.Equal(t, i == 1, rec.Header().Get("X-Idempotency-Replayed") == "true")
				var response struct {
					Data json.RawMessage `json:"data"`
				}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
				if principal == restricted {
					require.JSONEq(t, `{"id":42}`, string(response.Data))
				} else {
					expected, err := json.Marshal(dto.UserFromServiceAdmin(&stub.user))
					require.NoError(t, err)
					require.JSONEq(t, string(expected), string(response.Data))
				}
			}
		})
	}
}
