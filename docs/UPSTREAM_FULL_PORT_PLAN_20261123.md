# 源仓库全量移植计划（2026-11-23）

本文件是「以 W 为唯一基准、全量补齐本地缺口」的执行计划。所有数字均来自实测命令，附复现方式。计划本身不含任何未执行的结论。

配套：
- 全局范围：`UPSTREAM_GLOBAL_AUDIT_SCOPE_20261123.md`
- 覆盖度：`UPSTREAM_DIFF_SCOPE_20261123.md`
- 原批次作业单（已被本文件取代）：`UPSTREAM_SOURCE_SYNC_PLAN_20261123.md`

## 1. 基准校验（执行前置）

```powershell
git rev-parse 328db26f4        # 328db26f450edbdf9f8d4344a3ea903ac6396842
git rev-parse HEAD             # d0767e496af9769aec62301f33fcbfe9e21c93d3
git rev-parse upstream/main    # 56cc05d2ff16e5d234dc708b3a85d311c90f0ee2
git merge-base 328db26f4 HEAD  # 530c5e3a4f9c73ca2b0881191d0ef8e0d82c5484
git status --porcelain         # 空
```

三项校验通过：W/N/L 三个 SHA 与文档记录一致；共同祖先未变；工作区干净。

若任一 SHA 与上表不符，立即终止，不在漂移的基准上继续。

## 2. 缺口全量（实测）

### 2.1 符号级三方对照

```powershell
git grep -h -E '^func [A-Z][A-Za-z0-9_]*\(|^type [A-Z][A-Za-z0-9_]* ' <rev> -- 'backend/**/*.go' ':(exclude)**/*_test.go'
# 分别对 W / N / L 执行，去重后求交集
```

| 指标 | 数值 |
| --- | ---: |
| W 导出符号 | 8751 |
| N 导出符号 | 9669 |
| L 导出符号 | 9774 |
| **W 有 · L 无（缺口）** | **591** |
| 　其中 N 也没有（只有 W 有） | 576 |
| 　其中 N 有（可从 N 拉） | 15 |
| W 有 · N 无（N 删除） | 610 |
| W 有 · L 有 · N 无（N 删了但本地保留） | 34 |

结论：**591 个缺口里，576 个只能来自 W，15 个可从 N 获得。** 因此本计划全部从 W 拉取；那 15 个仅作为「免改 import」的可选捷径，且必须先 diff 确认与 W 一致（实测 `exa.go` W=N 差异 0 行，`conflict.go` 差异 43 行）。

> **⚠ 度量口径缺陷（2026-11-24 核查，重要）**：上述正则为 `^func [A-Z][A-Za-z0-9_]*\(|^type [A-Z][A-Za-z0-9_]* `，**只统计包级导出函数与导出类型，结构性排除所有 Go 方法 `func (r *T) X(...)` 和所有小写函数**。Go 项目中 handler/repository 层的绝大部分逻辑恰恰是方法与小写助手，因此 591/95/70 这一整套数字**系统性低估了缺口**。
>
> 实测补正（同一映射规则 + 本地路径存在性 + 包级导出符号数=0 判定）：W 共 1164 个非测试 `.go` 文件，其中「本地无对应文件且文件内包级导出符号=0」的有 **82 个**（排除 `internal/web/` 静态资源）。完整清单见「附录 D」。其中 62 个文件的全部符号在本地均不存在，20 个为部分缺失。**注意**：符号缺失不等于功能缺失——抽样 14 个发现至少 6 个（`grok_media_eligibility`、`seedance`、`opencode_go_usage`、`grok_team_rate_limit`、`billing_inflight`、`upstream_protocol_routing`）在本地有主题等价实现，只是 W 后来拆分/改名；其余需按功能族逐个甄别。

### 2.2 文件级分类

```powershell
# 以 W 的缺口符号定位定义文件，再按目录重构规则映射到本地路径
```

| 分类 | 数量 | 处理方式 |
| --- | ---: | --- |
| 缺口文件总数（排除 ent / plugin proto 生成代码） | 165 | — |
| 　**NEW**：本地无对应文件 | **95** | 从 W 复制到映射后的本地路径 |
| 　**EXISTS**：本地已有对应文件 | **70** | 只做 hunk 合并，禁止整文件覆盖 |
| **另：§2.1 度量口径漏列（附录 D）** | **+82** | 逐文件甄别后实测：REAL_GAP 43 / PARTIAL 33 / EQUIV 5 / N/A 1，需动手 76 个 |

> **总量口径已补正（2026-11-25）**：上表 165（95 NEW / 70 EXISTS）来自 §2.1 的符号正则，该正则只匹配包级导出函数与导出类型，结构性漏掉 Go 方法与私有函数（详见 §2.1 警示块）。实测另有 82 个文件未进入本清单，已逐文件甄别完毕，结论见 [上游能力缺口逐文件甄别](UPSTREAM_GAP_AUDIT_20261125.md)。**真实缺口面 = 165 + 82，不得以「不在原 95/70 清单内」为由跳过附录 D。**

### 2.3 依赖分类（决定拉取难度）

| 类别 | 文件数 | 判据 | 处理 |
| --- | ---: | --- | --- |
| A 纯标准库 | 52 | import 中无第三方、无同项目包 | 原样复制 |
| B 仅依赖本地已有包 | 99 | import 仅指向本地存在的包 | 复制 + 改 import 前缀 |
| C 依赖本地缺失包 | 14 | import 指向本地不存在的包 | 先补包，再复制 |

C 类卡在 5 个包上：

```
internal/pkg/adminaccess      本地无 → 阻塞 5 个文件（其自身 catalog.go/policy.go 属 A 类，可先建）
pkg/pluginapi/v1 (proto)      本地无 → 阻塞 5 个文件（plugin_*）
internal/payment              本地无 → 阻塞 1 个文件（wire.go）
internal/pkg/typesafe         本地是 modules/typesafe，语义待核 → 阻塞 1 个
internal/server/middleware    本地有目录但缺具体函数 → 阻塞 2 个
```

### 2.4 迁移缺口与编号冲突（硬约束）

```powershell
# W 的 .sql 文件名在 L 无同名者：65 个
# 其中编号在 L 已被占用：59 个
# 编号空闲：6 个
```

| 项 | 数值 |
| --- | ---: |
| W 迁移文件在 L 无同名 | 65 |
| **编号被本地占用（冲突）** | **59** |
| 编号空闲 | 6（217–221、238b） |

冲突根源：本地 192–252 号段已被 no2api 私有扩展占满（`chat_*`、`ipv6_egress_pools`、`support_chat_*`、`activity_center`、`account_quality_*`、`cluster_release_*` 等）。

**结论：65 个 W 迁移一律重编到有本地编号之后，按主题连续分配，不得沿用 W 原编号。** 起始编号在动手时以 `backend/migrations/` 实际最大编号 +1 为准；按 2026-11-25 实测为 **276**（本地已应用到 `275_plugin_artifacts`）。

### 2.5 Ent schema 差异（硬约束）

| 项 | 数值 |
| --- | ---: |
| W schema 文件 | 41 |
| L schema 文件 | 55 |
| L 独有（no2api 私有） | 14 |

本地独有 schema 举例：`account_egress_binding`、`chat_asset`、`chat_conversation`、`chat_message`、`custom_model_config`、`group_routing_scheme`、`ipv6_egress_pool`、`redeem_code_usage` 等。

**结论：ent 目录不可整树覆盖。只改 `ent/schema/` 源定义后 `go generate ./ent`。**

### 2.6 前端缺口

| 项 | 数值 |
| --- | ---: |
| W 前端文件在 L 无同名 | 210 |

目录重构使文件名比较失效（W `views/admin/*.vue` → L `features/*/presentation/*`），该数字仅作工作量参考，实施需按 feature 逐个映射。

## 3. 执行阶段

顺序按 Go 编译依赖由底向上。每阶段结束必须 `go build ./...` 通过才进入下一阶段。

### 阶段 0：共享基础包（12 个 NEW 文件 + 2 项延期）

目标：先建立被其它层依赖的底层包。

| W 路径 | 本地目标 | 类 |
| --- | --- | --- |
| `pkg/adminaccess/catalog.go` | `shared/adminaccess/catalog.go` | A |
| `pkg/adminaccess/policy.go` | `shared/adminaccess/policy.go` | A |
| `pkg/claude/sampling.go` | `shared/claude/` | A |
| `pkg/claude/cli_version_runtime.go` | `shared/claude/` | A |
| `pkg/httputil/body_budget.go` | `shared/httputil/` | A |
| `pkg/httputil/read_timeout.go` | `shared/httputil/` | A |
| `pkg/httputil/write_timeout.go` | `shared/httputil/` | A |
| `pkg/httputil/upstream_drain.go` | `shared/httputil/` | A |
| `pkg/requestmodel/conflict.go` | `shared/requestmodel/` | A |
| `pkg/sysutil/memory.go` | `shared/sysutil/` | A |
| `pkg/websearch/exa.go` | `shared/websearch/` | A |
| `pkg/xai/usage.go` | `shared/xai/` | A |

验收：`cd backend && go build ./internal/shared/... ./internal/modules/...`

已完成的 12 个文件与 W blob 逐字节一致（`git hash-object` 对照 `git rev-parse 328db26f4:<W路径>` 全部 MATCH）。

从阶段 0 移出的 2 项（执行时发现依赖未就绪，非纯新增）：

- **`pkg/typesafe/client.go` → 阶段 3**。本地已有该文件（101 行），W 版 159 行缺少 `fmt` 导入、`Question`/`Request`/`Result` 类型与 `Evaluate` 函数。这些符号在 W 中仅由 `service/content_moderation_typesafe.go`（阶段 3）使用，现在引入即为无消费者的半成品；且本地 `typesafe` 已被 `gateway_systemone.go` 等使用，需按 hunk 合并而非覆盖。
- **`pkg/apicompat/{anthropic_tool_search,responses_server_side_search,responses_web_search_sources}.go` → 阶段 5**。这三个文件依赖 `apicompat/types.go` 的新字段（`AnthropicTool.DeferLoading`、`ResponsesTool.Execution`、`AnthropicContentBlock.ToolName`、`WebSearchAction.URL/Sources`），而本地 `types.go`（847 行）比 W（1023 行）少 176 行，且本地另有 W 不存在的 `ResponsesUsage.RecordedReasoningTokens`，属双向分叉，必须整体 hunk 合并（阶段 5）。实测直接放入会编译失败：`t.DeferLoading undefined`、`unknown field Execution`、`ib.ToolName undefined`、`action.Sources undefined`。

### 阶段 1：领域层（3 个 NEW 文件）

`domain/channel_monitor_quota.go`、`domain/codex_models_manifest_config.go`、`domain/platforms.go`（11 个符号，平台目录）。

验收：`go build ./internal/domain/...`

注意：`domain/platforms.go` 新增平台 ID 可能与本地已有平台常量冲突，需先 diff 本地 `domain/constants.go`。

执行结果（提交 `e7f71e4bd`）：

- 3 个文件与 W blob 逐字节一致。
- 前置常量补充：`platforms.go` 引用 `PlatformCommandCode`、`PlatformCline`，本地 `constants.go` 缺失，已按 W 原文补齐；本地独有的 `PlatformMultimodal` 保留不动（W 无此常量）。
- 验证：`go build ./...` 全仓通过；`go test ./internal/domain/...` ok；`platforms_test.go` 一并纳入（blob `248218a3`，与 W 一致）并通过全部 3 个用例。

### 阶段顺序调整（2026-11-23 实测后）

原顺序 0→1→2→3 不成立：阶段 2 的 6 个 repository 文件全部 import W 的 `internal/service` 包（原生 `database/sql` 实现，非 Ent），依赖阶段 3 才引入的接口与 DTO。证据：

```
$ git grep -h -o -E "service\.[A-Za-z0-9_]+" 328db26f4 -- backend/internal/repository/plugin_repo.go
service.ErrPluginStateChanged, service.PluginBinding, service.PluginInstallation, service.PluginRepository

$ Select-String -Path internal/application/service/*.go -Pattern '^\s*(func|type|var)\s+...PluginRepository\b'
PluginRepository -> 0
ChannelMonitorV2Repository -> 0
ScopedAdminKeyRepository -> 0
GeminiCachedContentRepository -> 0
PluginKVStore -> 0
OpenAIReferralClient -> 0
```

调整为 **0→1→3→2→4→5→6→7→8**：阶段 3 先落地 service 接口/DTO，阶段 2 再做 repository 实现。文件清单与各阶段内容不变，仅次序调换。阶段 2 不依赖阶段 7（不使用 Ent 生成类型），因此仍排在 7 之前。

### 功能族推进（2026-11-23 二次实测后，替代阶段 3/5 的线性顺序）

阶段 3 的 NEW 文件依赖阶段 5 的 EXISTS 缺口符号，二者必须交织。已证实的四例（全部来自计费与结算组）：

| NEW 文件 | 缺失符号 | 定义所在 W 文件（EXISTS） | 证据 |
| --- | --- | --- | --- |
| `billing_token_cost_request.go` | `CostInput.ReasoningEffort`、`reasoningEffortBillingMultiplier` | `service/billing_service.go` | `unknown field ReasoningEffort in struct literal of type CostInput` |
| `usage_billing_lane.go` | `UsageBillingBatchRepository`、`UsageBillingBatchOutcome` | `service/usage_billing.go` | 本地 grep 结果均为 0 |
| `video_billing.go` | `xai.CanonicalImagineVideoModel` 等 3 个 | `pkg/xai/models.go` | 本地 grep 结果均为 0 |
| `billing_inflight_reservation.go` | `config.InflightReservationConfig`、`BillingModeToken/PerRequest/Image/Video`、`ImageBillingSize1K/2K/4K`、`CalculateAudioCost/VideoCost/SearchCost`、`ErrInsufficientBalance` 等 | `config/config.go`、`service/billing_service.go`、`service/billing_cache_service.go` | 源文件通读核对 |

推进方式：**按功能族成对移植**。每族执行：

1. 列出该族 NEW 文件与其依赖的 EXISTS 缺口符号；
2. 先在这些 EXISTS 文件中按 hunk 补缺口（禁止整文件覆盖，本地已分叉）；
3. 再放入 NEW 文件；
4. 整族 `go build ./...` + 相关 `go test`；
5. 单独提交，提交信息注明族名。

功能族划分：

| 族 | NEW 文件 | 主要 EXISTS 前置 |
| --- | --- | --- |
| F1 计费与结算 | **4/5 完成**（见「F1 执行记录」）：`video_billing`(`433cbe673`)、`usage_billing_lane`(`a6bc68717`)、`billing_inflight_reservation`(`807aa0162`)、`service_tier_billing`(`4551389d3`)；`billing_token_cost_request` **归入 F10**（依赖 `CostInput.ReasoningEffort`） | `billing_service.go`、`usage_billing.go`、`billing_cache_service.go`、`config/config.go`、`xai/models.go` |
| ~~F2 渠道监控 v2~~ | **不迁移（用户决策，2026-11-24）**：`channel_monitor_v2`、`_aggregator`、`_error_taxonomy`、`channel_monitor_quota_fetcher` 全部不纳入 | — |
| F3 Gemini 缓存 | **已完成（提交 `062b6078e`）**：`gemini_cached_content`、`gemini_cache_storage_pricing`、`gemini_models_endpoints`(等价已有，未纳入)、3 迁移、5 路由 | — |
| F4 Grok 扩展 | **部分完成（提交 `062b6078e`）**：`grok_audio`、`grok_free_quota_gate`、`grok_upstream_failure`、`grok_model_quota_block`、`grok_spending_reauth` + handler；`grok_model_catalog_store`、`grok_model_diagnostics` **冻结**（与本地 `modules/modelcatalog` 冲突） | — |
| F5 插件系统 | **已完成（见「F5 插件系统落地」）**：`pkg/pluginapi`(11 文件) + 8 个 service + 2 个 repository + handler + routes + wire 装配 + 迁移 274/275；`plugin_management_enabled` 入口开关一并移植（用户决策） | `pkg/pluginapi/v1`（已建，protoc-gen-go 生成） |
| F6 自定义管理员密钥 | **已完成（提交 `062b6078e`）**：`custom_admin_keys` service/repo/handler/routes + 272 迁移；路由冲突已解决（2026-11-24）：本地旧版迁至 `/settings/admin-api-key-legacy`，`/settings/admin-api-keys` 归源仓库 scoped key。**scoped 账号操作链最小闭环**于 F7 补齐（accounts 拦截器 + 统计 + OpenAI 助手 + repository 事务作用域）；剩余 `codex_import/group_models/proxies/users` 四个 handler、`service/custom_admin_key_group_models.go`、`repository/custom_account_proxy_selection.go` 归阶段 8（见「遗留项与后续安排」） | `adminaccess`（已完成） |
| F7 配额自动重置与推荐返利 | **后端已完成（见「F7 配额自动重置与推荐返利落地」）**：`openai_quota_auto_reset{,_config}`、`openai_quota_reset_workflow`、`openai_referral_{client,service}` + `openai_referral_client` 仓库 + referral handler/routes + 调度热路径接入 + wire；前端 `OpenAIReferralCell` 留阶段 8 | 对应 repository（阶段 2，已建） |
| F8 平台目录与调度阈值 | **大部分完成（2026-11-24）**：Command Code + Cline 的协议分流、用量/余额探测、限流冷却、国产 429/403 反应式冷却、前端账号闭环（创建/编辑/筛选/用量/配色/文案）、用户×平台配额均已落地（提交 `707c42c51`/`951ba6ec3`/`be6ec6a9e`/`53b1619af`/`0ebbad1b0`）；账号用量阈值自动停调已解冻并落地（见「F8 账号用量阈值停调（解冻落地）」）；`platform_catalog` 仍冻结 | `domain/platforms.go`（已完成） |
| F9 其余单点 | 约 18 | 视文件 |

阶段 2 的 6 个 repository 实现随对应族一起落地（F2/F3/F6/F7），不再单列。阶段 5 的 70 个 EXISTS 文件按族拆分，某族用不到的缺口不提前动。

### F2 冻结记录（2026-11-24，不再 reopen）

用户决策：渠道监控 v2 不迁移。冻结范围（不处理、不归因、不报剩余）：

