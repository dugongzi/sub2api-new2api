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
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

type geminiBindingRepo struct {
	service.GeminiCachedContentRepository
	records []*service.GeminiCachedContent
}

func (r *geminiBindingRepo) GetForOwner(_ context.Context, key int64, id string) (*service.GeminiCachedContent, error) {
	for _, record := range r.records {
		if record.APIKeyID == key && record.PublicID == id {
			return record, nil
		}
	}
	return nil, service.ErrGeminiCachedContentNotFound
}

func (r *geminiBindingRepo) ListForOwner(_ context.Context, key, group int64, now time.Time, before int64, limit int) ([]*service.GeminiCachedContent, error) {
	var result []*service.GeminiCachedContent
	for _, record := range r.records {
		if record.APIKeyID == key && record.GroupID == group && record.ExpireTime.After(now) && (before == 0 || record.ID < before) {
			result = append(result, record)
			if len(result) == limit {
				break
			}
		}
	}
	return result, nil
}

func TestGeminiCachedContentResolveBinding(t *testing.T) {
	record := &service.GeminiCachedContent{
		ID: 9, APIKeyID: 4, GroupID: 3, AccountID: 17, Model: "alias", PublicID: "abc",
		ExpireTime: time.Now().Add(time.Hour), UpstreamName: "projects/p/locations/eu/cachedContents/upstream",
	}
	repo := &geminiBindingRepo{records: []*service.GeminiCachedContent{record}}
	h := &GatewayHandler{geminiCachedContentService: service.NewGeminiCachedContentService(repo, nil, nil)}
	const ordinary = `{"cachedContent":"cachedContents/abc"}`
	const count = `{"generateContentRequest":{"cachedContent":"cachedContents/abc","model":"alias"}}`
	for _, tc := range []struct {
		name, body, model string
		key, group        int64
		status            int
	}{
		{"generate", ordinary, "alias", 4, 3, 200},
		{"count", count, "alias", 4, 3, 200},
		{"different key", ordinary, "alias", 5, 3, 403},
		{"different group", ordinary, "alias", 4, 5, 403},
		{"wrong model", ordinary, "other", 4, 3, 400},
		{"conflict", `{"cachedContent":"abc","generateContentRequest":{"cachedContent":"def"}}`, "alias", 4, 3, 400},
		{"expired", ordinary, "alias", 4, 3, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "expired" {
				record.ExpireTime = time.Now().Add(-time.Hour)
			}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/alias:generateContent", nil)
			key := &service.APIKey{ID: tc.key, GroupID: &tc.group, Group: &service.Group{Platform: service.PlatformGemini}}
			got, body, ok := h.resolveGeminiCachedContentBinding(c, zap.NewNop(), key, tc.model, []byte(tc.body))
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, tc.status == http.StatusOK, ok)
			if !ok {
				require.Nil(t, got)
				require.Nil(t, body)
				return
			}
			require.Equal(t, record.AccountID, got.AccountID)
			path := "cachedContent"
			if tc.body == count {
				path = "generateContentRequest.cachedContent"
				require.Equal(t, "alias", gjson.GetBytes(body, "generateContentRequest.model").String())
			}
			require.Equal(t, record.UpstreamName, gjson.GetBytes(body, path).String())
		})
	}
}

func TestGeminiCachedContentListPagination(t *testing.T) {
	future := time.Now().Add(time.Hour)
	repo := &geminiBindingRepo{records: []*service.GeminiCachedContent{
		{ID: 6, APIKeyID: 8, GroupID: 3, PublicID: "foreign", ExpireTime: future},
		{ID: 5, APIKeyID: 4, GroupID: 9, PublicID: "othergroup", ExpireTime: future},
		{ID: 4, APIKeyID: 4, GroupID: 3, PublicID: "expired", ExpireTime: time.Now().Add(-time.Hour)},
		{ID: 3, APIKeyID: 4, GroupID: 3, PublicID: "first", ExpireTime: future, UpstreamName: "cachedContents/private"},
		{ID: 2, APIKeyID: 4, GroupID: 3, PublicID: "second", ExpireTime: future},
	}}
	h := &GatewayHandler{geminiCachedContentService: service.NewGeminiCachedContentService(repo, nil, nil)}
	list := func(token string, status int) string {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/v1beta/cachedContents?pageSize=1&pageToken="+token, nil)
		group := &service.Group{ID: 3, Platform: service.PlatformGemini}
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 4, GroupID: &group.ID, Group: group})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 5})
		h.GeminiCachedContentsList(c)
		require.Equal(t, status, w.Code, w.Body.String())
		return w.Body.String()
	}
	first := list("", http.StatusOK)
	require.NotContains(t, first, "private")
	require.Equal(t, "cachedContents/first", gjson.Get(first, "cachedContents.0.name").String())
	require.Len(t, gjson.Get(first, "cachedContents").Array(), 1)
	token := gjson.Get(first, "nextPageToken").String()
	require.NotEmpty(t, token)
	second := list(token, http.StatusOK)
	require.Equal(t, "cachedContents/second", gjson.Get(second, "cachedContents.0.name").String())
	require.False(t, gjson.Get(second, "nextPageToken").Exists())
	list("invalid!", http.StatusBadRequest)
}
