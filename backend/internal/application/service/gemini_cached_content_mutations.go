package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// mutationUpstreamMustHaveExpired 判断 record 上未完成修改所涉及的上游缓存是否必已自行过期：
// 修改发生时记录尚未到期（Resolve 拒绝已过期记录），且单次延长不超过 MaxTTL，
// 所以上游有效期最晚为 record.ExpireTime + MaxTTL；再过 geminiCachedContentMutationAbandonGrace 后判定为已过期。
// MaxTTL 取判定时刻的配置并以默认上限兜底：配置被调低后判定可能早于上游真实过期，此时只影响运营方的上游存储费，
// 不涉及用户计费。
func (s *GeminiCachedContentService) mutationUpstreamMustHaveExpired(record *GeminiCachedContent) bool {
	maxTTL := s.MaxTTL()
	if maxTTL < geminiCachedContentDefaultMaxTTL {
		maxTTL = geminiCachedContentDefaultMaxTTL
	}
	return s.now().After(record.ExpireTime.Add(maxTTL + geminiCachedContentMutationAbandonGrace))
}

func (s *GeminiCachedContentService) Forget(ctx context.Context, record *GeminiCachedContent) error {
	return s.repo.SoftDelete(ctx, record.ID)
}

// BoundAccount 返回持有缓存的账号；账号已删除或不再支持显式缓存时返回 nil。
func (s *GeminiCachedContentService) BoundAccount(ctx context.Context, record *GeminiCachedContent) (*Account, error) {
	account, err := s.boundAccount(ctx, record)
	if errors.Is(err, errGeminiCachedContentAccountUnsupported) {
		return nil, nil
	}
	return account, err
}

