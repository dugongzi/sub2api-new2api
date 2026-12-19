package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
)

// CodexModels serves the authenticated key's manifest at /backend-api/codex/models.
func (handlers *Handlers) CodexModels(c *gin.Context) {
	h := handlers.OpenAIGateway
	if c.Request.Context().Err() != nil {
		return
	}
	apiKey, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok || apiKey == nil || apiKey.Group == nil {
		h.errorResponse(c, http.StatusUnauthorized, "invalid_request_error", "API key group is required")
		return
	}
	localCatalog := apiKey.Group.Platform != service.PlatformOpenAI && apiKey.Group.Platform != service.PlatformComposite
	if localCatalog && !canReadSingleGroupCodexCatalog(c, apiKey) {
		h.errorResponse(c, http.StatusNotFound, "not_found_error", "Codex models manifest is unavailable for this group")
		return
	}

	priorityAdmissionEnabled := metadataPriorityAdmissionEnabled(c, h.concurrencyHelper)
	if priorityAdmissionEnabled {
		authSubject, ok := middleware2.GetAuthSubjectFromContext(c)
		if !ok {
			h.errorResponse(c, http.StatusInternalServerError, "api_error", "User context not found")
			return
		}
		userRelease, err := acquireMetadataUserSlot(c, h.concurrencyHelper, authSubject)
		if err != nil {
			h.handleConcurrencyError(c, err, "user", false)
			return
		}
		if userRelease != nil {
			defer userRelease()
		}
	}

	if localCatalog {
		handlers.Gateway.singleGroupCodexModels(c, apiKey.Group)
		return
	}
	if apiKey.Group.Platform == service.PlatformComposite {
		c.Request = c.Request.WithContext(service.WithResolvedTargetPlatform(c.Request.Context(), service.PlatformOpenAI))
		handlers.Gateway.compositeCodexModels(c, apiKey)
		return
	}

	// 以下 pinned / configured 分支移植自 W backend/internal/handler/openai_codex_models_handler.go:37-94；
	// 偏差：L 在用户优先级槽位获取之后再进入该分支，以保持 L 的元数据准入语义。
	ifNoneMatch := c.GetHeader("If-None-Match")
	// 固定账号分支：开启后只用选定账号拉取 manifest，不经过调度器；
	// 全部不可用/全部失败时按 FallbackToScheduler 决定回退调度器或返回错误。
	if apiKey.Group.Platform == service.PlatformOpenAI &&
		apiKey.Group.CodexModelsManifestConfig.Enabled {
		pinnedManifest, pinnedAccount, pinnedErr := h.gatewayService.FetchPinnedCodexModelsManifest(
			c.Request.Context(),
			apiKey.Group,
			c.Query("client_version"),
		)
		if pinnedErr != nil {
			if c.Request.Context().Err() != nil {
				return
			}
			if !apiKey.Group.CodexModelsManifestConfig.FallbackToScheduler {
				if errors.Is(pinnedErr, service.ErrNoPinnedCodexModelsAccounts) {
					h.errorResponse(c, http.StatusServiceUnavailable, "upstream_error", "No available pinned OpenAI accounts")
					return
				}
				h.errorResponse(c, infraerrors.Code(pinnedErr), "upstream_error", infraerrors.Message(pinnedErr))
				return
			}
			// 回退开启：跌入下方调度器循环。
		} else {
			// 让 ops 错误日志携带实际拉取成功的首个固定账号。
			setOpsSelectedAccount(c, pinnedAccount.ID, pinnedAccount.Platform)
			if err := h.gatewayService.MergeGroupConfiguredCodexModels(c.Request.Context(), apiKey.Group, pinnedManifest, ifNoneMatch); err != nil {
				h.errorResponse(c, http.StatusInternalServerError, "api_error", "Failed to build Codex models manifest")
				return
			}
			if c.Request.Context().Err() != nil {
				return
			}
			h.writeCodexModelsResponse(c, apiKey.Group, pinnedManifest)
			return
		}
	}

	if !apiKey.Group.CodexModelsManifestConfig.Enabled {
		configuredManifest, configured, err := h.gatewayService.BuildGroupConfiguredCodexModelsManifest(
			c.Request.Context(),
			apiKey.Group,
			ifNoneMatch,
		)
		if err != nil {
			if c.Request.Context().Err() != nil {
				return
			}
			h.errorResponse(c, http.StatusInternalServerError, "api_error", "Failed to build Codex models manifest")
			return
		}
		if configured {
			h.writeCodexModelsResponse(c, apiKey.Group, configuredManifest)
			return
		}
	}

	maxAccountSwitches := h.maxAccountSwitches
	if maxAccountSwitches <= 0 {
		maxAccountSwitches = 3
	}
	var failedAccountIDs map[int64]struct{}
	switchCount := 0
	var lastUpstreamErr error

	for {
		account, err := h.gatewayService.SelectAccountForModelWithExclusions(c.Request.Context(), apiKey.GroupID, "", "", failedAccountIDs)
		if err != nil {
			if c.Request.Context().Err() != nil {
				return
			}
			if lastUpstreamErr != nil {
				if h.writeLocalCodexModelsFallback(c, apiKey.Group, lastUpstreamErr) {
					return
				}
				h.errorResponse(c, infraerrors.Code(lastUpstreamErr), "upstream_error", infraerrors.Message(lastUpstreamErr))
				return
			}
			h.errorResponse(c, http.StatusServiceUnavailable, "upstream_error", "No available OpenAI accounts")
			return
		}
		// 让 ops 错误日志携带实际选中的上游账号，便于定位失效账号（#4544）。
		setOpsSelectedAccount(c, account.ID, account.Platform)

		var accountRelease func()
		if priorityAdmissionEnabled {
			accountRelease, err = acquireMetadataAccountSlot(c, h.concurrencyHelper, h.cfg, account, h.gatewayService, apiKey.GroupID)
			if err != nil {
				if errors.Is(err, service.ErrAccountSchedulingChanged) {
					addFailedAccountID(&failedAccountIDs, account.ID)
					continue
				}
				h.handleConcurrencyError(c, err, "account", false)
				return
			}
		}

		// 返回类型对齐 W service/openai_codex_models_service.go:1734。
		manifest, err := func() (*service.OpenAIModelsResponse, error) {
			if accountRelease != nil {
				defer accountRelease()
			}
			// A filtered manifest gets its own ETag, so the upstream validator must not be forwarded.
			if apiKey.Group.ModelAllowlistEnabled() || service.MembershipNarrowsModels(account, apiKey.Group) || service.CodexManifestProjectionEnabled(account) {
				return h.gatewayService.FetchCodexModelsManifest(c.Request.Context(), account, c.Query("client_version"), "")
			}
			return h.gatewayService.FetchCodexModelsManifest(c.Request.Context(), account, c.Query("client_version"), c.GetHeader("If-None-Match"))
		}()
		if err != nil {
			if c.Request.Context().Err() != nil {
				return
			}
			if service.IsRetryableCodexModelsManifestError(err) && switchCount >= maxAccountSwitches && h.writeLocalCodexModelsFallback(c, apiKey.Group, err) {
				return
			}
			if service.IsRetryableCodexModelsManifestError(err) && switchCount < maxAccountSwitches {
				addFailedAccountID(&failedAccountIDs, account.ID)
				switchCount++
				lastUpstreamErr = err
				continue
			}
			h.errorResponse(c, infraerrors.Code(err), "upstream_error", infraerrors.Message(err))
			return
		}
		if c.Request.Context().Err() != nil {
			return
		}
		if !manifest.NotModified && service.CodexModelsManifestIsEmpty(manifest.Body) && h.writeLocalCodexModelsFallback(c, apiKey.Group, errors.New("upstream returned an empty models manifest")) {
			return
		}
		if service.CodexManifestProjectionEnabled(account) {
			ifNoneMatch := c.GetHeader("If-None-Match")
			if apiKey.Group.ModelAllowlistEnabled() || service.MembershipNarrowsModels(account, apiKey.Group) {
				ifNoneMatch = ""
			}
			manifest, err = service.ProjectCodexModelsManifestForAccount(manifest, account, apiKey.Group, ifNoneMatch)
			if err != nil {
				h.errorResponse(c, http.StatusBadGateway, "upstream_error", "invalid mapped Codex models manifest")
				return
			}
		}
		// Group filters must never mutate a shared cached response's metadata.
		clientManifest := *manifest
		manifest = &clientManifest
		if manifest.NotModified {
			h.writeCodexModelsResponse(c, apiKey.Group, manifest)
			return
		}
		if service.MembershipNarrowsModels(account, apiKey.Group) {
			filtered, filterErr := service.FilterCodexModelsBodyByMembership(manifest.Body, account, apiKey.Group)
			if filterErr != nil {
				h.errorResponse(c, http.StatusBadGateway, "upstream_error", "invalid Codex models manifest")
				return
			}
			manifest.Body = filtered
			manifest.ETag = service.CodexModelsManifestETag(filtered)
			manifest.NotModified = service.CodexModelsManifestETagMatches(ifNoneMatch, manifest.ETag)
		}
		if apiKey.Group.ModelAllowlistEnabled() {
			filtered, filterErr := filterCodexManifestByAllowlist(manifest.Body, apiKey.Group.ModelAllowlist)
			if filterErr != nil {
				h.errorResponse(c, http.StatusBadGateway, "upstream_error", "invalid Codex models manifest")
				return
			}
			manifest.Body = filtered
			manifest.ETag = service.CodexModelsManifestETag(filtered)
			manifest.NotModified = service.CodexModelsManifestETagMatches(ifNoneMatch, manifest.ETag)
		}

		h.writeCodexModelsResponse(c, apiKey.Group, manifest)
		return
	}
}

