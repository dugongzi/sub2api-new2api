//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type scopedQuotaReads struct {
	upsertCapturingQuotaRepo
	reads int
}

func (r *scopedQuotaReads) ListByUser(ctx context.Context, id int64) ([]service.UserPlatformQuotaRecord, error) {
	r.reads++
	return r.upsertCapturingQuotaRepo.ListByUser(ctx, id)
}

func TestScopedQuotaWriteResponse(t *testing.T) {
	for _, op := range []string{"update", "reset"} {
		for _, tc := range []struct {
			name      string
			principal *adminaccess.Principal
			canRead   bool
		}{
			{"writeOnly", &adminaccess.Principal{Policy: adminaccess.Policy{GlobalPermissions: []string{"users.quotas.write"}}}, false},
			{"readWrite", &adminaccess.Principal{Policy: adminaccess.Policy{GlobalPermissions: []string{"users.quotas.write", "users.quotas.read"}}}, true},
			{"fullKey", &adminaccess.Principal{Policy: adminaccess.Policy{FullAccess: true}}, true},
			{"admin", nil, true},
		} {
			t.Run(op+"/"+tc.name, func(t *testing.T) {
				repo := &scopedQuotaReads{}
				repo.listRecords = []service.UserPlatformQuotaRecord{{UserID: 42, Platform: "anthropic"}}
				cache := &billingCacheStub{}
				h := buildTestHandler(repo, cache)
				var c *gin.Context
				var w *httptest.ResponseRecorder
				var write func(*gin.Context)
				auditReads := 0
				if op == "update" {
					c, w = putReq(t, `{"quotas":[{"platform":"anthropic","daily_limit_usd":10}]}`)
					write = h.UpdateUserPlatformQuotas
					auditReads = 1
				} else {
					c, w = postReq(t, `{"platform":"anthropic","window":"daily"}`)
					write = h.ResetUserPlatformQuotaWindow
				}
				if tc.principal != nil {
					c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), tc.principal))
				}
				write(c)
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				require.Len(t, cache.deleteCalls, map[string]int{"update": len(service.AllowedQuotaPlatforms), "reset": 1}[op])
				require.Equal(t, 1, len(repo.upsertCalls)+len(repo.resetCalls))
				var result struct {
					Data json.RawMessage `json:"data"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
				if !tc.canRead {
					require.JSONEq(t, `{"id":42}`, string(result.Data))
					require.Equal(t, auditReads, repo.reads)
					return
				}
				var details struct {
					Quotas    []map[string]any `json:"platform_quotas"`
					Platforms []string         `json:"quota_platforms"`
				}
				require.NoError(t, json.Unmarshal(result.Data, &details))
				require.Len(t, details.Quotas, 1)
				require.Equal(t, "anthropic", details.Quotas[0]["platform"])
				require.Contains(t, details.Quotas[0], "daily_usage_usd")
				require.Contains(t, details.Platforms, "anthropic")
				require.Equal(t, auditReads+1, repo.reads)
			})
		}
	}
}

type scopedExtendRepo struct {
	service.UserSubscriptionRepository
	writes int
}

func (r *scopedExtendRepo) GetByID(context.Context, int64) (*service.UserSubscription, error) {
	return &service.UserSubscription{ID: 1, UserID: 2, GroupID: 3, ExpiresAt: time.Now().Add(time.Hour), DailyUsageUSD: 7}, nil
}
func (r *scopedExtendRepo) ExtendExpiry(context.Context, int64, time.Time) error {
	r.writes++
	return nil
}

func TestScopedSubscriptionExtendReplayBindsAuthorization(t *testing.T) {
	previous := service.DefaultIdempotencyCoordinator()
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previous) })
	cfg := service.DefaultIdempotencyConfig()
	cfg.ObserveOnly = false
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(newMemoryIdempotencyRepoStub(), cfg))
	repo := &scopedExtendRepo{}
	svc := service.NewSubscriptionService(nil, repo, nil, nil, nil)
	t.Cleanup(svc.Stop)
	h := NewSubscriptionHandler(svc)
	policy := adminaccess.Policy{GlobalPermissions: []string{"subscriptions.extend"}}
	key := &adminaccess.Principal{KeyID: "first", Policy: policy}
	var principal *adminaccess.Principal
	router := gin.New()
	router.POST("/subscriptions/:id/extend", func(c *gin.Context) {
		if principal != nil {
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), principal))
		}
		h.Extend(c)
	})
	for _, tc := range []struct {
		name   string
		actor  *adminaccess.Principal
		status int
		replay bool
	}{
		{"first write", key, http.StatusOK, false},
		{"same authorization", key, http.StatusOK, true},
		{"other key", &adminaccess.Principal{KeyID: "second", Policy: policy}, http.StatusConflict, false},
		{"changed policy", &adminaccess.Principal{KeyID: "first", Policy: adminaccess.Policy{GlobalPermissions: []string{"subscriptions.extend", "subscriptions.read"}}}, http.StatusConflict, false},
		{"ordinary admin", nil, http.StatusConflict, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			principal = tc.actor
			req := httptest.NewRequest(http.MethodPost, "/subscriptions/1/extend", strings.NewReader(`{"days":1}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "scoped-extend")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code, w.Body.String())
			require.Equal(t, tc.replay, w.Header().Get("X-Idempotency-Replayed") == "true")
			if tc.status == http.StatusOK {
				var result struct {
					Data json.RawMessage `json:"data"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
				require.JSONEq(t, `{"id":1}`, string(result.Data))
			}
			require.NotContains(t, w.Body.String(), "daily_usage_usd")
			require.Equal(t, 1, repo.writes)
		})
	}
}