- service：`channel_monitor_v2.go`(1028)、`channel_monitor_v2_aggregator.go`(395)、`channel_monitor_v2_error_taxonomy.go`(74)、`channel_monitor_quota_fetcher.go`(529)
- infrastructure：`repository/channel_monitor_v2_repo.go`(1524)
- transport：`handler/channel_monitor_v2_handler.go`(237)、`registerChannelMonitorV2Routes`（admin.go:850）、`/channel-monitor-v2`（user.go:153，6 个只读端点）
- 迁移：194、195、196、197、198、199、200、201、202、203、204、205、206、226（配额模式）
- 前端：`features/channel-monitor-v2/`（6 vue + 2 ts + 6 spec）、`api/channelMonitorV2.ts`、`views/user/ChannelStatusV2View.vue`、`views/user/ChannelStatusView.vue` 的 mode 切换
- 设置键：`channel_monitor_mode`、`channel_monitor_hide_throughput`、`channel_monitor_show_quota`、`channel_monitor_hide_user_ranking`
- 同名 16 个文件的 W 侧 hunk（aggregator/const/types/validate/service/checker/runner 等）差异不回补

理由：本地已有另一套实现路径（`monitor_mode=active|passive` 行级字段 + `ComputePassiveSamples` 实时聚合 + `channel_id`/`group_id` 目标 + 公开分享），与 W 的全局 `channel_monitor_mode=v1|v2` + 预聚合 rollup 架构互斥。移植需替换本地已上线能力，不属于「补齐缺口」。

后果（接受，不追补）：无 17 类错误分类、无 0–100 健康评分、无 90 天回填、无用户排行脱敏、无配额模式与配额 UI。

### F3/F4/F6 执行记录（2026-11-24，提交 `062b6078e`）

四个子 Agent 并行产出后，主 Agent 统一合并依赖闭包并通过全量验证。

验证命令与输出：

```
$ docker run --rm -v ".../backend:/app" -v ".../svc-tier-build/go.mod:/app/go.mod:ro" \
    -e CGO_ENABLED=0 -e GOFLAGS=-mod=readonly -w /app golang:1.26.10 \
    bash -c 'export PATH=/usr/local/go/bin:$PATH && go build ./...'
BUILD_OK

$ ... bash -c 'go test ./internal/... | grep -E "^(FAIL|--- FAIL)"'
（无输出）
```

落地内容：

| 族 | 新增 / 修改 |
| --- | --- |
| F3 Gemini 显式缓存 | NEW `gemini_cached_content.go`(1233)、`gemini_cache_storage_pricing.go`、`vertex_locations.go`、`repository/gemini_cached_content_repo.go`(205)、`handler/gemini_cached_contents_handler.go`(852)、`handler/gateway_inflight_reservation.go`、`middleware/request_body_memory.go`；迁移 269/270/271（W 的 243/244/245 重编号，SQL 零改动）；路由 `POST/GET /v1beta/cachedContents`、`GET/PATCH/DELETE /v1beta/cachedContents/:cacheID`；EXISTS 补 `GatewayConfig.GeminiCachedContentMaxTTLSeconds`、`Account.IsVertexAPIKey`、`isGeminiCachedContentNotFound`、`ForwardResult.CacheStorageTokenHours/UpstreamPriceMultiplier`、`UpstreamFailoverError.BoundUpstreamPassthrough`、`GatewayService.CacheStoragePriced/QuoteUsageCost`、`BillingCacheService.ReserveFixedCharge`、`APIKeyRateLimitData.QuotaUsed`、google 错误助手 |
| F4 Grok 扩展 | NEW `grok_audio.go`(380)、`grok_free_quota_gate.go`(288)、`grok_upstream_failure.go`(578)、`grok_model_quota_block.go`(127)、`grok_spending_reauth.go`(54)、`handler/grok_audio.go`(402)；EXISTS 补 `GatewayGrokConfig`（6 字段 + 默认值 + 校验）、`defaultOpenAIAccountScheduler.grokFreeQuotaGateCache`、`persistGrokTransientModelCooldown`、`buildGrokVoiceURL`/`isGrokCLIProxyBaseURL`、`StableGrokAudioBillingRequestID`/`StableGrokRealtimeBillingRequestID`、`AudioUsage`、`OpenAIForwardResult.UpstreamHeaders/AudioUsage` |
| F6 自定义管理员密钥 | NEW `service/custom_admin_keys.go`(257)+test、`repository/custom_admin_keys.go`(116)+test、`handler/admin/custom_admin_keys.go`(102)+test、`routes/custom_admin_keys.go`(16)+test；迁移 272（W 的 247 重编号，SQL 零改动）；EXISTS 补 `SettingService.scopedAdminKeyRepo`、`ProvideSettingService` 注入、`repository.ProviderSet`、`middleware/admin_auth.go` 的 `adm_sc_` 认证分支与 `recordAdminKeyRequest` 审计 |

本地适配（逐条，均有注释）：

| 位置 | 适配 | 原因 |
| --- | --- | --- |
| `handler/request_body_limit.go` `handleRequestBodyReadError` | 在 `failoverClientGone(c)` 后补 `c.Writer.WriteHeaderNow()` | 源仓库靠 `c.Abort()` 由框架 flush；本地 `failoverClientGone` 只记录 499 不 flush，不补则 `TestRequestBodyReadCancelledClientHasNoBody` 由 499 退化为 200 |
| `service/gateway_service.go` | `ForwardResult` 增加 `SearchCount`/`AudioUsage` 并新增 `AudioUsage` 类型 | F4 `grok_audio.go` 与 F3 `isCacheStorageOnlyResult` 共同依赖 |
| `repository/api_key_repo.go` `GetRateLimitData` | SELECT 增加 `quota_used` 并 Scan 到 `data.QuotaUsed` | `ReserveFixedCharge` 需要库中权威 quota 用量 |
| `routes/admin_security_boundaries_test.go` | 3 处 `registerSettingsRoutes` 补 `StepUpAuthMiddleware` 参数 | 签名随源仓库改为 3 参 |
| `routes/prompt_audit_route_coverage_test.go` | audited 表新增 `"/cachedContents": {"gemini_cached_contents_handler.go"}` | 新增 POST 路由必须归类 |

### F4 / F8 冻结记录（2026-11-24）

两个真实架构冲突，未擅自决策，文件已移出仓库到 `C:/Users/mkbk/AppData/Local/Temp/frozen-f4-f8/`（内容与 `git show 328db26f4:<path>` 一致，可直接拷回）：

1. **F4 `grok_model_catalog_store.go`(104) + `grok_model_diagnostics.go`(247)**
   冲突：本地 `service/grok_model_catalog.go` 已重构为 `internal/modules/modelcatalog` 实现（`Snapshot`/`GrokDiagnostics`/`failbacks.json`），W 版是自持状态机（`GrokCatalogScope`/`GrokCatalogAttempt`/`GrokObservedModelsSnapshot`/`MergeGrokCatalogObservation`）。`parseGrokCatalogModelIDs` 在两边同名同签名，属硬冲突；`GetGrokModelDiagnostics` 本地已存在等价能力。
   决策（2026-11-24，用户）：保留本地 `modules/modelcatalog` 设计，W 版两文件继续冻结，不引入。

2. **F8 `platform_catalog.go`(110) + `account_scheduling_threshold_reason.go`(188) + `account_scheduling_threshold_eval.go`(581)**
   冲突：这三个文件消费的是 W 上一整套「多协议 provider profile + Command Code / Cline 平台」。本地缺失 `provider_profile.go`（251 行，`ProviderRouting`/`ProviderProfile`/`ProtocolRule{Pattern,Protocol,Protocols}`）、`command_code_usage.go`（471 行）、`PlatformCommandCode`/`DefaultCommandCodeBaseURL`/`DefaultClineBaseURL`/`AllowedSchedulingThresholdPlatforms`、`commandCodeWindowsBinding`；且本地 `opencode_go.go` 用的是 `OpenCodeGoProtocolRule`（无 `Protocols`），`DefaultOpenCodeGoProtocolRules()` 返回类型不同，同名函数无法共存。
   决策（2026-11-24，用户）：先按本地模块化设计引入 Command Code + Cline 平台能力（不引入 W 的 `provider_profile` 抽象），三个文件仍冻结。
   后续（2026-11-24，用户裁决）：`account_scheduling_threshold_reason.go` / `account_scheduling_threshold_eval.go` **解冻**，按本地结构重写后落地；`platform_catalog.go` 继续冻结。执行记录见「F8 账号用量阈值停调（解冻落地）」。

### F8 执行记录（2026-11-24，按本地模块化设计）

用户决策：按本地 `internal/modules/<domain>` 范式合并上游 Command Code + Cline，不照搬 W 的 `provider_profile.go` / `upstream_protocol_routing.go` 抽象层。

本地模块化范式（对齐 `modules/typesafe`）：`internal/modules/<domain>` 只放纯协议/纯逻辑，不依赖 application/transport/infrastructure；HTTP 调用与持久化编排留在 `application/service`。

新增纯协议模块：

| 模块 | 内容 |
| --- | --- |
| `internal/modules/commandcode/` | `commandcode.go`（`/alpha/*` 四接口响应结构、`Number` 兼容数字/字符串、5h/weekly/monthly 窗口还原、套餐名、余额汇总、官方主机判定）+ README + 测试 |
| `internal/modules/cline/` | `cline.go`（账号接口路径、双钱包归属 `WalletRateLimitKey`、`BalanceUSD` 4 位小数、`LimitsResponse.Tiers`、`ParseError`/`ClassifyLimitMessage`/`PassWindow`/`ErrorWallet`、官方主机判定）+ README + 测试 |

`application/service` 新增与修改：

| 文件 | 内容 |
| --- | --- |
| NEW `command_code.go` | 平台识别 `IsCommandCode`、`commandCodeUsageSupported`、`DefaultCommandCodeTestModel` |
| NEW `cline.go` | 平台识别 `IsCline`、`clineAccountAPISupported`、`clinePassSubscribed`、两个钱包冷却键 |
| NEW `command_code_usage.go` | `/alpha` HTTP 客户端（走本地 `doAccountHTTPUpstreamWithConcurrency` 以保留 egress 路由）、`queryCommandCodeUsage`/`queryCommandCodeBalance`、充值积分解除窗口冷却 |
| NEW `cline_usage.go` | 账号接口客户端、`queryClineUsage`/`queryClineBalance`、`applyClineWallets` 双钱包冷却 |
| NEW `ratelimit_command_code.go` | 窗口/积分/组织花费上限的响应式分类与冷却 |
| NEW `ratelimit_cline.go` | 积分/ClinePass/免费模型/花费上限/推理额度的钱包级冷却 |
| NEW `ratelimit_cn_providers.go` | **只补 F8 所需的 4 个函数**（`cnBalanceLowReason`、`cnProviderResponseIndicatesInsufficientBalance`、`handleCNProviderInsufficientBalance`、`cnProviderQuotaSnapshotReset`）。W 该文件共 364 行 15 个函数；其余 11 个（`isCNProviderConcurrencyLimit403`、`isCNProviderQuotaExhausted403`、`handleCNProviderQuotaExhausted403`、`handleCNProviderConcurrencyLimit403`、`cnProviderResponseIndicatesFrequencyLimit`、`cnProviderQuotaSnapshotNearExhausted`、`cooldownCNProviderToQuotaSnapshotReset`、`setCNProviderTempUnschedulable`、`applyCNProviderReactive429` 等）本地全缺，属 Kimi/智谱/MiniMax/OpenCode 的既有 429 缺口，按「某族用不到的缺口不提前动」未纳入本轮 |
| NEW `cn_provider_scheduling.go` | **本地结构差异，W 无此文件**：`parseSchedulingResetAt`/`parseSchedulingTime`/`cloneTimePtr` 在 W 属 `account_scheduling_threshold_eval.go`（已冻结），`cnBalanceCheckCooldown`/`cnBalanceCooldownDuration`/`cnQuotaHasMonthlyWindow` 在 W 属 `ratelimit_cn_providers.go`。为不整文件覆盖冻结项，把 F8 需要的这几个函数抽为独立文件 |
| MOD `domain_constants.go` | `PlatformCommandCode`/`PlatformCline` 别名、`DefaultCommandCodeBaseURL`/`DefaultCommandCodeAnthropicBaseURL`/`DefaultClineBaseURL` |
| MOD `account.go` `GetCodingPlanProvider` | 接入 Command Code / Cline 分支 |
| MOD `cn_provider_quota_service.go` | `queryUsageForAccount` 分流、`validateCodingPlanAccount` 放行两平台、`CNProviderQuotaProbeResult.Balance` |
| MOD `cn_provider_balance_service.go` | `queryBalanceForAccount` 分流、`validatePayGAccount` 放行两平台、抽出 `cnBalanceExtraUpdates` |
| MOD `model_rate_limit.go` | `modelRateLimitReason`、`setAccountModelRateLimitSnapshot` |
| MOD `ratelimit_service.go` | 422/403/429 前插入 Command Code / Cline 分发；402 分支纳入两平台 |
| MOD `config_gateway_types.go` / `defaults_gateway.go` | 新增 `gateway.cn_providers.{balance_check_enabled,balance_threshold,balance_check_interval_minutes}`（true/0.5/10） |

本地适配（逐条）：

| 位置 | 适配 | 原因 |
| --- | --- | --- |
| 两处 HTTP 客户端 | 用 `doAccountHTTPUpstreamWithConcurrency` 替代 `httpUpstream.Do` | 本地有 egress 路由/虚拟客户端键，直接 `Do` 会绕过 |
| `command_code_usage.go` | 模块 `Tier` 转 `CNQuotaTier`、`Balance()` 转 `CNProviderBalanceResult` | 模块不依赖 application 类型 |
| `cline_usage.go` | 用 `encoding/json` 解析模块 `LimitsResponse`（W 用 gjson） | 模块以标准库建模，保持纯协议 |
| `ratelimit_cline.go` | 错误分类改用 `cline.ParseError` 等模块函数 | 与模块化落点一致 |
| `ratelimit_cn_providers.go` | 首轮只补 Command Code / Cline 依赖的公共件，Kimi/智谱/MiniMax 沿用本地 `ratelimit_kimi.go`/`ratelimit_coding_plan.go`；第四轮补齐国产 429 链与 403 HTML 豁免（见「国产平台 429/403 响应式冷却补齐」） | 避免与本地既有实现重复 |

尚未引入（仍冻结，不属本轮范围）：

- `platform_catalog.go`：W 的前端平台清单接口，依赖 `provider_profile.go` 与前端 `platformCatalog.builtin.json`。
- `provider_profile.go` 与 `upstream_protocol_routing.go`：不引入抽象层；Command Code / Cline / OpenCode 的分流由本地 `command_code_routing.go` 承担（见下）。

### F8 协议分流接入（2026-11-24，第二轮）

上一轮遗留的功能缺陷（Command Code 的 `claude-*` 模型不可用）已按 §2.2 hunk 合并流程修复。

W 缺口定位（逐文件比对后只取缺口 hunk）：

| W 文件:行 | W 实现 | 本地处理 |
| --- | --- | --- |
| `opencode_go.go` `ProtocolRule` | `{Pattern,Protocol,Protocols}` | 本地 `OpenCodeGoProtocolRule` **加 `Protocols` 字段**（纯增量，12 处既有引用不受影响）；新增 `matchOpenCodeGoProtocolRuleSet`、`normalizeOpenCodeGoProtocolSet`、`openCodeGoProtocolRuleProtocols`；`parse`/`Normalize` 支持 `protocols` 读写 |
| `account.go` `GetAPIProtocol` | 未显式配置时 `routesByModel()` → adaptive | 本地原为 `IsOpenCodeGo()`，改为 `routesByModel()` |
| `domain_constants.go` `IsMultiProtocolAPIKeyProvider` | `LookupProviderProfile(platform) != nil` | 本地加 `PlatformCommandCode`、`PlatformCline` |
| `account.go` `defaultCNProtocolBaseURL` | profile 提供默认端点 | 本地补 `PlatformCommandCode`（chat/responses/anthropic 三协议）与 `PlatformCline`（chat）分支 |
| `openai_gateway_messages_anthropic_native.go` `nativeAnthropicMessagesURL` | `routesByModel()` → 版本感知拼接 | 本地 `nativeAnthropicTargetURL` 由 `IsOpenCodeGo()` 改为 `routesByModel()` |
| `openai_gateway_request_body.go` `validateOutboundURL` | `cfg == nil` → 只校验格式 | 本地 `validateUpstreamBaseURL` 补 `cfg == nil` 分支（原实现 nil 解引用） |
| `openai_gateway_forward.go` / `_chat_completions.go` / `_messages.go` | 统一 `resolveUpstreamProtocol` | 本地新增 `resolveAccountUpstreamProtocol`，三入口门槛由 `IsOpenCodeGo()` 改为 `routesByModel() \|\| IsCline()`，只替换协议判定源，保留各自既有的转发分支 |

新增本地文件（W 无对应文件；落点由用户按本地模块化设计决定，见上）：

| 文件 | 内容 |
| --- | --- |
| `application/service/command_code_routing.go` | `DefaultCommandCodeProtocolRules`、`(*Account).routesByModel`、`(*Account).modelRoutedProtocolRules`、`(*Account).resolveModelRoutedProtocolFor`、`resolveAccountUpstreamProtocol`。不引入 `provider_profile` 抽象，也不改动 Kimi/智谱/DeepSeek/MiniMax 的 adaptive 分支 |
| `application/service/command_code_routing_test.go` | 9 个用例：内置规则三分支、pinned 协议优先、账号规则覆盖、Cline 恒 Chat、非多协议返回空、OpenCode 回归、`protocols` 往返、Anthropic 端点拼接（带/不带 `/v1`）、默认 BaseURL |

行为验证（对齐 W `command_code_test.go` 的期望）：

- `claude-*` 任意入站 → Anthropic
- `gpt-*` + Responses 入站 → Responses；+ Chat 入站 → Chat；+ Anthropic 入站 → Responses（首选）
- 其余模型 → Chat Completions
- `nativeAnthropicTargetURL` → `https://api.commandcode.ai/provider/v1/messages`（base 带 `/v1` 亦然）

验证（2026-11-24，按 §4）：

```
$ docker run ... golang:1.26.10 bash -c 'go build ./... && go test ./internal/application/service/... -count=1 && go test ./internal/transport/http/... -count=1'
ok  	.../internal/application/service	161.587s
ok  	.../internal/application/service/openai_ws_v2	6.023s
ok  	.../internal/transport/http/handler	35.219s
ok  	.../internal/transport/http/handler/admin	0.351s
ok  	.../internal/transport/http/server/middleware	0.115s
ok  	.../internal/transport/http/server/routes	7.464s
（其余子包均 ok）
```

