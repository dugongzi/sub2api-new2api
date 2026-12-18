package routes

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	pkghttputil "github.com/DR-lin-eng/sub2api-no2api/internal/shared/httputil"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openaivideo"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// RegisterGatewayRoutes 注册 API 网关路由（Claude/OpenAI/Gemini 兼容）
func RegisterGatewayRoutes(
	r *gin.Engine,
	h *handler.Handlers,
	apiKeyAuth middleware.APIKeyAuthMiddleware,
	apiKeyService *service.APIKeyService,
	subscriptionService *service.SubscriptionService,
	opsService *service.OpsService,
	settingService *service.SettingService,
	compositeResolver *service.CompositeRouteResolver,
	cfg *config.Config,
	publicResourceMiddleware ...gin.HandlerFunc,
) {
	bodyLimit := middleware.RequestBodyLimit(cfg.Gateway.MaxBodySize)
	textBodyLimit := middleware.RequestBodyLimit(cfg.Gateway.TextMaxBodySize)
	clientRequestID := middleware.ClientRequestID()
	opsErrorLogger := handler.OpsErrorLoggerMiddleware(opsService)
	endpointNorm := handler.InboundEndpointMiddleware()
	compositeTarget := compositeTargetPlatformMiddleware(compositeResolver, h.OpenAIGateway.IsVideoReadBridgeEnabledForAPIKey)
	compositeGeminiTarget := compositeGeminiTargetPlatformMiddleware(compositeResolver)
	gatewayModelValidation := middleware.GatewayModelValidation()
	groupModelAllowlist := middleware.GroupModelAllowlist()
	// Composite video reads have no model for routing. Let authenticated owner
	// metadata choose their existing task before generic balance admission.
	apiKeyAuth = middleware.WithMultimodalVideoOwnerResolver(apiKeyAuth, h.OpenAIGateway.ResolveMultimodalVideoTaskOwner)

	// 未分组 Key 拦截中间件（按协议格式区分错误响应）
	requireGroupAnthropic := middleware.RequireGroupAssignment(settingService, middleware.AnthropicErrorWriter)
	requireGroupGoogle := middleware.RequireGroupAssignment(settingService, middleware.GoogleErrorWriter)

	r.GET("/v1/api-key-groups", gin.HandlerFunc(apiKeyAuth), h.APIKey.GetAuthenticatedAPIKeyGroups)
	r.GET("/v1/announcements", gin.HandlerFunc(apiKeyAuth), h.Announcement.ListForAuthenticatedAPIKey)

	// W gateway.go:82-91. Multi-binding catalogues stay scoped to eligible bindings.
	modelsHandler := func(c *gin.Context) {
		if c.Query("format") == "codex" || c.Query("client_version") != "" {
			key, _ := middleware.GetAPIKeyFromContext(c)
			if key == nil || len(key.GroupBindings) == 0 {
				h.CodexModels(c)
				return
			}
			bindings := service.EligibleAPIKeyGroupBindings(key)
			if len(key.GroupBindings) == 1 && len(bindings) == 1 && key.Group != nil && bindings[0].GroupID == key.Group.ID {
				h.CodexModels(c)
				return
			}
		}
		h.Gateway.Models(c)
	}
	isOpenAIOnlyEndpointGatewayPlatform := func(c *gin.Context) bool {
		return getGroupPlatform(c) == service.PlatformOpenAI
	}
	// Multimodal groups only serve media endpoints. Text endpoints must answer
	// with an explicit local 404 instead of falling through to the Anthropic
	// gateway, which has no multimodal accounts to schedule.
	isMultimodalGatewayPlatform := func(c *gin.Context) bool {
		return getGroupPlatform(c) == service.PlatformMultimodal
	}
	rejectMultimodalTextEndpoint := func(c *gin.Context, endpointName string) {
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{
			"error": gin.H{
				"type":    "not_found_error",
				"message": endpointName + " is not supported for the multimodal platform",
			},
		})
	}
	xSearchHandler := func(c *gin.Context) {
		if getGroupPlatform(c) != service.PlatformGrok {
			service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{"type": "not_found_error", "message": "X Search API is not supported for this platform"},
			})
			return
		}
		h.OpenAIGateway.XSearch(c)
	}
	countTokensHandler := func(c *gin.Context) {
		if isMultimodalGatewayPlatform(c) {
			rejectMultimodalTextEndpoint(c, "Count Tokens API")
			return
		}
		dispatchOpenAICompatibleCountTokens(c, h.OpenAIGateway.CountTokens, h.OpenAIGateway.GrokCountTokens, h.Gateway.CountTokens)
	}
	imagesHandler := func(c *gin.Context) {
		switch getGroupPlatform(c) {
		case service.PlatformOpenAI:
			h.OpenAIGateway.Images(c)
		case service.PlatformGrok:
			h.OpenAIGateway.GrokImages(c)
		case service.PlatformMultimodal:
			h.OpenAIGateway.MultimodalImages(c)
		default:
			service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"type":    "not_found_error",
					"message": "Images API is not supported for this platform",
				},
			})
		}
	}
	videoGenerationHandler := func(c *gin.Context) {
		bodyBytes, buffered := pkghttputil.BufferedRequestBody(c.Request)
		if !buffered {
			var err error
			bodyBytes, err = pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
			if err != nil {
				middleware.AbortWithRequestBodyReadFailure(c, "middleware.video_route", err)
				return
			}
		}
		if len(bodyBytes) > 0 {
			resetRequestBody(c, bodyBytes)

			// 尝试解析模型名
			modelName := gjson.GetBytes(bodyBytes, "model").String()
			if modelName != "" {
				if validateErr := h.OpenAIGateway.ValidateCustomModelVideoRequest(c.Request.Context(), modelName, bodyBytes); validateErr != nil {
					c.JSON(infraerrors.Code(validateErr), gin.H{
						"error": gin.H{
							"type":    "invalid_request_error",
							"code":    infraerrors.Reason(validateErr),
							"message": infraerrors.Message(validateErr),
						},
					})
					return
				}
				videoAPIType, configured, resolveErr := h.OpenAIGateway.ResolveCustomModelVideoAPIType(c.Request.Context(), modelName)
				if resolveErr != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"error": gin.H{"type": "api_error", "message": "Failed to resolve video model configuration"},
					})
					return
				}
				if configured {
					switch videoAPIType {
					case "grok":
						h.OpenAIGateway.GrokVideoGeneration(c)
						return
					case "agnes":
						h.OpenAIGateway.AgnesVideoGeneration(c)
						return
					case "multimodal":
						h.OpenAIGateway.MultimodalVideoGeneration(c)
						return
					}
				}
			}
		}

		// 回退到平台检查（兼容未配置 CustomModelConfig 的情况）
		platform := getGroupPlatform(c)
		if platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoGeneration(c)
			return
		}
		if platform == service.PlatformMultimodal {
			h.OpenAIGateway.MultimodalVideoGeneration(c)
			return
		}

		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{
			"error": gin.H{
				"type":    "not_found_error",
				"message": "Videos API is not supported for this platform",
			},
		})
	}
	videoStatusHandler := func(c *gin.Context) {
		if h.OpenAIGateway.DispatchCompositeMultimodalVideoLookup(c, false) {
			return
		}
		if h.OpenAIGateway.HasAgnesVideoTaskBinding(c, c.Param("request_id")) {
			h.OpenAIGateway.AgnesVideoStatus(c)
			return
		}
		// Video status requests do not carry a model, so composite groups cannot
		// be resolved by compositeTargetPlatformMiddleware. Route them through
		// the platform-specific handler and let scheduler/account selection enforce capacity.
		platform := getGroupPlatform(c)
		if platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoStatus(c)
			return
		}
		if platform == service.PlatformMultimodal {
			h.OpenAIGateway.MultimodalVideoStatus(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{
			"error": gin.H{
				"type":    "not_found_error",
				"message": "Videos API is not supported for this platform",
			},
		})
	}
	videoContentHandler := func(c *gin.Context) {
		if h.OpenAIGateway.DispatchCompositeMultimodalVideoLookup(c, true) {
			return
		}
		if h.OpenAIGateway.HasAgnesVideoTaskBinding(c, c.Param("request_id")) {
			h.OpenAIGateway.AgnesVideoContent(c)
			return
		}
		// Video content requests do not carry a model, so composite groups cannot
		// be resolved by compositeTargetPlatformMiddleware. Route them through
		// the platform-specific handler just like video status lookups.
		platform := getGroupPlatform(c)
		if platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoContent(c)
			return
		}
		if platform == service.PlatformMultimodal {
			h.OpenAIGateway.MultimodalVideoContent(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{
			"error": gin.H{
				"type":    "not_found_error",
				"message": "Videos API is not supported for this platform",
			},
		})
	}
	videoEditHandler := func(c *gin.Context) {
		if getGroupPlatform(c) == service.PlatformGrok {
			h.OpenAIGateway.GrokVideoEdit(c)
			return
		}
		if getGroupPlatform(c) == service.PlatformMultimodal {
			h.OpenAIGateway.MultimodalVideoEdit(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Videos API is not supported for this platform"}})
	}
	videoExtensionHandler := func(c *gin.Context) {
		if getGroupPlatform(c) == service.PlatformGrok {
			h.OpenAIGateway.GrokVideoExtension(c)
			return
		}
		if getGroupPlatform(c) == service.PlatformMultimodal {
			h.OpenAIGateway.MultimodalVideoExtension(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Videos API is not supported for this platform"}})
	}
	guardResponsesSubpath := func(next gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			if service.IsOpenAIResponsesInputTokensRequestPath(c) {
				if isOpenAIResponsesCompatibleGatewayPlatform(c) {
					h.OpenAIGateway.ResponsesInputTokens(c)
					return
				}
				service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{
					"error": gin.H{
						"type":    "not_found_error",
						"message": "Responses input_tokens is not supported for this platform",
					},
				})
				return
			}
			if !service.IsForwardableOpenAIResponsesRequestPath(c) {
				service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalPolicyDenied)
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{
					"error": gin.H{"type": "not_found_error", "message": "Unsupported responses subpath"},
				})
				return
			}
			next(c)
		}
	}
	// Generated image URLs are short-lived, hash-addressed public assets. The
	// upstream target is resolved from Redis and never accepted from the client.
	r.GET("/generated/:filename", append(publicResourceMiddleware, h.OpenAIGateway.GeneratedImage)...)
	// API网关（Claude API兼容）
	gateway := r.Group("/v1")
	gateway.Use(bodyLimit)
	gateway.Use(clientRequestID)
	gateway.Use(opsErrorLogger)
	gateway.Use(endpointNorm)
	gateway.Use(gin.HandlerFunc(apiKeyAuth))
	gateway.GET("/sub2api/billing", h.Gateway.KeyBillingInfo)
	gateway.POST("/files", requireGroupAnthropic, h.OpenAIGateway.UploadVideoFile)
	gateway.DELETE("/files/:file_id", requireGroupAnthropic, h.OpenAIGateway.DeleteVideoFile)
	gateway.Use(gatewayModelValidation, groupModelAllowlist)
	gateway.Use(compositeTarget)
	gateway.Use(requireGroupAnthropic)
	{
		// /v1/messages: auto-route based on group platform
		gateway.POST("/messages", func(c *gin.Context) {
			if isMultimodalGatewayPlatform(c) {
				rejectMultimodalTextEndpoint(c, "Messages API")
				return
			}
			dispatchOpenAICompatibleGateway(c, h.OpenAIGateway.Messages, h.Gateway.Messages)
		})
		// System One carries only JSON text, so it uses the text body limit.
		gateway.POST("/systemone", textBodyLimit, h.Gateway.SystemOne)
		// /v1/messages/count_tokens: OpenAI bridges upstream, Grok estimates
		// locally, and Anthropic-compatible platforms retain their existing path.
		gateway.POST("/messages/count_tokens", countTokensHandler)
		gateway.GET("/models", modelsHandler)
		gateway.GET("/models/:model", h.Gateway.Models)
		gateway.GET("/usage", h.Gateway.Usage)
		gateway.POST("/live", h.OpenAIGateway.Live)
		gateway.GET("/live/:call_id", h.OpenAIGateway.LiveSideband)
		gateway.POST("/realtime/calls", h.OpenAIGateway.Live)
		// OpenAI Responses API: auto-route based on group platform
		gateway.POST("/responses", func(c *gin.Context) {
			if isMultimodalGatewayPlatform(c) {
				rejectMultimodalTextEndpoint(c, "Responses API")
				return
			}
			dispatchOpenAICompatibleGateway(c, h.OpenAIGateway.Responses, h.Gateway.Responses)
		})
		gateway.POST("/responses/*subpath", guardResponsesSubpath(func(c *gin.Context) {
			if isMultimodalGatewayPlatform(c) {
				rejectMultimodalTextEndpoint(c, "Responses API")
				return
			}
			if isOpenAIResponsesCompatibleGatewayPlatform(c) {
				h.OpenAIGateway.Responses(c)
				return
			}
			h.Gateway.Responses(c)
		}))
		gateway.POST("/alpha/search", textBodyLimit, h.OpenAIGateway.AlphaSearch)
		gateway.POST("/x_search", textBodyLimit, xSearchHandler)
		gateway.POST("/web_search", textBodyLimit, func(c *gin.Context) {
			if getGroupPlatform(c) != service.PlatformGrok {
				service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
				c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Web Search API is not supported for this platform"}})
				return
			}
			h.OpenAIGateway.WebSearch(c)
		})
		gateway.GET("/responses", func(c *gin.Context) {
			h.OpenAIGateway.ResponsesWebSocket(c)
		})
		// OpenAI Chat Completions API: auto-route based on group platform
		gateway.POST("/chat/completions", func(c *gin.Context) {
			if isMultimodalGatewayPlatform(c) {
				rejectMultimodalTextEndpoint(c, "Chat Completions API")
				return
			}
			dispatchOpenAICompatibleGateway(c, h.OpenAIGateway.ChatCompletions, h.Gateway.ChatCompletions)
		})
		gateway.POST("/embeddings", textBodyLimit, func(c *gin.Context) {
			if !isOpenAIOnlyEndpointGatewayPlatform(c) {
				service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
				c.JSON(http.StatusNotFound, gin.H{
					"error": gin.H{
						"type":    "not_found_error",
						"message": "Embeddings API is not supported for this platform",
					},
				})
				return
			}
			h.OpenAIGateway.Embeddings(c)
		})
		gateway.POST("/decisions", func(c *gin.Context) {
			if !isOpenAIOnlyEndpointGatewayPlatform(c) {
				service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
				c.JSON(http.StatusNotFound, gin.H{
					"error": gin.H{
						"type":    "not_found_error",
						"message": "Decisions API is not supported for this platform",
					},
				})
				return
			}
			h.OpenAIGateway.Decisions(c)
		})
		gateway.POST("/images/generations", imagesHandler)
		gateway.POST("/images/edits", imagesHandler)
		gateway.POST("/images/generations/async", h.AsyncImage.Submit)
		gateway.POST("/images/edits/async", h.AsyncImage.Submit)
		gateway.GET("/images/tasks/:task_id", h.AsyncImage.Get)
		gateway.POST("/images/batches", h.BatchImage.Submit)
		gateway.GET("/images/batches", h.BatchImage.List)
		gateway.GET("/images/batches/models", h.BatchImage.Models)
		gateway.GET("/images/batches/:id", h.BatchImage.Get)
		gateway.GET("/images/batches/:id/items", h.BatchImage.Items)
		gateway.GET("/images/batches/:id/items/:custom_id/content", h.BatchImage.ItemContent)
		gateway.GET("/images/batches/:id/download", h.BatchImage.Download)
		gateway.POST("/images/batches/:id/cancel", h.BatchImage.Cancel)
		gateway.DELETE("/images/batches/:id", h.BatchImage.DeleteRecord)
		gateway.DELETE("/images/batches/:id/outputs", h.BatchImage.DeleteOutputs)
		gateway.POST("/videos/generations", videoGenerationHandler)
		gateway.POST("/videos/edits", videoEditHandler)
		gateway.POST("/videos/extensions", videoExtensionHandler)
		gateway.GET("/videos/:request_id", videoStatusHandler)
		gateway.GET("/videos/:request_id/content", videoContentHandler)
	}

	// Native Seedance Ark task API. Register the same authenticated handler on
	// the documented and common OpenAI-compatible URL prefixes.
	for _, prefix := range []string{"/api/v3", "/v3", "/v1", ""} {
		seedance := func(method, path string) {
			r.Handle(method, prefix+path, bodyLimit, clientRequestID, opsErrorLogger, endpointNorm,
				gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic,
				func(c *gin.Context) {
					switch getGroupPlatform(c) {
					case service.PlatformMultimodal:
						switch c.Request.Method {
						case http.MethodPost:
							h.OpenAIGateway.MultimodalArkVideoTaskCreate(c)
						case http.MethodDelete:
							h.OpenAIGateway.MultimodalArkVideoTaskCancel(c)
						default:
							h.OpenAIGateway.MultimodalArkVideoTaskStatus(c)
						}
					default:
						h.OpenAIGateway.SeedanceTasks(c)
					}
				})
		}
		seedance(http.MethodPost, "/contents/generations/tasks")
		seedance(http.MethodGet, "/contents/generations/tasks/:task_id")
		seedance(http.MethodDelete, "/contents/generations/tasks/:task_id")
	}

	// Gemini 原生 API 兼容层（Gemini SDK/CLI 直连）
	gemini := r.Group("/v1beta")
	gemini.Use(bodyLimit)
	gemini.Use(clientRequestID)
	gemini.Use(opsErrorLogger)
	gemini.Use(endpointNorm)
	gemini.Use(middleware.APIKeyAuthWithSubscriptionGoogle(apiKeyService, subscriptionService, cfg))
	gemini.Use(gatewayModelValidation, groupModelAllowlist)
	gemini.Use(compositeGeminiTarget)
	gemini.Use(requireGroupGoogle)
	{
		gemini.GET("/models", h.Gateway.GeminiV1BetaListModels)
		gemini.GET("/models/:model", h.Gateway.GeminiV1BetaGetModel)
		// Gin treats ":" as a param marker, but Gemini uses "{model}:{action}" in the same segment.
		gemini.POST("/models/*modelAction", h.Gateway.GeminiV1BetaModels)
		// 显式上下文缓存：网关自管资源 ID 与账号绑定，list/get 只读本地记录。
		gemini.POST("/cachedContents", h.Gateway.GeminiCachedContentsCreate)
		gemini.GET("/cachedContents", h.Gateway.GeminiCachedContentsList)
		gemini.GET("/cachedContents/:cacheID", h.Gateway.GeminiCachedContentsGet)
		gemini.PATCH("/cachedContents/:cacheID", h.Gateway.GeminiCachedContentsPatch)
		gemini.DELETE("/cachedContents/:cacheID", h.Gateway.GeminiCachedContentsDelete)
	}

	// OpenAI Responses API（不带v1前缀的别名）— auto-route based on group platform
	responsesHandler := func(c *gin.Context) {
		if isMultimodalGatewayPlatform(c) {
			rejectMultimodalTextEndpoint(c, "Responses API")
			return
		}
		dispatchOpenAICompatibleGateway(c, h.OpenAIGateway.Responses, h.Gateway.Responses)
	}
	r.POST("/responses", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, responsesHandler)
	r.POST("/responses/*subpath", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, guardResponsesSubpath(responsesHandler))
	r.POST("/alpha/search", textBodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, h.OpenAIGateway.AlphaSearch)
	r.POST("/x_search", textBodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, xSearchHandler)
	r.POST("/web_search", textBodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, func(c *gin.Context) {
		if getGroupPlatform(c) != service.PlatformGrok {
			service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Web Search API is not supported for this platform"}})
			return
		}
		h.OpenAIGateway.WebSearch(c)
	})
	r.GET("/responses", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, func(c *gin.Context) {
		h.OpenAIGateway.ResponsesWebSocket(c)
	})
	// Keep /models as a strict alias of the local /v1/models list endpoint.
	// The explicit ChatGPT Codex manifest remains under /backend-api/codex/models.
	r.GET("/models", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, requireGroupAnthropic, modelsHandler)
	r.GET("/models/:model", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, requireGroupAnthropic, h.Gateway.Models)
	r.POST("/messages/count_tokens", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, countTokensHandler)
	r.POST("/files", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), requireGroupAnthropic, h.OpenAIGateway.UploadVideoFile)
	r.DELETE("/files/:file_id", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), requireGroupAnthropic, h.OpenAIGateway.DeleteVideoFile)
	r.POST("/live", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, h.OpenAIGateway.Live)
	r.GET("/live/:call_id", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, requireGroupAnthropic, h.OpenAIGateway.LiveSideband)
	r.POST("/realtime/calls", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, h.OpenAIGateway.Live)
	codexDirect := r.Group("/backend-api/codex")
	codexDirect.Use(bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic)
	{
		codexDirect.POST("/realtime/calls", h.OpenAIGateway.Live)
		codexDirect.GET("/:call_id", h.OpenAIGateway.LiveSideband)
		codexDirect.POST("/responses", responsesHandler)
		codexDirect.POST("/responses/*subpath", guardResponsesSubpath(responsesHandler))
		codexDirect.POST("/alpha/search", textBodyLimit, h.OpenAIGateway.AlphaSearch)
		codexDirect.GET("/responses", func(c *gin.Context) {
			h.OpenAIGateway.ResponsesWebSocket(c)
		})
		codexDirect.GET("/models", h.CodexModels)
	}
	// OpenAI Chat Completions API（不带v1前缀的别名）— auto-route based on group platform
	r.POST("/chat/completions", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, func(c *gin.Context) {
		if isMultimodalGatewayPlatform(c) {
			rejectMultimodalTextEndpoint(c, "Chat Completions API")
			return
		}
		dispatchOpenAICompatibleGateway(c, h.OpenAIGateway.ChatCompletions, h.Gateway.ChatCompletions)
	})
	r.POST("/embeddings", textBodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, func(c *gin.Context) {
		if !isOpenAIOnlyEndpointGatewayPlatform(c) {
			service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"type":    "not_found_error",
					"message": "Embeddings API is not supported for this platform",
				},
			})
			return
		}
		h.OpenAIGateway.Embeddings(c)
	})
	r.POST("/decisions", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, func(c *gin.Context) {
		if !isOpenAIOnlyEndpointGatewayPlatform(c) {
			service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"type":    "not_found_error",
					"message": "Decisions API is not supported for this platform",
				},
			})
			return
		}
		h.OpenAIGateway.Decisions(c)
	})
	r.POST("/images/generations", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, imagesHandler)
	r.POST("/images/edits", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, imagesHandler)
	r.POST("/images/generations/async", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, h.AsyncImage.Submit)
	r.POST("/images/edits/async", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, h.AsyncImage.Submit)
	r.GET("/images/tasks/:task_id", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, h.AsyncImage.Get)
	r.POST("/videos/generations", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, videoGenerationHandler)
	r.POST("/videos/edits", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, videoEditHandler)
	r.POST("/videos/extensions", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, videoExtensionHandler)
	r.GET("/videos/:request_id", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, videoStatusHandler)
	r.GET("/videos/:request_id/content", bodyLimit, clientRequestID, opsErrorLogger, endpointNorm, gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, compositeTarget, requireGroupAnthropic, videoContentHandler)

	// Antigravity 模型列表
	r.GET("/antigravity/models", gin.HandlerFunc(apiKeyAuth), gatewayModelValidation, groupModelAllowlist, requireGroupAnthropic, h.Gateway.AntigravityModels)

	// Antigravity 专用路由（仅使用 antigravity 账户，不混合调度）
	antigravityV1 := r.Group("/antigravity/v1")
	antigravityV1.Use(bodyLimit)
	antigravityV1.Use(clientRequestID)
	antigravityV1.Use(opsErrorLogger)
	antigravityV1.Use(endpointNorm)
	antigravityV1.Use(middleware.ForcePlatform(service.PlatformAntigravity))
	antigravityV1.Use(gin.HandlerFunc(apiKeyAuth))
	antigravityV1.Use(gatewayModelValidation, groupModelAllowlist)
	antigravityV1.Use(requireGroupAnthropic)
	{
		antigravityV1.POST("/messages", h.Gateway.Messages)
		antigravityV1.POST("/messages/count_tokens", h.Gateway.CountTokens)
		antigravityV1.GET("/models", h.Gateway.AntigravityModels)
		antigravityV1.GET("/usage", h.Gateway.Usage)
	}

	antigravityV1Beta := r.Group("/antigravity/v1beta")
	antigravityV1Beta.Use(bodyLimit)
	antigravityV1Beta.Use(clientRequestID)
	antigravityV1Beta.Use(opsErrorLogger)
	antigravityV1Beta.Use(endpointNorm)
	antigravityV1Beta.Use(middleware.ForcePlatform(service.PlatformAntigravity))
	antigravityV1Beta.Use(middleware.APIKeyAuthWithSubscriptionGoogle(apiKeyService, subscriptionService, cfg))
	antigravityV1Beta.Use(gatewayModelValidation, groupModelAllowlist)
	antigravityV1Beta.Use(requireGroupGoogle)
	{
		antigravityV1Beta.GET("/models", h.Gateway.GeminiV1BetaListModels)
		antigravityV1Beta.GET("/models/:model", h.Gateway.GeminiV1BetaGetModel)
		antigravityV1Beta.POST("/models/*modelAction", h.Gateway.GeminiV1BetaModels)
	}

}

