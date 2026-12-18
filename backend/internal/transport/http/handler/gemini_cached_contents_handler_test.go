//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type geminiDeleteLeaseRepo struct {
	service.GeminiCachedContentRepository
	record            service.GeminiCachedContent
	token             string
	deletedUnderLease bool
}

func (r *geminiDeleteLeaseRepo) GetForOwner(context.Context, int64, string) (*service.GeminiCachedContent, error) {
	return &r.record, nil
}

func (r *geminiDeleteLeaseRepo) BeginMutation(_ context.Context, id int64, baseline time.Time, token string, _ time.Duration) (bool, error) {
	if r.token != "" || r.record.ID != id || !r.record.ExpireTime.Equal(baseline) {
		return false, nil
	}
	r.token = token
	return true, nil
}
func (r *geminiDeleteLeaseRepo) TakeOverStaleMutation(context.Context, int64, string, time.Duration) (*service.GeminiCachedContent, error) {
	return nil, nil
}
func (r *geminiDeleteLeaseRepo) ReleaseMutation(ctx context.Context, id int64, token string) error {
	if ctx.Err() == nil && id == r.record.ID && token == r.token {
		r.token = ""
	}
	return ctx.Err()
}
func (r *geminiDeleteLeaseRepo) SoftDelete(ctx context.Context, id int64) error {
	r.deletedUnderLease = r.token != "" && id == r.record.ID
	return ctx.Err()
}

type geminiDeleteMissingAccount struct{ service.AccountRepository }

func (geminiDeleteMissingAccount) GetByID(context.Context, int64) (*service.Account, error) {
	return nil, service.ErrAccountNotFound
}

func TestGeminiCachedContentDeleteSharesPatchLease(t *testing.T) {
	repo := &geminiDeleteLeaseRepo{record: service.GeminiCachedContent{ID: 1, AccountID: 2, GroupID: 3, PublicID: "abc", ExpireTime: time.Now().Add(time.Hour)}}
	patcher := service.NewGeminiCachedContentService(repo, nil, nil)
	compat := service.NewGeminiMessagesCompatService(geminiDeleteMissingAccount{}, nil, nil, nil, nil, nil, nil, nil, nil)
	h := &GatewayHandler{geminiCachedContentService: service.NewGeminiCachedContentService(repo, compat, nil)}
	call := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodDelete, "/v1beta/cachedContents/abc", nil)
		c.Params = gin.Params{{Key: "cacheID", Value: "abc"}}
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 4, GroupID: &repo.record.GroupID, Group: &service.Group{Platform: service.PlatformGemini}})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 5})
		h.GeminiCachedContentsDelete(c)
		return w
	}
	m, err := patcher.BeginMutation(t.Context(), &repo.record)
	require.NoError(t, err)
	busy := call()
	require.Equal(t, http.StatusConflict, busy.Code, busy.Body.String())
	require.Contains(t, busy.Body.String(), "ABORTED")
	require.False(t, repo.deletedUnderLease)
	require.NotEmpty(t, repo.token)
	require.NoError(t, patcher.ReleaseMutation(t.Context(), m))
	success := call()
	require.Equal(t, http.StatusOK, success.Code, success.Body.String())
	require.True(t, repo.deletedUnderLease)
	require.Empty(t, repo.token)
}
