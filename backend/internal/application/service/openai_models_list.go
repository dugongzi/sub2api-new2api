package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/httpclient"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
	"golang.org/x/sync/singleflight"
)

// OpenAIModelsResponse 承载 OpenAI /v1/models 目录（或等价的 Codex manifest）
// 以及上游与客户端缓存元数据。字段与上游 0.2.24 冻结版本保持一致。
type OpenAIModelsResponse struct {
	sourceETags                  []string
	Body                         []byte
	ETag                         string
	upstreamETag                 string
	upstreamSourceBody           []byte
	convertedFromOpenAIModelList bool
	NotModified                  bool
	// 偏差（L 专有，W openai_codex_models_service.go:112-119 无此二字段）：
	// 旧 CodexModelsManifest 的 rawBody/apiKeyUpstream 并入本结构，供
	// ProjectCodexModelsManifestForAccount 使用，不能用 W 字段替代：
	//   - rawBody 是“已转成 Codex 信封、尚未 adjustAPIKeyCodexModelsManifest”的
	//     manifest；upstreamSourceBody 是转换前的上游原文（可能仍是 data 列表形状），
	//     两者关系为 rawBody == convertOpenAIModelListToCodexManifestRaw(upstreamSourceBody)，
	//     投影需要的是前者。
	//   - apiKeyUpstream 表示来源是自定义 API-key 上游；convertedFromOpenAIModelList
	//     只表示发生过 /v1/models→manifest 转换，原生 manifest 的 API-key 上游为 false，
	//     不能据此决定是否重做 API-key 兼容调整。
	rawBody        []byte
	apiKeyUpstream bool
}

// FetchOpenAIModelsList 发现单个账号的原始公开模型目录。
// API-Key 账号走标准 /v1/models 端点；OAuth 账号复用已鉴权且带缓存的 Codex
// 清单来源。账号映射与分组策略由调用方在本层缓存之后施加。
func (s *OpenAIGatewayService) FetchOpenAIModelsList(ctx context.Context, account *Account) (*OpenAIModelsResponse, error) {
	if s == nil || account == nil {
		return nil, infraerrors.New(http.StatusInternalServerError, "OPENAI_MODELS_ACCOUNT_REQUIRED", "OpenAI account is required")
	}
	credentialAccount, err := resolveCredentialAccount(ctx, s.accountRepo, account)
	if err != nil {
		return nil, fmt.Errorf("resolve model list credentials: %w", err)
	}
	if credentialAccount.IsOpenAIOAuth() {
		clientVersion := CodexCanonicalClientVersion()
		if s.settingService != nil {
			clientVersion = s.settingService.GetOpenAICodexClientVersion(ctx)
		}
		response, err := s.FetchCodexModelsManifest(ctx, account, clientVersion, "")
		if err != nil {
			return nil, err
		}
		// 共享发现响应是原始上游目录，先归一为标准 OpenAI 模型列表，
		// 账号映射与分组策略由调用方在此之后施加。
		body, err := standardOpenAIModelsBody(response.Body, true)
		if err != nil {
			return nil, invalidOpenAIModelsList(err)
		}
		return &OpenAIModelsResponse{Body: body, ETag: codexModelsManifestBodyETag(body)}, nil
	}
	req, err := buildOpenAIAPIKeyModelsRequest(ctx, credentialAccount, s.validateUpstreamBaseURL)
	if err != nil {
		return nil, infraerrors.Newf(http.StatusBadGateway, "OPENAI_MODELS_REQUEST_INVALID", "cannot build upstream model list request: %v", err)
	}
	request := openAIModelsRequest{
		url: req.URL.String(), headers: req.Header,
		proxyURL: upstreamModelsProxyURL(account), accountID: account.ID,
		credentialAccountID: credentialAccount.ID, credentialAccount: credentialAccount,
		accountConcurrency: account.Concurrency, useAPIKeyUpstream: true,
		standardModelsList: true,
	}
	response, err := s.fetchCachedOpenAIModels(ctx, request, func(fetchCtx context.Context, etag string) (*OpenAIModelsResponse, error) {
		response, err := s.fetchOpenAIModelsUpstream(fetchCtx, request, etag)
		if err != nil || response.NotModified {
			return response, err
		}
		body, err := standardOpenAIModelsBody(response.Body, false)
		if err != nil {
			return nil, invalidOpenAIModelsList(err)
		}
		response.Body = body
		response.ETag = codexModelsManifestBodyETag(body)
		return response, nil
	}, "")
	if err != nil {
		return nil, err
	}
	if response.NotModified {
		return nil, invalidOpenAIModelsList(fmt.Errorf("upstream returned 304 without a cached catalog"))
	}
	return response, nil
}