// getGroupPlatform extracts the group platform from the API Key stored in context.
func getGroupPlatform(c *gin.Context) string {
	apiKey, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || apiKey.Group == nil {
		return ""
	}
	if apiKey.Group.Platform == service.PlatformComposite {
		if platform, ok := service.ResolvedTargetPlatformFromContext(c.Request.Context()); ok {
			return platform
		}
	}
	return apiKey.Group.Platform
}

// isOpenAICompatibleGatewayFamilyPlatform 报告单个平台是否经 OpenAI 网关转发
// （openai、grok 与多协议 API Key 供应商，见平台清单）。
func isOpenAICompatibleGatewayFamilyPlatform(platform string) bool {
	return domain.UsesOpenAIGateway(platform)
}

// compositePoolCandidatePlatforms 返回 composite 账号池请求的候选平台集合；
// 非池请求（未写池候选）返回 false。与 service pool 语义一致：已有明确
// resolved endpoint pin（如 Gemini fallback、显式 single 决策）时按 single
// 处理——候选数据保留在 ctx 但不作为活跃池。
func compositePoolCandidatePlatforms(c *gin.Context) ([]string, bool) {
	if c == nil || c.Request == nil {
		return nil, false
	}
	if _, resolved := service.ResolvedTargetPlatformFromContext(c.Request.Context()); resolved {
		return nil, false
	}
	candidates := service.CompositeCandidatePlatformsFromContext(c.Request.Context())
	if len(candidates) == 0 {
		return nil, false
	}
	return candidates, true
}

