# 源仓库全局审计范围（2026-11-23）

本文件一次性给出「本地（L）与源仓库（W）差异」的**完整范围**，不含逐项结论。用途是让任何人能一眼看到：有多少东西要审、分成哪几块、每块当前状态如何。

配套：
- 作业单（怎么移植）：`UPSTREAM_SOURCE_SYNC_PLAN_20261123.md`
- 覆盖度盘点（审了多少）：`UPSTREAM_DIFF_SCOPE_20261123.md`

## 1. 冻结基准

```text
W = 328db26f450edbdf9f8d4344a3ea903ac6396842   Wei-Shaw/sub2api（v0.2.24，2026-11-20）
N = 56cc05d2ff16e5d234dc708b3a85d311c90f0ee2   DR-lin-eng/sub2api-no2api
L = HEAD（sync/from-source-20261123）
祖先 = 530c5e3a4f9c73ca2b0881191d0ef8e0d82c5484
```

```powershell
git rev-parse 328db26f4; git rev-parse HEAD; git rev-parse upstream/main
git merge-base 328db26f4 HEAD
```

## 2. 全局规模（实测）

```powershell
$mb = (git merge-base 328db26f4 HEAD).Trim()
git diff --name-only "$mb" "328db26f4"
```

| 指标 | 数值 |
| --- | ---: |
| W 独有提交 | 328 |
| L 独有提交 | 1202 |
| N 独有（W 没有） | 1242 |
| L 落后 N | 387 |
| W 侧改动文件 | 533 |
| 　其中生产文件 | 274 |
| 　其中测试文件 | 255 |
| W 新增文件（生产） | 26 |

生产文件按域：

| 域 | 文件数 |
| --- | ---: |
| `backend/internal/service` | 约 150 |
| `frontend/src` | 33 |
| `backend/internal/pkg/apicompat` | 11 |
| `backend/internal/repository` | 17 |
| `backend/internal/handler` | 15 |
| `backend/ent`（生成代码） | 9 |
| `backend/internal/pkg/websearch` | 4 |
| `backend/internal/pkg/antigravity` | 4 |
| `backend/internal/securityaudit` | 4 |
| `backend/internal/server/middleware` | 3 |
| `backend/migrations` | 3 |
| 其余（cmd、config、web、payment、Docker、docs） | 约 25 |

## 3. 三类差异框架（决定策略的关键）

「W 有、L 无」不是单一类别。必须先分三类，否则会做出错误决策（例如把本地落后 no2api 的东西当成「源独有」去移植，或者反之）。

| 类别 | 定义 | 处理路径 | 判据 |
| --- | --- | --- | --- |
| **A** | W 有 · N 有 · L 无 | 追平 N（本地滞后 387 提交） | 三方 grep 均为 W>0 N>0 L=0 |
| **B** | W 有 · N 无 · L 无 | 从 W 直连移植（本分支的作业） | W>0 N=0 L=0 |
| **C** | W 有 · N 改写 · L 继承改写 | 逐 hunk 语义对照，判断改写是否合理 | 三方都有，但语义不同 |

C 类最隐蔽，因为它不出现在任何两方 diff 里。已发现一例：`service_tier_billing.go`（W 2026-08-23 引入「只降不升」，N 的 `b9924475d` 改成「无条件采信」）。

## 4. 符号级抽样结果（17 个代表符号）

```powershell
foreach ($s in @('ExaProvider','vertexAPIHost','usageBillingLane',...)) {
  $w=(git grep -l "\b$s\b" 328db26f4 -- backend | Measure-Object -Line).Lines
  $n=(git grep -l "\b$s\b" upstream/main -- backend | Measure-Object -Line).Lines
  $l=(git grep -l "\b$s\b" HEAD -- backend | Measure-Object -Line).Lines
  "$s W=$w N=$n L=$l"
}
```

2026-11-23 实测：

```text
symbol                                   W      N      L      class
ApplyNativeToolSearch                    3      0      0      B:源独有
IsServerSideSearchCall                   6      4      0      A:落后N
IncludeWebSearchSources                  2      2      0      A:落后N
RejectsTemperature                       3      3      0      A:落后N
NewExaProvider                           3      3      0      A:落后N
RejectConflictingRequestFields           4      0      0      B:源独有
checkAndUpdatePricing                    2      1      1      L已存在
isVertexMultiRegion                      2      0      0      B:源独有
VertexUpstreamPriceMultiplier            6      0      0      B:源独有
normalizeBedrockErrorMessage             1      1      0      A:落后N
adaptThinkingToClaude55                  3      3      0      A:落后N
applyGeminiChatResponseFormat            3      3      0      A:落后N
snapshotUserPlatformQuotaDefaults        3      0      0      B:源独有
JSONMayEscapePlainASCII                  5      0      0      B:源独有
applyHTMLNoCacheHeaders                  3      3      0      A:落后N
usageBillingLane                         1      0      0      B:源独有
WithGatewaySchedulingModel               3      3      0      A:落后N
```

统计：A 类 9、B 类 7、已存在 1。