const (
	openAIModelsCacheBodyLimit = 1 << 20
	// openAIModelsCacheMaxEntries 上限按「账号数 × 客户端版本数 × 代理形态」
	// 估算：缓存同时覆盖 OAuth 与 API Key 账号，且缓存键含 Authorization 与
	// Version 头，不同客户端版本各自占一条；64 条在大规模部署下会被淘汰导致
	// 额外上游请求。单条清单通常几十 KB，512 条最坏内存占用在几十 MB 量级。
	openAIModelsCacheMaxEntries = 512
	// 三段时效：≤TTL 为新鲜（直接返回缓存，零上游请求）；TTL 到 StaleTTL 之间
	// 乐观返回旧值并后台单飞刷新（携带上游 ETag，304 续期）；超过 StaleTTL 丢弃
	// 缓存同步等待刷新。TTL 取 1 分钟：manifest 变化低频，1 分钟内同账号重复
	// 请求完全吸收；StaleTTL 取 5 分钟，控制旧内容最长可见时间在分钟级。
	openAIModelsCacheTTL      = 60 * time.Second
	openAIModelsCacheStaleTTL = 5 * time.Minute
)

type openAIModelsRequest struct {
	url                 string
	headers             http.Header
	proxyURL            string
	accountID           int64
	credentialAccountID int64
	credentialAccount   *Account
	accountConcurrency  int
	useAPIKeyUpstream   bool
	// Cached bodies have already been converted to their requested format.
	standardModelsList bool
	// 偏差（L 专有，W openai_codex_models_service.go:1637-1648 无此字段）：原
	// codexModelsManifestRequest.account。L 的 manifest 出站按账号解析 egress 路由，
	// 缓存键也必须区分路由（见 buildOpenAIModelsCacheKey）。为 nil 时（如
	// FetchOpenAIModelsList 的 API-key 标准列表路径）路由段为空。
	account *Account
}

type openAIModelsCacheEntry struct {
	manifest   *OpenAIModelsResponse
	order      uint64
	expiresAt  time.Time
	staleUntil time.Time
}

type openAIModelsCacheState uint8

const (
	openAIModelsCacheMiss openAIModelsCacheState = iota
	openAIModelsCacheFresh
	openAIModelsCacheStale
)

type openAIModelsCache struct {
	mu        sync.Mutex
	entries   map[string]openAIModelsCacheEntry
	nextOrder uint64
	refresh   singleflight.Group
}

func (c *openAIModelsCache) get(key string, now time.Time) (*OpenAIModelsResponse, openAIModelsCacheState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, openAIModelsCacheMiss
	}
	if !now.Before(entry.staleUntil) {
		delete(c.entries, key)
		return nil, openAIModelsCacheMiss
	}
	if now.Before(entry.expiresAt) {
		return entry.manifest, openAIModelsCacheFresh
	}
	return entry.manifest, openAIModelsCacheStale
}

func (c *openAIModelsCache) set(key string, manifest *OpenAIModelsResponse, now time.Time) {
	if manifest == nil || len(manifest.Body) > openAIModelsCacheBodyLimit {
		return
	}
	remainingBodyBudget := openAIModelsCacheBodyLimit - len(manifest.Body)
	if len(manifest.upstreamSourceBody) > remainingBodyBudget {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]openAIModelsCacheEntry)
	}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= openAIModelsCacheMaxEntries {
		oldestKey := ""
		var oldestOrder uint64
		for candidateKey, entry := range c.entries {
			if !now.Before(entry.staleUntil) {
				delete(c.entries, candidateKey)
				continue
			}
			if oldestKey == "" || entry.order < oldestOrder {
				oldestKey = candidateKey
				oldestOrder = entry.order
			}
		}
		if len(c.entries) >= openAIModelsCacheMaxEntries && oldestKey != "" {
			delete(c.entries, oldestKey)
		}
	}
	c.nextOrder++
	c.entries[key] = openAIModelsCacheEntry{
		manifest:   manifest,
		order:      c.nextOrder,
		expiresAt:  now.Add(openAIModelsCacheTTL),
		staleUntil: now.Add(openAIModelsCacheStaleTTL),
	}
}

func (s *OpenAIGatewayService) fetchCachedOpenAIModels(ctx context.Context, request openAIModelsRequest, fetch func(ctx context.Context, ifNoneMatch string) (*OpenAIModelsResponse, error), ifNoneMatch string) (*OpenAIModelsResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cacheKey := buildOpenAIModelsCacheKey(request)
	manifest, state := s.openAIModelsCache.get(cacheKey, time.Now())
	if state == openAIModelsCacheFresh {
		return openAIModelsResponseForClient(manifest, ifNoneMatch), nil
	}
	resultCh := s.refreshCachedOpenAIModels(cacheKey, request, fetch)
	if state == openAIModelsCacheStale {
		return openAIModelsResponseForClient(manifest, ifNoneMatch), nil
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-resultCh:
		if result.Err != nil {
			return nil, result.Err
		}
		manifest, ok := result.Val.(*OpenAIModelsResponse)
		if !ok || manifest == nil {
			return nil, infraerrors.New(http.StatusInternalServerError, "OPENAI_CODEX_MODELS_REQUEST_FAILED", "invalid shared Codex models manifest result")
		}
		return openAIModelsResponseForClient(manifest, ifNoneMatch), nil
	}
}

