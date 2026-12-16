package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const maxGeminiListModelsPageTokenLen = 4096

// GeminiListModelsQuery 表示 GET /v1beta/models 允许透传到 AI Studio 兼容上游的分页查询参数。
// 仅白名单放行 pageSize 与 pageToken，避免把客户端鉴权用的 ?key= 或其他任意参数透传给上游。
type GeminiListModelsQuery struct {
	PageSize  int
	PageToken string
}

// ParseGeminiListModelsQuery 校验并解析客户端传入的 pageSize 与 pageToken 查询参数。
// pageSize 允许为空或非负整数（0 表示沿用上游默认值）；pageToken 作为不透明游标仅拒绝控制字符与超长输入。
func ParseGeminiListModelsQuery(rawPageSize, rawPageToken string) (GeminiListModelsQuery, error) {
	var q GeminiListModelsQuery
	if rawPageSize != "" {
		n, err := strconv.Atoi(rawPageSize)
		if err != nil || n < 0 {
			return GeminiListModelsQuery{}, errors.New("pageSize must be a non-negative integer")
		}
		q.PageSize = n
	}
	if rawPageToken != "" {
		if !isSafeOpaquePageToken(rawPageToken) {
			return GeminiListModelsQuery{}, errors.New("invalid pageToken")
		}
		q.PageToken = rawPageToken
	}
	return q, nil
}

func isSafeOpaquePageToken(token string) bool {
	if len(token) > maxGeminiListModelsPageTokenLen {
		return false
	}
	for i := 0; i < len(token); i++ {
		b := token[i]
		if b < 0x20 || b == 0x7f {
			return false
		}
	}
	return true
}

func (q GeminiListModelsQuery) toURLValues() (url.Values, error) {
	if q.PageSize < 0 {
		return nil, errors.New("pageSize must be a non-negative integer")
	}
	if q.PageToken != "" && !isSafeOpaquePageToken(q.PageToken) {
		return nil, errors.New("invalid pageToken")
	}
	if q.PageSize == 0 && q.PageToken == "" {
		return nil, nil
	}
	values := url.Values{}
	if q.PageSize > 0 {
		values.Set("pageSize", strconv.Itoa(q.PageSize))
	}
	if q.PageToken != "" {
		values.Set("pageToken", q.PageToken)
	}
	return values, nil
}

func buildGeminiModelsEndpointURL(normalizedBaseURL, sanitizedPath string, query url.Values) (string, error) {
	u, err := url.Parse(normalizedBaseURL)
	if err != nil {
		return "", fmt.Errorf("invalid base_url: %w", err)
	}
	u.Fragment = ""
	u.ForceQuery = false
	u.Path = strings.TrimRight(u.Path, "/") + sanitizedPath
	u.RawPath = ""
	if len(query) > 0 {
		q := u.Query()
		for k, vals := range query {
			if len(vals) == 0 {
				continue
			}
			q.Set(k, vals[0])
		}
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func (s *GeminiMessagesCompatService) ForwardAIStudioGETWithQuery(ctx context.Context, account *Account, query GeminiListModelsQuery) (*UpstreamHTTPResult, error) {
	values, err := query.toURLValues()
	if err != nil {
		return nil, err
	}
	return s.forwardAIStudioGETWithQuery(ctx, account, "/v1beta/models", values)
}