// writeCompositeRouteAdmissionError 按实际入站 endpoint 选择错误信封：
// messages 系列（Anthropic 协议入口）沿用 {"type":"error","error":{...}}，
// 其余 OpenAI 端点沿用 {"error":{...}}，随后 Abort。
func writeCompositeRouteAdmissionError(c *gin.Context, status int, message string) {
	service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalModelConfiguration)
	envelope := gin.H{"error": gin.H{"type": "invalid_request_error", "message": message}}
	if c.Request != nil && c.Request.URL != nil && strings.Contains(c.Request.URL.Path, "/messages") {
		envelope = gin.H{"type": "error", "error": gin.H{"type": "invalid_request_error", "message": message}}
	}
	c.JSON(status, envelope)
	c.Abort()
}

// isCompositeOpenAIFamilyPool 报告账号池候选是否全部属于 OpenAI 兼容族。
// 池的 handler 家族只由族归属决定，与池大小无关。
func isCompositeOpenAIFamilyPool(candidates []string) bool {
	if len(candidates) == 0 {
		return false
	}
	for _, platform := range candidates {
		if !isOpenAICompatibleGatewayFamilyPlatform(platform) {
			return false
		}
	}
	return true
}

// isOpenAIResponsesCompatibleGatewayPlatform 报告请求是否应进入 OpenAI 兼容族
// handler。账号池请求没有单一目标平台：池候选全部属于兼容族才进入，混入其他
// 族的池返回 false 落通用网关（generic handler 按选中账号的协议能力分发，
// 不再显式拒绝），不允许按池大小或猜测选族。
func isOpenAIResponsesCompatibleGatewayPlatform(c *gin.Context) bool {
	if candidates, ok := compositePoolCandidatePlatforms(c); ok {
		return isCompositeOpenAIFamilyPool(candidates)
	}
	return isOpenAICompatibleGatewayFamilyPlatform(getGroupPlatform(c))
}