func (s *OpenAIGatewayService) refreshCachedOpenAIModels(cacheKey string, request openAIModelsRequest, fetch func(ctx context.Context, ifNoneMatch string) (*OpenAIModelsResponse, error)) <-chan singleflight.Result {
	return s.openAIModelsCache.refresh.DoChan(cacheKey, func() (any, error) {
		cached, state := s.openAIModelsCache.get(cacheKey, time.Now())
		// 调用方读缓存之后、进入 singleflight 之前，上一轮刷新可能已写入新鲜结果：直接复用，不重复请求上游。
		if state == openAIModelsCacheFresh {
			return cached, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), codexModelsManifestRequestTimeout)
		defer cancel()
		ifNoneMatch := ""
		if cached != nil {
			ifNoneMatch = cached.upstreamETag
		}
		manifest, err := fetch(ctx, ifNoneMatch)
		if err != nil {
			return nil, err
		}
		if manifest.NotModified && cached != nil {
			s.openAIModelsCache.set(cacheKey, cached, time.Now())
			return cached, nil
		}
		if !manifest.NotModified {
			s.openAIModelsCache.set(cacheKey, manifest, time.Now())
		}
		return manifest, nil
	})
}

func (s *OpenAIGatewayService) fetchOpenAIModelsUpstream(ctx context.Context, request openAIModelsRequest, ifNoneMatch string) (*OpenAIModelsResponse, error) {
	reqCtx, cancel := context.WithTimeout(ctx, codexModelsManifestRequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, request.url, nil)
	if err != nil {
		return nil, infraerrors.Newf(http.StatusInternalServerError, "OPENAI_CODEX_MODELS_REQUEST_FAILED", "create codex models request: %v", err)
	}
	req.Header = request.headers.Clone()
	if ifNoneMatch = strings.TrimSpace(ifNoneMatch); ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}

	var resp *http.Response
	if request.useAPIKeyUpstream {
		if s.httpUpstream == nil {
			return nil, infraerrors.New(http.StatusInternalServerError, "OPENAI_CODEX_MODELS_UPSTREAM_NOT_CONFIGURED", "Codex models upstream HTTP client is not configured")
		}
		req = req.WithContext(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileOpenAI))
		resp, err = s.httpUpstream.Do(req, request.proxyURL, request.accountID, request.accountConcurrency)
	} else {
		handled := false
		if s.pluginManager != nil {
			resp, handled, err = s.pluginManager.RoundTripOpenAIOAuth(reqCtx, req, request.proxyURL, request.credentialAccount)
		}
		if !handled {
			client, clientErr := httpclient.GetClient(httpclient.Options{
				ProxyURL:              request.proxyURL,
				Timeout:               codexModelsManifestRequestTimeout,
				ResponseHeaderTimeout: 10 * time.Second,
			})
			if clientErr != nil {
				return nil, infraerrors.Newf(http.StatusInternalServerError, "OPENAI_CODEX_MODELS_PROXY_INVALID", "invalid proxy configuration: %v", clientErr)
			}
			resp, err = client.Do(req)
		}
	}
	if err != nil {
		return nil, &codexModelsManifestUpstreamError{
			err:       infraerrors.Newf(http.StatusBadGateway, "OPENAI_CODEX_MODELS_UPSTREAM_FAILED", "codex models manifest request failed: %v", err),
			retryable: isRetryableCodexModelsManifestTransportError(err),
		}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotModified {
		return &OpenAIModelsResponse{ETag: resp.Header.Get("ETag"), NotModified: true}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		body = s.redactAgentIdentitySensitiveBody(reqCtx, request.credentialAccount, body)
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = resp.Status
		}
		return nil, &codexModelsManifestUpstreamError{
			err:        infraerrors.Newf(http.StatusBadGateway, "OPENAI_CODEX_MODELS_UPSTREAM_FAILED", "codex models manifest upstream error %d: %s", resp.StatusCode, message),
			statusCode: resp.StatusCode,
			headers:    resp.Header.Clone(),
			body:       body,
			retryable:  isRetryableCodexModelsManifestStatus(resp.StatusCode, request.useAPIKeyUpstream),
		}
	}

	bodyLimit := resolveModelsListReadLimit(s.cfg)
	body, err := io.ReadAll(io.LimitReader(resp.Body, bodyLimit+1))
	if err != nil {
		return nil, &codexModelsManifestUpstreamError{
			err:       infraerrors.Newf(http.StatusBadGateway, "OPENAI_CODEX_MODELS_UPSTREAM_FAILED", "read codex models manifest response: %v", err),
			retryable: isRetryableCodexModelsManifestTransportError(err),
		}
	}
	if int64(len(body)) > bodyLimit {
		return nil, &codexModelsManifestUpstreamError{
			err:       infraerrors.Newf(http.StatusBadGateway, "OPENAI_CODEX_MODELS_UPSTREAM_FAILED", "codex models manifest response exceeds %d bytes", bodyLimit),
			retryable: true,
		}
	}
	etag := resp.Header.Get("ETag")
	return &OpenAIModelsResponse{Body: body, ETag: etag, upstreamETag: etag}, nil
}