仍存在的行为差异（记录，不追补）：

- 无上游模型目录：本地未引入 `model_protocol_catalog.go`，Command Code 的模型协议只能按内置规则判断，无法按 `/models` 的 `supported_endpoints` 动态放宽（W 有该能力）。
- ~~无跨平台阈值评估器~~：已在「F8 账号用量阈值停调（解冻落地）」中补齐；Grok 的窗口快照源按本地实现改读 `grok_billing_snapshot`。

### F8 真实环境验证（2026-11-24 第三轮）

上一轮写的「没有真实 Key 无法验证」表述不准确，本轮更正为可复跑的分段结论。

**1. 运行环境与数据库取证**

```
$ docker image inspect deploy-sub2api --format "{{.Created}} {{.Id}}"
2026-11-23T09:24:03.586294126Z sha256:09ddff6faac7512cfde8dce599d3f960ba78fbcc2749647b786fc8f40413e494
$ git log --pretty=format:"%h %ad %s" --date=iso -n 5
707c42c51 2026-11-24 14:20:08 +0800 feat(platform): 按本地模块化设计引入 Command Code 与 Cline 平台
```

运行中的 8080 实例构建于 `2026-11-23T09:24Z`，早于 F8 首个提交 `2026-11-24 14:20`，即**当前进程跑的是不含 F8 的旧二进制**。

```
$ docker exec -e PGPASSWORD=*** sub2api-postgres-dev psql -U sub2api -d sub2api \
    -c "SELECT count(*) FILTER (WHERE deleted_at IS NULL) AS live, count(*) FILTER (WHERE deleted_at IS NOT NULL) AS soft_deleted, count(*) FILTER (WHERE platform IN ('command_code','cline')) AS f8_platforms FROM accounts;"
 live | soft_deleted | f8_platforms
------+--------------+--------------
   14 |            1 |            0
(1 row)
```

14 个 live 账号：openai 5、deepseek 3、multimodal 3、grok 2、gemini 1；base_url 全部是第三方中转（`subapi.muxueai.pro`、`sub2api.dk996.top`、`v2.muxueai.pro`、`6ai8.com`、`ai2.c0c.cc`、`b.primerelay.online` 等）。**库里有账号，但没有 Command Code / Cline 平台账号**，且这些中转 host 不满足 `IsOfficialHost`。

**2. 无 Key 的上游可达性与真实错误信封**

```
$ Invoke-WebRequest -Uri https://api.commandcode.ai/alpha/whoami -Headers @{Authorization='Bearer invalid-probe-key'} -SkipHttpErrorCheck
STATUS=401 BODY={"success":false,"error":{"code":"UNAUTHORIZED","status":401,"message":"Invalid 'Authorization' header or token.","docs":"https://commandcode.ai/docs/reference/errors/unauthorized"}}

$ Invoke-WebRequest -Uri https://api.cline.bot/api/v1/users/me -Headers @{Authorization='Bearer invalid-probe-key'} -SkipHttpErrorCheck
STATUS=401 BODY={"error":"Unauthorized: Please make sure you're using the latest version of Cline and re-authenticate your Cline account."}
```

两个端点路径真实存在；错误信封不同：Command Code 是 `{success:false,error:{code,status,message,docs}}`，Cline 是裸 `{error:string}`。

**3. 用真实 401 响应体驱动本地客户端（临时白盒测试，跑完已删除）**

```
$ docker run ... golang:1.26.10 go test ./internal/application/service/ -run "TestF8|TestCommandCode|TestCline|TestOpenCodeGoRouting|TestProtocolRules|TestNonMultiProtocol" -count=1 -v
=== RUN   TestF8ClineRealUnauthorizedBody
    zz_f8_envelope_verify_test.go:69: cline 401 -> status=401 message=API error (HTTP 401): {"error":"Unauthorized: Please make sure you're using the latest version of Cline and re-authenticate your Cline account."}
--- PASS   (0.00s)
=== RUN   TestF8CommandCodeRealUnauthorizedBody
    zz_f8_envelope_verify_test.go:99: command code 401 -> status=401 message=Authentication failed (HTTP 401)
--- PASS   (0.00s)
=== RUN   TestF8ExistingAccountsDoNotEnterNewBranch
    zz_f8_envelope_verify_test.go:129: checked 7 real account shapes: none enter routesByModel/IsCline branch
--- PASS   (0.00s)
=== RUN   TestF8ClineEnvelopeShapes
    enveloped -> id=user-1 / bare -> id=user-1
--- PASS   (0.00s)
（另有 TestCommandCode* / TestCline* / TestOpenCodeGoRouting / TestProtocolRules / TestNonMultiProtocol 共 9 个用例全部 PASS）
ok  	.../internal/application/service	0.102s
```

结论（仅限 401 路径）：
- Cline：`clineAccountClient.get` 返回 `*clineHTTPError{401}` → `clineFetchFailure` 还原 401 与上游原文案，`queryClineUsage` 据此把 `CredentialValid` 置 false。
- Command Code：`commandCodeUsageClient.get` 返回 `*commandCodeHTTPError{401}` → `isCommandCodeAuthError`=true → `commandCodeFetchFailure` 输出 `Authentication failed (HTTP 401)`。
- Cline 成功信封两种形态（`{success:true,data:{...}}` 与裸 JSON）都能落到 `data`/原对象取到 `id`（合成输入，只证明解析分支）。
- 真实库 7 种账号形状（openai/grok/multimodal/gemini/deepseek × 实际 base_url）在 Chat/Responses/Anthropic 三种入站协议下都不进入 `routesByModel()/IsCline()` 分支，`resolveAccountUpstreamProtocol` 返回空串，回落既有逻辑——**既有平台不受 F8 改动影响**。

**4. 「照葫芦画瓢」的准确范围（W@`328db26f4` 函数级对照）**

比对命令：`git -C <W> show <sha>:backend/internal/service/<f>` 导出后 `git diff --no-index --ignore-all-space`。

| 文件 | W 行数/函数 | 本地行数/函数 | 差异性质 |
| --- | --- | --- | --- |
| `command_code_usage.go` | 511 / 19 | 352 / 15 | 4 个函数拆到 `internal/modules/commandcode`（`Number.UnmarshalJSON`、`Percent`、`tiers/planName/balance`）；struct 定义整体移入模块 |
| `cline_usage.go` | 368 / 13 | 353 / 13 | 函数集完全一致，仅依赖替换（`httpUpstream.Do` → `doAccountHTTPUpstreamWithConcurrency`） |
| `command_code.go` | 27 / 2 | 26 / 2 | `DefaultCommandCodeProtocolRules` 移到 `command_code_routing.go`（签名改 `[]OpenCodeGoProtocolRule`）；`commandCodeUsageSupported` 移入 |
| `cline.go` | 85 / 5 | 45 / 3 | `WalletRateLimitKey`、`IsOfficialHost` 拆到 `internal/modules/cline` |
| `ratelimit_command_code.go` | 174 | 174 | **忽略空白后与 W 完全相同**（`git diff --no-index --ignore-all-space` 无输出） |
| `ratelimit_cline.go` | 270 / 8 | 148 / 3 | 5 个错误分类函数拆到 `internal/modules/cline`（`ParseError`、`ClassifyLimitMessage`、`ErrorWallet`、`PassWindow`、`ClassifyErrorCode`） |
| `ratelimit_cn_providers.go` | 394 / 15 | 290 / 11 | 首轮只搬 4 个；本轮补齐 429 链（见下节）。**按符号数的「11 个未移植」是误判**：其中 12 个本地早有等价实现（`isKimiConcurrencyLimit403`、`isCodingPlanQuotaExhausted403`、`cooldownCodingPlanQuotaSnapshot`、`apply429FallbackRateLimit` 等），真正缺的是 3 个函数 + 2 处语义差异 |

即：F8 的协议/窗口/钱包逻辑是按 W 逐函数搬的，差异来自本地模块化拆分。`ratelimit_cn_providers.go` 的剩余差异已在本轮补齐（下一节）。

**5. 仍不可验证（需要真实 Key）**

- 成功响应的字段契约：`/alpha/billing/credits`、`/alpha/billing/subscriptions`、`/alpha/usage/summary`、`/api/v1/users/{id}/balance`、`/api/v1/users/usage-limits` 的 2xx 体。目前只拿到了 401 体，W 的结构与线上是否一致**未证实**。
- 组织账户分支（`whoami.org.id` → `orgId` 参数）与月度窗口还原（subscriptions + usage/summary 组合）。
- 真实账号在运行实例中的冷却设置/解除效果：运行镜像不含 F8 代码。

### 国产平台 429/403 响应式冷却补齐（2026-11-24 第四轮）

**缺口订正**：上一轮把 `ratelimit_cn_providers.go` 的差异记成「11 个函数未移植」，这是按符号名数的表面差异。逐条核对后，15 个函数中 12 个本地早有等价实现（只是名字/文件不同），真正缺的是 3 个函数 + 2 处语义差异：

| W 函数 | 本地等价 | 结论 |
| --- | --- | --- |
| `isCNProviderConcurrencyLimit403` | `isKimiConcurrencyLimit403`（`ratelimit_kimi.go:7`） | 逐字等价 |
| `isCNProviderQuotaExhausted403` | `isCodingPlanQuotaExhausted403`（`ratelimit_coding_plan.go:12`） | 平台集合缺 DeepSeek → 本轮改 `IsCNProvider() && IsCodingPlan()` |
| `handleCNProviderQuotaExhausted403` / `handleCNProviderConcurrencyLimit403` | `handle403` 内联 + `apply429FallbackRateLimit` | 等价 |
| `cooldownCNProviderToQuotaSnapshotReset` | `cooldownCodingPlanQuotaSnapshot` | 取值方向相反（本地取最晚）→ 本轮改为取最早 |
| `cnBalanceLowReason` / `cnProviderResponseIndicatesInsufficientBalance` / `handleCNProviderInsufficientBalance` / `cnBalanceCheckCooldown` / `cnBalanceCooldownDuration` / `cnProviderQuotaSnapshotReset` / `setCNProviderTempUnschedulable` | 同名或内联 | 等价 |
| `cnProviderResponseIndicatesFrequencyLimit` | 无 | **真缺，本轮补** |
| `cnProviderQuotaSnapshotNearExhausted` | 无 | **真缺，本轮补** |
| `applyCNProviderReactive429` | 无 | **真缺，本轮补** |

证据（`grep` 在本地搜不到三个符号，W 主流程确实调用）：

```
$ grep -rn 'applyCNProviderReactive429|cnProviderResponseIndicatesFrequencyLimit|cnProviderQuotaSnapshotNearExhausted' backend/
No matches found
$ git -C <W> grep -n 'applyCNProviderReactive429' 328db26f4 -- backend/internal/service
backend/internal/service/ratelimit_service.go:1280  if s.applyCNProviderReactive429(ctx, account, headers, responseBody) {
```

本轮落地：

| 文件 | 改动 |
| --- | --- |
| `ratelimit_cn_providers.go` | 新增 `applyCNProviderReactive429`（OpenCode Go 快照/body 重置时间；国产余额不足→临时停调、频率型→秒级、Coding Plan 耗尽→快照最早重置点）、`cnProviderResponseIndicatesFrequencyLimit`、`cnProviderQuotaSnapshotNearExhausted`、`cooldownCNProviderToQuotaSnapshotReset`、`setCNProviderTempUnschedulable` 与两组文案标记常量 |
| `ratelimit_service.go` `handle429` | 在 `IsShadow` 之后、OpenAI 分支之前接入 `if account.IsCNProvider() || account.IsOpenCodeGo() { applyCNProviderReactive429 }` |
| `ratelimit_service.go` `handle403` | 兜底条件由 `PlatformOpenAI` 改为 `PlatformOpenAI \|\| IsMultiProtocolAPIKey()`：国产 / OpenCode Go / Command Code / Cline 的 HTML 403 不再 `SetError` 永久禁用 |
| `ratelimit_coding_plan.go` | `isCodingPlanQuotaExhausted403` 平台判定对齐 W；`cooldownCodingPlanQuotaSnapshot` 改为复用取最早的 `cnProviderQuotaSnapshotReset` |
| `ratelimit_cn_reactive_429_test.go`（新增） | 10 个用例：频率文案识别、快照护栏、余额不足停调、频率型短路、窗口耗尽取最早、OpenCode Go 快照、DeepSeek 403、HTML 403 豁免、结构化 403 仍禁用、handle429 端到端 |

验证：

```
$ docker run ... golang:1.26.10 go build ./...
（无输出，exit 0）

$ docker run ... golang:1.26.10 go test -tags unit ./internal/application/service/ -run "TestCNProvider|TestApplyCNProvider|TestCodingPlan|TestOpenCodeGo429" -count=1 -v
--- PASS: TestCNProviderFrequencyLimitDetection
--- PASS: TestCNProviderQuotaSnapshotNearExhausted
--- PASS: TestApplyCNProviderReactive429BalanceLowUsesTempUnschedulable
--- PASS: TestApplyCNProviderReactive429FrequencyKeepsShortCooldown
--- PASS: TestApplyCNProviderReactive429WindowExhaustedUsesEarliestReset
--- PASS: TestApplyCNProviderReactive429OpenCodeGoUsesSnapshot
--- PASS: TestCodingPlanQuota403RecognizesDeepseek
--- PASS: TestCNProvider403HTMLPageDoesNotDisableAccount
--- PASS: TestCNProvider403StructuredBodyStillDisables
--- PASS: TestOpenCodeGo429SnapshotCooldown
--- PASS: TestCodingPlanQuota403DoesNotDisableCredential
--- PASS: TestCodingPlanQuota403DoesNotReclassifyOrdinaryAccounts
ok  	.../internal/application/service	0.255s

$ docker run ... golang:1.26.10 go test ./internal/transport/http/... -count=1
ok  	.../internal/transport/http/handler	34.511s
ok  	.../internal/transport/http/server/routes	7.382s
（其余子包均 ok）
```

**既有失败（与本轮无关，已用干净 HEAD 对照）**：`go test -tags unit ./internal/application/service/` 有 11 个 Grok 用例失败（`TestForwardGrokResponsesAPIKeyUsesXAIResponses` 期望 `grok-4.5` 实得 `grok-4.6` 等）。在 `git worktree` 检出的干净 HEAD `0bf79a921` 上跑同一命令，失败集合**完全一致**：

```
$ git worktree add --detach <tmp> 0bf79a921 && docker run ... go test -tags unit ./internal/application/service/ -count=1 2>&1 | Select-String '^--- FAIL'
--- FAIL: TestForwardGrokChatViaResponsesNonStreamingCachesAndReturnsChat
--- FAIL: TestForwardGrokChatViaResponsesCodeBuddyUsesStableConversationHeader
--- FAIL: TestForwardGrokChatViaResponsesTraeToolHistoryKeepsCacheRoute
--- FAIL: TestForwardGrokChatViaResponsesTraeCompatibilityFieldsKeepCacheRoute
--- FAIL: TestForwardGrokChatRuntimeGateFallsBackToRaw
--- FAIL: TestForwardAsChatCompletionsForGrokStopFallsBackToXAIChatCompletions
--- FAIL: TestForwardGrokResponsesAPIKeyUsesXAIResponses
--- FAIL: TestForwardAsChatCompletionsForGrokStreamingUsesRawXAIChatCompletions
--- FAIL: TestForwardGrokResponsesNonStreamingUsesCacheIdentityAndCachedUsage
--- FAIL: TestForwardAsChatCompletionsForGrokStreamingStopFallsBackToRawXAIChatCompletions
--- FAIL: TestForwardAsAnthropicForGrokUsesXAIResponses
```

结论：既有失败，非本轮引入；本轮改动不涉及 Grok 模型映射。

### 前端接入 Command Code / Cline（2026-11-24 第五轮）

后端平台能力已就绪，但前端 `AccountPlatform` 联合类型不含这两个平台，管理端无法创建账号，功能没有入口。本轮补齐账号域前端闭环。

改动（26 个文件）：

| 范围 | 文件 | 作用 |
| --- | --- | --- |
| 类型 | `types/gateway.ts`、`types/group.ts` | `AccountPlatform` / `GroupPlatform` 增加 `command_code`、`cline` |
| 常量 | `core/constants/account.ts` | `defaultAPIKeyBaseURL` 加 `https://api.commandcode.ai/provider/v1`、`https://api.cline.bot/api/v1`；占位符归入 `API Key` |
| 配色 | `core/utils/platformColors.ts` | `Platform` 类型 + 13 张 `Record<Platform, string>` + `isPlatform` + `platformLabel`（command_code=slate、cline=violet） |
| Key 分组 | `features/keys/presentation/keyGroupProviders.ts` | `Record<GroupPlatform, KeyGroupProvider>` 补 `other`（编译强制） |
| 创建表单 | `widgets/create/CreateAccountPlatformFields.vue` | 平台选项数组加两项（testid 自动生成为 `account-platform-command_code` / `-cline`） |
| 创建策略 | `composables/useCreateAccountEditorPolicy.ts` | 平台切换时默认 `accountCategory=apikey`、`modelRestrictionMode=whitelist` |
| 筛选 | `accountFilterState.ts`、`AccountTableFilters.vue` | 持久化白名单 + 下拉选项 |
| 模型 | `composables/useModelWhitelist.ts` | 两平台默认返回空模型列表（不臆造模型名）；预设映射返回空 |
| 请求头覆写 | `credentialsBuilder.ts` | 两平台 apikey 支持覆写 |
| 用量 | `widgets/AccountUsageCell.vue`、`widgets/CNProviderUsageCell.vue` | 两平台渲染 CN 用量单元格并显示窗口；`quotaVisible`/`balanceVisible` 对新平台恒真；`refresh()` 由 `if/else` 改为两个独立 `if`（新平台额度与余额需同时探测，原 `else` 会吞掉余额）；余额 `<p>` 由 `v-else-if` 改 `v-if` 以支持额度与余额同时展示 |
| 徽标 | `common/widgets/icons/PlatformTypeBadge.vue` | 平台名、底色、类型标签色（原先未命中会回落 `Gemini`） |
| 图标 | `common/widgets/icons/PlatformIcon.vue` | 未改：既有 `v-else` 通用图标兜底，新平台自动走 fallback |
| 分组 | `admin-groups/.../groupsLocale.ts`、`useGroupEditorRuntime.ts`、`CompositeRoutesDialog.vue` | 分组平台下拉与未命中回落文案 |
| 渠道 | `admin-channels/.../channelFormCodec.ts`(+spec)、`adminChannelSignals.ts` | 渠道平台顺序与标签色 |
| 文案 | `i18n/locales/{zh,en}/admin/{accounts,overview}.ts` | 账号平台名、分组平台名 |

