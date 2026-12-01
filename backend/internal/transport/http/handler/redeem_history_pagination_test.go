package handler

import (
	"context"
	"encoding/json"
	"math"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type historyCapture struct {
	service.RedeemCodeRepository
	userID int64
	limit  int
	params pagination.PaginationParams
	calls  int
}

func (r *historyCapture) ListByUser(_ context.Context, id int64, limit int) ([]service.RedeemCode, error) {
	r.calls++
	r.userID = id
	r.limit = limit
	return []service.RedeemCode{}, nil
}
func (r *historyCapture) ListByUserPaginated(_ context.Context, id int64, p pagination.PaginationParams, _ string) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	r.calls++
	r.userID = id
	r.params = p
	return []service.RedeemCode{}, &pagination.PaginationResult{Total: 30}, nil
}
func TestRedeemHistoryHTTPContract(t *testing.T) {
	repo := &historyCapture{}
	h := NewRedeemHandler(service.NewRedeemService(repo, nil, nil, nil, nil, nil, nil, nil))
	router := gin.New()
	router.GET("/redeem/history", func(c *gin.Context) {
		if c.GetHeader("test-auth") == "user" {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		}
		h.GetHistory(c)
	})
	get := func(query string, auth bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/redeem/history"+query, nil)
		if auth {
			req.Header.Set("test-auth", "user")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	require.Equal(t, 401, get("?page=1", false).Code)
	require.Zero(t, repo.calls)
	rec := get("", true)
	require.Equal(t, 200, rec.Code)
	var old struct{ Data []json.RawMessage }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &old))
	require.NotNil(t, old.Data)
	require.Equal(t, 25, repo.limit)
	for _, q := range []string{"?page=1", "?page_size=20", "?page=2&page_size=20&user_id=88"} {
		rec = get(q, true)
		require.Equal(t, 200, rec.Code)
		require.EqualValues(t, 42, repo.userID)
		require.Equal(t, 20, repo.params.PageSize)
		require.Contains(t, rec.Body.String(), `"total":30`)
	}
	lastSafePage := math.MaxInt/100 + 1
	for _, tc := range []struct {
		query             string
		page, size, pages int
	}{
		{"?page_size=101", 1, 100, 1},
		{"?page=3&page_size=20", 3, 20, 2},
		{"?page=" + strconv.Itoa(lastSafePage) + "&page_size=101", lastSafePage, 100, 1},
	} {
		rec := get(tc.query, true)
		require.Equal(t, 200, rec.Code, tc.query)
		var reply struct {
			Data struct {
				Items              []json.RawMessage
				Page, Total, Pages int
				PageSize           int `json:"page_size"`
			}
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &reply))
		require.NotNil(t, reply.Data.Items)
		require.Empty(t, reply.Data.Items)
		require.Equal(t, 30, reply.Data.Total)
		require.Equal(t, tc.page, reply.Data.Page)
		require.Equal(t, tc.size, reply.Data.PageSize)
		require.Equal(t, tc.pages, reply.Data.Pages)
		require.Equal(t, tc.size, repo.params.PageSize)
	}
	calls := repo.calls
	for _, q := range []string{"?page=", "?page_size=", "?page=-1", "?page_size=0", "?page=one", "?page=%zz", "?page=1&page=2", "?page=9223372036854775808", "?page_size=9223372036854775808", "?page=" + strconv.Itoa(lastSafePage+1) + "&page_size=101"} {
		require.Equal(t, 400, get(q, true).Code, q)
	}
	require.Equal(t, calls, repo.calls)
}