func isRetryableCodexModelsManifestStatus(statusCode int, useAPIKeyUpstream bool) bool {
	return (useAPIKeyUpstream &&
		(statusCode == http.StatusNotFound || statusCode == http.StatusMethodNotAllowed)) ||
		(statusCode == http.StatusUnauthorized && !useAPIKeyUpstream) ||
		statusCode == http.StatusTooManyRequests ||
		(statusCode >= http.StatusInternalServerError && statusCode < 600)
}

// 移植自 W openai_codex_models_service.go:2622-2637。
// 偏差（L 专有）：沿用原 buildCodexModelsManifestCacheKey 的 egress 路由段
// accountEgressRoute(account, proxyURL).CacheKey()，否则同账号经不同出口路由
// 拉取的 manifest 会串用同一缓存条目。
func buildOpenAIModelsCacheKey(request openAIModelsRequest) string {
	hasher := sha256.New()
	routeKey := ""
	if request.account != nil {
		routeKey = accountEgressRoute(request.account, request.proxyURL).CacheKey()
	}
	_, _ = fmt.Fprintf(hasher, "%d\n%d\n%t\n%s\n%s\n%s\n", request.accountID, request.credentialAccountID, request.standardModelsList, request.proxyURL, routeKey, request.url)
	if !request.standardModelsList && shouldForwardOpenAIResponsesViaRawChatCompletions(request.account) {
		_, _ = fmt.Fprint(hasher, "search_tool_bridge\n")
	}
	headerNames := make([]string, 0, len(request.headers))
	for name := range request.headers {
		headerNames = append(headerNames, name)
	}
	sort.Strings(headerNames)
	for _, name := range headerNames {
		_, _ = fmt.Fprintf(hasher, "%s\n", strings.ToLower(name))
		for _, value := range request.headers[name] {
			_, _ = fmt.Fprintf(hasher, "%s\n", value)
		}
	}
	return fmt.Sprintf("%x", hasher.Sum(nil))
}

func cloneOpenAIModelsResponse(manifest *OpenAIModelsResponse) *OpenAIModelsResponse {
	if manifest == nil {
		return nil
	}
	cloned := *manifest
	cloned.sourceETags = append([]string(nil), manifest.sourceETags...)
	if manifest.Body != nil {
		cloned.Body = append([]byte(nil), manifest.Body...)
	}
	if manifest.upstreamSourceBody != nil {
		cloned.upstreamSourceBody = append([]byte(nil), manifest.upstreamSourceBody...)
	}
	// 偏差（L 专有）：rawBody 同样深拷贝，避免客户端修改共享缓存条目。
	if manifest.rawBody != nil {
		cloned.rawBody = append([]byte(nil), manifest.rawBody...)
	}
	return &cloned
}

func openAIModelsResponseForClient(manifest *OpenAIModelsResponse, ifNoneMatch string) *OpenAIModelsResponse {
	if manifest == nil {
		return nil
	}
	if codexModelsManifestETagMatches(ifNoneMatch, manifest.ETag) {
		return &OpenAIModelsResponse{ETag: manifest.ETag, NotModified: true}
	}
	return cloneOpenAIModelsResponse(manifest)
}

func invalidOpenAIModelsList(err error) error {
	return &codexModelsManifestUpstreamError{
		err:       infraerrors.Newf(http.StatusBadGateway, "OPENAI_MODELS_UPSTREAM_INVALID", "invalid upstream model list: %v", err),
		retryable: true,
	}
}

// modelCatalogEntries 要求真实数组。空数组是权威结果；缺字段、null 与错误信封
// 都不能变成「成功的空列表」。
func modelCatalogEntries(body []byte, field string) (map[string]json.RawMessage, []json.RawMessage, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, nil, err
	}
	raw := bytes.TrimSpace(envelope[field])
	if len(raw) == 0 || raw[0] != '[' {
		return nil, nil, fmt.Errorf("missing or invalid %s array", field)
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, nil, err
	}
	return envelope, entries, nil
}