**结论性事实：抽样中约半数「缺失」其实是本地落后 no2api，不是源仓库独有。** 因此追平 N 与直连 W 是两条必须并行的路线，缺一不可。

## 5. 逐域范围清单

每个域给出：W 侧文件、已知缺口（符号级）、状态。状态只有三种：`已审`、`已登记未审`、`未扫描`。

### D1 计费与定价

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `billing_service.go`、`billing_cache_service.go`、`gateway_usage_billing.go`、`usage_billing.go`、`usage_billing_lane.go`、`pricing_service.go`、`model_pricing_resolver.go`、`account_stats_pricing.go`、`openai_gateway_usage.go`（共 9+） |
| 已知缺口 | `CacheStoragePricePerTokenHour`(W6/L0)、`applyUpstreamPriceFactor`(W2/L0)、`enforceOpenAIFastPricingRatio`(W1/L0)、`openAIModelFastPricingRatio`(W1/L0)、`openAIUltrafastMultiplier`(W3/L0)、`reasoningEffortBillingMultiplier`(W4/L0)、`usageBillingLane`(B类)、`usage_billing_batch_repo.go`(B类，14 个函数) |
| 已审 | 档位只降不升（已移植，`4092ba060`） |
| 状态 | 已登记未审（除档位项） |

### D2 网关请求处理与转发

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `gateway_forward*.go`、`gateway_request.go`、`gateway_upstream_*.go`、`gateway_scheduling.go`、`gateway_billing_header.go`、`gateway_tool_rewrite.go`、`gateway_websearch_emulation.go`、`gateway_systemone.go`、`gateway_anthropic_passthrough.go`、`gateway_bedrock.go`（共 12） |
| 已知缺口 | `request_field_conflict.go`（B类）、`json_escape_probe.go`（B类）、`openai_json_object_field_edit.go`（B类）、`openai_call_output_probe.go`（未查） |
| 状态 | 未扫描 |

### D3 OpenAI 网关与协议桥

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `openai_gateway_*.go`（约 20 个）、`openai_ws_*.go`（4）、`openai_compat_*.go`、`openai_codex_*.go`（5）、`openai_responses_*.go`、`openai_images_responses.go`、`chat_completions_metadata.go`（A类）、`openai_gateway_buffered_hosted_items.go`（B类待核）、`openai_gateway_deepseek_anthropic_thinking.go`（B类待核） |
| 状态 | 未扫描 |

### D4 协议兼容层（pkg/apicompat）

| 项 | 内容 |
| --- | --- |
| W 侧文件 | 11 个，含新增 `anthropic_tool_search.go`（B类）、`responses_server_side_search.go`（A类）、`responses_web_search_sources.go`（A类） |
| 状态 | 未扫描 |

### D5 调度与限流

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `scheduler_cache.go`、`scheduler_snapshot_service.go`、`account_scheduling_threshold_eval.go`、`model_rate_limit.go`、`ratelimit_service.go`、`ratelimit_bedrock.go`（A类）、`gateway_scheduling.go` |
| 已知缺口 | `ratelimit_bedrock.go` 全部 5 个符号（A类，落后 N） |
| 状态 | 未扫描 |

### D6 鉴权与中间件

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `api_key_auth_cache.go`、`api_key_auth_cache_impl.go`、`auth_service.go`、`server/middleware/ingress_reject.go`、`server/middleware/request_body_read_failure.go`、`server/middleware/request_field_conflict.go`（B类）、`server/routes/gateway.go` |
| 已审 | 仅批次 1 的 `GetByKeyForAuth` 投影（已修复 `0e972bcf0`） |
| 状态 | 已登记未审 |

### D7 持久化与批处理

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `repository/` 下 17 个，含新增 `usage_billing_batch_repo.go`（B类，14 函数）、`http_upstream_keepalive*.go`（3 个，B类）、`ops_repo_openai_token_stats.go`、`user_group_rate_repo.go`、`usage_billing_repo.go` 等 |
| 状态 | 未扫描 |

### D8 渠道与分组管理

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `channel.go`、`channel_service.go`、`channel_monitor_quota_fetcher.go`、`group.go`、`group_model_allowlist.go`、`admin_group.go`、`admin_group_duplicate.go`、`composite_platform.go`、`handler/admin/*`、`ent/schema/group.go`、`migrations/251/252` |
| 已审 | 批次 1 的 `force_openai_fast` / `free_openai_fast` |
| 待移植 | `force_openai_ultrafast`（B类，批次 2）、`ultrafast_multiplier`（B类，批次 3） |
| 状态 | 部分已审 |

### D9 账户、配额与用量统计

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `account.go`、`account_service.go`、`account_usage_service.go`、`account_stats_pricing.go`、`account_test_service*.go`、`cn_provider_quota_service.go`、`gemini_quota.go`、`user_platform_quota_defaults.go`（B类）、`dashboard_aggregation_service.go`、`custom_group_usage_rollup.go`、`ops_repo_openai_token_stats.go` |
| 状态 | 未扫描 |

