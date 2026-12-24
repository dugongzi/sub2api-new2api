package handler

import (
	"math"
	"net/url"
	"strconv"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/dto"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"

	"github.com/gin-gonic/gin"
)

// RedeemHandler handles redeem code-related requests
type RedeemHandler struct {
	redeemService *service.RedeemService
}

// NewRedeemHandler creates a new RedeemHandler
func NewRedeemHandler(redeemService *service.RedeemService) *RedeemHandler {
	return &RedeemHandler{
		redeemService: redeemService,
	}
}

// RedeemRequest represents the redeem code request payload
type RedeemRequest struct {
	SkipInflation bool   `json:"skip_inflation"`
	Code          string `json:"code" binding:"required"`
}

// RedeemResponse represents the redeem response
type RedeemResponse struct {
	Message        string   `json:"message"`
	Type           string   `json:"type"`
	Value          float64  `json:"value"`
	NewBalance     *float64 `json:"new_balance,omitempty"`
	NewConcurrency *int     `json:"new_concurrency,omitempty"`
}

// Redeem handles redeeming a code
// POST /api/v1/redeem
func (h *RedeemHandler) Redeem(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	var req RedeemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	result, err := h.redeemService.Redeem(service.WithRechargeOptions(c.Request.Context(), false, req.SkipInflation), subject.UserID, req.Code)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, dto.RedeemCodeFromService(result).Localized(c.GetHeader("Accept-Language")))
}

// GetHistory returns the user's redemption history
// GET /api/v1/redeem/history
func (h *RedeemHandler) GetHistory(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		response.BadRequest(c, "Invalid history query")
		return
	}
	if query.Has("page") || query.Has("page_size") {
		params := pagination.PaginationParams{Page: 1, PageSize: 20}
		for _, field := range []struct {
			name string
			dest *int
		}{{"page", &params.Page}, {"page_size", &params.PageSize}} {
			if values, ok := query[field.name]; ok {
				n, err := strconv.Atoi(values[0])
				if len(values) != 1 || err != nil || n < 1 {
					response.BadRequest(c, "Invalid "+field.name)
					return
				}
				*field.dest = n
			}
		}
		params.PageSize = min(params.PageSize, 100)
		if params.Page-1 > math.MaxInt/params.PageSize {
			response.BadRequest(c, "Pagination out of range")
			return
		}
		codes, result, err := h.redeemService.GetUserHistoryPaginated(c.Request.Context(), subject.UserID, params)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Paginated(c, redeemHistoryDTOs(codes, c.GetHeader("Accept-Language")), result.Total, params.Page, params.PageSize)
		return
	}
	// Default limit is 25
	limit := 25

	codes, err := h.redeemService.GetUserHistory(c.Request.Context(), subject.UserID, limit)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, redeemHistoryDTOs(codes, c.GetHeader("Accept-Language")))
}

func redeemHistoryDTOs(codes []service.RedeemCode, language string) []dto.RedeemCode {
	out := make([]dto.RedeemCode, 0, len(codes))
	for i := range codes {
		out = append(out, *dto.RedeemCodeFromService(&codes[i]).Localized(language))
	}
	return out
}