// boundAccount 返回持有缓存的账号：账号已删除返回 nil；账号存在但当前不支持显式缓存返回
// errGeminiCachedContentAccountUnsupported，调用方据此区分"永久不可用"与"暂时不可用"。
func (s *GeminiCachedContentService) boundAccount(ctx context.Context, record *GeminiCachedContent) (*Account, error) {
	if s.compat == nil || s.compat.accountRepo == nil {
		return nil, errors.New("account repository not configured")
	}
	account, err := s.compat.accountRepo.GetByID(ctx, record.AccountID)
	if err != nil {
		if errors.Is(err, ErrAccountNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if account == nil {
		return nil, nil
	}
	if !IsGeminiExplicitCacheAccount(account) {
		return nil, errGeminiCachedContentAccountUnsupported
	}
	return account, nil
}

// GeminiCachedContentUpstreamModelResource 返回创建缓存时发往上游的模型资源名。
func GeminiCachedContentUpstreamModelResource(account *Account, mappedModel string) (string, error) {
	switch account.Type {
	case AccountTypeAPIKey:
		return "models/" + mappedModel, nil
	case AccountTypeServiceAccount:
		projectID := strings.TrimSpace(account.VertexProjectID())
		if projectID == "" {
			return "", errors.New("vertex project_id is required")
		}
		location := strings.TrimSpace(account.VertexLocation(mappedModel))
		if location == "" {
			location = vertexDefaultLocation
		}
		if !vertexLocationPattern.MatchString(location) {
			return "", fmt.Errorf("invalid vertex location: %s", location)
		}
		return fmt.Sprintf("projects/%s/locations/%s/publishers/google/models/%s", projectID, location, mappedModel), nil
	default:
		return "", fmt.Errorf("account type %s does not support explicit context caching", account.Type)
	}
}

// CreateUpstream 在账号上创建上游缓存。
func (s *GeminiCachedContentService) CreateUpstream(ctx context.Context, account *Account, req *GeminiCachedContentCreateRequest, mappedModel, publicID string, ttl time.Duration) (*GeminiCachedContentUpstream, error) {
	upstreamModel, err := GeminiCachedContentUpstreamModelResource(account, mappedModel)
	if err != nil {
		return nil, err
	}
	payload := make(map[string]any, len(req.payload)+3)
	for k, v := range req.payload {
		payload[k] = v
	}
	payload["model"] = upstreamModel
	payload["ttl"] = fmt.Sprintf("%ds", int64(math.Ceil(ttl.Seconds())))
	payload["displayName"] = geminiCachedContentUpstreamTagPrefix + publicID
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	base, err := s.apiBase(account)
	if err != nil {
		return nil, err
	}
	collectionURL, err := geminiCachedContentCollectionURL(account, base, mappedModel)
	if err != nil {
		return nil, err
	}
	respBody, err := s.doUpstream(ctx, account, http.MethodPost, collectionURL, body, geminiCachedContentUpstreamTimeout)
	if err != nil {
		return nil, err
	}
	upstream, err := parseGeminiCachedContentUpstream(respBody)
	if err != nil {
		return nil, err
	}
	if upstream.TotalTokenCount <= 0 {
		return nil, &GeminiCachedContentMalformedResponseError{Name: upstream.Name, Err: errors.New("missing usageMetadata.totalTokenCount")}
	}
	return upstream, nil
}

// PatchUpstream 把上游缓存的有效期改为自现在起 ttl。
func (s *GeminiCachedContentService) PatchUpstream(ctx context.Context, account *Account, record *GeminiCachedContent, ttl time.Duration) (*GeminiCachedContentUpstream, error) {
	resourceURL, err := s.upstreamResourceURL(account, record)
	if err != nil {
		return nil, err
	}
	seconds := int64(math.Ceil(ttl.Seconds()))
	body, _ := json.Marshal(map[string]any{"ttl": fmt.Sprintf("%ds", seconds)})
	respBody, err := s.doUpstream(ctx, account, http.MethodPatch, resourceURL+"?updateMask=ttl", body, geminiCachedContentMutationUpstreamTimeout)
	if err != nil {
		return nil, err
	}
	out := &GeminiCachedContentUpstream{Name: record.UpstreamName}
	if raw := gjson.GetBytes(respBody, "expireTime").String(); raw != "" {
		if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			out.ExpireTime = t
		}
	}
	return out, nil
}

// DeleteUpstream 删除上游缓存。
func (s *GeminiCachedContentService) DeleteUpstream(ctx context.Context, account *Account, record *GeminiCachedContent) error {
	resourceURL, err := s.upstreamResourceURL(account, record)
	if err != nil {
		return err
	}
	_, err = s.doUpstream(ctx, account, http.MethodDelete, resourceURL, nil, geminiCachedContentMutationUpstreamTimeout)
	return err
}

// upstreamResourceURL 返回 record 对应上游缓存资源的地址；失败时请求不会发出。
func (s *GeminiCachedContentService) upstreamResourceURL(account *Account, record *GeminiCachedContent) (string, error) {
	base, err := s.apiBase(account)
	if err != nil {
		return "", geminiCachedContentNotSent(err)
	}
	resourceURL, err := geminiCachedContentResourceURL(account, base, record.UpstreamName)
	if err != nil {
		return "", geminiCachedContentNotSent(err)
	}
	return resourceURL, nil
}

func geminiCachedContentNotSent(err error) error {
	return fmt.Errorf("%w: %w", ErrGeminiCachedContentRequestNotSent, err)
}

// doUpstream 调用上游缓存接口并返回 2xx 响应体，单次调用不超过 timeout。上游调用与客户端连接脱钩：客户端断开不会中途取消
// 已发出的创建 / 修改，调用方据结果完成落库、计费或清理。请求发出前的失败包装为 ErrGeminiCachedContentRequestNotSent。
func (s *GeminiCachedContentService) doUpstream(ctx context.Context, account *Account, method, target string, body []byte, timeout time.Duration) ([]byte, error) {
	if s.compat == nil || s.compat.httpUpstream == nil {
		return nil, geminiCachedContentNotSent(errors.New("gemini upstream client not configured"))
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, geminiCachedContentNotSent(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	switch account.Type {
	case AccountTypeAPIKey:
		apiKey := strings.TrimSpace(account.GetCredential("api_key"))
		if apiKey == "" {
			return nil, geminiCachedContentNotSent(errors.New("gemini api_key not configured"))
		}
		req.Header.Set("x-goog-api-key", apiKey)
	case AccountTypeServiceAccount:
		if s.compat.tokenProvider == nil {
			return nil, geminiCachedContentNotSent(errors.New("gemini token provider not configured"))
		}
		accessToken, err := s.compat.tokenProvider.GetAccessToken(ctx, account)
		if err != nil {
			return nil, geminiCachedContentNotSent(err)
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)
	default:
		return nil, geminiCachedContentNotSent(fmt.Errorf("account type %s does not support explicit context caching", account.Type))
	}
	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	resp, err := s.compat.httpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, geminiCachedContentResponseMaxBytes))
	success := resp.StatusCode >= 200 && resp.StatusCode < 300
	if err != nil {
		if success {
			return nil, &GeminiCachedContentMalformedResponseError{Err: err}
		}
		return nil, err
	}
	if !success {
		return nil, &GeminiCachedContentUpstreamError{StatusCode: resp.StatusCode, Body: respBody, UpstreamGateway: account.GeminiExplicitCacheUpstreamEnabled()}
	}
	return respBody, nil
}

// apiBase 返回 API Key 账号经地址校验后的上游根地址；Vertex 账号返回空串（地址由区域决定）。
func (s *GeminiCachedContentService) apiBase(account *Account) (string, error) {
	if account.Type != AccountTypeAPIKey {
		return "", nil
	}
	if s.compat == nil {
		return "", errors.New("gemini upstream client not configured")
	}
	return s.compat.validateUpstreamBaseURL(geminiCachedContentAPIBase(account))
}

func parseGeminiCachedContentUpstream(body []byte) (*GeminiCachedContentUpstream, error) {
	name := strings.TrimSpace(gjson.GetBytes(body, "name").String())
	if name == "" {
		return nil, &GeminiCachedContentMalformedResponseError{Err: errors.New("missing name")}
	}
	if !geminiCachedContentAIStudioName.MatchString(name) && !geminiCachedContentVertexName.MatchString(name) {
		return nil, &GeminiCachedContentMalformedResponseError{Err: fmt.Errorf("unexpected name %q", name)}
	}
	out := &GeminiCachedContentUpstream{
		Name:            name,
		TotalTokenCount: gjson.GetBytes(body, "usageMetadata.totalTokenCount").Int(),
	}
	if raw := gjson.GetBytes(body, "expireTime").String(); raw != "" {
		if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			out.ExpireTime = t
		}
	}
	return out, nil
}

