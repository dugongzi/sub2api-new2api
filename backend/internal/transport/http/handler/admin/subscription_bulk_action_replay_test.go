package admin

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type bulkActionHandlerSubscriptionRepo struct {
	service.UserSubscriptionRepository
	sub         *service.UserSubscription
	extendCalls int
}

type cancellationAwareBulkActionRepo struct {
	*bulkActionHandlerSubscriptionRepo
	cancelRequest context.CancelFunc
}

func (r *cancellationAwareBulkActionRepo) GetByID(ctx context.Context, id int64) (*service.UserSubscription, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.bulkActionHandlerSubscriptionRepo.GetByID(ctx, id)
}

func (r *cancellationAwareBulkActionRepo) ExtendExpiry(ctx context.Context, id int64, expiry time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := r.bulkActionHandlerSubscriptionRepo.ExtendExpiry(ctx, id, expiry)
	r.cancelRequest()
	return err
}

type cancellationAwareAdminIdempotencyRepo struct {
	*memoryIdempotencyRepoStub
	saves int
}

func (r *cancellationAwareAdminIdempotencyRepo) MarkSucceeded(ctx context.Context, id int64, status int, body string, expiresAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.saves++
	return r.memoryIdempotencyRepoStub.MarkSucceeded(ctx, id, status, body, expiresAt)
}

func (r *bulkActionHandlerSubscriptionRepo) GetByID(_ context.Context, id int64) (*service.UserSubscription, error) {
	if r.sub == nil || r.sub.ID != id {
		return nil, service.ErrSubscriptionNotFound
	}
	copy := *r.sub
	return &copy, nil
}

func (r *bulkActionHandlerSubscriptionRepo) GetByIDForUpdate(ctx context.Context, id int64) (*service.UserSubscription, error) {
	return r.GetByID(ctx, id)
}

func (r *bulkActionHandlerSubscriptionRepo) ExtendExpiry(_ context.Context, _ int64, expiry time.Time) error {
	r.extendCalls++
	r.sub.ExpiresAt = expiry
	return nil
}

func bulkActionHandlerRequest(router *gin.Engine, path, body, key string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestSubscriptionBulkAction_ClientCancellationStillPersistsReplay(t *testing.T) {
	gin.SetMode(gin.TestMode)
	idempotencyRepo := &cancellationAwareAdminIdempotencyRepo{memoryIdempotencyRepoStub: newMemoryIdempotencyRepoStub()}
	previous := service.DefaultIdempotencyCoordinator()
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(idempotencyRepo, service.DefaultIdempotencyConfig()))
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previous) })
	requestCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	expiresAt := time.Now().AddDate(0, 0, 30)
	repo := &cancellationAwareBulkActionRepo{
		bulkActionHandlerSubscriptionRepo: &bulkActionHandlerSubscriptionRepo{sub: &service.UserSubscription{ID: 1, UserID: 1, GroupID: 10, ExpiresAt: expiresAt}},
		cancelRequest:                     cancel,
	}
	svc := service.NewSubscriptionService(nil, repo, nil, nil, nil)
	t.Cleanup(svc.Stop)
	router := gin.New()
	path := "/api/v1/admin/subscriptions/bulk-action"
	router.POST(path, NewSubscriptionHandler(svc).BulkAction)
	body := `{"subscription_ids":[1],"action":"extend","days":7}`
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body)).WithContext(requestCtx)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "canceled-request")
	first := httptest.NewRecorder()
	router.ServeHTTP(first, request)
	require.ErrorIs(t, requestCtx.Err(), context.Canceled)
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	require.JSONEq(t, `{"success_count":1,"failed_count":0,"results":[{"subscription_id":1,"success":true}]}`, gjson.Get(first.Body.String(), "data").Raw)
	require.Equal(t, 1, idempotencyRepo.saves)

	replayed := bulkActionHandlerRequest(router, path, body, "canceled-request")
	require.Equal(t, http.StatusOK, replayed.Code, replayed.Body.String())
	require.Equal(t, "true", replayed.Header().Get("X-Idempotency-Replayed"))
	require.JSONEq(t, first.Body.String(), replayed.Body.String())
	require.Equal(t, 1, repo.extendCalls)
	require.Equal(t, expiresAt.AddDate(0, 0, 7), repo.sub.ExpiresAt)
}

func (r *bulkActionHandlerSubscriptionRepo) ClaimBulkActionItem(ctx context.Context, operationID string, id int64) (bool, error) {
	return operationID != "" && id > 0, ctx.Err()
}