// standardOpenAIModelsBody 把任一表示投影为 OpenAI /v1/models 形状。
// manifest 条目重建为最小字段集合；普通 OpenAI 列表保留其上游字段。
// 两者都保留 display_name，管理员选择器与别名投影会读取它。
func standardOpenAIModelsBody(body []byte, fromManifest bool) ([]byte, error) {
	field, idField := "data", "id"
	if fromManifest {
		field, idField = "models", "slug"
	}
	_, entries, err := modelCatalogEntries(body, field)
	if err != nil {
		return nil, err
	}
	models := make([]json.RawMessage, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, raw := range entries {
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entry); err != nil || entry == nil {
			return nil, fmt.Errorf("model entry must be an object")
		}
		var id string
		if err := json.Unmarshal(entry[idField], &id); err != nil || strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("model entry has no valid %s", idField)
		}
		id = strings.TrimSpace(id)
		if _, ok := seen[id]; ok || strings.Contains(id, "*") {
			continue
		}
		seen[id] = struct{}{}
		if fromManifest {
			// Codex manifest entries carry dozens of client-only fields (instructions,
			// model_messages, reasoning levels) that must not reach the public catalog,
			// so the entry is rebuilt from scratch. Carry over the small subset of
			// user-facing metadata (display_name, context_window, max_context_window)
			// explicitly instead of dropping them with the rest.
			var displayName string
			if err := json.Unmarshal(entry["display_name"], &displayName); err == nil {
				displayName = strings.TrimSpace(displayName)
			}
			contextWindow, hasContextWindow := parsePositiveJSONInt64(entry["context_window"])
			maxContextWindow, hasMaxContextWindow := parsePositiveJSONInt64(entry["max_context_window"])
			entry = make(map[string]json.RawMessage)
			if displayName != "" {
				entry["display_name"], _ = json.Marshal(displayName)
			}
			if hasContextWindow {
				entry["context_window"], _ = json.Marshal(contextWindow)
			}
			if hasMaxContextWindow {
				entry["max_context_window"], _ = json.Marshal(maxContextWindow)
			}
		}
		entry["id"], _ = json.Marshal(id)
		entry["object"] = json.RawMessage(`"model"`)
		if len(entry["created"]) == 0 || string(entry["created"]) == "null" {
			entry["created"] = json.RawMessage(`0`)
		}
		if len(entry["owned_by"]) == 0 || string(entry["owned_by"]) == "null" {
			entry["owned_by"] = json.RawMessage(`"openai"`)
		}
		encoded, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		models = append(models, encoded)
	}
	return json.Marshal(struct {
		Object string            `json:"object"`
		Data   []json.RawMessage `json:"data"`
	}{Object: "list", Data: models})
}

// projectAccountModelsBody 在校验路由资格前，把上游条目投影为公开名称。
// 对源 ID 施加账号映射会把上游名称当成别名来解释，可能保留已退役目标，
// 或丢弃合法替换别名所需的元数据。
func projectAccountModelsBody(body []byte, account *Account, group *Group, codex bool) ([]byte, error) {
	projected, err := projectAccountModelAliases(body, account, group, codex)
	if err != nil {
		return nil, err
	}
	if group != nil {
		projected, err = filterModelsBodyByMembership(projected, account.MembershipModelAllowlist(group.ID), codex)
		if err != nil {
			return nil, err
		}
	}
	filtered, _, err := filterRetiredOpenAIPublicModelsBody(projected, []Account{*account}, codex)
	return filtered, err
}

// filterModelsBodyByMembership drops entries the account may not serve inside the group.
// The body is returned untouched when the membership lists no models.
func filterModelsBodyByMembership(body []byte, membership GroupModelAllowlist, codex bool) ([]byte, error) {
	if !membership.Enabled {
		return body, nil
	}
	field, idField := "data", "id"
	if codex {
		field, idField = "models", "slug"
	}
	envelope, entries, err := modelCatalogEntries(body, field)
	if err != nil {
		return nil, err
	}
	kept := make([]json.RawMessage, 0, len(entries))
	for _, raw := range entries {
		var entry map[string]json.RawMessage
		if json.Unmarshal(raw, &entry) != nil {
			continue
		}
		var id string
		if json.Unmarshal(entry[idField], &id) != nil || !membership.Allows(id) {
			continue
		}
		kept = append(kept, raw)
	}
	if len(kept) == len(entries) {
		return body, nil
	}
	envelope[field], err = json.Marshal(kept)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope)
}