func geminiCachedContentCollectionURL(account *Account, base, mappedModel string) (string, error) {
	switch account.Type {
	case AccountTypeAPIKey:
		base = strings.TrimRight(strings.TrimSpace(base), "/")
		if base == "" {
			return "", errors.New("gemini base url is required")
		}
		return base + "/v1beta/cachedContents", nil
	case AccountTypeServiceAccount:
		projectID := strings.TrimSpace(account.VertexProjectID())
		if projectID == "" {
			return "", errors.New("vertex project_id is required")
		}
		location := strings.TrimSpace(account.VertexLocation(mappedModel))
		if location == "" {
			location = vertexDefaultLocation
		}
		if !vertexLocationPattern.MatchString(location) {
			return "", fmt.Errorf("invalid vertex location: %s", location)
		}
		return fmt.Sprintf("https://%s/v1/projects/%s/locations/%s/cachedContents",
			vertexAPIHost(location), url.PathEscape(projectID), url.PathEscape(location)), nil
	default:
		return "", fmt.Errorf("account type %s does not support explicit context caching", account.Type)
	}
}

func geminiCachedContentResourceURL(account *Account, base, upstreamName string) (string, error) {
	switch account.Type {
	case AccountTypeAPIKey:
		if !geminiCachedContentAIStudioName.MatchString(upstreamName) {
			return "", fmt.Errorf("invalid upstream cached content name: %s", upstreamName)
		}
		base = strings.TrimRight(strings.TrimSpace(base), "/")
		if base == "" {
			return "", errors.New("gemini base url is required")
		}
		return base + "/v1beta/" + upstreamName, nil
	case AccountTypeServiceAccount:
		m := geminiCachedContentVertexName.FindStringSubmatch(upstreamName)
		if m == nil {
			return "", fmt.Errorf("invalid upstream cached content name: %s", upstreamName)
		}
		return fmt.Sprintf("https://%s/v1/%s", vertexAPIHost(m[1]), upstreamName), nil
	default:
		return "", fmt.Errorf("account type %s does not support explicit context caching", account.Type)
	}
}

// GeminiCachedContentView 返回客户端可见的缓存元数据。
func GeminiCachedContentView(record *GeminiCachedContent) map[string]any {
	view := map[string]any{
		"name":          record.PublicName(),
		"model":         "models/" + record.Model,
		"usageMetadata": map[string]any{"totalTokenCount": record.TotalTokenCount},
		"createTime":    record.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updateTime":    record.UpdatedAt.UTC().Format(time.RFC3339Nano),
		"expireTime":    record.ExpireTime.UTC().Format(time.RFC3339Nano),
	}
	if record.DisplayName != "" {
		view["displayName"] = record.DisplayName
	}
	return view
}

// GeminiExplicitCacheExclusions 返回显式缓存请求在 gemini 分组内需要排除的可调度账号。
// boundAccountID > 0 时只保留该账号；否则排除不支持显式缓存的账号。判定所需的凭据键
// （api_key、base_url、auth_mode、上游显式缓存声明）都在调度快照投影内，候选过滤一次算全；
// 选中后仍对完整账号复核。
func (s *GatewayService) GeminiExplicitCacheExclusions(ctx context.Context, groupID *int64, boundAccountID int64) (map[int64]struct{}, error) {
	accounts, _, err := s.listSchedulableAccounts(ctx, groupID, PlatformGemini, false)
	if err != nil {
		return nil, err
	}
	excluded := make(map[int64]struct{}, len(accounts))
	for i := range accounts {
		account := &accounts[i]
		keep := IsGeminiExplicitCacheAccount(account)
		if boundAccountID > 0 {
			keep = account.ID == boundAccountID
		}
		if !keep {
			excluded[account.ID] = struct{}{}
		}
	}
	return excluded, nil
}
