//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type affiliatePageRepo struct {
	service.AffiliateRepository
	t     *testing.T
	quota float64
}

func (r *affiliatePageRepo) ThawFrozenQuota(_ context.Context, userID int64) (float64, error) {
	require.EqualValues(r.t, 42, userID)
	return 0, nil
}
func (r *affiliatePageRepo) EnsureUserAffiliate(_ context.Context, userID int64) (*service.AffiliateSummary, error) {
	require.EqualValues(r.t, 42, userID)
	return &service.AffiliateSummary{UserID: userID, AffCode: "LOCAL", AffQuota: r.quota}, nil
}
func (r *affiliatePageRepo) ListInvitees(_ context.Context, userID int64, _ int) ([]service.AffiliateInvitee, error) {
	require.EqualValues(r.t, 42, userID)
	return []service.AffiliateInvitee{}, nil
}
func (r *affiliatePageRepo) TransferQuotaToBalance(_ context.Context, userID int64) (float64, float64, error) {
	require.EqualValues(r.t, 42, userID)
	amount := r.quota
	r.quota = 0
	return amount, 10, nil
}

func TestUserAffiliatePageHTTPContract(t *testing.T) {
	repo := &affiliatePageRepo{t: t, quota: 6}
	h := &UserHandler{affiliateService: service.NewAffiliateService(repo, nil, nil, nil)}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42}) })
	router.GET("/api/v1/user/aff", h.GetAffiliate)
	router.POST("/api/v1/user/aff/transfer", h.TransferAffiliateQuota)
	request := func(method, path string) map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		require.Equal(t, http.StatusOK, rec.Code)
		var body struct {
			Code int
			Data map[string]any
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.Zero(t, body.Code)
		return body.Data
	}
	detail := request(http.MethodGet, "/api/v1/user/aff")
	require.Equal(t, "LOCAL", detail["aff_code"])
	require.Equal(t, 6.0, detail["aff_quota"])
	require.Contains(t, detail, "effective_rebate_rate_percent")
	require.Equal(t, map[string]any{"transferred_quota": 6.0, "balance": 10.0}, request(http.MethodPost, "/api/v1/user/aff/transfer"))
	require.Equal(t, 0.0, request(http.MethodGet, "/api/v1/user/aff")["aff_quota"])
}