// writeLocalCodexModelsFallback writes a locally generated Codex manifest when
// the selected upstreams cannot serve /models. It reports false when the local
// model list is empty so the caller can preserve the original upstream error.
func (h *OpenAIGatewayHandler) writeLocalCodexModelsFallback(c *gin.Context, group *service.Group, upstreamErr error) bool {
	if h == nil || h.gatewayService == nil {
		return false
	}
	var groupID int64
	if group != nil {
		groupID = group.ID
	}
	reqLog := requestLogger(c, "handler.openai_gateway.codex_models", zap.Int64("group_id", groupID))
	manifest, configured, err := h.gatewayService.BuildLocalCodexModelsFallbackManifest(
		c.Request.Context(),
		group,
		c.GetHeader("If-None-Match"),
	)
	if err != nil {
		reqLog.Warn("openai.codex_models_local_fallback_failed", zap.Error(err), zap.NamedError("upstream_error", upstreamErr))
		return false
	}
	if !configured || manifest == nil {
		return false
	}
	// The client gets a 200, so this is the only signal that the upstream
	// /models endpoint is unusable for the group.
	reqLog.Warn("openai.codex_models_local_fallback_served", zap.NamedError("upstream_error", upstreamErr))
	h.writeCodexModelsResponse(c, group, manifest)
	return true
}

func filterCodexManifestByAllowlist(body []byte, allowlist service.GroupModelAllowlist) ([]byte, error) {
	if !allowlist.Enabled {
		return body, nil
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, err
	}
	var models []json.RawMessage
	if raw, ok := envelope["models"]; ok {
		if err := json.Unmarshal(raw, &models); err != nil {
			return nil, err
		}
	}
	filtered := models[:0]
	for _, raw := range models {
		var item struct {
			Slug string `json:"slug"`
			ID   string `json:"id"`
		}
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, err
		}
		model := strings.TrimSpace(item.Slug)
		if model == "" {
			model = strings.TrimSpace(item.ID)
		}
		if model != "" && allowlist.Allows(model) {
			filtered = append(filtered, raw)
		}
	}
	envelope["models"], _ = json.Marshal(filtered)
	return json.Marshal(envelope)
}

func (h *OpenAIGatewayHandler) writeCodexModelsResponse(c *gin.Context, group *service.Group, manifest *service.OpenAIModelsResponse) {
	if group != nil && h.gatewayService != nil {
		h.gatewayService.RecordCodexModelsManifestETag(group.ID, manifest)
	}
	writeOpenAIModelsResponse(c, manifest)
}