// dispatchOpenAICompatibleGateway 把文本端点（messages/responses/chat
// completions）路由进 OpenAI 兼容族：账号池候选全部属于兼容族 → OpenAI 网关；
// 其余（跨族池 / 全原生协议族池）落通用网关——generic handler 在池激活时按
// 选中账号的协议能力分发转发，不信任「一定有 anthropic 能力」；单目标沿用
// 既有族判断落通用网关。
func dispatchOpenAICompatibleGateway(c *gin.Context, openAIHandler, genericHandler gin.HandlerFunc) {
	if candidates, ok := compositePoolCandidatePlatforms(c); ok {
		if isCompositeOpenAIFamilyPool(candidates) {
			openAIHandler(c)
			return
		}
		genericHandler(c)
		return
	}
	if isOpenAICompatibleGatewayFamilyPlatform(getGroupPlatform(c)) {
		openAIHandler(c)
		return
	}
	genericHandler(c)
}

// dispatchOpenAICompatibleCountTokens 沿用 count_tokens 的既有语义：openai 与
// 国产兼容供应商走 OpenAI CountTokens，grok 走本地估算；账号池候选全部属于
// 兼容族时进入 OpenAI CountTokens（沿用其原有端点能力/不支持语义），其余池落
// 通用 CountTokens（generic 链路对不可计数账号按排除重选处理）。
func dispatchOpenAICompatibleCountTokens(c *gin.Context, compatibleHandler, grokHandler, genericHandler gin.HandlerFunc) {
	if candidates, ok := compositePoolCandidatePlatforms(c); ok {
		if isCompositeOpenAIFamilyPool(candidates) {
			compatibleHandler(c)
			return
		}
		genericHandler(c)
		return
	}
	switch platform := getGroupPlatform(c); {
	case platform == service.PlatformGrok:
		grokHandler(c)
	case isOpenAICompatibleGatewayFamilyPlatform(platform):
		compatibleHandler(c)
	default:
		genericHandler(c)
	}
}