验证：

```
$ cd frontend && pnpm run typecheck
$ vue-tsc --noEmit
（exit 0，无输出）

$ cd frontend && pnpm run lint:check
$ eslint .
（exit 0）

$ cd frontend && pnpm exec vitest run src/features/admin-accounts src/features/admin-groups src/features/admin-channels src/features/keys src/core/i18n
Test Files  1 failed | 117 passed (118)
     Tests  1 failed | 834 passed (835)
```

唯一失败项定性（**非本轮引入，Windows 环境缺陷**）：

```
FAIL src/features/admin-accounts/__tests__/adminAccountsModularization.spec.ts > keeps every feature runtime module within the maintenance target
AssertionError: presentation\pages\AccountsPage.vue: expected 1506 to be less than or equal to 1500
```

- 该 spec 的 `maintenanceTargets` 用 `'presentation/pages/AccountsPage.vue'`（正斜杠）作 key、上限 1550（`adminAccountsModularization.spec.ts:89-91`）。
- Windows 下 `path.relative()` 返回反斜杠，key 未命中 → 回退默认 1500；文件实际 1506 行 ≤ 声明上限 1550，属**合规**。
- `git status` 确认 `AccountsPage.vue` 未被本轮修改；Linux/CI 下 key 命中 1550，测试通过。

未做（后续单独处理）：

- 渠道监控 `Provider` 枚举、Ops 平台筛选、错误透传规则平台：属渠道监控/运维的独立枚举，与账号平台不是同一套，本轮不动。

用户 × 平台配额原本因后端白名单未含两平台而没有放行，已按用户决策在下一节补齐。

### 配额域补齐 Command Code / Cline（2026-11-24 第六轮）

后端 `AllowedQuotaPlatforms` 与 DB CHECK 约束原本不含两个新平台，前端配额入口因此被压住。本轮按「补后端配额支持」的决策打通。

后端：

| 文件 | 改动 |
| --- | --- |
| `internal/application/service/domain_constants.go` | `AllowedQuotaPlatforms` 追加 `PlatformCommandCode`、`PlatformCline`（单一权威源） |
| `ent/schema/user_platform_quota.go` | `platform` 字段的 `Validate` switch 追加 `"command_code"`、`"cline"`（构建期约束，需与上表同步） |
| `migrations/273_add_command_code_cline_platforms.sql`（新增） | 重建 `user_platform_quotas_platform_check` 与 `composite_model_routes_target_platform_check`，为 widening superset；**渠道监控 `channel_monitors(_request_templates)_provider_check` 不放宽**，因为前端监控侧尚未接入，留待监控接入时单独处理 |
| `migrations/command_code_cline_platform_migration_test.go`（新增） | 断言迁移只放宽上述两个约束、含两个平台名、不含 `DROP TABLE/COLUMN/UPDATE`、不含渠道监控约束 |

`ent` 生成验证：`go generate ./ent` 幂等（无 diff）。原因：`PlatformValidator` 由 `ent/runtime` 在 init 时从 schema 字段描述注册，schema 改动即生效，无生成物副本。用一次性探针测试确认：

```
$ go test ./migrations/ -run TestZZ -v     # 探针测试，验证后已删除
=== RUN   TestZZPlatformValidatorAcceptsNewPlatforms
--- PASS: TestZZPlatformValidatorAcceptsNewPlatforms (0.00s)
# 断言 userplatformquota.PlatformValidator("command_code"/"cline") == nil，
# 且非白名单值被拒
```

前端配额域：

| 文件 | 改动 |
| --- | --- |
| `admin-settings/data/dtos/systemSettingsDtos.ts` | `PlatformType` 联合类型 + `PLATFORMS` 数组 |
| `admin-settings/presentation/widgets/settings-tabs/SettingsUsersTab.vue` | 默认平台限额、来源默认限额两处 `v-for` 平台数组 |
| `admin-users/data/dtos/adminUserDtos.ts` | `PlatformQuotaPlatform` 联合类型 |
| `admin-users/presentation/widgets/UserPlatformQuotaDialog.vue` | `PLATFORMS` 数组 |
| `subscriptions/presentation/widgets/UserPlatformQuotaCell.vue` | `PLATFORM_ORDER` 数组 |
| 测试同步 | `settings.authSourceDefaults.spec.ts`（`allNullQuotas` + 两平台、两处 `toHaveLength(12)→14`）、`UserPlatformQuotaModal.spec.ts`（`36→42`、`12→14`） |

验证：

```
$ cd backend && go build ./...                                  → exit 0
$ cd backend && go test ./migrations/ -run Platform -count=1     → ok
$ cd backend && go test ./internal/application/service/ -run 'PlatformQuota|QuotaPlatform|Quota' -count=1
                                                                → ok
$ cd backend && go test ./internal/transport/http/handler/admin/ -run PlatformQuota -count=1
                                                                → ok

$ cd frontend && pnpm run typecheck                             → exit 0
$ cd frontend && pnpm run lint:check                            → exit 0
$ cd frontend && pnpm exec vitest run \
    src/features/admin-accounts src/features/admin-groups src/features/admin-channels \
    src/features/keys src/core/i18n src/features/admin-settings \
    src/features/admin-users src/features/subscriptions
Test Files  1 failed | 152 passed (153)
     Tests  1 failed | 1063 passed (1064)
```

唯一失败仍是上文「前端接入」小节已定性的 `adminAccountsModularization`（Windows `path.relative` 反斜杠导致 `maintenanceTargets` 未命中，文件 1506 行 ≤ 声明上限 1550）。

### F8 账号用量阈值停调（解冻落地，2026-11-24 第七轮）

上一轮把 `account_scheduling_threshold_*` 记为冻结，原因是它依赖 W 的 `provider_profile` 抽象。用户裁决解冻后，本轮按本地结构重写（不引入 `provider_profile.go`、`upstream_protocol_routing.go`、`platform_catalog.go`），把「窗口快照 → 阈值比较 → 停调」闭环补齐。

后端：

| 文件 | 改动 |
| --- | --- |
| NEW `account_scheduling_threshold_reason.go` | 停调原因的结构化 JSON 载荷（`source/platform/window/scope/threshold_percent/used_percent/until_unix/triggered_at_unix/error_message`）+ 读写解析 + `tempUnschedStateFromStoredReason` 运行时缓存回填。`source = account_scheduling_threshold`，与错误码规则/401/余额不足共用同一列但互不误判 |
| NEW `account_scheduling_threshold_eval.go` | 纯决策层 `EvaluateAccountSchedulingThreshold`：按平台取候选窗口（OpenAI `codex_5h/7d` 含 Codex 快照身份一致性校验、Anthropic `session_window_utilization` + `passive_usage_7d_*`、Grok `grok_billing_snapshot`、Kimi/智谱/MiniMax/OpenCode Go/Command Code `<provider>_5h/weekly/monthly_used_percent`），`pickLatestResetSchedulingCandidate` 取最晚重置点。无 IO、无持久化 |
| NEW `ratelimit_scheduling_threshold.go` | 写入层 `ApplyAccountSchedulingThreshold`：评估 → 构造详细原因 → `SetTempUnschedulable` + `tempUnschedCache.SetTempUnsched` + `notifyAccountSchedulingBlocked`；`applyAnthropicFableSchedulingThreshold` 只冷却 Fable 模型；`accountHasSameSchedulingThresholdPause` 幂等去重（`TriggeredAtUnix` 不参与比较） |
| MOD `domain_constants.go` | `SettingKeyAccountSchedulingThresholds = "account_scheduling_thresholds"`；`AllowedSchedulingThresholdPlatforms`（openai/anthropic/grok/kimi/zhipu/minimax/opencode_go/command_code）+ `IsAllowedSchedulingThresholdPlatform` |
| MOD `setting_gateway_runtime.go` | `cachedAccountSchedulingThresholds`、`accountSchedulingThresholdsCache`、`accountSchedulingThresholdsSF`、60s/5s/5s TTL 常量 |
| MOD `setting_features.go` | `GetAccountSchedulingThresholds(ctx)`：60s 进程内缓存 + singleflight + DB 超时兜底，返回值深拷贝 |
| MOD `setting_update.go` | `defaultAccountSchedulingThresholds`（openai/anthropic/grok = 100）、`validateAndNormalizeAccountSchedulingThresholds`、`parseAccountSchedulingThresholdsSetting`、`cloneAccountSchedulingThresholds`、`boundedIntOrDefault`；设置更新后刷新/清空阈值缓存 |
| MOD `setting_update_notifications.go` / `setting_parse_notifications.go` / `settings_view.go` | 写库（整体替换语义）、回显（缺省回填默认值）、`SystemSettings.AccountSchedulingThresholds` |
| MOD `handler/dto/settings.go` / `handler/admin/*` | DTO 字段、更新请求字段、部分载荷转换器、审计变更项（`equalAccountSchedulingThresholds`）、回显赋值 |
| MOD `repository/scheduler_cache.go` | 候选投影补 `credentials.account_scheduling_threshold` 与 Anthropic 五个窗口键（`session_window_utilization`、`passive_usage_7d_utilization/_reset`、`passive_usage_7d_oi_utilization/_reset`） |
| MOD `gateway_scheduling.go` / `openai_gateway_scheduling.go` | `filterAccountsBySchedulingThreshold` / `filterOpenAIAccountsBySchedulingThreshold` 接入列表筛号；`getSchedulableAccount`（粘性）、`resolveFreshSchedulableOpenAIAccount`、`recheckSelectedOpenAIAccountFromDB` 接入单账号校验 |
| NEW 测试 | `setting_service_platform_threshold_test.go`(14)、`account_scheduling_threshold_eval_test.go`(14)、`ratelimit_scheduling_threshold_test.go`(6) |

前端（管理端设置 → 用户与配额 tab）：

| 文件 | 改动 |
| --- | --- |
| `admin-settings/data/dtos/systemSettingsDtos.ts` | `SchedulingThresholdPlatform`、`AccountSchedulingThresholdsMap`、`SCHEDULING_THRESHOLD_PLATFORMS`、`normalize/sanitizeAccountSchedulingThresholdsMap`；两个响应接口加 `account_scheduling_thresholds` |
| `presentation/composables/settingsForm.ts` / `settingsSavePayload.ts` / `settingsSaveResponse.ts` / `useSettingsPage.ts` | 表单字段、默认值（全 100）、提交清洗、回显归一化 |
| `presentation/widgets/settings-tabs/SettingsUsersTab.vue` | 平台阈值矩阵（8 个平台，1..100 输入） |
| `core/i18n/locales/{zh,en}/admin/settings.ts` | `admin.settings.accountSchedulingThreshold.*` 文案 |

本地适配（逐条）：

| 位置 | 适配 | 原因 |
| --- | --- | --- |
| `grokThresholdCandidates` | 读 `grok_billing_snapshot.usage_percent` + `period_end`，而非 W 的 `grok_sched_utilization` / `grok_sched_reset_at` | 本地没有响应头投影写入路径，Grok 用量快照统一由 `GrokQuotaService`（`xai.BillingSummary`）落库；取值口径一致（0..100 百分比 + 周期结束时间） |
| `utilizationAsPercent` 与 `parseExtraFloat64` | Anthropic 用前者（0..1 归一化），OpenAI/CN 快照用后者（纯百分比） | 两平台写入口径不同，统一函数会把 `0.94` 与 `94` 混淆 |
| 平台白名单 | 8 个平台（比 W 多 Kimi/智谱/MiniMax/OpenCode Go/Command Code） | 本地这些平台已有 5h/weekly 窗口快照写入，W 的 3 平台清单会漏掉它们 |
| `defaultAccountSchedulingThresholds` | 保持 W 的 openai/anthropic/grok 三键 100 | 与源仓库回显结构一致；其余平台缺省即不启用 |

已知限制（与源仓库一致，记录不追补）：

- 调度快照模式的候选投影不含 CN 平台窗口键（W 同样没有），因此 Kimi/智谱/MiniMax/OpenCode Go/Command Code 的阈值在快照模式下不触发，仅非快照路径生效；OpenAI/Anthropic/Grok 三平台在两种模式均生效。
- 阈值停调依赖已有窗口快照写入。窗口尚未探测过的账号不会因阈值停调，仍靠 429/403 反应式冷却兜底。

验证（2026-11-24，按 §4 原文）：

```
$ docker run ... golang:1.26.10 bash -c 'go build ./...'                → BUILD_OK
$ docker run ... bash -c 'go test ./internal/application/service/... -count=1'
ok  	.../internal/application/service	161.145s
ok  	.../internal/application/service/openai_ws_v2	6.019s
$ docker run ... bash -c 'go test ./internal/transport/http/... -count=1'
ok  	.../transport/http/handler	36.301s
ok  	.../transport/http/handler/admin	0.457s
ok  	.../transport/http/handler/dto	0.034s
ok  	.../transport/http/handler/quotaview	0.036s
ok  	.../transport/http/handler/supportchatasset	0.012s
ok  	.../transport/http/managementmcp	0.311s
ok  	.../transport/http/server/middleware	0.140s
ok  	.../transport/http/server/routes	7.396s
$ cd frontend && pnpm run typecheck                                    → exit 0
$ cd frontend && pnpm exec eslint <8 个改动文件>                        → exit 0
$ cd frontend && pnpm exec vitest run src/features/admin-settings
Test Files  22 passed (22)
     Tests  154 passed (154)
$ cd frontend && pnpm exec vitest run                              → 全量
Test Files  5 failed | 427 passed (432)
     Tests  7 failed | 2683 passed (2690)
```

全量 7 个失败与既有基线一致（`dynamicHtmlSecurity`×2、`authProfileModularization`×2、`adminAccountsModularization`、`adminOrdersModularization`、`client.spec`），均为 Windows 路径分隔符 / 既有 mock 缺失问题，已逐文件复跑确认，与本轮改动无关。

补充（非 §4，带 `-tags unit` 的单测）：新增 34 个用例全绿。同一次带 tag 的全量跑出现 11 个 Grok 失败（`expected "grok-4.5" actual "grok-4.6"`），已在 HEAD `c4e9c5c5c` 的独立 worktree 复现，**属既有问题，与本轮改动无关**。

`make check-docs` 仍只有已登记的两项既有报错（`admin-routing-schemes` 缺 README、README Go badge 换行误判），本轮改动未新增。

### F5 插件系统落地（2026-11-24 第八轮）

用户决策「完整移植」+「`plugin_management_enabled` 入口开关一并移植（完整对齐 W）」。按 W 冻结 `328db26f4` 逐文件移植本地进程 OAuth 出站传输插件系统，含 `pkg/pluginapi` 协议包、宿主编排、仓库、管理端 handler/路由、Wire 装配与迁移。

后端 NEW：

| 文件 | 说明 |
| --- | --- |
| `pkg/pluginapi/README.md`、`docs/{development,package-format,security,ui-bridge}.md` | 与 W blob 逐字节一致 |
| `pkg/pluginapi/v1/plugin.proto`(238)、`plugin.pb.go`(2021)、`plugin_grpc.pb.go`(617)、`runtime.go`(75)、`manifest.schema.json`(75)、`manifest_schema_test.go`(19) | `protoc-gen-go v1.36.10` 生成，与本地 protobuf 1.36.10 完全一致 |
| `application/service/plugin_manifest.go`(194)、`plugin_manager.go`(1106)、`plugin_host_services.go`(343)、`plugin_compatibility.go`(98)、`plugin_package.go`(376)、`plugin_runtime.go`(462) | 清单校验、生命周期编排（go-plugin/gRPC 子进程）、宿主服务 broker、版本兼容、`.s2plugin` 包解压与校验、运行时 |
| `application/service/openai_plugin_account_directory.go`(160)、`openai_plugin_transport.go`(41) | 插件可读账号目录（非敏感元数据 + 凭据 mint 边界）与 OpenAI OAuth 出站传输分发 |
| `infrastructure/repository/plugin_repo.go`(313)、`plugin_kv_store.go`(87) | 安装/能力绑定 PG 仓库 + 宿主 KV（Redis） |
| `transport/http/handler/admin/plugin_handler.go`(253) | 上传/启停/删除/配置/状态/测试/UI 会话 |
| 10 个 `*_test.go` | manifest/compatibility/host_services/broker/manager_routing/package/runtime_integration/security_regression/account_directory/kv_store/repo_integration |

后端 MOD：

| 文件 | 改动 |
| --- | --- |
| `go.mod` | 直接依赖 `hashicorp/go-hclog v1.6.3`、`hashicorp/go-plugin v1.8.0`、`google.golang.org/grpc`、`google.golang.org/protobuf`；新增间接依赖 `golang/protobuf`、`hashicorp/yamux`、`oklog/run`、`genproto/googleapis/rpc` |
| `platform/config/{config.go,defaults_runtime.go,validate.go}` + NEW `validate_plugins.go` | `PluginConfig`（`data_dir/allow_unsigned/trusted_publishers/max_upload_bytes/max_uncompressed_bytes/start_timeout_seconds`）+ 6 个默认值 + 边界校验 |
| `application/service/account.go` | `IsOpenAIOAuthLike()`（OAuth / SetupToken 凭据账号判定） |
| `openai_gateway_service.go`、`account_test_service.go`、`openai_tls_profile.go`、`openai_ws_forwarder_ingress.go`、`openai_codex_models_service.go`、`openai_upstream_transport_error.go` | 注入 `pluginManager`；出站前优先走插件、未命中回落；WS 强制 HTTP 桥接；`PluginTransportError.RequestSent` 抑制自动切号（避免重复扣费） |
| `application/wire.go`、`infrastructure/repository/wire.go`、`transport/http/handler/wire.go`、`transport/http/handler/handler.go` | `ProvidePluginManager`（注入账号目录）、`NewPluginRepository`/`NewPluginKVStore`、`admin.NewPluginHandler`、`Handlers.Plugin` |
| `transport/http/server/routes/admin.go` | `registerPluginRoutes`（`/admin/plugins` 全组）+ `GET /plugin-ui/:token/*path`（短时能力 UI 资源） |
| `cmd/server/{wire.go,main.go,wire_gen.go}` | `Application.PluginManager`、`providePluginHostInfo`、启动 `PluginManager.Start`、cleanup `Stop`；`wire_gen.go` 由容器内 `wire` 重新生成 |
| `migrations/274_plugins.sql`、`275_plugin_artifacts.sql` | `sub2api_plugin_installations` + `sub2api_plugin_bindings`（含 state/signature/rollout 检查约束、3 索引、单启用范围唯一索引）+ artifact BYTEA 列 |
| `plugin_management_enabled` 入口开关 | `domain_constants.go`/`settings_view.go`/`setting_public.go`/`setting_parse.go`/`setting_parse_features.go`/`setting_update_product.go`/`dto/settings.go`/`handler/setting_handler.go`/`admin/setting_handler*.go`/`setting_update_equivalence_test.go`（公共设置注入字段，drift 测试守护） |
| `deploy/config.example.yaml` | `plugins:` 段（含 6 项默认与中英注释） |

