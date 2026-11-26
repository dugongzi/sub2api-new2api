package service

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/modelcatalog"
)

// anthropicLongContextMinContextWindow 是生成 `[1m]` 变体所需的最小上游上下文窗口。
// 低于该值说明上游侧并非 1M 窗口，生成变体只会让客户端请求到不可用的模型 ID。
const anthropicLongContextMinContextWindow = 900_000

// ExpandAnthropicLongContextModels 为 Anthropic 分组的模型列表补齐 `[1m]` 长上下文变体。
//
// 仅当某个可调度账号确实在上游报告了 ≥900k 上下文窗口时才追加 `<model>[1m]`：
// 客户端靠这个后缀请求 1M 窗口，服务端若没有同账号的上游事实就追加，会让请求
// 打到不支持的服务端而直接失败。分组配置了路由账号时只看这些账号。
//
// 与 W 的差异：W 用 Account.GetUpstreamModelMetadata 读取账号级上游模型快照，
// 本地改用等价的 modelcatalog.ReadSnapshot(account.Extra)；两者读的是同一个
// extra key（upstream_model_metadata），本地不额外回退内置目录。
func (s *GatewayService) ExpandAnthropicLongContextModels(ctx context.Context, group *Group, models []string) []string {
	var accounts []Account
	var err error
	if group != nil {
		accounts, err = s.accountRepo.ListSchedulableByGroupID(ctx, group.ID)
	} else {
		accounts, err = s.accountRepo.ListSchedulable(ctx)
	}
	if err != nil {
		return models
	}
	result := cloneStringSlice(models)
	seen := make(map[string]bool, len(models))
	for _, model := range models {
		seen[strings.ToLower(model)] = true
	}
	for _, model := range models {
		if strings.HasSuffix(strings.ToLower(model), claudeCodeLongContextModelSuffix) || strings.Contains(model, "*") {
			continue
		}
		var routedAccountIDs []int64
		if group != nil {
			routedAccountIDs = group.GetRoutingAccountIDs(model)
		}
		for _, account := range accounts {
			if !account.IsAnthropic() || !account.IsModelSupported(model) ||
				(len(routedAccountIDs) > 0 && !slices.Contains(routedAccountIDs, account.ID)) {
				continue
			}
			window, ok := upstreamModelContextWindow(&account, account.GetMappedModel(model))
			variant := model + claudeCodeLongContextModelSuffix
			if ok && window >= anthropicLongContextMinContextWindow && !seen[strings.ToLower(variant)] {
				result = append(result, variant)
				seen[strings.ToLower(variant)] = true
			}
		}
	}
	return result
}

// upstreamModelContextWindow 从账号持久化的上游模型目录快照读取模型上下文窗口。
// 快照来自上游模型同步，缺失或字段非法时返回 ok=false（不做内置目录回退，
// 避免在没有上游事实的情况下对外宣称长上下文）。
func upstreamModelContextWindow(account *Account, modelID string) (int64, bool) {
	if account == nil {
		return 0, false
	}
	snapshot := modelcatalog.ReadSnapshot(account.Extra)
	if snapshot == nil {
		return 0, false
	}
	descriptor, ok := snapshot.Models[strings.TrimSpace(modelID)]
	if !ok {
		return 0, false
	}
	var window int64
	if json.Unmarshal(descriptor["context_window"], &window) != nil || window <= 0 {
		return 0, false
	}
	return window, true
}