func compositeTargetPlatformMiddleware(resolver *service.CompositeRouteResolver, videoEnabled ...func(context.Context, *service.APIKey) bool) gin.HandlerFunc {
	if resolver == nil {
		resolver = service.NewCompositeRouteResolver(nil)
	}
	return func(c *gin.Context) {
		apiKey, ok := middleware.GetAPIKeyFromContext(c)
		if !ok || apiKey == nil || apiKey.Group == nil || apiKey.Group.Platform != service.PlatformComposite {
			c.Next()
			return
		}
		if c.Request == nil || c.Request.Method == http.MethodGet {
			c.Next()
			return
		}

		body, err := pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
		if err != nil {
			middleware.AbortWithRequestBodyReadFailure(c, "middleware.request_body", err)
			return
		}

		model := compositeRequestModelFromBody(c.GetHeader("Content-Type"), body)
		if model != "" {
			decision, err := resolver.Resolve(c.Request.Context(), apiKey.Group.ID, model, compositeRouteEndpointForPath(c.Request.URL.Path))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"type": "server_error", "message": "Failed to resolve composite model route"}})
				c.Abort()
				return
			}
			if decision.OAuthAmbiguous() {
				service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalModelConfiguration)
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": decision.AmbiguousMessage()}})
				return
			}
			if !decision.Matched {
				if !compositeRouteResolutionRequired(c.Request.URL.Path) {
					// 非文本端点（Seedance 任务、媒体等）由 handler 按自身平台语义处理。
					resetRequestBody(c, body)
					c.Next()
					return
				}
				// 文本端点的模型既无显式路由、也无账号映射/候选池可归入具体平台：
				// 继续放行只会落到通用网关并按通用协议报错。对 composite 在入口明确
				// 以请求错误拒绝（带模型名与原因），信封按入站 endpoint 协议选择。
				writeCompositeRouteAdmissionError(c, http.StatusBadRequest, fmt.Sprintf("Model %q cannot be resolved to any platform in this composite group (%s)", model, decision.Reason))
				return
			}
			if isCompositePoolResponsesContinuation(c, decision, body) {
				// 续链绑定只由 OpenAI 网关链创建，归属账号必然属于 OpenAI 兼容族：候选池收窄到
				// 兼容族后由 OpenAI handler 按归属账号钉住与守卫，避免跨族池选到无该响应状态的
				// 账号（静默丢失上下文或跨租户续链）。
				decision.CandidatePlatforms = openAICompatibleCandidatePlatforms(decision.CandidatePlatforms)
				if len(decision.CandidatePlatforms) == 0 {
					writeCompositeRouteAdmissionError(c, http.StatusBadRequest, fmt.Sprintf("Model %q has no OpenAI-compatible account in this composite group to continue previous_response_id; resend the full conversation without previous_response_id", model))
					return
				}
			} else if isCompositePoolResponsesCompact(c, decision, body) {
				// /responses/compact（含裸 /responses 的 compaction_trigger v1/v2）仅由 OpenAI 网关链
				// 支持（含 compact 归一化、渠道限制与心跳）：跨族候选池收窄到 OpenAI 兼容族，
				// 避免落入通用网关按普通 Responses 误转协议。
				decision.CandidatePlatforms = openAICompatibleCandidatePlatforms(decision.CandidatePlatforms)
				if len(decision.CandidatePlatforms) == 0 {
					writeCompositeRouteAdmissionError(c, http.StatusBadRequest, fmt.Sprintf("Model %q has no OpenAI-compatible account in this composite group to support /responses/compact", model))
					return
				}
			} else if isCompositePoolResponsesInputTokens(c, decision) {
				// /responses/input_tokens 为免计费 token 预检端点，仅由 OpenAI 网关链支持：
				// 跨族候选池收窄到 OpenAI 兼容族，防止落入通用网关触发真实推理并扣费。
				decision.CandidatePlatforms = openAICompatibleCandidatePlatforms(decision.CandidatePlatforms)
				if len(decision.CandidatePlatforms) == 0 {
					writeCompositeRouteAdmissionError(c, http.StatusBadRequest, fmt.Sprintf("Model %q has no OpenAI-compatible account in this composite group to support /responses/input_tokens", model))
					return
				}
			}
			if decision.Matched {
				if len(videoEnabled) > 0 && videoEnabled[0] != nil && isCompositePoolResponsesVideoRead(c, decision, body) && (openaivideo.ClientRead(body) || videoEnabled[0](c.Request.Context(), apiKey)) {
					decision.CandidatePlatforms = openAIOnlyCandidatePlatforms(decision.CandidatePlatforms)
					if len(decision.CandidatePlatforms) == 0 {
						c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": "No OpenAI account in composite group for video_read"}})
						return
					}
				}
				c.Request = c.Request.WithContext(service.WithCompositeRouteDecision(c.Request.Context(), decision))
				if upstreamModel := strings.TrimSpace(decision.UpstreamModel); upstreamModel != "" && upstreamModel != model && gjson.ValidBytes(body) {
					body = service.RewriteCompositeRequestModel(body, "model", upstreamModel)
				}
			}
		}
		resetRequestBody(c, body)
		c.Next()
	}
}