// projectAccountModelAliases 保留源条目的元数据，绝不修改共享响应，
// 也绝不合成该账号并不存在的模型。
func projectAccountModelAliases(body []byte, account *Account, group *Group, codex bool) ([]byte, error) {
	passthrough := account.IsOpenAIPassthroughEnabled()
	if (passthrough && !account.IsOpenAIPassthroughModelFilterEnabled()) || len(account.GetModelMapping()) == 0 {
		return body, nil
	}
	field, idField := "data", "id"
	if codex {
		field, idField = "models", "slug"
	}
	envelope, entries, err := modelCatalogEntries(body, field)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]json.RawMessage, len(entries))
	candidates := make([]string, 0, len(entries))
	for _, raw := range entries {
		var entry map[string]json.RawMessage
		if json.Unmarshal(raw, &entry) != nil {
			continue
		}
		var id string
		if json.Unmarshal(entry[idField], &id) != nil {
			continue
		}
		id = strings.TrimSpace(id)
		if id == "" || strings.Contains(id, "*") {
			continue
		}
		// 允许清单作用于映射后的公开名称，而非上游目标。
		if codex {
			if isCodexDedicatedMediaModel(id) {
				continue
			}
			if strings.HasPrefix(id, codexAutoModelPrefix) && len(FilterCodexModelIDsForGroup([]string{id}, group)) == 0 {
				continue
			}
		}
		if _, ok := byID[id]; !ok {
			byID[id] = raw
			candidates = append(candidates, id)
		}
	}
	aliases := make([]string, 0, len(account.GetModelMapping()))
	for alias := range account.GetModelMapping() {
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	candidates = append(candidates, aliases...)
	if group.ModelAllowlistEnabled() {
		candidates = append(candidates, group.ModelAllowlist.Models...)
	}
	projected := make([]json.RawMessage, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))
	for _, id := range candidates {
		id = strings.TrimSpace(id)
		if id == "" || strings.Contains(id, "*") {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		target, matched := account.ResolveMappedModel(id)
		if passthrough {
			// 过滤只改变资格，绝不改变上游/公开模型名。
			target, matched = id, account.IsModelSupported(id)
		}
		raw, available := byID[strings.TrimSpace(target)]
		if !matched || !available {
			continue
		}
		seen[id] = struct{}{}
		if id == target {
			projected = append(projected, raw)
			continue
		}
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entry); err != nil {
			return nil, err
		}
		entry[idField], _ = json.Marshal(id)
		if id != target {
			entry["display_name"], _ = json.Marshal(id)
		}
		encoded, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		projected = append(projected, encoded)
	}
	if slices.EqualFunc(entries, projected, func(a, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
		return body, nil
	}
	envelope[field], err = json.Marshal(projected)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope)
}

// codexAutoModelPrefix 标记由 gateway 自动派生、非功能开关的 Codex 模型 ID。
const codexAutoModelPrefix = "codex-auto-"

// FilterCodexModelIDsForGroup 剔除通配符、专用媒体模型与未经分组显式启用的
// codex-auto 模型。允许清单启用时再经 FilterForListing 二次收敛。
func FilterCodexModelIDsForGroup(modelIDs []string, group *Group) []string {
	explicitlyEnabled := make(map[string]struct{})
	if group != nil && group.ModelAllowlistEnabled() {
		for _, modelID := range group.ModelAllowlist.Models {
			modelID = strings.TrimSpace(modelID)
			if strings.HasPrefix(modelID, codexAutoModelPrefix) {
				explicitlyEnabled[modelID] = struct{}{}
			}
		}
	}

	filtered := make([]string, 0, len(modelIDs))
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		if modelID == "" {
			continue
		}
		if isCodexDedicatedMediaModel(modelID) {
			continue
		}
		if strings.Contains(modelID, "*") {
			continue
		}
		if strings.HasPrefix(modelID, codexAutoModelPrefix) {
			if _, ok := explicitlyEnabled[modelID]; !ok {
				continue
			}
		}
		filtered = append(filtered, modelID)
	}
	if group != nil && group.ModelAllowlistEnabled() {
		filtered = group.ModelAllowlist.FilterForListing(filtered)
	}
	return filtered
}

func isCodexDedicatedMediaModel(modelID string) bool {
	canonical := codexProviderQualifiedModelID(modelID)
	return IsGPTImageGenerationModel(canonical) ||
		isImageGenerationModel(canonical) ||
		xai.IsGrokImagineModel(modelID)
}

func codexProviderQualifiedModelID(modelID string) string {
	modelID = strings.TrimSpace(modelID)
	if slash := strings.LastIndexByte(modelID, '/'); slash >= 0 {
		modelID = strings.TrimSpace(modelID[slash+1:])
	}
	return strings.TrimPrefix(modelID, "models/")
}

