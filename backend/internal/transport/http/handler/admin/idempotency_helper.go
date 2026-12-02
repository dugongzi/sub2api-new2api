package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/response"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"

	"github.com/gin-gonic/gin"
)

type idempotencyStoreUnavailableMode int

const (
	idempotencyStoreUnavailableFailClose idempotencyStoreUnavailableMode = iota
	idempotencyStoreUnavailableFailOpen
)

func executeAdminIdempotent(
	c *gin.Context,
	scope string,
	payload any,
	ttl time.Duration,
	execute func(context.Context) (any, error),
) (*service.IdempotencyExecuteResult, error) {
	return executeAdminIdempotentWithTimeout(c, scope, payload, ttl, 0, execute)
}

func executeAdminIdempotentWithTimeout(
	c *gin.Context,
	scope string,
	payload any,
	ttl time.Duration,
	executionTimeout time.Duration,
	execute func(context.Context) (any, error),
) (*service.IdempotencyExecuteResult, error) {
	coordinator := service.DefaultIdempotencyCoordinator()
	if coordinator == nil {
		ctx := c.Request.Context()
		if executionTimeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), executionTimeout)
			defer cancel()
		}
		data, err := execute(ctx)
		if err != nil {
			return nil, err
		}
		return &service.IdempotencyExecuteResult{Data: data}, nil
	}

	return coordinator.Execute(c.Request.Context(), service.IdempotencyExecuteOptions{
		Scope:            scope,
		ActorScope:       adminActorScope(c),
		Method:           c.Request.Method,
		Route:            c.FullPath(),
		IdempotencyKey:   c.GetHeader("Idempotency-Key"),
		Payload:          payload,
		RequireKey:       true,
		TTL:              ttl,
		ExecutionTimeout: executionTimeout,
	}, execute)
}

func adminActorScope(c *gin.Context) string {
	if principal := adminaccess.FromContext(c.Request.Context()); principal != nil {
		// Bind cached writes to the key and its permissions at the time of the write.
		policy, _ := json.Marshal(principal.Policy)
		digest := sha256.Sum256(policy)
		return "admin-key:" + principal.KeyID + ":" + hex.EncodeToString(digest[:])
	}
	actorScope := "admin:0"
	if subject, ok := middleware2.GetAuthSubjectFromContext(c); ok {
		actorScope = "admin:" + strconv.FormatInt(subject.UserID, 10)
	}
	return actorScope
}

func executeAdminIdempotentJSON(
	c *gin.Context,
	scope string,
	payload any,
	ttl time.Duration,
	execute func(context.Context) (any, error),
) {
	executeAdminIdempotentJSONWithMode(c, scope, payload, ttl, idempotencyStoreUnavailableFailClose, execute)
}

func executeAdminIdempotentJSONWithTimeout(
	c *gin.Context,
	scope string,
	payload any,
	ttl, executionTimeout time.Duration,
	execute func(context.Context) (any, error),
) {
	executeAdminIdempotentJSONWithModeAndProjection(c, scope, payload, ttl, executionTimeout, idempotencyStoreUnavailableFailClose, execute, nil)
}

func executeAdminIdempotentJSONFailOpenOnStoreUnavailable(
	c *gin.Context,
	scope string,
	payload any,
	ttl time.Duration,
	execute func(context.Context) (any, error),
) {
	executeAdminIdempotentJSONWithMode(c, scope, payload, ttl, idempotencyStoreUnavailableFailOpen, execute)
}

func executeAdminIdempotentJSONWithMode(
	c *gin.Context,
	scope string,
	payload any,
	ttl time.Duration,
	mode idempotencyStoreUnavailableMode,
	execute func(context.Context) (any, error),
) {
	executeAdminIdempotentJSONWithModeAndProjection(c, scope, payload, ttl, 0, mode, execute, nil)
}

// executeAdminIdempotentJSONWithProjection 在写出响应前对结果应用投影函数。
// 投影同时作用于「首次执行」与「命中幂等缓存重放」两条路径，避免受限密钥
// 从缓存读到未经裁剪的完整 DTO（对应 W 的 executeAdminIdempotentJSONWithProjection）。
func executeAdminIdempotentJSONWithProjection(
	c *gin.Context,
	scope string,
	payload any,
	ttl time.Duration,
	execute func(context.Context) (any, error),
	present func(any) any,
) {
	executeAdminIdempotentJSONWithModeAndProjection(c, scope, payload, ttl, 0, idempotencyStoreUnavailableFailClose, execute, present)
}

func executeAdminIdempotentJSONWithModeAndProjection(
	c *gin.Context,
	scope string,
	payload any,
	ttl, executionTimeout time.Duration,
	mode idempotencyStoreUnavailableMode,
	execute func(context.Context) (any, error),
	present func(any) any,
) {
	if present == nil {
		present = func(data any) any { return data }
	}
	result, err := executeAdminIdempotentWithTimeout(c, scope, payload, ttl, executionTimeout, execute)
	if err != nil {
		if infraerrors.Code(err) == infraerrors.Code(service.ErrIdempotencyStoreUnavail) {
			strategy := "fail_close"
			if mode == idempotencyStoreUnavailableFailOpen {
				strategy = "fail_open"
			}
			service.RecordIdempotencyStoreUnavailable(c.FullPath(), scope, "handler_"+strategy)
			logger.LegacyPrintf("handler.idempotency", "[Idempotency] store unavailable: method=%s route=%s scope=%s strategy=%s", c.Request.Method, c.FullPath(), scope, strategy)
			if mode == idempotencyStoreUnavailableFailOpen {
				data, fallbackErr := execute(c.Request.Context())
				if fallbackErr != nil {
					response.ErrorFrom(c, fallbackErr)
					return
				}
				c.Header("X-Idempotency-Degraded", "store-unavailable")
				response.Success(c, present(data))
				return
			}
		}
		if retryAfter := service.RetryAfterSecondsFromError(err); retryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
		}
		response.ErrorFrom(c, err)
		return
	}
	if result != nil && result.Replayed {
		c.Header("X-Idempotency-Replayed", "true")
	}
	var data any
	if result != nil {
		data = result.Data
	}
	response.Success(c, present(data))
}