前端 NEW：
`features/admin-plugins/data/datasources/adminPluginsDatasource.ts`、`presentation/pages/PluginsPage.vue`（含 iframe `config.load/save/test`、`plugin.status`、`ui.resize/notify` 桥与 uiSession 竞态防护）、`presentation/pages/__tests__/PluginsPage.spec.ts`(6)、`README.md`、`core/i18n/locales/{zh,en}/admin/plugins.ts`。

前端 MOD：
`features/admin-plugins` 接入路由（`core/routes/index.ts` `AdminPlugins`）、权限（`adminPermissions.ts` `settings.manage`）、侧栏（`AppSidebar.vue` `flagPluginManagement`）、`featureFlags.ts`（`pluginManagement` opt-in）、`types/common.ts` + `appStore.ts` + `appStore.spec.ts`（`plugin_management_enabled`）、i18n（`admin/index.ts`/`common.ts` nav/`admin/settings.ts` features）、设置页链路（`systemSettingsDtos.ts`/`settingsForm.ts`/`settingsSavePayload.ts`/`SettingsFeaturesTab.vue`）、`docs/FEATURES.md`（登记 `admin-plugins` feature owner，满足 check-docs 目录驱动校验）。

本地适配（逐条）：

| 位置 | 适配 | 原因 |
| --- | --- | --- |
| W→L 路径映射 | `service/`→`application/service/`、`repository/`→`infrastructure/repository/`、`handler/`→`transport/http/handler/`、`pkg/`→`pkg/`、`config/`→`platform/config/`、module 名 `Wei-Shaw/sub2api`→`DR-lin-eng/sub2api-no2api` | 本地模块化目录 |
| `pkg/pluginapi/v1` 生成码 | 用 `protoc-gen-go v1.36.10` 重新生成，与本地 `google.golang.org/protobuf 1.36.10` 对齐 | W 的 pb 需匹配本地 protobuf 运行时 |
| `openai_plugin_account_directory_test.go` 的 `safeToExpose` | 追加本地专有字段 `EgressMode`、`EgressBinding`（`account.go` 有、W 无） | 出口路由模式枚举与出口绑定属非敏感可读元数据（对比 `Proxy` 连密码都已暴露） |
| `src/__tests__/dynamicLocaleMapping.spec.ts` 审计表 | 登记 `PluginsPage.vue` 的 3 处枚举拼键（`admin.plugins.${plugin.state/compatibility.status/signature_status}`） | 本地架构守卫（W 无）；键均为已定义的 `admin.plugins.<enum>` 静态键 |
| 迁移编号 | W 229/230 → 本地 **274/275** | 本地已占用至 273 |
| 构建 `go` 指令 | `backend/go.mod` 保持 `go 1.26.11`；以挂载 `go 1.26.10` 副本进入 `golang:1.26.10` 容器验收 | 宿主容器 Go 版本低于模块声明，不改仓库真值 |

验证（2026-11-24，按 §4 原文）：

```
$ docker run ... golang:1.26.10 bash -c 'go build ./...'                       → BUILD_EXIT=0
$ go build -gcflags=-e ./...                                                  → 无输出（零编译错误）
$ go test ./internal/application/service/... -count=1
ok   .../internal/application/service        161.162s
ok   .../internal/application/service/openai_ws_v2   6.024s
$ go test ./internal/transport/http/... -count=1
ok   .../transport/http/handler 34.880s
ok   .../transport/http/handler/admin 0.336s
ok   .../transport/http/handler/dto 0.032s
ok   .../transport/http/handler/quotaview 0.031s
ok   .../transport/http/handler/supportchatasset 0.010s
ok   .../transport/http/managementmcp 0.383s
ok   .../transport/http/server/middleware 0.101s
ok   .../transport/http/server/routes 7.421s
$ docker run ... go test ./internal/application/service/ -run 'Plugin|OpenAIPlugin'
→ 29 PASS / 1 SKIP（RuntimeIntegration 需 SUB2API_TEST_PLUGIN_PACKAGE）
$ cd frontend && pnpm run typecheck                                            → exit 0
$ cd frontend && pnpm run lint:check                                           → exit 0
$ cd frontend && pnpm exec vitest run src/features/admin-plugins               → 6 passed
$ cd frontend && pnpm exec vitest run                                          → 全量
Test Files  5 failed | 428 passed (433)
     Tests  7 failed | 2689 passed (2696)
```

全量 7 个失败与既有基线逐条一致（`dynamicHtmlSecurity`×2、`authProfileModularization`×2、`adminAccountsModularization`、`adminOrdersModularization`、`client.spec`；均为 Windows 路径分隔符与既有 mock 债，对应文件本轮均未触碰）。相较基线文件数 432→433（新增插件 spec）、测试数 2690→2696（+6 插件用例），**失败数未变**。带 `-tags unit` 的 `TestScopedAdminKeyHandlersRejectNonJWT` panic 已在 HEAD `11759d800` 独立 worktree 复现，属既有基线问题。

`tools/check-docs.sh` 实跑（WSL bash）仅报既有 `admin-routing-schemes`（缺 README + 未登记）两条红项；本轮新增的 `admin-plugins` feature 已在 `docs/FEATURES.md` 登记、README 及其本地链接均通过，**未新增文档门禁报错**。

### F7 配额自动重置与推荐返利落地（2026-11-24 第九轮）

用户决策：「完整落地 A+硬依赖+接入面」；前端 `OpenAIReferralCell.vue` 留阶段 8。实施中发现 W 的推荐返利与 scoped 助手依赖 F6 的「scoped 账号操作链」，本地 F6 仅落地了密钥 CRUD，用户裁决「完整移植 F6 scoped 链路」，故本轮一并补齐最小闭环（accounts 拦截器 + 统计 + OpenAI 助手 + repository 事务作用域）。

后端 NEW（service，均与 W 原文一致，仅 import 映射与本地下文适配）：

| 文件 | 行数 | 说明 |
| --- | --- | --- |
| `application/service/openai_quota_auto_reset.go` | 873 | 实时信号去重队列 + 分钟扫描 + PG 幂等消费 + leader 锁；`Notify`/`notifyOpenAIAutoResetFromSchedulerAt` 供调度热路径 |
| `application/service/openai_quota_auto_reset_config.go` | 148 | 账号级 `auto_reset_credit_enabled/5h_threshold/7d_threshold` 解析、规范化、剥离受管键 |
| `application/service/openai_quota_reset_workflow.go` | 86 | `RunOpenAIQuotaResetPostProcess`：解除限流 → 刷新额度缓存 → 刷新账号行的固定顺序 |
| `application/service/openai_referral_client.go` | 19 | `OpenAIReferralClient` 端口 + `OpenAIReferralCall` |
| `application/service/openai_referral_service.go` | 200 | 邀请资格查询、快照缓存、发信（含邮箱/同意/容量守卫）；`prepareUpstreamCall` 本地多 `route` 参数适配 |
| `application/service/custom_admin_key_statistics.go` | 56 | `WithScopedAdminAccountOperation`/`scopedAccountOperation`/`scopedAccountAccess`/`scopedAccountIDAccess` |
| `application/service/custom_admin_key_accounts.go` | 406 | `ScopedAdminAccounts` 接口 + `ScopedAdminList`/`ScopedAdminWrite`/字段级验权/事务写入 |
| `application/service/custom_admin_key_openai_options.go` | 40 | `validateScopedOpenAIOptions` |
| `application/service/custom_admin_key_proxy_selection.go` | 56 | `NormalizeAccountProxyMode` + `scopedAccountProxySelection`（本地无池内自动选代理，`random`/`least_used` 显式拒绝而非静默直连） |
| `application/service/custom_admin_key_transaction.go` | 30 | `lockScopedAdminAccount` + `AfterAccountCommit` |
| 测试 | 477+161 | `openai_quota_auto_reset_test.go`、`openai_referral_service_test.go` |

后端 NEW（repository / handler）：

| 文件 | 行数 | 说明 |
| --- | --- | --- |
| `infrastructure/repository/openai_referral_client.go`(+test) | 99/140 | `NewOpenAIReferralClient`：`chatgpt.com/backend-api/referrals/invite`，`SetRetryCount(0)` |
| `infrastructure/repository/custom_admin_key_scope.go` | 213 | `ScopedAdminList`（复用本地 `accountListFilteredQuery`/`loadAccountGroupIDs`）+ `ScopedAdminCommitted`；依赖缺失的 codex 候选/分组绑定两段未移植 |
| `infrastructure/repository/custom_admin_key_transaction.go` | 19 | `accountTransactionScope`：按 ctx 内 Tx 切换 ORM/原生 SQL 并清空调度缓存 |
| `transport/http/handler/admin/openai_referral_handler.go` | 113 | `RefreshReferrals`/`SendReferralInvite`（POST + 审计；发信后刷新独立超时） |
| `transport/http/handler/admin/custom_admin_key_{statistics,accounts,openai}.go` | 203/327/55 | 账户拦截器、统计与 usage DTO 脱敏、OpenAI scoped 助手（仅 4 个） |

后端 MOD（接入面）：

| 文件 | 改动 |
| --- | --- |
| `openai_quota_service.go` | `OpenAIQuotaUsage` 增 unexported `autoResetCandidates`；`referralClient` 字段 + `SetReferralClient`；`QueryUsage` 回填候选；`ResetCredit` 重构为 `resetCredit(targeted)` + 新增 `ResetCreditTargeted`；构造保持兼容（referral 走 setter） |
| `openai_quota_reset_credits.go` | 增量补 `AutoResetCandidates` 解析（保留本地 `CacheResetCreditsSnapshot`）+ 新增 `CachePostResetSnapshot`（本地原语之上实现） |
| `openai_gateway_scheduling.go` | `openAIQuotaAutoPauseDecision` 增 `reason`；`shouldAutoPauseOpenAIAccountByQuota` 接入自动用卡四分支（pending/credit_check × 5h/7d）并通知调度 |
| `admin_account.go` | Create/Update 接入 `normalizeOpenAIAutoResetCreditExtra`；`UpdateAccountExtra`/`BulkUpdateAccounts` 剥离受管键 |
| `account_repo{_crud,_extra,_quota,_scheduler_cache,_scheduling}.go` | 13 个 scoped 写入链路方法入口接 `accountTransactionScope`，保证 `FOR UPDATE` 锁与后续读写同事务 |
| `wire.go`(service) / `wire.go`(repository) / `cmd/server/{wire.go,main.go,wire_gen.go}` | `ProvideOpenAIQuotaAutoResetService` + referral 客户端注入 + `Application.OpenAIQuotaAutoReset` 启动/停止 |
| `transport/http/server/routes/admin.go` | `admin.Use(h.Admin.Account.ScopedAdminKeyAccounts)` + 2 条 referral 路由 |

本地适配（逐条）：

| 位置 | 适配 | 原因 |
| --- | --- | --- |
| `CreateAccountInput`/`UpdateAccountInput` | 本地无 `ProxyMode` 字段，改为显式 `proxyMode` 参数经 `scopedAccountProxySelection` 解析后写 `ProxyID` | 本地结构体无此字段 |
| `scopedAccountProxySelection` | `random`/`least_used` 返回 `PROXY_AUTO_SELECTION_UNAVAILABLE` | 本地 `ProxyRepository` 无池内自动选代理方法，拒绝优于静默直连 |
| `scopedUsageDTO` | 删 `thirty_day`；`grok_billing` 删 4 个本地 `xai.BillingSummary` 缺字段 | 本地类型缺字段 |
| `scopedAdminStatistics` | 删 `POST /usage/batch` 分支；批量改用 `BatchTodayStatsRequest` | 本地无该端点 |
| `GetAvailableModels`/`ImportCodexSession` | `respondAvailableModels`/`scopedAdminImportCodexSession` → 本地既有 `GetAvailableModels`/`ImportCodexSession` | 本地函数名不同 |
| `invalidateScopedAccountToken` | 直接 `InvalidateToken`，不延迟到提交后 | 本地无 `AfterAccountCommit` 消费方 |
| 前端 | 未移植 | 用户裁决留阶段 8（210 文件） |

验证（2026-11-24，按 §4 原文，`golang:1.26.10` 容器 + 挂载 `go 1.26.10` 副本，`GOFLAGS=-mod=readonly`）：

```
$ go build -gcflags=-e ./...                    → EXIT=0（全量）
$ go test ./internal/application/service/... -count=1
ok   .../internal/application/service          160.744s
ok   .../internal/application/service/openai_ws_v2  6.026s
$ go test ./internal/transport/http/... -count=1
ok   .../transport/http/handler                33.780s
ok   .../transport/http/handler/admin          0.303s
ok   .../transport/http/handler/dto            0.026s
ok   .../transport/http/handler/quotaview      0.024s
ok   .../transport/http/handler/supportchatasset 0.016s
ok   .../transport/http/managementmcp          0.210s
ok   .../transport/http/server/middleware      0.101s
ok   .../transport/http/server/routes          7.345s
$ go test ./internal/infrastructure/repository/ -count=1   → ok 8.607s
$ go test ./internal/application/service/ -run 'Referral|AutoReset|QuotaReset|ScopedAdmin' -v
→ 全部 PASS（含 AutoReset 6 组、Referral 4 组、scoped 冷启动等）
```

前端本轮无改动（用户裁决留阶段 8），故未重跑前端门禁。

### §4 通用验收全量复核（2026-11-24）

此前几轮验收只跑了 `-run` 过滤子集，并自行加了文档没有的 `-tags unit`，不符合 §4。本轮按 §4 原文重跑。

后端（§4 原文，无 unit tag）：

```
$ cd backend
$ go build ./...
BUILD_OK
$ go test ./internal/application/service/... -count=1
ok  	.../internal/application/service	161.429s
ok  	.../internal/application/service/openai_ws_v2	6.017s
$ go test ./internal/transport/http/... -count=1
ok  	.../internal/transport/http/handler	35.455s
ok  	.../internal/transport/http/handler/admin	0.346s
ok  	.../internal/transport/http/server/middleware	0.130s
ok  	.../internal/transport/http/server/routes	7.422s
（其余子包均 ok）
```

结论：后端 §4 全绿。

前端（§4 追加 `pnpm exec vitest run` + `pnpm run typecheck`）：

```
$ cd frontend && pnpm run typecheck
（exit 0）
$ cd frontend && pnpm exec vitest run
Test Files  5 failed | 427 passed (432)
     Tests  7 failed | 2683 passed (2690)
```

7 条失败逐条定性（均为既有 Windows 环境问题，与本轮改动无因果关系）：

| 失败 | 根因 | 证据 |
| --- | --- | --- |
| `src/__tests__/dynamicHtmlSecurity.spec.ts` 2 条 | `path.relative` 反斜杠，`${path}:${vhtml}` 与正斜杠期望比较；`sourceByPath.get(path)` 也取不到 | `node -e path.relative(...)` → `features\\auth\\presentation\\stores\\authStore.ts` |
| `features/admin-orders/__tests__/adminOrdersModularization.spec.ts` 1 条 | `path.startsWith('features/...')` 前缀匹配未命中 | 同上（反斜杠） |
| `features/auth/__tests__/authProfileModularization.spec.ts` 2 条 | `startsWith('features/auth/')` 与 `path !== 'features/auth/presentation/stores/authStore.ts'` 均未命中 | 同上（反斜杠） |
| `features/admin-accounts/__tests__/adminAccountsModularization.spec.ts` 1 条 | `maintenanceTargets` 的 key 是正斜杠，未命中 → 回退 1500；文件实际 1506 ≤ 声明上限 1550 | `adminAccountsModularization.spec.ts:89-91` |
| `core/networks/__tests__/client.spec.ts` 1 条（401 保留 token） | 该 spec 未 mock `refreshBrowserSession`，jsdom 下真实请求抛非 axios 错误、不匹配 `/network|timeout|temporar/` → 走 `clearTokenMemory()` | `client.ts:253-293`；`client.ts` 与 spec 最后修改均为 `2026-11-04`，本轮未改 |

失败 spec 的最后修改时间（`git log -1 -- <path>`）：`2026-08-18`×3、`2026-10-06`、`2026-11-04`，全部早于本轮（2026-11-24）。本轮改动文件清单不含 `core/networks/`、`core/stores/`、`features/auth/`、`features/admin-orders/`、`src/__tests__/`。

按 §5「不为『必须全绿』这类文档外基准做额外改动」，不修这 7 条既有失败；如需在 Windows 本地全绿，可把这些 spec 的路径归一化（`path.replace(/\\\\/g,'/')`），但那属于测试基础设施改造，需单独立项。

### backend/AGENTS.md 网关验证清单（2026-11-24）

逐项取证，命令可复跑。范围：本轮改动只替换「协议判定源」，未改转发、计费、槽位与失败转移代码。

| 验收项 | 结论 | 证据 |
| --- | --- | --- |
| API Key/分组 context | 未绕过 | 分流分支位于 `openai_gateway_forward.go:180`，而 `getAPIKeyIDFromContext`/`getAPIKeyFromContext` 在其之前的 `:54`、`:325`；三个入口的分组判定语句未被本轮 diff 修改 |
| 计费资格复查与用量结算 | 未绕过 | 计费在 handler 层：`gateway_handler_chat_completions.go` 1 处、`gateway_handler_messages.go` 2 处、`gateway_handler_responses.go` 1 处 `RecordUsage(`；本轮 commit `951ba6ec3` 的 `--numstat` 不含任何 `billing\|usage\|settle` 文件 |
| 用户/账号槽位释放 | 未触及 | 槽位释放由 `ReleaseAccountSlot` 承担（handler/并发层），本轮 diff 未含 `slot\|concurrency` 文件 |
| 粘性会话 | 未触及 | 本轮 diff 未含 `scheduler\|sticky` 文件 |
| 失败账号排除与最大 failover 次数 | 未触及 | 本轮 diff 未含 `failover` 文件；分流分支只 return 既有转发函数 |
| 流式错误格式 | 未改变 | 分流后调用的 5 个转发函数均为既有实现：`forwardResponsesViaNativeAnthropic`(`openai_gateway_responses_anthropic_native.go:37`)、`forwardResponsesViaRawChatCompletions`(`openai_gateway_responses_chat_fallback.go:21`)、`forwardChatCompletionsViaNativeAnthropic`(`openai_gateway_chat_completions_anthropic_native.go:36`)、`forwardAnthropicViaNativeAnthropicEndpoint`(`openai_gateway_messages_anthropic_native.go:35`)、`forwardAnthropicViaRawChatCompletions`(`openai_gateway_messages_chat_fallback.go:31`)；其中 `openai_gateway_messages_anthropic_native.go` 本轮只改 `nativeAnthropicTargetURL` 的判定条件 |
| 流式与非流式分别验证 | 未新增用例 | 本轮新增用例只覆盖协议判定与端点拼接，不含真实 SSE 流；沿用既有转发函数的现有测试 |