// openaiCodexDisplayName 用本地目录补齐上游未提供 display_name 的模型标签。
func openaiCodexDisplayName(modelID string) string {
	normalized := canonicalizeOpenAIModelAliasSpelling(modelID)
	if normalized == "" {
		return modelID
	}
	for _, model := range openai.DefaultModels {
		if strings.EqualFold(model.ID, normalized) && strings.TrimSpace(model.DisplayName) != "" {
			return model.DisplayName
		}
	}
	return modelID
}

// ---- 以下参照 W backend/internal/service/openai_models_list.go:281-420 移植（D-1 pinned 模型目录）----

// ApplyPinnedCodexModelsMapping projects all remotely discovered Codex catalogs,
// including ordinary discovery and pinned scheduler fallback. Locally generated
// catalogs retain their existing policy and do not pass through this function.
func ApplyPinnedCodexModelsMapping(response *OpenAIModelsResponse, account *Account, group *Group) error {
	if group == nil || group.Platform != PlatformOpenAI {
		return nil
	}
	body, err := projectAccountModelsBody(response.Body, account, group, true)
	if err != nil {
		return err
	}
	if !bytes.Equal(response.Body, body) {
		response.Body = body
		response.ETag = codexModelsManifestBodyETag(body)
	}
	return nil
}

// FetchPinnedOpenAIModelsList includes explicitly enabled scheduler fallback.
// An authoritative empty catalog is success, including after group filtering.
func (s *OpenAIGatewayService) FetchPinnedOpenAIModelsList(ctx context.Context, group *Group, maxAccountSwitches int, ifNoneMatch string) (*OpenAIModelsResponse, *Account, error) {
	fetch := func(ctx context.Context, account *Account) (*OpenAIModelsResponse, error) {
		response, err := s.FetchOpenAIModelsList(ctx, account)
		if err != nil {
			return nil, err
		}
		response.Body, err = projectAccountModelsBody(response.Body, account, group, false)
		return response, err
	}
	results, err := s.fetchPinnedOpenAIModels(ctx, group, fetch)
	if err != nil && ctx.Err() == nil && group != nil && group.CodexModelsManifestConfig.FallbackToScheduler {
		results, err = s.fetchScheduledOpenAIModels(ctx, group, maxAccountSwitches, fetch)
	}
	if err != nil {
		return nil, nil, err
	}
	models := make([]json.RawMessage, 0)
	modelIDs := make([]string, 0)
	byID := make(map[string]json.RawMessage)
	for _, result := range results {
		_, entries, err := modelCatalogEntries(result.response.Body, "data")
		if err != nil {
			return nil, nil, err
		}
		for _, raw := range entries {
			var model struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(raw, &model); err != nil {
				return nil, nil, err
			}
			if _, exists := byID[model.ID]; !exists {
				byID[model.ID] = raw
				modelIDs = append(modelIDs, model.ID)
				models = append(models, raw)
			}
		}
	}
	if GroupAllowsImageGeneration(group) {
		seen := make(map[string]struct{}, len(byID))
		for id := range byID {
			seen[id] = struct{}{}
		}
		for _, result := range results {
			for _, model := range openAIOAuthSupplementImageModels(result.account, seen) {
				if group != nil && !result.account.MembershipAllowsModel(&group.ID, model.ID) {
					delete(seen, model.ID)
					continue
				}
				raw, marshalErr := json.Marshal(model)
				if marshalErr != nil {
					return nil, nil, marshalErr
				}
				byID[model.ID] = raw
				modelIDs = append(modelIDs, model.ID)
				models = append(models, raw)
			}
		}
	}
	if group.ModelAllowlistEnabled() {
		models = selectModelCatalogEntries(byID, group.ModelAllowlist.FilterForListing(modelIDs))
	}
	body, err := json.Marshal(struct {
		Object string            `json:"object"`
		Data   []json.RawMessage `json:"data"`
	}{Object: "list", Data: models})
	if err != nil {
		return nil, nil, err
	}
	response := &OpenAIModelsResponse{Body: body, ETag: codexModelsManifestBodyETag(body)}
	return openAIModelsResponseForClient(response, ifNoneMatch), results[0].account, nil
}

func parsePositiveJSONInt64(raw json.RawMessage) (int64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	var value int64
	if err := json.Unmarshal(raw, &value); err != nil || value <= 0 {
		return 0, false
	}
	return value, true
}