func compositeRequestModelFromBody(contentType string, body []byte) string {
	if model := strings.TrimSpace(gjson.GetBytes(body, "model").String()); model != "" {
		return model
	}
	return compositeMultipartModelFromBody(contentType, body)
}

func compositeMultipartModelFromBody(contentType string, body []byte) string {
	mediaType, params, err := mime.ParseMediaType(strings.TrimSpace(contentType))
	if err != nil || !strings.EqualFold(mediaType, "multipart/form-data") {
		return ""
	}
	boundary := strings.TrimSpace(params["boundary"])
	if boundary == "" {
		return ""
	}
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return ""
		}
		if err != nil {
			return ""
		}
		if part.FormName() != "model" || part.FileName() != "" {
			continue
		}
		data, err := io.ReadAll(part)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(data))
	}
}

func compositeGeminiTargetPlatformMiddleware(resolver *service.CompositeRouteResolver) gin.HandlerFunc {
	if resolver == nil {
		resolver = service.NewCompositeRouteResolver(nil)
	}
	return func(c *gin.Context) {
		apiKey, ok := middleware.GetAPIKeyFromContext(c)
		if ok && apiKey != nil && apiKey.Group != nil && apiKey.Group.Platform == service.PlatformComposite {
			model := compositeGeminiModelFromParams(c)
			if model != "" {
				decision, err := resolver.Resolve(c.Request.Context(), apiKey.Group.ID, model, service.CompositeRouteEndpointGemini)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"type": "server_error", "message": "Failed to resolve composite model route"}})
					c.Abort()
					return
				}
				if decision.Matched {
					if narrowed, ok := narrowCompositeDecisionForGeminiEndpoint(decision); ok {
						c.Request = c.Request.WithContext(service.WithCompositeRouteDecision(c.Request.Context(), narrowed))
					}
				}
			}
			if _, resolved := service.ResolvedTargetPlatformFromContext(c.Request.Context()); !resolved {
				c.Request = c.Request.WithContext(service.WithResolvedTargetPlatform(c.Request.Context(), service.PlatformGemini))
			}
		}
		c.Next()
	}
}