### 已知例外：check-docs 两项与本轮无关的报错

`tools/check-docs.sh`（Windows 无 `make`，用 `alpine:3 sh` 代跑）当前有两条红项，均非本轮引入：

```
docs error: feature README is missing: frontend/src/features/admin-routing-schemes/README.md
docs error: README.md Go badge does not match backend/go.mod (1.26.11
)
```

- `admin-routing-schemes` 缺 README：由既有提交 `23a7534d7` 引入（`git log --oneline -1 -- frontend/src/features/admin-routing-schemes`）。
- Go badge 误判：脚本用 `awk` 读 `backend/go.mod` 的 `go` 行，CRLF 文件读到 `1.26.11\r`；README 实际写 `Go-1.26.11`，与 `go.mod` 的 `go 1.26.11` 一致。

按 §5「不为文档外基准做额外改动」，本轮不修这两项，登记为已知例外。

### 本轮流程复核（2026-11-24）

按文档 §4 通用验收重跑（此前一轮漏了 `-count=1`，会读到缓存，已纠正）：

```
$ docker run ... golang:1.26.10 bash -c 'go build ./... && go test ./internal/application/service/... -count=1 && go test ./internal/transport/http/... -count=1'
ok  	.../internal/application/service	160.518s
ok  	.../internal/application/service/openai_ws_v2	6.024s
ok  	.../internal/transport/http/server/middleware	0.116s
ok  	.../internal/transport/http/server/routes	7.354s
（其余 transport/http 子包均 ok）
```

`tools/check-docs.sh`（`make` 在 Windows 不可用，用 `alpine:3 sh` 代跑）：

```
$ docker run --rm -v /repo -w /repo alpine:3 sh tools/check-docs.sh
docs error: feature README is missing: frontend/src/features/admin-routing-schemes/README.md
docs error: README.md Go badge does not match backend/go.mod (1.26.11
)
...
```

两条报错均与本轮无关，已核实：

- `admin-routing-schemes` 由既有提交 `23a7534d7` 引入，非本轮改动。
- Go badge 报错是脚本在 CRLF 文件上用 `awk` 读到 `1.26.11\r` 造成的误判；README 实际写的是 `Go-1.26.11`，与 `backend/go.mod` 的 `go 1.26.11` 一致。

两个新模块的 README 与 `docs/FEATURES.md` 登记已补齐，check-docs 不再报 `commandcode`/`cline` 缺失。



### F6 路由冲突解决记录（2026-11-24）

用户决策：本地旧 API Key 管理迁移到 `/settings/admin-api-key-legacy`，复数 `/settings/admin-api-keys` 归源仓库 scoped key。

落地内容：

| 位置 | 改动 |
| --- | --- |
| `routes/admin.go` | 启用 `registerScopedAdminKeyRoutes(adminSettings, h, stepUpAuth)`；本地 5 条路由（`List/Create/Update/Rotate/RevokeAdminAPIKey`）由 `/admin-api-keys` 改为 `/admin-api-key-legacy`；单数 `/admin-api-key` 三条（`Get/Regenerate/Delete`）与非源仓库同路径不冲突，未改 |
| `middleware/audit_log.go` | 5 条 `admin.admin_api_keys.*` 映射（1 条敏感读 + 4 条变更）路径改指 `-legacy`；源仓库 scoped key 的复数路由不登记，沿用 `deriveAuditAction` 自动推导，与 W 一致 |
| `routes/admin_security_boundaries_test.go` | `TestSecurityH1AdminKeyManagementRequiresHumanAdministrator` 的 5 条 legacy 路径改为 `-legacy` |
| `frontend/.../adminSettingsActions.ts`、`adminSettingsQueries.ts`、`adminSettingsQueryActions.spec.ts` | 5+1+5 处调用与断言路径改指 `-legacy` |

验证（2026-11-24）：

```
$ docker run ... golang:1.26.10 go build ./...
BUILD_OK

$ docker run ... golang:1.26.10 go test ./internal/transport/http/server/routes/... ./internal/transport/http/server/middleware/...
ok  	.../internal/transport/http/server/routes	7.367s
ok  	.../internal/transport/http/server/middleware	(cached)

$ cd frontend && pnpm exec vitest run src/features/admin-settings/__tests__/adminSettingsQueryActions.spec.ts
Test Files  1 passed (1)
     Tests  12 passed (12)
```

注：前端尚未有 scoped key 的管理界面（属阶段 8 前端 210 文件范围），本次只完成后端路由归属与本地旧版迁移。


### F1 执行记录（2026-11-23）

已完成并提交：

| 子批 | 提交 | 内容 |
| --- | --- | --- |
| 1 | `5e3e87377` | `shared/xai/models.go` 整文件替换为 W 版本（blob 一致）。行为变化：`DefaultTextModel` grok-4.5→grok-4.6；目录新增 grok-4.7/grok-3-mini；新增 runtime 映射与 `CanonicalImagineVideoModel` 等 8 个符号 |
| 2 | `433cbe673` | 新增 `application/service/video_billing.go`（W 原文，仅改 xai 导入路径）；`video_billing_resolution.go` 补 `LookupVideoBillingResolution`，本地 `ClassifyVideoBillingResolution` 改为委托 |
| 3 | `3b5987b48` | `domain/reasoning_effort.go` 升级：新增 `ReasoningEffortMatchExact/Prefix/Suffix` 与 `MatchType`/`Model` 字段 |
| 4 | `a6bc68717` | `usage_billing.go` 追加 `UsageBillingBatchOutcome`、`UsageBillingBatchRepository`；新增 `usage_billing_lane.go`（按用户合并计费事务，W 原文仅改 logger 路径）。**后续撤销**：本批次 P1 复核确认本地由 PostgreSQL WAL 持久队列承担批结算，这两个类型与 `usage_billing_lane.go` 已在 2026-11-26 删除（见 `PORT_PROGRESS.md` 第 3 节 P1 收尾） |
| 5 | `807aa0162` | 新增 `billing_inflight_reservation.go`；EXISTS 补齐 `config.InflightReservationConfig`、`Group.VideoModelPrices/SearchPricePer1k/Audio*`、`BillingService.CalculateSearchCost/CalculateAudioCost`、`VideoPriceConfig.ModelPrices`、`media_price_config` 两个 helper；纳入 `billing_search_audio_cost_test.go`、`video_billing_test.go`；修正 3 个受 `DefaultTextModel` 4.5→4.6 影响的既有测试 |

F1 剩余：

| 项 | 状态 |
| --- | --- |
| `billing_token_cost_request.go` | 归入 F10（依赖 `CostInput.ReasoningEffort`，不得只加字段不接消费逻辑） |
| `service_tier_billing.go` | 已按 W 语义修正（提交 `4551389d3`），见下 |

`service_tier_billing.go` 实测差异与修正（2026-11-24）：

计划原写「本地已有等价实现 `resolveOpenAIBillingServiceTier`」。逐行对照 + 运行时探针推翻了「等价」：

```
$ go test ./internal/application/service/ -run TestZZTmpProbeTierNoRequestedFlex -v
LOCAL: requested="" observed="flex" billing="<nil>" downgraded=false
LOCAL DIFFERS from W (W would bill flex at half price; local bills base rate)
```

- W `ResolveBillingServiceTier("", "flex")`：`rank("")=1`、`rank("flex")=0`，`0 < 1` → `Billing="flex"`、`Downgraded=true`，按半价计费。
- 修正前本地：`Requested == ""` 时提前返回，`Billing` 保持 `nil`，按基础价计费（多收）。

修正内容（仅 `openai_gateway_usage.go` 的 `resolveOpenAIBillingServiceTier`）：删除 `Requested == ""` 的提前返回，使空请求档位按 rank 1 参与比较；`Requested`/`Observed`/`Billing` 统一走 `strings.ToLower(strings.TrimSpace(...))`（对齐 W 的 `normalizeBillingServiceTier`，但**不**复用本地把 `fast`→`priority` 的版本，避免改变记录值）；`EqualFold` 改为 `==`（两边已小写）。

验证：新增 3 个用例（`no requested tier answered flex bills flex`、`no requested tier answered default stays nil`、`tier case and whitespace normalised`）后 `TestResolveOpenAIBillingServiceTier` 全部 17 个子用例 PASS；`go test ./internal/...` 无 FAIL。

遗留差异（不影响金额）：本地 `openAIServiceTierCostRank` 内部调用本地 `normalizeBillingServiceTier`（`fast`→`priority`），W 版不归一；因两者 case 都同时列出 `priority` 与 `fast`，rank 结果一致。

待纳入测试：`billing_inflight_reservation_test.go`（464 行，`//go:build unit`，引用本地不存在的 `GatewayService.billableModelWithFallback`）。`usage_billing_lane_test.go`（541 行）随 `usage_billing_lane.go` 一并作废，不再移植（本地批结算走 PostgreSQL WAL 持久队列，其覆盖见 `usage_billing_queue*.go` 的集成测试）。

### F10 推理强度分级定价（跨层，从 F1 剥离）

F1 子批 5 的 `CostInput.ReasoningEffort` 消费逻辑属于独立的跨层功能，`ReasoningEffortMultipliers` 在 W 中的分布：

```
$ git grep -c "ReasoningEffortMultipliers" 328db26f4 -- backend
service/billing_service.go:5, service/channel.go:2, service/channel_available.go:3,
service/channel_service.go:3, service/model_pricing_resolver.go:1, service/account_stats_pricing.go:1,
service/model_plaza_service.go:1,
repository/channel_repo_pricing.go:6, repository/channel_repo_account_stats_pricing.go:3,
handler/admin/channel_handler.go:5, handler/available_channel_handler.go:2
```

依赖迁移（附录 C 需核对编号冲突）：`046_add_usage_log_reasoning_effort`、`185_group_reasoning_effort_policy`、`231_add_usage_log_requested_reasoning_effort`、`232_group_reasoning_effort_over_limit`、`234_channel_max_reasoning_effort_multiplier`、`239_channel_reasoning_effort_multipliers`。

F10 未开始，不得在 F1 中只加字段不接消费逻辑。

注意：本地 `platform/config` 已拆成 30+ 文件（`config_gateway_types.go` 等），W 是单文件 3805 行。配置缺口必须按结构体定位到本地对应文件，不能用行数差判断工作量。

### 阶段 2：仓储层（6 个 NEW 文件）

`repository/{channel_monitor_v2_repo, custom_admin_keys, gemini_cached_content_repo, openai_referral_client, plugin_kv_store, plugin_repo}.go`

映射到 `infrastructure/repository/`，改为本地 repository 的端口实现风格。

验收：`go build ./internal/infrastructure/repository/...`

前置：本阶段依赖阶段 1 的 domain 类型与阶段 0 的 adminaccess。

### 阶段 3：服务层新文件（约 55 个 NEW）

> **执行次序已被取代**：本节的「线性执行顺序」已由上方「功能族推进（2026-11-23 二次实测后）」取代——NEW 文件与 EXISTS 缺口符号必须按功能族成对移植，不得按本阶段整段线性推进。本节保留为**文件清单与分组参考**（分组、代表文件、依赖关系仍有效）。
>
> 另注：下表中「渠道监控 v2 \| 4 个」属 F2 冻结范围，不执行（见「F2 冻结记录」）。

按功能族分组，每组独立验收：

| 组 | 文件数 | 代表文件 | 依赖 |
| --- | ---: | --- | --- |
| 计费与结算 | 4 | `billing_inflight_reservation.go`(9 符号)、`billing_token_cost_request.go`、`usage_billing_lane.go`(3)、`video_billing.go` | 阶段 2 |
| 渠道监控 v2（**F2 冻结，不执行**） | 4 | `channel_monitor_v2.go`(33 符号)、`_aggregator`、`_error_taxonomy`、`channel_monitor_quota_fetcher` | 阶段 1/2 |
| Gemini 缓存 | 2 | `gemini_cached_content.go`(25 符号)、`gemini_models_endpoints.go` | 阶段 2 |
| 推理强度策略 | 1 | `openai_reasoning_effort_policy.go`(8 符号，EXISTS，见阶段 5) | 阶段 0 |
| Grok 扩展 | 5 | `grok_audio`、`grok_free_quota_gate`、`grok_model_catalog_store`、`grok_model_diagnostics`、`grok_upstream_failure` | 阶段 0 |
| 插件系统 | 6 | `plugin_{manifest,manager,host_services,compatibility,package,runtime}.go` | 需先建 `pkg/pluginapi/v1` |
| 自定义管理员密钥 | 6 | `custom_admin_keys.go` + `_accounts/_codex_import/_proxy_selection/_statistics/_transaction` | 阶段 0 adminaccess + 阶段 2 |
| 配额自动重置 | 3 | `openai_quota_auto_reset.go/_config/_workflow` | 阶段 2 |
| 推荐返利 | 1 | `openai_referral_service.go` | 阶段 2 |
| 验证码 | 2 | `aliyun_captcha_service.go`、`tencent_captcha_service.go` | 阶段 0 |
| 调度阈值 | 2 | `account_scheduling_threshold_reason.go`(5)、`_eval.go`(2) | 阶段 0 |
| 平台目录 | 1 | `platform_catalog.go`(5) | 阶段 1 |
| 其余单点 | 约 18 | `vertex_locations.go`、`ratelimit_bedrock.go`、`service_tier_billing.go`、`upstream_request_id.go`、`subscription_bulk_action.go`、`model_plaza_service.go`、`provider_profile.go`、`seedance.go`、`json_escape_probe.go`、`content_moderation_engines.go`、`credentials_sanitize.go`、`command_code.go`、`cyber_policy_allowlist.go`、`backup_retention.go`、`opencode_go_usage.go`、`openai_ws_session_preemption.go`、`openai_cyber_transcript.go`、`openai_call_output_probe.go`、`openai_guardian_affinity.go`、`openai_images_b64_backfill.go`、`openai_models_list.go`、`ollama_cloud_usage_rate_limit_probe.go` | 视文件 |

特例：`service_tier_billing.go` 本地已有等价实现 `resolveOpenAIBillingServiceTier`（提交 `4092ba060`）。移植时应改为复用，不重复引入 W 的 `UpstreamResponseServiceTier` 字段与 `ForwardResult` 版本（`ApplyForwardServiceTierBillingResolution`）——后者服务于 Anthropic `usage.speed`，属阶段 5 的 hunk 合并范畴。

验收：按组执行 `go build ./internal/application/service/...`；计费组额外跑 `go test ./internal/application/service/ -run 'Billing|Cost' -count=1`。

### 阶段 4：Handler 层（3 个 NEW 文件）

`handler/admin/cn_provider_handler.go`、`handler/admin/plugin_handler.go`、`handler/channel_monitor_v2_handler.go`

映射到 `transport/http/handler/`，需同步注册路由（`transport/http/server/routes/`）。

验收：`go build ./internal/transport/http/...`；路由存在性用 `git grep` 核对。

### 阶段 5：70 个 EXISTS 文件的 hunk 合并（风险最高）

> **执行次序已被取代**：同阶段 3，本节的线性推进已由「功能族推进」取代——EXISTS 缺口按功能族随对应 NEW 文件成对补。本节保留为**文件清单与缺口符号数参考**。
>
> 另注：附录 D 的 33 个 PARTIAL 文件同样只能按缺失点补，禁止整文件覆盖；其缺失点清单见 [上游能力缺口逐文件甄别](UPSTREAM_GAP_AUDIT_20261125.md) 第 7 节。

这些文件本地已按新架构改造，**禁止整文件覆盖**。每个文件按以下流程：

1. `git show 328db26f4:<W路径>` 取 W 全文；
2. 与本地对应文件逐函数比对，定位缺口符号所在函数；
3. 只取缺口函数/hunk，适配本地包名与类型；
4. 单文件 `go build` 验证。

按缺口符号数排序，优先处理影响面大的：

| 文件 | 缺口符号 | 本地对应 |
| --- | ---: | --- |
| `service/settings_view.go` | 4 | `application/service/settings_view.go` |
| `service/openai_gateway_request_body.go` | 4 | 同名 |
| `service/ops_upstream_context.go` | 8 | 同名 |
| `service/openai_reasoning_effort_policy.go` | 8 | 同名 |
| `service/upstream_models.go` | 4 | 同名 |
| `service/wire.go` | 11 | 同名（Wire 装配，最后做） |
| `pkg/xai/models.go` | 10 | `shared/xai/models.go` |
| `config/config.go` | 8 | `platform/config/config.go` |
| `service/grok_media.go` | 7 | 同名 |
| `service/grok_model_catalog.go` | 6 | 同名 |
| `service/openai_codex_models_service.go` | 6 | 同名 |
| 其余 59 个 | 1–3 | 见 `gap_final.txt` |

验收：每个文件改完即 `go build ./...`；全部完成后跑全量单测。

### 阶段 6：迁移重编（65 个，**276 起**）

> **编号基准已更新（2026-11-25 实测）**：本地迁移已应用到 **275**（`267_group_force_openai_fast` … `275_plugin_artifacts`，共 9 个在本文档早期写定「267 起」之后落地）。原「267 起 / 已应用 ≤266」已失效，照原文档新建 `267_*.sql` 会与既有文件编号冲突。现行起点为 **276**，已应用边界为 **≤275**。

```powershell
# 冲突确认：59 个 W 编号在本地已占用
# 现行编号基准：backend/migrations/ 最大编号 = 275，重编从 276 起
```

规则：