// openAIOAuthSupplementImageModels returns locally supported GPT image models
// that OpenAI's Codex manifest omits (it lists Responses drivers, not
// image_generation models). Shared by the admin test picker and pinned
// /v1/models discovery so both apply identical passthrough and mapping rules.
func openAIOAuthSupplementImageModels(account *Account, seen map[string]struct{}) []openai.Model {
	if account == nil || !account.IsOpenAIOAuthLike() {
		return nil
	}
	passthrough := account.IsOpenAIPassthroughEnabled()
	if seen == nil {
		seen = make(map[string]struct{})
	}
	supplemented := make([]openai.Model, 0)
	for _, model := range openai.DefaultModels {
		if _, exists := seen[model.ID]; exists {
			continue
		}
		if !IsGPTImageGenerationModel(model.ID) || !account.IsModelSupported(model.ID) {
			continue
		}
		if !passthrough && !IsGPTImageGenerationModel(account.GetMappedModel(model.ID)) {
			continue
		}
		supplemented = append(supplemented, model)
		seen[model.ID] = struct{}{}
	}
	// Image models that a configured alias points at are absent from the Codex
	// manifest, so the projection alone cannot surface them. Resolve each public
	// name to its target and keep the entry when that target is an image model.
	// Judging by the target rather than the public name keeps a lookalike name
	// (for example an alias spelled "gpt-image-*" that maps to a text model)
	// from being synthesized. Passthrough keeps native image names without
	// applying mapping targets.
	mapping := account.GetModelMapping()
	if len(mapping) == 0 {
		return supplemented
	}
	publicIDs := make([]string, 0, len(mapping))
	for publicID := range mapping {
		publicIDs = append(publicIDs, publicID)
	}
	sort.Strings(publicIDs)
	for _, publicID := range publicIDs {
		if strings.Contains(publicID, "*") {
			continue
		}
		if _, exists := seen[publicID]; exists {
			continue
		}
		target := publicID
		if !passthrough {
			target = account.GetMappedModel(publicID)
		}
		if !IsGPTImageGenerationModel(target) {
			continue
		}
		supplemented = append(supplemented, openai.Model{
			ID:          publicID,
			Object:      "model",
			Type:        "model",
			OwnedBy:     "openai",
			DisplayName: openaiCodexDisplayName(publicID),
		})
		seen[publicID] = struct{}{}
	}
	return supplemented
}

func selectModelCatalogEntries(byID map[string]json.RawMessage, selected []string) []json.RawMessage {
	models := make([]json.RawMessage, 0, len(selected))
	seen := make(map[string]struct{}, len(selected))
	for _, id := range selected {
		id = strings.TrimSpace(id)
		if _, ok := seen[id]; ok {
			continue
		}
		if raw, exists := byID[id]; exists {
			models = append(models, raw)
			seen[id] = struct{}{}
		}
	}
	return models
}

func orderPinnedCodexModelsBySelection(body []byte, allowlist GroupModelAllowlist) ([]byte, error) {
	envelope, entries, err := modelCatalogEntries(body, "models")
	if err != nil {
		return nil, err
	}
	byID := make(map[string]json.RawMessage, len(entries))
	modelIDs := make([]string, 0, len(entries))
	for _, raw := range entries {
		var entry struct {
			Slug string `json:"slug"`
		}
		if err := json.Unmarshal(raw, &entry); err != nil {
			return nil, err
		}
		byID[entry.Slug] = raw
		modelIDs = append(modelIDs, entry.Slug)
	}
	envelope["models"], err = json.Marshal(selectModelCatalogEntries(byID, allowlist.FilterForListing(modelIDs)))
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope)
}

func (s *OpenAIGatewayService) fetchScheduledOpenAIModels(ctx context.Context, group *Group, maxSwitches int, fetch func(context.Context, *Account) (*OpenAIModelsResponse, error)) ([]pinnedOpenAIModelsResult, error) {
	if maxSwitches <= 0 {
		maxSwitches = 3
	}
	excluded := make(map[int64]struct{})
	var lastErr error
	for attempt := 0; attempt <= maxSwitches; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		account, err := s.SelectAccountForModelWithExclusions(ctx, &group.ID, "", "", excluded)
		if err != nil {
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, ErrNoPinnedCodexModelsAccounts
		}
		response, err := fetch(ctx, account)
		if err == nil {
			return []pinnedOpenAIModelsResult{{account: account, response: response}}, nil
		}
		lastErr = err
		if !IsRetryableCodexModelsManifestError(err) {
			return nil, err
		}
		excluded[account.ID] = struct{}{}
	}
	return nil, lastErr
}

// MembershipNarrowsModels reports whether the account's membership in group lists models.
func MembershipNarrowsModels(account *Account, group *Group) bool {
	return account != nil && group != nil && account.MembershipModelAllowlist(group.ID).Enabled
}

// FilterCodexModelsBodyByMembership drops Codex manifest entries the account may not serve
// inside group. The body is returned untouched when the membership lists no models.
func FilterCodexModelsBodyByMembership(body []byte, account *Account, group *Group) ([]byte, error) {
	if !MembershipNarrowsModels(account, group) {
		return body, nil
	}
	return filterModelsBodyByMembership(body, account.MembershipModelAllowlist(group.ID), true)
}
