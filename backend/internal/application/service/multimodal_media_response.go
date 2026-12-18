package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func (s *OpenAIGatewayService) handleMultimodalMediaErrorResponse(
	ctx context.Context,
	resp *http.Response,
	c *gin.Context,
	account *Account,
	requestIDHeader string,
	requestedModel string,
) (*OpenAIForwardResult, error) {
	body := s.readUpstreamErrorBody(resp)
	s.handleOpenAIAccountUpstreamError(ctx, account, resp.StatusCode, resp.Header, body, requestedModel)
	upstreamMsg := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(body)))
	if upstreamMsg == "" {
		upstreamMsg = fmt.Sprintf("multimodal upstream returned status %d", resp.StatusCode)
	}

	upstreamDetail := ""
	if s.cfg != nil && s.cfg.Gateway.LogUpstreamErrorBody {
		maxBytes := s.cfg.Gateway.LogUpstreamErrorBodyMaxBytes
		if maxBytes <= 0 {
			maxBytes = 2048
		}
		upstreamDetail = truncateString(string(body), maxBytes)
	}
	setOpsUpstreamError(c, resp.StatusCode, upstreamMsg, upstreamDetail)

	if status, errType, errMsg, matched := applyErrorPassthroughRule(
		c,
		account.Platform,
		resp.StatusCode,
		body,
		http.StatusBadGateway,
		"upstream_error",
		"Upstream request failed",
	); matched {
		MarkResponseCommitted(c)
		writeMultimodalMediaErrorResponse(c, status, errType, errMsg)
		return nil, fmt.Errorf("upstream error: %d (passthrough rule matched) message=%s", resp.StatusCode, upstreamMsg)
	}

	if !account.ShouldHandleErrorCode(resp.StatusCode) {
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: resp.StatusCode,
			UpstreamRequestID:  requestIDHeader,
			Kind:               "http_error",
			Message:            upstreamMsg,
			Detail:             upstreamDetail,
		})
		MarkResponseCommitted(c)
		writeMultimodalMediaErrorResponse(c, http.StatusInternalServerError, "upstream_error", "Upstream gateway error")
		return nil, fmt.Errorf("upstream error: %d (not in custom error codes) message=%s", resp.StatusCode, upstreamMsg)
	}

	kind := "http_error"
	if s.shouldFailoverOpenAIUpstreamResponse(resp.StatusCode, upstreamMsg, body) {
		kind = "failover"
	}
	appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
		Platform:           account.Platform,
		AccountID:          account.ID,
		AccountName:        account.Name,
		UpstreamStatusCode: resp.StatusCode,
		UpstreamRequestID:  requestIDHeader,
		Kind:               kind,
		Message:            upstreamMsg,
		Detail:             upstreamDetail,
	})
	if kind == "failover" {
		return nil, &UpstreamFailoverError{
			StatusCode:             resp.StatusCode,
			ResponseBody:           body,
			ResponseHeaders:        resp.Header.Clone(),
			RetryableOnSameAccount: account.IsPoolMode() && account.IsPoolModeRetryableStatus(resp.StatusCode),
		}
	}

	MarkResponseCommitted(c)
	writeMultimodalMediaErrorResponse(c, resp.StatusCode, multimodalMediaErrorType(resp.StatusCode), upstreamMsg)
	return nil, fmt.Errorf("upstream error: %d %s", resp.StatusCode, upstreamMsg)
}

func multimodalMediaErrorType(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "invalid_request_error"
	case http.StatusNotFound:
		return "not_found_error"
	case http.StatusTooManyRequests:
		return "rate_limit_error"
	default:
		return "upstream_error"
	}
}

func writeMultimodalMediaErrorResponse(c *gin.Context, statusCode int, errType, message string) {
	if OpenAIImagesJSONKeepalivePresent(c) {
		writeOpenAIImagesUpstreamErrorResponse(c, &OpenAIImagesUpstreamError{StatusCode: statusCode, ErrorType: errType, Message: message})
		return
	}
	if c == nil || c.Writer == nil || c.Writer.Written() {
		return
	}
	c.JSON(statusCode, gin.H{
		"error": gin.H{
			"type":    strings.TrimSpace(errType),
			"message": strings.TrimSpace(message),
		},
	})
}

func writeMultimodalMediaResponse(
	c *gin.Context,
	statusCode int,
	contentType string,
	body []byte,
	upstreamHeader http.Header,
	filter *responseheaders.CompiledHeaderFilter,
) {
	if c == nil {
		return
	}
	writeOpenAIPassthroughResponseHeaders(c.Writer.Header(), upstreamHeader, filter)
	contentType = strings.TrimSpace(contentType)
	if contentType == "" {
		contentType = "application/json"
	}
	// Gin's Data renderer preserves an existing Content-Type, including the
	// upstream SSE value copied above. Explicitly replace it after aggregation.
	c.Header("Content-Type", contentType)
	// 聚合后长度已变化，上游 Content-Length 必须丢弃。
	c.Writer.Header().Del("Content-Length")
	c.Data(statusCode, contentType, body)
}