func compositeGeminiModelFromParams(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if model := strings.TrimSpace(c.Param("model")); model != "" {
		return model
	}
	modelAction := strings.TrimPrefix(strings.TrimSpace(c.Param("modelAction")), "/")
	if modelAction == "" {
		return ""
	}
	if idx := strings.LastIndex(modelAction, ":"); idx >= 0 {
		return strings.TrimSpace(modelAction[:idx])
	}
	return modelAction
}

func resetRequestBody(c *gin.Context, body []byte) {
	c.Request = pkghttputil.WithBufferedRequestBody(c.Request, body)
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	c.Request.ContentLength = int64(len(body))
	c.Request.Header.Set("Content-Length", strconv.Itoa(len(body)))
}

// isCompositePoolResponsesContinuation 报告请求是否为 composite 账号池上的 Responses
// 续链（带 previous_response_id）。
func isCompositePoolResponsesContinuation(c *gin.Context, decision service.CompositeRouteDecision, body []byte) bool {
	if c == nil || c.Request == nil || c.Request.URL == nil || !strings.Contains(c.Request.URL.Path, "/responses") {
		return false
	}
	if strings.TrimSpace(decision.TargetPlatform) != "" || len(decision.CandidatePlatforms) == 0 {
		return false
	}
	return strings.TrimSpace(gjson.GetBytes(body, "previous_response_id").String()) != ""
}

