//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const liteAccountsPath = "/api/v1/admin/accounts"

func readLiteTestRow(t *testing.T, router *gin.Engine, path, etag string, status int) (map[string]any, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("If-None-Match", etag)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, rec.Body.String())
	if status != 200 {
		return nil, rec.Header().Get("ETag")
	}
	var envelope struct{ Data map[string]any }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
	if items, ok := envelope.Data["items"].([]any); ok {
		require.Len(t, items, 1)
		return items[0].(map[string]any), rec.Header().Get("ETag")
	}
	return envelope.Data, rec.Header().Get("ETag")
}

func TestAccountsLiteProjectionAndETag(t *testing.T) {
	router, svc := setupAccountListRouter()
	a := &svc.accounts[0]
	a.GroupIDs = []int64{4}
	a.Groups = []*service.Group{{ID: 4, Name: "group"}}
	a.AccountGroups = []service.AccountGroup{{GroupID: 4, AccountID: a.ID}}
	a.Proxy = &service.Proxy{ID: 9, Name: "test-proxy"}
	svc.getAccountResult = a
	handler := &AccountHandler{adminService: svc}
	router.GET(liteAccountsPath+"/:id", handler.GetByID)
	row, etag := readLiteTestRow(t, router, liteAccountsPath+"?lite=1", "", 200)
	require.NotEmpty(t, etag)
	require.NotContains(t, row, "groups")
	require.NotContains(t, row, "account_groups")
	require.Equal(t, []any{float64(4)}, row["group_ids"])
	require.Contains(t, row, "current_concurrency")
	require.Equal(t, "test-proxy", row["proxy"].(map[string]any)["name"])
	compact, compactETag := readLiteTestRow(t, router, liteAccountsPath+"?lite=1&projection=compact", etag, 200)
	require.NotEqual(t, etag, compactETag)
	require.NotContains(t, compact, "proxy")
	a.Groups[0].Name = "renamed"
	readLiteTestRow(t, router, liteAccountsPath+"?lite=1", etag, 304)
	for _, path := range []string{liteAccountsPath, liteAccountsPath + "/1"} {
		detail, _ := readLiteTestRow(t, router, path, etag, 200)
		require.Contains(t, detail, "groups")
		require.Contains(t, detail, "account_groups")
	}
	a.GroupIDs = []int64{8}
	_, changed := readLiteTestRow(t, router, liteAccountsPath+"?lite=1", etag, 200)
	require.NotEqual(t, etag, changed)
}

func TestAccountsLiteSimpleModeGroupIDs(t *testing.T) {
	svc := newStubAdminService()
	a := &svc.accounts[0]
	a.GroupIDs = []int64{1, 2, 3, 4}
	a.Groups = []*service.Group{{ID: 2, Platform: service.PlatformComposite}}
	a.AccountGroups = []service.AccountGroup{{GroupID: 4, Group: &service.Group{ID: 4, Platform: service.PlatformComposite}}}
	h := &AccountHandler{adminService: svc}
	h.SetSimpleMode(true)
	r := gin.New()
	r.GET(liteAccountsPath, h.List)
	row, _ := readLiteTestRow(t, r, liteAccountsPath+"?lite=1", "", 200)
	require.Equal(t, []any{float64(1), float64(3)}, row["group_ids"])
	compact, _ := readLiteTestRow(t, r, liteAccountsPath+"?lite=1&projection=compact", "", 200)
	require.Equal(t, []any{float64(1), float64(3)}, compact["group_ids"])
	require.NotContains(t, compact, "credentials")
	require.NotContains(t, compact, "extra")
	require.Equal(t, []int64{1, 2, 3, 4}, a.GroupIDs)
}

type liteScopedAccounts struct {
	*scopedStatisticsAccounts
	service.ScopedAdminAccounts
}

func (s *liteScopedAccounts) ScopedAdminList(context.Context, pagination.PaginationParams, string, string, string, string, int64) ([]service.Account, int64, error) {
	return []service.Account{*s.accounts[1], *s.accounts[2]}, 1, nil
}

func TestAccountsLiteScopedWhitelist(t *testing.T) {
	a := &service.Account{ID: 1, Platform: "openai", Type: "oauth", GroupIDs: []int64{1, 2}, Credentials: map[string]any{"model_mapping": map[string]string{"model": "alias"}, "email": "fixture", "api_key": "fixture"}, Extra: map[string]any{"email": "fixture", "codex_7d_used_percent": 12, "private": "fixture"}}
	svc := &liteScopedAccounts{scopedStatisticsAccounts: &scopedStatisticsAccounts{accounts: map[int64]*service.Account{1: a, 2: {ID: 2, Platform: "openai", Type: "oauth", GroupIDs: []int64{2}}}}}
	h := &AccountHandler{adminService: svc}
	for _, permission := range []string{"accounts.read", "accounts.identity.read", "accounts.usage.read"} {
		t.Run(permission, func(t *testing.T) {
			p := statisticsPolicy("accounts.read")
			if permission != "accounts.read" {
				p.Rules[0].Permissions = append(p.Rules[0].Permissions, permission)
			}
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{Policy: p}))
			})
			r.Use(h.ScopedAdminKeyAccounts)
			r.GET(liteAccountsPath, h.List)
			r.GET(liteAccountsPath+"/:id", h.GetByID)
			for _, path := range []string{liteAccountsPath + "?lite=1", liteAccountsPath + "/1"} {
				row, _ := readLiteTestRow(t, r, path, "", 200)
				require.Equal(t, []any{float64(1)}, row["group_ids"])
				keys := []string{"id", "name", "notes", "platform", "type", "status", "schedulable", "concurrency", "priority", "group_ids", "expires_at", "rate_limit_reset_at", "overload_until", "temp_unschedulable_until", "credentials"}
				creds := map[string]any{"model_mapping": map[string]any{"model": "alias"}}
				switch permission {
				case "accounts.identity.read":
					keys = append(keys, "created_at", "extra")
					creds["email"] = "fixture"
					require.Equal(t, map[string]any{"email": "fixture"}, row["extra"])
				case "accounts.usage.read":
					keys = append(keys, "extra")
					require.Equal(t, map[string]any{"codex_7d_used_percent": float64(12)}, row["extra"])
				}
				require.Equal(t, creds, row["credentials"])
				require.Len(t, row, len(keys))
				for _, key := range keys {
					require.Contains(t, row, key)
				}
			}
			compact, _ := readLiteTestRow(t, r, liteAccountsPath+"?lite=1&projection=compact", "", 200)
			require.Equal(t, []any{float64(1)}, compact["group_ids"])
			for _, field := range []string{"credentials", "extra", "notes", "parent_account_id", "error_message"} {
				require.NotContains(t, compact, field)
			}
			readLiteTestRow(t, r, liteAccountsPath+"/2", "", 404)
		})
	}
}
