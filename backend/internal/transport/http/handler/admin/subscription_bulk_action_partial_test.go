package admin

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// W backend/internal/handler/admin/subscription_bulk_action_test.go:86-128,164-197.
func TestSubscriptionBulkAction_ReplaysPartialResultWithoutRepeatingExtension(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := service.DefaultIdempotencyConfig()
	cfg.ObserveOnly = false
	previous := service.DefaultIdempotencyCoordinator()
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(newMemoryIdempotencyRepoStub(), cfg))
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previous) })
	expiresAt := time.Now().AddDate(0, 0, 30)
	repo := &bulkActionHandlerSubscriptionRepo{sub: &service.UserSubscription{ID: 1, UserID: 1, GroupID: 10, ExpiresAt: expiresAt}}
	svc := service.NewSubscriptionService(nil, repo, nil, nil, nil)
	t.Cleanup(svc.Stop)
	h := NewSubscriptionHandler(svc)
	router := gin.New()
	path := "/api/v1/admin/subscriptions/bulk-action"
	router.POST(path, h.BulkAction)
	body := `{"subscription_ids":[1,404,1],"action":"extend","days":7}`

	missingKey := bulkActionHandlerRequest(router, path, body, "")
	require.Equal(t, http.StatusBadRequest, missingKey.Code)
	require.Zero(t, repo.extendCalls)

	first := bulkActionHandlerRequest(router, path, body, "bulk-extend-once")
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	var result struct {
		Data service.BulkSubscriptionActionResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(first.Body.Bytes(), &result))
	require.Equal(t, 1, result.Data.SuccessCount)
	require.Equal(t, 1, result.Data.FailedCount)
	require.Len(t, result.Data.Results, 2)

	replayed := bulkActionHandlerRequest(router, path, body, "bulk-extend-once")
	require.Equal(t, http.StatusOK, replayed.Code, replayed.Body.String())
	require.Equal(t, "true", replayed.Header().Get("X-Idempotency-Replayed"))
	require.JSONEq(t, first.Body.String(), replayed.Body.String())
	require.Equal(t, 1, repo.extendCalls)
	require.Equal(t, expiresAt.AddDate(0, 0, 7), repo.sub.ExpiresAt)

	conflict := bulkActionHandlerRequest(router, path, `{"subscription_ids":[1,404,1],"action":"extend","days":14}`, "bulk-extend-once")
	require.Equal(t, http.StatusConflict, conflict.Code)
	require.Equal(t, 1, repo.extendCalls)
}

func TestSubscriptionBulkAction_ValidatesBeforeIdempotencyAndExecution(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previous := service.DefaultIdempotencyCoordinator()
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(storeUnavailableRepoStub{}, service.DefaultIdempotencyConfig()))
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previous) })
	router := gin.New()
	path := "/api/v1/admin/subscriptions/bulk-action"
	router.POST(path, NewSubscriptionHandler(nil).BulkAction)
	tooManyIDs := make([]int64, 101)
	for i := range tooManyIDs {
		tooManyIDs[i] = 1
	}
	tooManyBody, err := json.Marshal(service.BulkSubscriptionActionInput{SubscriptionIDs: tooManyIDs, Action: "revoke"})
	require.NoError(t, err)
	for _, body := range []string{
		`{"subscription_ids":[1],"action":"delete"}`,
		`{"subscription_ids":[1,0],"action":"revoke"}`,
		`{"subscription_ids":[],"action":"restore"}`,
		`{"subscription_ids":[1],"action":"extend","days":0}`,
		`{"subscription_ids":[1],"action":"extend","days":36501}`,
		`{"subscription_ids":[1],"action":"reset_quota"}`,
		`{"subscription_ids":[1],"action":"reset_quota","daily":"yes"}`,
		`{"subscription_ids":[1],"action":"revoke"`,
		string(tooManyBody),
	} {
		t.Run(body, func(t *testing.T) {
			response := bulkActionHandlerRequest(router, path, body, "bulk-invalid")
			require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
		})
	}

	// A valid request must still fail closed when replay protection is unavailable.
	response := bulkActionHandlerRequest(router, path, `{"subscription_ids":[1],"action":"revoke"}`, "bulk-valid")
	require.Equal(t, http.StatusServiceUnavailable, response.Code)
}