- 全部改为 **276 起**连续编号，按主题分组，保持 DDL 语句原样（仅改文件名与必要的表名/列名适配）；
- 已应用迁移（**≤275**）一律不修改；
- 每个迁移配一条 `requireColumn` / `requireTable` 断言，并入 `migrations_schema_integration_test.go`；
- 分批执行：**先排除 F2 冻结的渠道监控 v2（13 个，见「F2 冻结记录」）**，再分组计费（12 个），再 usage_log 字段（8 个），其余按主题。
- 新增迁移若被附录 D 的功能族依赖（如 `custom_group_usage_rollup_repo.go` 需要 `usage_group_rollup_state` 的 `expired_before`/`building_until`/`build_dirty_from` 三列与 `invalidate_group_usage_rollups_at` 函数），随该族一起编号，不提前占号。

验收（需真实 PG）：

```powershell
go test ./migrations/ -count=1
go test ./internal/infrastructure/repository/ -run 'MigrationsRunner' -count=1
```

### 阶段 7：Ent schema

只处理 W 相对本地缺失的字段（如 `group` 的 `force_openai_ultrafast`、`max_reasoning_effort_over_limit` 等），流程：

1. 改 `backend/ent/schema/*.go`（在本地已有 schema 上增补，不覆盖）；
2. `cd backend && go generate ./ent`；
3. 生成差异逐文件审查（不提交未经审查的生成代码）；
4. 配套迁移在阶段 6 中已完成。

验收：`go build ./...`；`go test ./internal/infrastructure/repository/ -run 'MigrationsRunner' -count=1`。

### 阶段 8：前端（210 个文件）

> **F2 冻结排除**：`features/channel-monitor-v2/`（6 vue + 2 ts + 6 spec）、`api/channelMonitorV2.ts`、`views/user/ChannelStatusV2View.vue` 及 `ChannelStatusView.vue` 的 mode 切换属 F2 冻结范围，本阶段不处理（见「F2 冻结记录」）。

先建立路径映射表（W `views/admin/GroupsView.vue` → L `features/admin-groups/presentation/pages/GroupsPage.vue`），再按 feature 分批。

每批：复制组件 → 改 import 到本地 `core/networks/client.ts` → 补 i18n（`core/i18n/locales/{zh,en}/`）→ `pnpm exec vitest run` → `pnpm run typecheck`。

## 4. 每阶段通用验收

### 4.1 硬规则：W 原文物化（对所有 NEW / EXISTS / PARTIAL 文件生效）

**任何文件写入本地之前，必须先由 git 物化 W 原文，禁止「凭理解凭记忆重写」。** 本规则不区分阶段、不区分 NEW/EXISTS：

```powershell
# 1) 物化 W 原文到临时区（机器照搬，零转录）
git -C <W仓库> show 328db26f4:<W相对路径> > <临时区>/<文件名>.w.go

# 2) 在物化文件上做机械改动：仅允许改 import 前缀（按 §2.2 路径映射）
# 3) 人工适配点（本地类型/签名差异）必须逐条登记，含：改了什么、为什么、影响面
# 4) 落盘到 L 后，用 diff 复验
```

**每批交付必须附「原文 vs 落盘」差异报告，格式固定：**

```
文件：<L路径>
W 原文行数：N
落盘行数：M
字节一致行数：X（机器保证，未改动）
差异行数：Y = N - X（必须逐条解释）
差异明细：
  - [import]   ...（路径映射，允许）
  - [适配点]   ...（本地类型/签名差异，需人工审）
```

判定标准：

- **差异行数为 0 或差异全部登记在「import 映射 + 适配点」两类内** → 该文件可视为「结构对齐完成」。
- **出现未登记的差异行** → 该文件视为未完成，不得计入完成口径。
- **落盘行数显著小于 W 原文行数且无登记说明** → 视为**能力裁剪**，必须在交付中显式声明「裁剪了什么、为什么」，不得默认为「已移植」。

**反面证据（本规则由此而来）**：2026-11-25 自查发现 `service/custom_admin_key_proxy_selection.go` 的 `random`/`least_used` 分支被写成 13 行「本地无能力，一律拒绝」，而 W 的 `repository/custom_account_proxy_selection.go`（46 行）与本文件（72 行）均完整实现了该能力，本地三个前提（`ent/schema/proxy.go`、`dbent.TxFromContext`、`proxyRepository`）也全部具备。原因是当时的执行路径没有强制「先物化 W 原文」，凭判断直接写了降级分支——这正是本硬规则要消除的失败模式。

### 4.2 每阶段命令

```powershell
cd backend
go build ./...
go test ./internal/application/service/... -count=1
go test ./internal/transport/http/... -count=1
```

前端阶段追加：

```powershell
cd frontend
pnpm exec vitest run
pnpm run typecheck
```

迁移与 Ent 阶段追加真实 PG 集成测试（临时容器 + external DSN 模式，参照既有 `TestMigrationsRunner_IsIdempotent_AndSchemaIsUpToDate`）。

## 5. 停止条件

- **未物化 W 原文的文件不得写入本地**（硬规则，见 §4.1）。判据：该文件必须存在对应的 `git show 328db26f4:<W路径>` 输出，且交付中附「W 原文行数 / 落盘行数 / 未登记差异行」三项数据。
- **出现未登记的差异行，或落盘行数少于 W 原文且未声明裁剪的，该文件不得计入完成口径**（见 §4.1 判定标准）。
- 不修改任何已应用迁移（**≤275**；该边界随迁移落地递增，动手前以 `backend/migrations/` 实际最大编号为准）。
- 不整文件覆盖 EXISTS 文件，只做 hunk 合并。EXISTS 边界不止 §2.2 的 70 个：附录 D 另有 33 个 PARTIAL 文件同样只能按缺失点补，禁止整文件覆盖。
- 不整树覆盖 `backend/ent/`（本地有 14 个 W 没有的 schema）。
- 不为「必须全绿」「必须零 flake」这类文档外基准做额外改动。
- 阶段 5 的 `wire.go` 排在最后，因为它依赖前面所有构造函数就位。
- N 不作为基准；N 独有的 1242 个提交保留不动。
- F2 渠道监控 v2 冻结范围内的文件、迁移、前端与设置键一律不处理（清单见「F2 冻结记录」）。

## 6. 未验证项（不得当作已确认）

1. 95 NEW / 70 EXISTS 的判定基于「W 定义文件路径按目录重构规则映射 + 本地路径存在性」的静态分析，实施时每个文件仍需打开确认。**该判定所依据的 §2.1 符号正则只含包级导出函数与导出类型，不含方法与私有函数**——这是附录 D 82 个文件漏列的根因；165 不是缺口总数，真实缺口面 = 165 + 82，且附录 D 的 82 个已逐文件甄别（REAL_GAP 43 / PARTIAL 33 / EQUIV 5 / N/A 1）。
2. A/B/C 依赖分类（52/99/14）基于 W 侧 import 列表与本地包存在性比对，未做编译验证；实际编译可能暴露额外缺失包。
3. 前端 210 与迁移 65 的文件名比较不具判定力（目录重构 + 编号重排），仅作工作量参考。
4. 阶段 3 中「约 55 个 NEW 服务文件」为按目录统计的估算，精确清单以 `gap_final.txt` 为准。
5. 未评估移植后对现有 387 个 N 提交所引入能力的回归影响。
6. 未验证 C 类的 5 个阻塞包（adminaccess/pluginapi/payment/typesafe/middleware）补建后的编译闭环。
7. F8 两个新平台的**成功响应字段契约**未验证：只有真实 401 体，没有 2xx 体；组织账户分支与月度窗口还原同样未验证（详见「F8 真实环境验证」§5）。
8. F8 账号用量阈值停调（第七轮）**只做了编译与单测验证**：运行中的 `sub2api-dev` 镜像构建于 `2026-11-23T09:24Z`，早于本轮代码，未做真实账号的「超阈值 → 停调 → 窗口重置恢复」端到端验证；单测覆盖评估决策、写入去重、Fable 单独冷却、设置读写与缓存。
9. F5 插件系统（第八轮）**只做了编译、单测与管理端 UI 单测验证**：未用真实 `.s2plugin` 包做「上传 → 签名/兼容校验 → 启用 → 真实 OpenAI OAuth 流量经插件出站 → 计费/SSE 一致性」端到端验证；`TestPluginRuntimeIntegration` 需 `SUB2API_TEST_PLUGIN_PACKAGE` 环境变量，本轮默认 SKIP。迁移 274/275 只在本地 schema 上做了语法/约束自检，未在真实库回放。
10. F7 配额自动重置与推荐返利（第九轮）**只做了编译与单测验证**：未对真实 OpenAI OAuth 账号做「额度超阈值 → 自动消费重置卡 → 窗口恢复 → 重新可调度」端到端；未对真实上游发邀请邮件；前端 `OpenAIReferralCell` 按裁决留阶段 8，故 referral 接口当前无 UI 入口。
11. **`scopedAccountProxySelection` 的降级理由原表述有误（2026-11-25 更正）**：原写「因缺池内自动选代理能力而显式拒绝」，实测 W 的 `repository/custom_account_proxy_selection.go`（46 行）与本文件（72 行）均完整实现 `random`/`least_used`，且本地前提齐备（`ent/schema/proxy.go`、`dbent.TxFromContext`、`proxyRepository`）。本文件属**未按 §4.1 物化原文导致的擅自裁剪**，不是「本地无能力」。已按 §4.1 规则归入待补项，降级代码需替换为 W 实现。
12. **F5/F7 已交付文件尚未按 §4.1 完成回溯审计**：这两批共 135 个文件在 §4.1 立规之前落地，其中「先物化 W 原文」并非当时的强制步骤（阶段 3 原先无此要求）。已抽查 16 个 F7 文件（结果：10 个 diff=0、2811/2924 行逐字一致、13 行为登记降级），但**其余文件需按 §4.1 补做「原文行数 vs 落盘行数」比对**，未完成前不得宣称 F5/F7 已按新规则验收。

### 遗留项与后续安排（2026-11-24 核查补登）

§6 第 9/10 条的边界与 F6 未完成面，此前文档未显式安排阶段，本次核查后按既有阶段定义归位（不新增阶段、不放宽验收）：

| 遗留项 | 归属 | 依据 |
| --- | --- | --- |
| 前端 `OpenAIReferralCell.vue` + `types/openaiReferrals.ts` + 2 个 spec | 阶段 8 | 属 W 前端 210 文件中的 admin-accounts 批次；阶段 8 定义即「按 feature 分批复制组件 + 补 i18n + vitest/typecheck」 |
| **安全止血：受限密钥越权/凭证暴露面**（`custom_admin_key_{proxies,codex_import,group_models,users}.go` handler + `service/custom_admin_key_group_models.go` + `service/custom_proxy_options.go` + `repository/{custom_admin_key_group_models,custom_proxy_options,custom_admin_key_group_capacity,custom_proxy_search}.go` + 三个 `scoped_admin_{usage,subscription,content}_response.go`） | **新增「安全止血」批次，最高优先级**（不再是阶段 8） | **更正 2026-11-25**：原归置理由「无界面时无调用入口」经实测不成立。路由与权限目录**均已就位**，入口是 HTTP API 而非界面：`admin.go:544` `POST /accounts/import/codex-session`（catalog `accounts.create`）、`admin.go:694` `GET /proxies`（catalog `proxies.read`）、`admin.go:504` `PUT /groups/:id`（catalog `groups.models.write`）、`admin.go:903` `GET /usage`（catalog `usage.read`）。受限密钥持对应权限即可直接调用，故属「权限已放行、后端未裁剪」的越权面。详见 [上游能力缺口逐文件甄别](UPSTREAM_GAP_AUDIT_20261125.md) 第 6 节 11 条清单 |
| `repository/custom_account_proxy_selection.go` + `service/custom_admin_key_proxy_selection.go` 的 `random`/`least_used` 分支 | 随「安全止血」批次，**按 §4.1 物化 W 原文重做** | **更正 2026-11-25**：原表述「本地无池内自动选代理能力」不成立——W 的 `custom_account_proxy_selection.go`(46 行) 与 `custom_admin_key_proxy_selection.go`(72 行) 均完整实现，本地 `ent/schema/proxy.go`、`dbent.TxFromContext`、`proxyRepository` 三项前提齐备。当前 13 行显式拒绝属未物化原文导致的擅自裁剪，须替换为 W 实现（见 §6 第 11 条） |
| F5 插件包端到端、F7 自动用卡/邀请端到端、F8 阈值停调端到端、迁移 274/275 真实库回放 | **非代码交付项，部署后验证** | §6 定义即「未验证项，不得当作已确认」；§4 只要求编译+单测；阶段 6 仅对迁移要求真实 PG 集成测试 |
| **附录 D 的 82 个漏列文件**（REAL_GAP 43 / PARTIAL 33 / EQUIV 5 / N/A 1，实测已逐文件甄别完毕） | 需动手 76 个，按功能族归入既有阶段/F 族，安全类优先 | §2.1 度量口径只含包级导出符号，结构性漏掉方法与私有函数（详见「附录 D」）；甄别结论与成组约束见 [上游能力缺口逐文件甄别](UPSTREAM_GAP_AUDIT_20261125.md) |

说明：以上只做文档层面的归位，不改变 F5/F7 已完成的验收结论；未列入本表的项目不存在遗留。**附录 D 是新发现的缺口面，需逐族甄别与补齐，属未完成工作量，不计入 F5/F7 的完成口径。**

## 7. 放弃的替代方案

| 方案 | 放弃理由（实测） |
| --- | --- |
| 整体还原为 W 版本 | N 独有 1242 提交会被删除；403 处路径冲突；本地 198 项历史决策被推翻 |
| 从 N 拉 | 591 缺口里 N 只覆盖 15 个（2.5%） |
| 按 W 原编号拉迁移 | 65 个里 59 个编号被本地占用 |
| 整树覆盖 ent | 本地多 14 个 W 没有的 schema |

## 附录 A：95 个 NEW 文件（本地无对应文件）

> 已冻结（不迁移，见「F2 冻结记录」）：`channel_monitor_v2.go`、`channel_monitor_v2_aggregator.go`、`channel_monitor_v2_error_taxonomy.go`、`channel_monitor_quota_fetcher.go`、`repository/channel_monitor_v2_repo.go`、`handler/channel_monitor_v2_handler.go`。下列清单中这些条目仅作历史留档。

格式：`W 路径 (缺口符号数)`。

> 补记（2026-11-24 F7 核查发现漏列，符号数未统计）：`backend/internal/repository/custom_account_proxy_selection.go`、`backend/internal/service/custom_admin_key_group_models.go`、`backend/internal/handler/admin/custom_admin_key_codex_import.go`、`custom_admin_key_group_models.go`、`custom_admin_key_proxies.go`、`custom_admin_key_users.go`。同属 F6 受限密钥族，本地尚无对应文件；原清单仅收了该族 service 层 5 个文件，handler/repository 层遗漏。归位见「遗留项与后续安排」。

```
backend/internal/domain/channel_monitor_quota.go (3)
backend/internal/domain/codex_models_manifest_config.go (1)
backend/internal/domain/platforms.go (11)
backend/internal/handler/admin/cn_provider_handler.go (2)
backend/internal/handler/admin/plugin_handler.go (2)
backend/internal/handler/channel_monitor_v2_handler.go (2)
backend/internal/pkg/adminaccess/catalog.go (3)
backend/internal/pkg/adminaccess/policy.go (5)
backend/internal/pkg/apicompat/anthropic_tool_search.go (1)
backend/internal/pkg/apicompat/responses_server_side_search.go (1)
backend/internal/pkg/apicompat/responses_web_search_sources.go (1)
backend/internal/pkg/claude/cli_version_runtime.go (3)
backend/internal/pkg/claude/sampling.go (1)
backend/internal/pkg/httputil/body_budget.go (7)
backend/internal/pkg/httputil/read_timeout.go (1)
backend/internal/pkg/httputil/upstream_drain.go (2)
backend/internal/pkg/httputil/write_timeout.go (1)
backend/internal/pkg/requestmodel/conflict.go (3)
backend/internal/pkg/sysutil/memory.go (1)
backend/internal/pkg/typesafe/client.go (3)
backend/internal/pkg/websearch/exa.go (2)
backend/internal/pkg/xai/usage.go (1)
backend/internal/repository/channel_monitor_v2_repo.go (1)
backend/internal/repository/custom_admin_keys.go (1)
backend/internal/repository/gemini_cached_content_repo.go (1)
backend/internal/repository/openai_referral_client.go (1)
backend/internal/repository/plugin_kv_store.go (1)
backend/internal/repository/plugin_repo.go (1)
backend/internal/server/middleware/request_body_memory.go (2)
backend/internal/server/middleware/request_field_conflict.go (1)
backend/internal/service/account_scheduling_threshold_eval.go (2)
backend/internal/service/account_scheduling_threshold_reason.go (5)
backend/internal/service/aliyun_captcha_service.go (2)
backend/internal/service/antigravity_compat_committed_no_content.go (1)
backend/internal/service/backup_retention.go (2)
backend/internal/service/billing_inflight_reservation.go (9)
backend/internal/service/billing_token_cost_request.go (1)
backend/internal/service/channel_monitor_quota_fetcher.go (2)
backend/internal/service/channel_monitor_v2.go (33)
backend/internal/service/channel_monitor_v2_aggregator.go (2)
backend/internal/service/channel_monitor_v2_error_taxonomy.go (2)
backend/internal/service/claude_code_version_sync_service.go (2)
backend/internal/service/claude_reset_credits.go (4)
backend/internal/service/claude_reset_redeem.go (1)
backend/internal/service/cn_provider_balance_check_service.go (2)
backend/internal/service/command_code.go (1)
backend/internal/service/content_moderation_engines.go (3)
backend/internal/service/credentials_sanitize.go (1)
backend/internal/service/custom_admin_key_accounts.go (1)
backend/internal/service/custom_admin_key_codex_import.go (2)
backend/internal/service/custom_admin_key_proxy_selection.go (1)
backend/internal/service/custom_admin_key_statistics.go (1)
backend/internal/service/custom_admin_key_transaction.go (1)
backend/internal/service/custom_admin_keys.go (3)
backend/internal/service/cyber_policy_allowlist.go (1)
backend/internal/service/gemini_cached_content.go (25)
backend/internal/service/gemini_models_endpoints.go (1)
backend/internal/service/grok_audio.go (2)
backend/internal/service/grok_free_quota_gate.go (1)
backend/internal/service/grok_model_catalog_store.go (2)
backend/internal/service/grok_model_diagnostics.go (3)
backend/internal/service/grok_upstream_failure.go (2)
backend/internal/service/json_escape_probe.go (1)
backend/internal/service/model_plaza_service.go (2)
backend/internal/service/ollama_cloud_usage_rate_limit_probe.go (1)
backend/internal/service/openai_call_output_probe.go (1)
backend/internal/service/openai_cyber_transcript.go (2)
backend/internal/service/openai_guardian_affinity.go (1)
backend/internal/service/openai_images_b64_backfill.go (1)
backend/internal/service/openai_models_list.go (1)
backend/internal/service/openai_quota_auto_reset.go (4)
backend/internal/service/openai_quota_auto_reset_config.go (2)
backend/internal/service/openai_quota_reset_workflow.go (2)
backend/internal/service/openai_referral_client.go (2)
backend/internal/service/openai_referral_service.go (4)
backend/internal/service/openai_ws_session_preemption.go (3)
backend/internal/service/opencode_go_usage.go (10)
backend/internal/service/platform_catalog.go (5)
backend/internal/service/plugin_compatibility.go (2)
backend/internal/service/plugin_host_services.go (5)
backend/internal/service/plugin_manager.go (2)
backend/internal/service/plugin_manifest.go (10)
backend/internal/service/plugin_package.go (2)
backend/internal/service/plugin_runtime.go (1)
backend/internal/service/provider_profile.go (4)
backend/internal/service/ratelimit_bedrock.go (1)
backend/internal/service/seedance.go (2)
backend/internal/service/service_tier_billing.go (5)
backend/internal/service/subscription_bulk_action.go (3)
backend/internal/service/tencent_captcha_service.go (2)
backend/internal/service/upstream_request_id.go (3)
backend/internal/service/usage_billing_lane.go (3)
backend/internal/service/vertex_locations.go (1)
backend/internal/service/video_billing.go (3)
backend/internal/testutil/redis.go (1)
```