func writeMultimodalMediaContentResponse(c *gin.Context, resp *http.Response) error {
	if c == nil || resp == nil || resp.Body == nil {
		return fmt.Errorf("multimodal media content response is incomplete")
	}
	for _, name := range []string{
		"Content-Type",
		"Content-Length",
		"Content-Range",
		"Accept-Ranges",
		"Content-Disposition",
	} {
		if value := strings.TrimSpace(resp.Header.Get(name)); value != "" {
			c.Header(name, value)
		}
	}
	if strings.TrimSpace(c.Writer.Header().Get("Content-Length")) == "" && resp.ContentLength >= 0 {
		c.Header("Content-Length", strconv.FormatInt(resp.ContentLength, 10))
	}
	if strings.TrimSpace(c.Writer.Header().Get("Content-Type")) == "" {
		c.Header("Content-Type", "application/octet-stream")
	}
	c.Status(resp.StatusCode)
	MarkResponseCommitted(c)
	_, err := io.Copy(c.Writer, resp.Body)
	return err
}

// renderMultimodalVideoResponse 把上游视频任务响应整理成稳定结构，
// 避免把上游私有字段直接暴露给客户端：
//   - id / task_id 统一为同一个任务标识（上游可能只给 job_id）；
//   - 补 object=video、progress、created_at，创建阶段再补 model / seconds / size；
//   - 删除 quoted_price_usd（上游自己的报价，与本地计费无关）、重复的 job_id；
//   - 删除全零 usage（上游在任务创建阶段尚未产生真实用量）。
func renderMultimodalVideoResponse(
	endpoint MultimodalMediaEndpoint,
	requestInfo GrokMediaRequestInfo,
	requestBody []byte,
	responseBody []byte,
) []byte {
	if !gjson.ValidBytes(responseBody) {
		return responseBody
	}
	root := gjson.ParseBytes(responseBody)
	if !root.IsObject() {
		return responseBody
	}
	taskID := firstNonEmpty(
		strings.TrimSpace(root.Get("id").String()),
		strings.TrimSpace(root.Get("task_id").String()),
		strings.TrimSpace(root.Get("job_id").String()),
	)
	if taskID == "" {
		return responseBody
	}

	rendered := responseBody
	setField := func(path string, value any) {
		updated, err := sjson.SetBytes(rendered, path, value)
		if err == nil {
			rendered = updated
		}
	}
	deleteField := func(path string) {
		if !gjson.GetBytes(rendered, path).Exists() {
			return
		}
		updated, err := sjson.DeleteBytes(rendered, path)
		if err == nil {
			rendered = updated
		}
	}

	setField("id", taskID)
	setField("task_id", taskID)
	setField("object", "video")
	if !root.Get("created_at").Exists() {
		setField("created_at", time.Now().Unix())
	}
	if !root.Get("progress").Exists() {
		setField("progress", multimodalVideoProgressForStatus(root.Get("status").String()))
	}

	deleteField("quoted_price_usd")
	deleteField("job_id")
	if multimodalVideoUsageIsZero(root.Get("usage")) {
		deleteField("usage")
	}

	if endpoint.IsVideoGenerationRequest() {
		if !root.Get("model").Exists() && strings.TrimSpace(requestInfo.Model) != "" {
			setField("model", requestInfo.Model)
		}
		if !root.Get("seconds").Exists() {
			if seconds := multimodalVideoRequestedSeconds(requestBody); seconds > 0 {
				setField("seconds", seconds)
			}
		}
		if !root.Get("size").Exists() && strings.TrimSpace(requestInfo.Resolution) != "" {
			setField("size", requestInfo.Resolution)
		}
		return rendered
	}

	// 轮询阶段没有请求体，只能从上游响应里把等价字段改名到标准位置。
	if !root.Get("seconds").Exists() {
		if duration := root.Get("duration"); duration.Exists() && duration.Int() > 0 {
			setField("seconds", duration.Int())
		}
	}
	if !root.Get("size").Exists() {
		if size := strings.TrimSpace(root.Get("resolution").String()); size != "" {
			setField("size", size)
		}
	}
	return rendered
}

func multimodalVideoProgressForStatus(status string) int {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "done", "completed", "succeeded", "success":
		return 100
	default:
		return 0
	}
}

// multimodalVideoRequestedSeconds 只回显客户端显式请求的时长；
// duration=-1 表示按模型最长时长生成，实际值未知，因此不输出。
func multimodalVideoRequestedSeconds(requestBody []byte) int {
	if !gjson.ValidBytes(requestBody) {
		return 0
	}
	duration := gjson.GetBytes(requestBody, "duration")
	if !duration.Exists() || duration.Int() <= 0 {
		return 0
	}
	return int(duration.Int())
}

func multimodalVideoUsageIsZero(usage gjson.Result) bool {
	if !usage.Exists() || !usage.IsObject() {
		return false
	}
	zero := true
	usage.ForEach(func(_, item gjson.Result) bool {
		switch item.Type {
		case gjson.Number:
			if item.Float() != 0 {
				zero = false
				return false
			}
		case gjson.String:
			if strings.TrimSpace(item.String()) != "" {
				zero = false
				return false
			}
		case gjson.Null:
		default:
			// 嵌套结构或布尔值不参与零值判定，避免误删有效统计。
			zero = false
			return false
		}
		return true
	})
	return zero
}

// rewriteMultimodalVideoContentURLs 把上游自有的取片地址改写成本服务的代理地址，
// 避免把需要上游 API Key 的 URL 暴露给客户端。外部 CDN 地址保持原样。
func rewriteMultimodalVideoContentURLs(body []byte, requestID, proxyURL string) []byte {
	return rewriteGrokMediaVideoContentURLs(body, requestID, proxyURL)
}

func multimodalMediaContentProxyURL(c *gin.Context, requestID string) string {
	return grokMediaContentProxyURL(c, requestID)
}
