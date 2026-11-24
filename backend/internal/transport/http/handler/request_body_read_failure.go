package handler

import (
	"net/http"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/httputil"
	"go.uber.org/zap"
)

func requestBodyReadFailure(log *zap.Logger, req *http.Request, err error) (int, string) {
	failure := httputil.DescribeRequestBodyReadFailure(req, err)
	if failure.Kind == httputil.RequestBodyReadErrorMaxBytes {
		return failure.Status, buildBodyTooLargeMessage(failure.MaxBytesLimit)
	}
	logRequestBodyReadFailure(log, failure)
	return failure.Status, failure.Message
}

func logRequestBodyReadFailure(reqLog *zap.Logger, failure httputil.RequestBodyReadFailure) {
	if reqLog != nil {
		reqLog.Warn("read request body failed", failure.LogFields()...)
	}
}