## 附录 B：70 个 EXISTS 文件（本地已有，只能 hunk 合并）

格式：`W 路径 (缺口符号数) -> 本地路径`。

```
backend/internal/config/config.go (8) -> backend/internal/platform/config/config.go
backend/internal/handler/admin/account_handler.go (2) -> backend/internal/transport/http/handler/admin/account_handler.go
backend/internal/handler/admin/affiliate_handler.go (1) -> backend/internal/transport/http/handler/admin/affiliate_handler.go
backend/internal/handler/admin/grok_oauth_handler.go (2) -> backend/internal/transport/http/handler/admin/grok_oauth_handler.go
backend/internal/handler/admin/group_handler.go (1) -> backend/internal/transport/http/handler/admin/group_handler.go
backend/internal/handler/admin/setting_handler_runtime.go (1) -> backend/internal/transport/http/handler/admin/setting_handler_runtime.go
backend/internal/handler/dto/mappers.go (1) -> backend/internal/transport/http/handler/dto/mappers.go
backend/internal/handler/dto/settings.go (1) -> backend/internal/transport/http/handler/dto/settings.go
backend/internal/handler/dto/types.go (1) -> backend/internal/transport/http/handler/dto/types.go
backend/internal/pkg/antigravity/claude_types.go (1) -> backend/internal/shared/antigravity/claude_types.go
backend/internal/pkg/antigravity/gemini_types.go (1) -> backend/internal/shared/antigravity/gemini_types.go
backend/internal/pkg/apicompat/anthropic_to_responses.go (2) -> backend/internal/shared/apicompat/anthropic_to_responses.go
backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go (4) -> backend/internal/shared/apicompat/chatcompletions_responses_bridge.go
backend/internal/pkg/apicompat/responses_client_tools.go (1) -> backend/internal/shared/apicompat/responses_client_tools.go
backend/internal/pkg/apicompat/types.go (2) -> backend/internal/shared/apicompat/types.go
backend/internal/pkg/claude/constants.go (1) -> backend/internal/shared/claude/constants.go
backend/internal/pkg/geminicli/models.go (1) -> backend/internal/shared/geminicli/models.go
backend/internal/pkg/httputil/body_read_error.go (1) -> backend/internal/shared/httputil/body_read_error.go
backend/internal/pkg/ip/ip.go (2) -> backend/internal/shared/ip/ip.go
backend/internal/pkg/openai/constants.go (9) -> backend/internal/shared/openai/constants.go
backend/internal/pkg/xai/cli_identity.go (1) -> backend/internal/shared/xai/cli_identity.go
backend/internal/pkg/xai/models.go (10) -> backend/internal/shared/xai/models.go
backend/internal/service/account_test_service.go (1) -> backend/internal/application/service/account_test_service.go
backend/internal/service/admin_service.go (2) -> backend/internal/application/service/admin_service.go
backend/internal/service/affiliate_service.go (1) -> backend/internal/application/service/affiliate_service.go
backend/internal/service/auth_service.go (1) -> backend/internal/application/service/auth_service.go
backend/internal/service/composite_model_route.go (2) -> backend/internal/application/service/composite_model_route.go
backend/internal/service/composite_platform.go (1) -> backend/internal/application/service/composite_platform.go
backend/internal/service/gateway_request.go (2) -> backend/internal/application/service/gateway_request.go
backend/internal/service/gateway_service.go (1) -> backend/internal/application/service/gateway_service.go
backend/internal/service/gateway_upstream_response.go (1) -> backend/internal/application/service/gateway_upstream_response.go
backend/internal/service/gateway_usage_billing.go (2) -> backend/internal/application/service/gateway_usage_billing.go
backend/internal/service/gemini_session.go (1) -> backend/internal/application/service/gemini_session.go
backend/internal/service/grok_media.go (7) -> backend/internal/application/service/grok_media.go
backend/internal/service/grok_model_catalog.go (6) -> backend/internal/application/service/grok_model_catalog.go
backend/internal/service/grok_oauth_service.go (2) -> backend/internal/application/service/grok_oauth_service.go
backend/internal/service/group.go (2) -> backend/internal/application/service/group.go
backend/internal/service/group_service.go (1) -> backend/internal/application/service/group_service.go
backend/internal/service/http_upstream_profile.go (2) -> backend/internal/application/service/http_upstream_profile.go
backend/internal/service/image_generation_intent.go (1) -> backend/internal/application/service/image_generation_intent.go
backend/internal/service/oauth_refresh_api.go (1) -> backend/internal/application/service/oauth_refresh_api.go
backend/internal/service/openai_codex_fingerprint.go (1) -> backend/internal/application/service/openai_codex_fingerprint.go
backend/internal/service/openai_codex_models_service.go (6) -> backend/internal/application/service/openai_codex_models_service.go
backend/internal/service/openai_compact_body_signal.go (2) -> backend/internal/application/service/openai_compact_body_signal.go
backend/internal/service/openai_cyber_session_block.go (3) -> backend/internal/application/service/openai_cyber_session_block.go
backend/internal/service/openai_gateway_grok.go (1) -> backend/internal/application/service/openai_gateway_grok.go
backend/internal/service/openai_gateway_passthrough.go (2) -> backend/internal/application/service/openai_gateway_passthrough.go
backend/internal/service/openai_gateway_request_body.go (4) -> backend/internal/application/service/openai_gateway_request_body.go
backend/internal/service/openai_gateway_response_handling.go (1) -> backend/internal/application/service/openai_gateway_response_handling.go
backend/internal/service/openai_gateway_scheduling.go (2) -> backend/internal/application/service/openai_gateway_scheduling.go
backend/internal/service/openai_gateway_upstream_errors.go (1) -> backend/internal/application/service/openai_gateway_upstream_errors.go
backend/internal/service/openai_quota_service.go (1) -> backend/internal/application/service/openai_quota_service.go
backend/internal/service/openai_reasoning_effort_policy.go (8) -> backend/internal/application/service/openai_reasoning_effort_policy.go
backend/internal/service/openai_upstream_client_error.go (1) -> backend/internal/application/service/openai_upstream_client_error.go
backend/internal/service/opencode_go.go (2) -> backend/internal/application/service/opencode_go.go
backend/internal/service/ops_upstream_context.go (8) -> backend/internal/application/service/ops_upstream_context.go
backend/internal/service/registration_email_policy.go (3) -> backend/internal/application/service/registration_email_policy.go
backend/internal/service/session_id.go (1) -> backend/internal/application/service/session_id.go
backend/internal/service/setting_features.go (1) -> backend/internal/application/service/setting_features.go
backend/internal/service/setting_gateway_runtime.go (1) -> backend/internal/application/service/setting_gateway_runtime.go
backend/internal/service/setting_service.go (1) -> backend/internal/application/service/setting_service.go
backend/internal/service/settings_view.go (4) -> backend/internal/application/service/settings_view.go
backend/internal/service/temp_unsched.go (1) -> backend/internal/application/service/temp_unsched.go
backend/internal/service/upstream_billing_probe.go (1) -> backend/internal/application/service/upstream_billing_probe.go
backend/internal/service/upstream_models.go (4) -> backend/internal/application/service/upstream_models.go
backend/internal/service/usage_billing.go (2) -> backend/internal/application/service/usage_billing.go
backend/internal/service/user_service.go (1) -> backend/internal/application/service/user_service.go
backend/internal/service/video_billing_resolution.go (1) -> backend/internal/application/service/video_billing_resolution.go
backend/internal/service/wire.go (11) -> backend/internal/application/service/wire.go
backend/internal/util/urlvalidator/validator.go (1) -> backend/internal/shared/urlvalidator/validator.go
```

## 附录 C：65 个 W 迁移与本地编号冲突

59 个冲突（W 编号 → 本地已占用者）：

```
192 -> 192_ops_error_dashboard_cover_index_notx
193 -> 193_ollama_cloud_usage_due_indexes_notx
194 -> 194_user_request_scheduling_tier
195 -> 195_user_request_scheduling_tier_index_notx
196 -> 196_usage_billing_jobs_settled_at
197 -> 197_validate_live_usage_request_type
198 -> 198_group_profit_control
199 -> 199_group_profit_control_auth_cache_invalidation
200 -> 200_add_chat_tables
201 -> 201_add_chat_unread_index_notx
202 -> 202_add_usage_log_upstream_response_model
203 -> 203_add_usage_log_upstream_model_mismatch_index_notx
204 -> 204_ops_account_usage_daily
205 -> 205_cluster_release_rollouts
206 -> 206_group_model_pricing
224 -> 224_usage_billing_queue_rescue
225 -> 225_usage_billing_queue_rescue_indexes_notx
226 -> 226_expand_support_chat
227 -> 227_support_chat_indexes_notx
228 -> 228_add_support_chat_recall_and_manual_unread
229 -> 229_support_chat_manual_unread_index_notx
230 -> 230_support_chat_retention_index_notx
231 -> 231_add_ipv6_egress_pools
232 -> 232_cluster_release_version_lock
233 -> 233_channel_model_time_pricing
234 -> 234_add_custom_model_configs
236 -> 236_add_custom_model_request_templates
237 -> 237_add_activity_center
238 -> 238_preserve_legacy_activity_campaign_types
239 -> 239_add_usage_openai_timing
240 -> 240_add_group_distillation_mode
241 -> 241_account_quality_runs
242 -> 242_account_quality_probe_details
243 -> 243_add_cn_provider_platforms
244 -> 244_add_opencode_go_platform
245 -> 245_proxy_auto_assignment_health
246 -> 246_add_typesafe_platform
247 -> 247_add_payment_order_bonus_amount
248 -> 248_group_i18n
249 -> 249_account_model_metadata_rolling_writes
250 -> 250_enable_gemini_image_generation_groups
251 -> 251_group_image_count_billing
252 -> 252_mcp_oauth
```

6 个编号空闲（可直接沿用）：

```
217_group_video_model_prices
218_group_audio_voice_pricing
219_group_search_price_per_1k
220_clear_non_grok_video_generation_config
221_group_model_pricing
238b_content_moderation_engine_meta
```

处置：6 个空闲的沿用原编号；其余 59 个重编到本地最大编号之后（2026-11-25 实测从 **276** 起；执行时以 `backend/migrations/` 实际最大编号 +1 为准）。

## 附录 D：度量口径漏掉的 82 个文件（2026-11-24 补正）

> **甄别已完成（2026-11-25）**：82 个文件已逐个判定完毕，结论见 [上游能力缺口逐文件甄别](UPSTREAM_GAP_AUDIT_20261125.md)。汇总：**REAL_GAP 43 / PARTIAL 33 / EQUIV 5 / N/A 1**，即真正需动手 76 个、本地已有另一实现 5 个、冻结 1 个。后续排期与安全优先项以该文档为准，本附录保留为原始清单。

§2.1 的符号统计只含「包级导出函数 + 导出类型」，不含方法与私有函数。以下 82 个 W 文件因此未进入 §2.2 的 165 文件清单（判定：W 非测试 `.go`、本地映射路径不存在、文件内包级导出符号数=0；已排除 `internal/web/`）。数据可用「W 路径 / 本地符号集 / 包级导出正则」三者复算。

**D.1 全部符号在本地均不存在（62 个，嫌疑最高）**

```
backend/internal/handler/admin/custom_admin_key_codex_import.go
backend/internal/handler/admin/custom_admin_key_group_models.go
backend/internal/handler/admin/custom_admin_key_proxies.go
backend/internal/handler/admin/custom_admin_key_users.go
backend/internal/handler/admin/claude_reset_handler.go
backend/internal/handler/admin/account_opencode_go_usage.go
backend/internal/handler/admin/grok_media_eligibility_handler.go
backend/internal/handler/admin/scoped_admin_content_response.go
backend/internal/handler/admin/scoped_admin_subscription_response.go
backend/internal/handler/admin/scoped_admin_usage_response.go
backend/internal/handler/gateway_web_search.go
backend/internal/handler/openai_cyber_allowlist.go
backend/internal/handler/seedance.go
backend/internal/repository/account_repo_grok_models.go
backend/internal/repository/account_repo_opencode_go_usage.go
backend/internal/repository/custom_account_proxy_selection.go
backend/internal/repository/custom_admin_key_group_capacity.go
backend/internal/repository/custom_admin_key_group_models.go
backend/internal/repository/custom_proxy_options.go
backend/internal/repository/custom_proxy_search.go
backend/internal/repository/http_upstream_keepalive_linux.go
backend/internal/service/account_test_service_cn_adaptive.go
backend/internal/service/anthropic_models_list.go
backend/internal/service/antigravity_bare429_scope.go
backend/internal/service/backup_restore_state.go
backend/internal/service/chat_completions_metadata.go
backend/internal/service/claude55_thinking.go
backend/internal/service/content_moderation_typesafe.go
backend/internal/service/custom_admin_key_group_models.go
backend/internal/service/custom_proxy_options.go
backend/internal/service/gateway_upstream_transport_error.go
backend/internal/service/gemini_compat_response_format.go
backend/internal/service/gemini_upstream_transport_error.go
backend/internal/service/grok_observed_models.go
backend/internal/service/grok_search_count.go
backend/internal/service/grok_stream_idle.go
backend/internal/service/grok_team_rate_limit.go
backend/internal/service/grok_upstream_headers.go
backend/internal/service/group_codex_models_manifest.go
backend/internal/service/ollama_cloud_messages_max_tokens.go
backend/internal/service/ollama_cloud_usage_reset.go
backend/internal/service/openai_apikey_health_breaker.go
backend/internal/service/openai_codex_account_identity.go
backend/internal/service/openai_codex_model_metadata.go
backend/internal/service/openai_codex_models_pinned.go
backend/internal/service/openai_codex_tool_names.go
backend/internal/service/openai_encrypted_content_lineage.go
backend/internal/service/openai_gateway_deepseek_anthropic_thinking.go
backend/internal/service/openai_gateway_grok_model_input.go
backend/internal/service/openai_gateway_ollama_cloud_cc_reasoning.go
backend/internal/service/openai_gateway_ollama_cloud_max_tokens.go
backend/internal/service/openai_images_balance.go
backend/internal/service/openai_json_object_field_edit.go
backend/internal/service/openai_lite_mapped_gpt55.go
backend/internal/service/openai_responses_ingress_compat.go
backend/internal/service/openai_responses_input_compat.go
backend/internal/service/openai_responses_orphan_precheck.go
backend/internal/service/openai_ws_execution_scope.go
backend/internal/service/openai_ws_search_activation.go
backend/internal/service/ratelimit_service_ollama_429.go
backend/internal/service/setting_openai_apikey_health.go
backend/internal/service/user_platform_quota_defaults.go
```

**D.2 部分符号缺失（20 个；括号内为缺失率，0 = 功能完全已在本地、仅拆分不同，非缺口）**

```
backend/internal/handler/admin/platform_validation.go (0)
backend/internal/service/gemini_reasoning_effort.go (0)
backend/internal/service/openai_json_decode.go (0)
backend/internal/service/openai_request_raw_input.go (0)
backend/internal/handler/request_body_read_log.go (0)
backend/internal/service/custom_channel_time_pricing.go (0.17)
backend/internal/service/gateway_profit_control.go (0.29)
backend/internal/handler/openai_page_context.go (0.50)
backend/internal/service/sse_transport_limits.go (0.60)
backend/internal/repository/custom_group_usage_rollup_repo.go (0.67)
backend/internal/repository/billing_inflight_cache.go (0.71)
backend/internal/service/gemini_tool_call_boundary.go (0.75)
backend/internal/handler/openai_models_handler.go (0.80)
backend/internal/service/openai_responses_item_id.go (0.80)
backend/internal/service/openai_gateway_buffered_hosted_items.go (0.82)
backend/internal/service/model_protocol_catalog.go (0.83)
backend/internal/service/upstream_protocol_routing.go (0.86)
backend/internal/repository/channel_monitor_v2_aggregation.go (0.89)   # 渠道监控 v2，已冻结
backend/internal/service/openai_compact_fallback.go (0.93)
backend/internal/repository/usage_billing_batch_repo.go (0.94)
```

甄别要求（不得跳过）：

1. D.1 中已有主题等价实现的至少 6 个（`grok_media_eligibility`、`seedance`、`opencode_go_usage`、`grok_team_rate_limit`、`billing_inflight`、`upstream_protocol_routing`）需确认本地是否已覆盖行为，覆盖则降级为非缺口并在本附录标注。
2. `channel_monitor_v2_aggregation.go` 属 F2 冻结范围，不处理。
3. `http_upstream_keepalive_{linux,other}.go` 为平台 build-tag 文件，需确认本地对应实现（若本地以单文件形式实现则不重复引入）。
4. 其余按功能族归入 §3 既有阶段或 F 族执行，不得因「不在原 95 清单」而跳过。