func isCompositePoolResponsesCompact(c *gin.Context, decision service.CompositeRouteDecision, body []byte) bool {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return false
	}
	if strings.TrimSpace(decision.TargetPlatform) != "" || len(decision.CandidatePlatforms) == 0 {
		return false
	}
	path := strings.TrimRight(c.Request.URL.Path, "/")
	if strings.HasSuffix(path, "/responses/compact") {
		return true
	}
	if path == "/v1/responses" || path == "/responses" || path == "/backend-api/codex/responses" {
		return service.HasCompactionTriggerInInput(body)
	}
	return false
}

func isCompositePoolResponsesInputTokens(c *gin.Context, decision service.CompositeRouteDecision) bool {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return false
	}
	if strings.TrimSpace(decision.TargetPlatform) != "" || len(decision.CandidatePlatforms) == 0 {
		return false
	}
	return service.IsOpenAIResponsesInputTokensRequestPath(c)
}

// openAICompatibleCandidatePlatforms 返回候选平台中经 OpenAI 网关转发的平台（保持顺序）。
func openAICompatibleCandidatePlatforms(candidates []string) []string {
	out := make([]string, 0, len(candidates))
	for _, platform := range candidates {
		if isOpenAICompatibleGatewayFamilyPlatform(platform) {
			out = append(out, platform)
		}
	}
	return out
}

// compositeRouteResolutionRequired 报告 composite 未解析的模型是否必须在入口拒绝：
// 文本端点放行后会被 handler 的 detector 折叠成单平台或落到通用网关错发协议。
func compositeRouteResolutionRequired(path string) bool {
	return strings.Contains(path, "/messages") ||
		strings.Contains(path, "/responses") ||
		strings.Contains(path, "/chat/completions")
}

func compositeRouteEndpointForPath(path string) string {
	switch {
	case strings.Contains(path, "/messages/count_tokens"):
		return service.CompositeRouteEndpointCountTokens
	case strings.Contains(path, "/messages"):
		return service.CompositeRouteEndpointMessages
	case strings.Contains(path, "/responses"):
		return service.CompositeRouteEndpointResponses
	case strings.Contains(path, "/chat/completions"):
		return service.CompositeRouteEndpointChatCompletions
	case strings.Contains(path, "/embeddings"):
		return service.CompositeRouteEndpointEmbeddings
	case strings.Contains(path, "/decisions"):
		return service.CompositeRouteEndpointDecisions
	case strings.Contains(path, "/images/"):
		return service.CompositeRouteEndpointImages
	case strings.Contains(path, "/videos/"):
		return service.CompositeRouteEndpointVideos
	case strings.Contains(path, "/v1beta/"):
		return service.CompositeRouteEndpointGemini
	default:
		return service.CompositeRouteEndpointAny
	}
}

func narrowCompositeDecisionForGeminiEndpoint(decision service.CompositeRouteDecision) (service.CompositeRouteDecision, bool) {
	if decision.Source != service.CompositeRouteSourceAccount && decision.Source != service.CompositeRouteSourceAccountPool {
		return decision, true
	}
	isGeminiCapable := func(platform string) bool {
		return platform == service.PlatformGemini || platform == service.PlatformAntigravity
	}
	if target := strings.TrimSpace(decision.TargetPlatform); target != "" {
		if !isGeminiCapable(target) {
			return service.CompositeRouteDecision{}, false
		}
		return decision, true
	}
	narrowed := make([]string, 0, len(decision.CandidatePlatforms))
	for _, p := range decision.CandidatePlatforms {
		if isGeminiCapable(p) {
			narrowed = append(narrowed, p)
		}
	}
	if len(narrowed) == 0 {
		return service.CompositeRouteDecision{}, false
	}
	decision.Source = service.CompositeRouteSourceAccount
	if len(narrowed) == 1 {
		decision.TargetPlatform = narrowed[0]
	} else {
		decision.TargetPlatform = service.PlatformGemini
	}
	decision.CandidatePlatforms = nil
	if strings.TrimSpace(decision.UpstreamModel) == "" {
		decision.UpstreamModel = decision.PublicModel
	}
	return decision, true
}

func isCompositePoolResponsesVideoRead(c *gin.Context, decision service.CompositeRouteDecision, body []byte) bool {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return false
	}
	if strings.TrimSpace(decision.TargetPlatform) != "" || len(decision.CandidatePlatforms) == 0 {
		return false
	}
	path := strings.TrimRight(c.Request.URL.Path, "/")
	if path != "/v1/responses" && path != "/responses" && path != "/backend-api/codex/responses" {
		return false
	}
	if !openaivideo.MayContainVideoReference(body) {
		return false
	}
	_, matched, _ := openaivideo.Reference(body)
	return matched
}

func openAIOnlyCandidatePlatforms(candidates []string) []string {
	out := make([]string, 0, 1)
	for _, platform := range candidates {
		if platform == service.PlatformOpenAI {
			out = append(out, platform)
		}
	}
	return out
}