### D10 上游厂商适配（Gemini / Vertex / Antigravity / Grok / Bedrock）

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `gemini_cached_content.go`、`gemini_compat_*.go`（3）、`gemini_session.go`、`gemini_models_endpoints.go`、`vertex_service_account.go`、`vertex_locations.go`（B类，批次 4）、`antigravity_*.go`（9）、`grok_media.go`、`grok_search_count.go`、`grok_upstream_errors.go`、`bedrock_request.go`、`bedrock_stream.go`、`claude55_thinking.go`（A类）、`pkg/antigravity/*`（4） |
| 已知缺口 | `vertexAPIHost` 等 6 个符号（B类）、`adaptThinkingToClaude55`（A类） |
| 状态 | 未扫描 |

### D11 Web 搜索

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `pkg/websearch/*`（4）、`websearch_config.go`、`gateway_websearch_emulation.go` |
| 已知缺口 | `NewExaProvider`（A类，落后 N）；本地已有 brave / tavily，无 exa |
| 状态 | 未扫描 |

### D12 安全审计

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `securityaudit/coordinator.go`、`prompt_scanner.go`、`prompt_service.go`、`prompt_snapshot.go` |
| 状态 | 未扫描 |

### D13 前端

| 项 | 内容 |
| --- | --- |
| W 侧文件 | 33 个生产文件，分布在 `views/admin`（4）、`components/account`（7）、`components/admin`（3）、`components/modelPlaza`（1）、`composables`（1）、`i18n/locales`（10）、`api/admin`（2）、`types`、`utils` |
| 路径映射 | W `views/admin/GroupsView.vue` → L `features/admin-groups/presentation/pages/GroupsPage.vue` + 拆分组件 |
| 已审 | 批次 1 的 `groupsOpenAIFast.ts` + `GroupEditorProviderFields.vue` |
| 状态 | 部分已审 |

### D14 迁移与 Schema

| 项 | 内容 |
| --- | --- |
| W 侧新增 | `251_group_force_openai_ultrafast.sql`、`251_group_usage_rollup_nonblocking_build.sql`、`252_channel_pricing_ultrafast_multiplier.sql` |
| 已处理 | 批次 1 的 232/233 → 本地 267/268 |
| 待处理 | 上述 3 个 → 需重编为 269 起 |
| 状态 | 已登记未审 |

### D15 其他

| 项 | 内容 |
| --- | --- |
| W 侧文件 | `.github/workflows/*`（3）、`Dockerfile`、`deploy/*`、`backend/internal/config/config.go`、`domain/constants.go`、`payment/provider/alipay.go`、`web/embed_on.go`、`web/html_cache_headers.go`（A类）、`pkg/claude/sampling.go`（A类）、`pkg/httputil`、`pkg/usagestats`、`resources/model-pricing`、`go.mod` |
| 状态 | 未扫描 |

## 6. 审计优先级

按「错误后果的严重性 × 触发概率」排序：

| 优先级 | 域 | 理由 |
| --- | --- | --- |
| P0 | D1 计费与定价 | 直接影响收钱；已证实存在被 N 静默改写的先例 |
| P0 | D5 调度与限流 | 影响可用性与公平性；错配账号会串号 |
| P1 | D6 鉴权与投影 | 已暴露一次漏字段（`GetByKeyForAuth`），同类风险高 |
| P1 | D7 持久化与批处理 | 结算可靠性 |
| P1 | D10 上游厂商适配 | 多厂商计费口径差异 |
| P2 | D2/D3/D4 网关与协议桥 | 功能覆盖，影响面大但不直接动钱 |
| P2 | D8 渠道分组、D9 账户配额 | 管理面 |
| P3 | D11/D12/D13/D14/D15 | 外围 |

## 7. 已完成的审计（截至本文件）

| 项 | 结论 | 证据 |
| --- | --- | --- |
| OpenAI `service_tier` 只降不升 | 已移植并验证 | 40 组矩阵 34 一致，6 组不可达；`4092ba060`；usage_logs 156/157/158 |
| 批次 1 分组 Fast 开关 | 已移植并验证 | `0d9f14c8b`、`0e972bcf0`、`712dcaeda`、`e736b5393` |
| `GetByKeyForAuth` 投影漏字段 | 已修复 | `0e972bcf0` |
| Anthropic `usage.speed` 降档 | 本地缺失，未移植 | grep 退出码 1 |

覆盖率：274 个生产文件中，逐 hunk 审过的约 6 个（2.2%）。

## 8. 终止条件

- 本文件只定义范围，不产出移植清单；移植顺序见作业单。
- 第 5 节各域的状态，在对应域的审计完成前，不得被引用为「一致」。
- 第 4 节抽样只覆盖 17 个符号，不代表全域结论。
- A 类（落后 N）与 B 类（源独有）不得混为一谈；任何「要不要移植」的决策必须写明属于哪一类。
- 已定决策：不整体还原为 W 版本（理由见 `UPSTREAM_DIFF_SCOPE_20261123.md`：N 独有 1242 提交、路径重构 403 冲突、本地已有 198 项历史决策）。
