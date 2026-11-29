# 上游能力缺口逐文件甄别（附录 D 的 82 个文件）

> 本文是对 [源仓库全量移植计划](UPSTREAM_FULL_PORT_PLAN_20261123.md) 附录 D 的落地核查结论。
>
> - 源仓库 W（唯一真源）：`Wei-Shaw/sub2api`，冻结 SHA `328db26f450edbdf9f8d4344a3ea903ac6396842`（VERSION 0.2.24）
> - 本地仓库 L：`dugongzi/sub2api-new2api`，分支 `sync/from-source-20261123`
> - 基线核查时间：2026-11-25；原始核查方式：10 个批次并行只读甄别，逐文件读取 W 原文 + 逐符号 Grep 本地
> - 本文后续状态更新截至 2026-11-28；基线审计表保留当时判断，当前处置见各节状态更新
> - 事实源：基线结论可复算，复算口径见「第 2 节」
>
> 当前状态边界（2026-11-28）：下文附录 D 表格仍保留基线逐文件甄别结论；已关闭项以带日期的处置记录为准。迁移与 Ent 仅有冻结 Git 树静态映射，不代表 SQL 已部署或 Ent 已生成；详见[全局审计范围 §5](UPSTREAM_GLOBAL_AUDIT_SCOPE_20261123.md#5-迁移缺口-63-个-w-迁移在-l-无同名文件)及 §5.2。阶段 6 不按异名文件数推算待新增迁移数。

## 1. 结论摘要

附录 D 的 82 个文件（§2.1 符号正则漏掉方法与私有函数所致）已全部甄别完毕：

| 判定 | 数量 | 含义 |
| --- | ---: | --- |
| **REAL_GAP** | **43** | 本地完全没有该能力，必须移植 |
| **PARTIAL** | **33** | 本地有部分，缺具体能力点，需按点补齐 |
| **EQUIV** | **5** | 本地已有**另一种实现**，行为覆盖，非缺口 |
| **N/A** | **1** | 属 F2 渠道监控冻结范围，不处理 |
| 合计 | 82 | — |

派生口径：

| 指标 | 数量 |
| --- | ---: |
| 真正需要动手的文件（REAL_GAP + PARTIAL） | **76** |
| 其中「本地已有另一实现」可直接关闭 | 5 |
| 其中「冻结/不处理」 | 1 |
| 安全相关（越权/凭证泄露）必须优先 | **11**（详见第 6 节） |
| 计费正确性相关 | **4**（`billing_inflight_cache`、`grok_search_count`、`usage_billing_batch_repo`、`custom_group_usage_rollup_repo`） |
| 属「成组移植」——单独移植某文件无消费者或编译不过 | **26**（详见第 8 节） |

> 说明：这 82 个文件**不在**计划文档原有的 95 NEW / 70 EXISTS 清单内，是 §2.1 度量口径缺陷暴露出的真实缺口面。原清单的 F5/F7 验收结论不受影响（那些是清单内已交付项）。

## 2. 甄别方法与复算口径

1. **候选集**：W 全部非测试 `.go` 文件（1164 个）中，映射到 L 的路径不存在、且该文件内包级导出符号数 = 0 的，共 82 个（已排除 `internal/web/` 静态资源）。
2. **路径映射**：`internal/service`→`internal/application/service`；`internal/repository`→`internal/infrastructure/repository`；`internal/handler`→`internal/transport/http/handler`；`internal/pkg`→`internal/shared`；`internal/server`→`internal/transport/http/server`；`internal/config`→`internal/platform/config`。
3. **判定**：逐个文件读 W 原文，提取导出符号 + 关键私有函数/方法，再在 L 的 `backend/` 下 Grep 同名符号与同义关键词，比对后给出上文四类判定之一。判定「EQUIV」必须给出 L 文件路径 + 符号名；判定「PARTIAL」必须列出缺失能力点及 W 侧对应函数。
4. **复算**：W 侧可用 `git -C <W> show <SHA>:<path>` 取原文；L 侧 `Grep`/`Glob` 可直接复现。

---

## 3. 本地已有另一种实现（EQUIV，5 个，可直接关闭）

这 5 个文件在本地以不同文件名/不同拆分实现了同等行为，**不需要移植**。

| W 文件 | L 对应实现 | 覆盖说明 |
| --- | --- | --- |
| `service/openai_json_decode.go` | `application/service/openai_deepseek_compat.go::decodeOpenAIJSONUseNumber` | 同为 `UseNumber` 解码 + 二次 Decode 拒绝多顶层值；仅错误文案与 `io.EOF` 判断写法不同 |
| `handler/request_body_read_log.go` | `transport/http/handler/request_body_read_failure.go::requestBodyReadFailure` / `logRequestBodyReadFailure` | 共用 `shared/httputil.DescribeRequestBodyReadFailure`；`max_bytes` 不记日志，其余记 Warn，语义一致 |
| `service/openai_request_raw_input.go` | `application/service/openai_raw_input_replace.go::replaceOpenAIRawInput` / `hasDuplicateJSONObjectKeys` | 逻辑一致；L 额外带 `input.Index` 边界保护，调用点含 `openai_gateway_request_body.go`、`openai_oauth_replay_history.go` |
| `service/custom_channel_time_pricing.go` | `application/service/channel_time_pricing.go::ValidateChannelTimePricing` | 近乎逐行一致，仅导出名不同 |
| `service/user_platform_quota_defaults.go` | `application/service/auth_service.go::snapshotPlatformQuotaDefaults` | 完整覆盖（HasAnyLimit 过滤 + `dbent.WithoutTx` + `BulkInsertInitial` + fail-open），OAuth/邮件注册路径均已接入 |

## 4. 冻结/不处理（N/A，1 个）

| W 文件 | 原因 |
| --- | --- |
| `repository/channel_monitor_v2_aggregation.go` | 属 F2 渠道监控范围，用户已决策不迁移。双重证据：本地全 backend Grep `channel_monitor_v2` / `channelMonitorV2` 零命中；迁移仅有 v1 `channel_monitor*`。不再进入缺口统计 |

---

## 5. 真实缺口（REAL_GAP，43 个）按功能族分组

> **状态更新（2026-11-26）**：本节的甄别结论保留为历史记录（判定依据仍是当时的源码比对）。下列文件已随 P0–P4 落地，不再视为缺口，处置记录见 [PORT_PROGRESS](../PORT_PROGRESS.md) 第 3 节：
>
> | 已关闭 | 关单批次 |
> | --- | --- |
> | §5.1 全 11 个（Scoped 管理端受限密钥族） | P0（`custom_admin_key_{proxies,codex_import,group_models,users}.go`、`scoped_admin_*_response.go`、`custom_proxy_{options,search}.go`、`custom_account_proxy_selection.go` 等） |
> | §5.2 `ollama_cloud_messages_max_tokens.go`、`openai_gateway_ollama_cloud_max_tokens.go` | P2 |
> | §5.2 `openai_gateway_ollama_cloud_cc_reasoning.go` | P2（账号判定）+ P4 D-4（归一化） |
> | §5.4 `grok_search_count.go` | P1-2 |
> | §5.6 两个（`gateway_upstream_transport_error.go`、`http_upstream_keepalive_linux.go`） | P3 |
> | §5.7 `billing_inflight_cache.go` | P1-1 |
>
> 仍未关闭：§5.2 的 `ratelimit_service_ollama_429.go` / `ollama_cloud_usage_reset.go`（随 probe 整体，未排期）、§5.3 OpenCode Go usage 族、§5.4 `grok_team_rate_limit.go` / `account_repo_grok_models.go`、§5.5 OpenAI Codex/Responses 族 9 个、§5.8 健康熔断、§5.9 其余单点。

### 5.1 Scoped 管理端受限密钥族（11 个，**安全优先**）

下表为 2026-11-25 基线甄别时的缺口快照，不是当前缺口清单。P0 安全类 11 项已于 2026-11-26 收口，具体处置见 §6 状态更新及 [PORT_PROGRESS](PORT_PROGRESS.md) 第 3 节。F6 scoped 前端现已在 `SettingsSecurityTab.vue` 接入 `SettingsAdminAccessKeysPanel.vue`；四个测试文件覆盖面板行为、安全页签入口、datasource 与国际化。代理报告相关 11 个测试通过、`admin-settings` 165 个测试通过及 typecheck 退出码 0；均为代理运行结果，非浏览器 E2E。

| W 文件 | 现状（L） | 关键点 |
| --- | --- | --- |
| `handler/admin/custom_admin_key_codex_import.go` | **越权**：`custom_admin_key_accounts.go:101` 对受限密钥直接调用全量 `ImportCodexSession`，无 scope 校验 | 需先补 `service.ScopedAdminCodexAccounts` 端口，再移植；`catalog.go:36` 把该路径挂在 `accounts.create` 下 |
| `handler/admin/custom_admin_key_group_models.go` | 路由 `PUT /groups/:id` 已注册（`routes/admin.go:504`）但无 `RestrictedFromContext` 拦截 | 受限密钥可改分组费率等敏感字段；`catalog.go:47-50,57` 广告的能力后端不可用 |
| `handler/admin/custom_admin_key_proxies.go` | **凭证泄露**：`proxy_handler.go:127/156/188` 三处 handler 无 scoped 分支，返回含 `username/password` 的完整代理 | `catalog.go:49` 声称 `proxies.read` 不含凭证，实现与之矛盾 |
| `handler/admin/scoped_admin_usage_response.go` | `usage_handler.go:211-215` 无条件返回完整 `dto.UsageLogFromServiceAdmin` | 受限密钥可读 APIKey/User 关联内容 |
| `handler/admin/scoped_admin_subscription_response.go` | `subscription_handler.go` 直出完整订阅 DTO（含 user_id/usage/notes） | 信息暴露，改动面小，优先修 |
| `handler/admin/scoped_admin_content_response.go` | 两个响应构造函数缺失（promo-code usages / announcement read-status 直出 User、Email、Balance） | 纯 handler 层裁剪，高性价比 |
| `service/custom_admin_key_group_models.go` | 无 `ScopedAdmin*GroupModels`、`ValidateSimpleModeGroupOperation` | 与 repo/handler 三件套同批 |
| `repository/custom_admin_key_group_models.go` | 无单字段写入；受限密钥走通用 `PUT /groups/:id` | 三件套同批 |
| `service/custom_proxy_options.go` | `ProxyRepository` 无 `ListOptions`/`SampleOptions` | 三件套同批 |
| `repository/custom_proxy_options.go` | 同上层缺失，无调用者 | 三件套同批 |
| `repository/custom_account_proxy_selection.go` | `custom_admin_key_proxy_selection.go:53-55` 显式注释无实现，`random`/`least_used` 直接 400 拒绝 | 事务内选择实现；否则保持显式拒绝 |

### 5.2 Ollama Cloud 族（5 个）

本地 `ratelimit_service.go` 对 ollama 零引用（Grep `[Oo]llama` 零命中），整族缺失。

| W 文件 | 关键点 / 阻塞 |
| --- | --- |
| `service/ollama_cloud_messages_max_tokens.go` | Anthropic Messages 经 ollama.com 的 DeepSeek 请求不带 max_tokens 收敛 → 稳定 400（功能失败）；底层 `clampOllamaCloudMaxTokens` 需一并引入 |
| `service/openai_gateway_ollama_cloud_max_tokens.go` | 同为上游 400 硬故障；高性价比，可按 raw CC 出站 + responses 前向两钩子独立移植 |
| `service/openai_gateway_ollama_cloud_cc_reasoning.go` | ForceChatCompletions 客户的 reasoning_content 兼容，三个挂钩点 |
| `service/ratelimit_service_ollama_429.go` | 需 repo 新增 `SetRateLimitedIfUnchanged` CAS + probe 调度器；跨层，风险高 |
| `service/ollama_cloud_usage_reset.go` | 调用方 `ollama_cloud_usage_rate_limit_probe.go` 本地全缺，单独移植无收益；随 probe 整体移植 |

### 5.3 OpenCode Go usage 族（2 个）

| W 文件 | 关键点 |
| --- | --- |
| `handler/admin/account_opencode_go_usage.go` | 5 条路由 + 8 个符号全缺；依赖 service 端口（下一条） |
| `repository/account_repo_opencode_go_usage.go` | 10 个符号全缺；依赖 `service.IsOpenCodeGoUsageAccount`/`OpenCodeGoUsageSnapshot` 等类型（本地全无），需先建 service 类型 |

参照模板：本地已有 ollama 版 `account_ollama_cloud_usage.go` + `account_repo_ollama_cloud_usage.go` 结构。

### 5.4 Grok 族（3 个）

| W 文件 | 关键点 |
| --- | --- |
| `service/grok_search_count.go` | **计费漏收**：`OpenAIForwardResult.SearchCount` 是死字段（`openai_gateway_service.go:290` 只声明从不赋值），Grok 多次 web/x/tool search 全按 1 计；需先补 `apicompat.IsServerSideSearchCall` |
| `service/grok_team_rate_limit.go` | 无 team+model 维度覆盖层（本地只有 account+model 的 `grok_model_quota_block.go`）；依赖齐备，可直接移植（注意 W 是进程内状态，多实例不共享） |
| `repository/account_repo_grok_models.go` | 依赖整套 grok observed-models 子系统，单独补无消费者 |

### 5.5 OpenAI Codex / Responses 族（9 个）

| W 文件 | 关键点 / 阻塞 |
| --- | --- |
| `service/openai_codex_tool_names.go` | 22 个符号全缺；依赖均为本地已有 helper，可整文件移植（重点验证 6 类声明点与 WS 隔离语义） |
| `service/openai_codex_model_metadata.go` | 缺 Codex 能力派生（分组级 capability 交集/冲突降级、gpt-6.2/Ultrafast 档）；需 `modelcatalog.Descriptor` 适配层 |
| `service/openai_codex_models_pinned.go` | 依赖 Group 持久化 + `accountRepo.ListByGroup`；domain 孤立类型未接线 |
| `service/group_codex_models_manifest.go` | 仅存孤立 `domain.GroupCodexModelsManifestConfig` 类型，无 normalize/validate、无接线 |
| `service/openai_responses_input_compat.go` | 孤儿 tool-output 清洗缺失；与下一条成组 |
| `service/openai_responses_orphan_precheck.go` | 是上一条的前置门控，单独移植无消费者；两者成组，接入本地 HTTP/WS 规范化链路 |
| `service/openai_responses_ingress_compat.go` | 兼容仍发 CC 形状的 Responses 客户端；依赖 `decodeOpenAIJSONUseNumber` 与 `chatCompletionsToResponses` 本地均已具备 |
| `service/openai_ws_execution_scope.go` | codex 多智能体 WS 线程+key+lane 隔离；依赖可复用，先确认本地 WS 是否有抢占挂点 |
| `service/openai_lite_mapped_gpt55.go` | 单 helper，依赖 4 个 lite 符号本地已有；只改最终 `*http.Request`，不污染 ingress |

### 5.6 传输层与错误处理（2 个）

| W 文件 | 关键点 / 阻塞 |
| --- | --- |
| `service/gateway_upstream_transport_error.go` | 5 个符号全缺；Anthropic/Bedrock 传输故障仍内联写 502，不换号不摘号。需先提供通用 `classifyUpstreamTransportError` / `isClientCanceledTransportError`（本地只有 OpenAI 专用版） |
| `repository/http_upstream_keepalive_linux.go` | `newUpstreamDialer()`（`http_upstream.go:1665`）只有 `Timeout`+`KeepAlive:30s`，无 `KeepAliveConfig`/`Control`，全仓无 `TCP_USER_TIMEOUT`；须与 `http_upstream_keepalive.go`（常量）+ `_other.go`（nil）三文件一起引入并接线 |

### 5.7 计费正确性（1 个）

| W 文件 | 关键点 |
| --- | --- |
| `repository/billing_inflight_cache.go` | 100% 缺失。本地只有端口与编排（`billing_inflight_reservation.go`），`infrastructure` 内 `billing:inflight`/`ReserveInflight*`/ZSET+PEXPIRE Lua 零命中 → `s.cache.(InflightBalanceReservationCache)` 生产恒 false，在途预留全程 fail-open，**透支保护实际不存在**。需移植 5 个 Redis 方法 + 4 段 Lua 并加编译期接口断言 |

### 5.8 健康熔断与设置（1 个）

| W 文件 | 关键点 |
| --- | --- |
| `service/setting_openai_apikey_health.go` | setting key + 类型 + getter 全缺；**与 PARTIAL 的 `openai_apikey_health_breaker.go` 同族**，单独移植为死配置，须整族落地 |

### 5.9 其他单点（9 个）

| W 文件 | 关键点 / 阻塞 |
| --- | --- |
| `service/anthropic_models_list.go` | Anthropic 长上下文列表扩展；用 `modelcatalog.Descriptor.context_window` 替代 W 的 `GetUpstreamModelMetadata`。**已处置（2026-11-26，P4）**：最终**未采用替代**——W 的 `UpstreamModelMetadata` 5 个符号已逐字补进 `upstream_models.go`（读同一 extra key），并由测试证明本地 `modelcatalog.Snapshot` 写入可被其读取；`ExpandAnthropicLongContextModels` 与 handler 接线均逐字，W 12 子例通过 |
| `service/chat_completions_metadata.go` | 单 helper，依赖齐备；在 marshal 后、mimicry 前调用，保持原始字节 token。**已处置（2026-11-26，P4）**：`withChatCompletionsMetadataUserID` 已移植并接入两条 CC 转发路径（Anthropic 平台 + native Anthropic 端点） |
| `service/gemini_compat_response_format.go` | 单 helper；在 `forwardClaudeBodyAsChatCompletions` 后以原始 CC body 的 `response_format` 调用。**已处置（2026-11-26，P4）**：随 `5846bfbbf` 三件套一起落地——helper + signature 加 `responseFormat` + Code Assist 包装改原字节嵌入（`sjson.SetRawBytes`），测试 4 组 |
| `service/openai_gateway_deepseek_anthropic_thinking.go` | DeepSeek Anthropic 原生思考占位补位；需先补 `targetsDeepSeekAPIHost`。**已处置（2026-11-26，P4）**：整文件逐字落地 + `targetsDeepSeekAPIHost` 逐字（`url.Parse` 双侧 `Hostname()` + `EqualFold`，未额外加 scheme 限制）+ native 直通链接线，W 3 组 19 子例通过 |
| `service/account_test_service_cn_adaptive.go` | 国产平台连通性自适应测试；需先补 `providerDefaultTestModel`/`providerSupportsProtocol`/`applyOpenCodeUpstreamUserAgent` 三个依赖 |
| `service/backup_restore_state.go` | CAS 单写者语义；独立可做部分是 `RestoreStartedAt` + `saveRestoreRecord` CAS；`MonthlyArchive` 需先确认取舍 |
| `service/content_moderation_typesafe.go` | **单片不可编译**：需同时引入 engine profile 子系统 + setting/DB 字段 + `typesafe.Evaluate`，按整体特性评估 |
| `handler/openai_cyber_allowlist.go` | 需连带 W `service/cyber_policy_allowlist.go` + setting 项，作为「cyber 白名单/log-only」整批移植 |
| `handler/admin/claude_reset_handler.go` | 整族：handler + `service/claude_reset_credits.go` + `claude_reset_redeem.go` + wire 注入 + 2 条路由 |

---

### 5.10 内容级差异（文件存在但实现落后）

> 本节针对前 9 节的**方法缺陷**：那些清单按「文件是否存在」甄别，会系统性漏掉「W 在本地已有文件中新增的行」——文件在本地存在，所以永远不进缺失清单，但内容落后于 W。

**方法**（可复跑）：对 P3/P4 改动过的每个本地文件，与 W 同名文件跑

```sh
git --no-pager diff --no-index --unified=0 <W文件> <本地文件> | grep -c '^-[^-]'
```

`-` 行数即「W 有、本地无」的行数。2026-11-26 实测结果（仅列非零项）：

| 本地文件 | W 独有行 | 本地独有行 | 性质 |
| --- | ---: | ---: | --- |
| `openai_gateway_passthrough.go` | 1227 | 1405 | ✅ 已补流式终态分类整族（语义状态码 / 账号副作用 / 凭据判别 / access-state / 容量降载分类 / 耗尽帧透传，见下）；余项为 fork 独有特性与结构差异 |
| `upstream_models.go` | 1177 | 212 | ✅ 已补 Vertex SA 发布方模型分页同步 + `UpstreamModelSyncError.StatusCode`/internal 类 + 404/405 配置模型回退（见下）；models.dev 注册表与 Grok 同步观察按 fork 架构有意保留差异 |
| `gemini_messages_compat_service.go` | 1092 | 367 | ✅ 已补 11 项：Vertex API Key/Express 端点与缓存区域路由（含 `buildVertexGeminiAccountURL` 组）、缓存不存在 403 + 请求级归因、绑定缓存透传契约（`BoundUpstreamPassthrough` + `Scope=request`，仅在可重试时设置）、ForwardResult `ImageEndpoint`/`UpstreamPriceMultiplier`/`ReasoningEffort`、第三方上游 429、Vertex 429 冷却与共享容量保活、`geminiQuotaTierKeyForAccount` 短路、尾部 functionResponse 拆轮、`parseGeminiRetryDelayResetTime`（见下）；另完成绑定缓存转发接线与 `AntigravityGeminiModelIDs`（见下） |
| `gateway_forward_as_responses.go` | 235 | 185 | 已补观测接线（4 处 `beginUpstreamResponseModelObservation` / `ObserveAnthropic` / `Model`·`Conflict`·`ServiceTier`）；余项待逐项甄别 |
| `ops_upstream_context.go` | 256 | 31 | 已按本地现状复核；原始行数差异不再代表当前待办，当前能力边界见下方 Ops 状态更新 |
| `gateway_forward.go` | 92 | 117 | ✅ 已补 8 处 Proxy 归因 + 401 轮换 token 重试 + Anthropic Fast 档位（见下）；余项为 fork 独有与等价实现 |
| `gateway_forward_as_chat_completions.go` | 89 | 88 | 已补观测接线（2 处 observer + `ObserveAnthropic` + 结果字段）；余项待逐项甄别 |
| `openai_gateway_chat_completions_raw.go` | 112 | 122 | 已补 `SetOpsUpstreamModel` 归因 + GPT-6 Sol/Luna tool+reasoning 门（见下）；结构性重构（`sendCCUpstreamRequest` / `streamRawChatCompletions`）属 fork 组织差异；GPT-6.2 族见 D-5 |
| `gateway_anthropic_passthrough.go` | 113 | 64 | ✅ 已补 4 项（Proxy 归因 ×3、composite 模型回显 ×2）；余项为 fork 特性与 apicompat 依赖（见下） |
| `gemini_chat_completions_compat_service.go` | 75 | 90 | 已补 3 处 Proxy 归因 + Vertex `UpstreamPriceMultiplier` + `ErrorPolicySkipped` 自定义错误码分支 + `geminiToolCallBoundary` 工具边界（见下）；余项为 import/结构差异 |
| `openai_gateway_chat_completions_anthropic_native.go` | 70 | 60 | ✅ 已补 2 项（端点归因 + 强制回传 usage）；余项为 fork 独有特性与 apicompat 缓存明细依赖（见下） |
| `openai_gateway_messages_anthropic_native.go` | 69 | 41 | 见下（已修 4 项，余 3 项） |
| `openai_gateway_ollama_cloud_cc_reasoning.go` | 33 | 3 | W 的账号判定函数在本地另一文件（已逐字，属文件组织差异） |
| `gateway_bedrock.go` | 25 | 5 | ✅ 已补（见下；余 2 行 = import 路径 + fork 独有 TLS 传输） |
| `gateway_systemone.go` | 22 | 8 | ✅ 已补（见下） |
| `openai_upstream_transport_error.go` | 16 | 115 | ✅ 已核对并补唯一语义差（见下）；其余为注释/import + fork 独有特性 |
| `gateway_upstream_transport_error.go` | 1 | 1 | 注释/包路径级 |
| `openai_gateway_deepseek_anthropic_thinking.go` | 2 | 23 | 注释指向 + 函数搬入 |

新建文件（`anthropic_models_list.go`、`chat_completions_metadata.go`、`gemini_compat_response_format.go`、`gemini_upstream_transport_error.go`、`openai_json_object_field_edit.go`、`ollama_cloud_raw_chat_completions_account.go`）均为 **0/0**。

**`gateway_anthropic_passthrough.go` + composite 平台回显明细**（2026-11-26 已处置）：

| 项 | 状态 |
| --- | --- |
| 3 处 `OpsUpstreamErrorEvent` 补 `ProxyID` / `ProxyName` | ✅ 已补 |
| composite 模型回显：新建 `composite_platform.go` 的 `compositeClientModel` / `restoreCompositeClientModel`（逐字 W），并在本文件流式 `message_start` 改写 `message.model`、非流式 `restoreCompositeClientModel` | ✅ 已补（W 在 `gateway_anthropic_passthrough.go:504/852`） |
| `RewriteCompositeRequestModel` + 新建 `claude55_thinking.go`（`adaptThinkingToClaude55`，逐字 W）；middleware 改写上游模型时同步适配 thinking 模式 | ✅ 已补（W `server/routes/gateway.go:619`） |
| `DetectModelPlatform` 补 `k3` / `k3-256k` → Kimi、`abab5/6/7` → MiniMax | ✅ 已补 |
| 其余 composite 回显接线：`gateway_upstream_response.go`（流式 `message.model` + 非流式 restore）、`openai_gateway_messages.go`（2 处）、`openai_gateway_messages_chat_fallback.go`（2 处） | ✅ 已补（对应 W 同名 6 处调用点） |
| `parseSSEUsagePassthrough` 的 Kimi/GLM/DeepSeek prompt 归一化（`normalizeAnthropicCompatiblePromptUsage` / `normalizeAnthropicPromptTotal` / `mergeRawAnthropicCacheCreationUsage`） | ⬜ **计费语义缺口，阻塞于 apicompat**：依赖 `AnthropicUsage.CacheCreationInputTokensPresent` / `CacheCreation{E5m,E1h}` / `HasCacheCreationInputTokens()`；本地 `shared/apicompat/types.go` 比 W 少 205 行（含 `AnthropicUsage` 自定义 JSON presence 机制）。单独列为「apicompat 共享层同步」工作流 |
| 流式 Content-Type：W 回显上游值并 fallback `text/event-stream`，本地固定 `text/event-stream` | ⛔ 本地有意保留（注释说明：下游 wire protocol 由下游 stream 标志决定，上游可能错标） |
| `setAnthropicAPIKeyAuthHeader` 4 参 vs 本地 3 参、`newBoundedSSESplit`/`newSSEQueueBudget` | ⛔ 本地签名/§7.1 排期 |

**`gateway_forward.go` + 观测/Fast 档位明细**（2026-11-26 已处置）：

| 项 | 状态 |
| --- | --- |
| 8 处 `OpsUpstreamErrorEvent` 补 `ProxyID` / `ProxyName` | ✅ 已补 |
| `rotatedClaudeAccessToken` 401 轮换 token 重试（`Forward` 循环 + `forward_as_chat_completions` + `forward_as_responses` 三处接入） | ✅ 逐字（含 token 缓存失效；`GetByID` 重读最新账号、未轮换则保留常规 401 策略） |
| `anthropicSpeedModel` / `anthropicSpeedServiceTier` / `modelSupportsAnthropicFastMode` | ✅ 逐字（Fable/Mythos 5.2、Opus 5 / 4.8；排除 Bedrock） |
| `Forward` 签名改具名返回 + `defer` 落请求侧 `ServiceTier` | ✅ 逐字 |
| `ParsedRequest.Speed` + `domain.PlatformAnthropic` 解析 + `clearGatewayRequestDerivedState` 重置 | ✅ 逐字语义（本地逐字段解析风格） |
| `ThinkingEnabled` 判定补 `between_tools` + `(PlatformAnthropic && isClaude55SignedThinkingModel)` | ✅ 逐字（W `gateway_request.go:370`） |
| `ForwardResult.UpstreamResponseServiceTier` / `.ServiceTier` 字段 | ✅ |
| `upstreamResponseModelObserver` 的 tier 观测：`ObserveServiceTier` / `ServiceTier` / `normalizeObservedOpenAIServiceTier` / `normalizeObservedAnthropicSpeed` / `observedUpstreamResponseServiceTier` | ✅ 逐字（沿用本地 `firstValidTrimmedGJSONModel` helper） |
| 新建 `service_tier_billing.go`：`ResolveBillingServiceTier` / `serviceTierCostRank` / `ApplyForwardServiceTierBillingResolution` / `logServiceTierBillingDowngrade` | ✅；`ResolveOpenAIServiceTierBilling` / `ApplyOpenAIServiceTierBillingResolution` **未移植**——本地 `resolveOpenAIBillingServiceTier`（`openai_gateway_usage.go`）已等价（rank 表逐项相同、只降不升、OAuth/Codex default 不可采信） |
| 计费接线：`recordUsageCore` 调降档 + `UsageLog.ServiceTier` + `CalculateCostUnified(CostInput.ServiceTier)` | ✅ |
| 观测结果字段接线：`gateway_anthropic_passthrough.go` / `gateway_upstream_response.go` / `gateway_forward_as_chat_completions.go`(2) / `gateway_forward_as_responses.go`(2) | ✅（后两者此前完全没接 observer，本轮补 `beginUpstreamResponseModelObservation` + `ObserveAnthropic` + 三个结果字段） |
| `validationModel` 块 → 本地 `resolveClaudeForwardModel`（含 Bedrock / Vertex 归一化） | 等价且更全，保留 |
| `systemHasBillingAttributionBlock` 判定 → 本地 `isProxiedClaudeCodeRequest`（要求 `metadata.user_id` 可解析） | 本地有意加严，保留 |
| `sseStreamErrorEventFailover` helper → 本地 inline 展开（已含 Proxy 归因） | 等价 |
| `s.httpUpstream.DoWithTLS` → `doAccountHTTPUpstreamWithTLS` | ⛔ fork 独有（账号级 TLS 指纹/egress），保留 |
| distillation 包裹（`!distillation` 守卫 + `stripDistillationCacheFields`） | ⛔ fork 独有，保留 |
| `gateway_upstream_response.go` 余 40+ 行 W 独有（`newBoundedSSESplit`、`parseSSEUsagePassthrough` prompt 归一化等） | ⬜ 逐项甄别 / 阻塞于 apicompat（见上） |

**`openai_gateway_passthrough.go` 流式终态分类明细**（2026-11-27 已处置）：

| 项 | 状态 |
| --- | --- |
| `openAIStreamFailureStatus` 语义塌陷（本地仅保留 429，401/403/529/503 全成 502） | ✅ 改为 W 语义：保留 401/403/429/529，503 仅 capacity shed 时保留 |
| `openAIStreamFailedEventSemanticStatus` 缺结构化 access-state → 403 | ✅ 已补 |
| `openAIStreamErrorEventShouldFailover`（裸 `type:error` 专用判定） | ✅ 逐字新建（`openai_stream_failure.go`） |
| `handleOpenAIStreamTerminalAccountSideEffects`（流内终态账号副作用唯一入口） | ✅ 逐字新建；403 仅在有结构化凭据信号时动账号；429 走 `openAIWSSemantic429Headers` |
| `openAIStreamCredentialAuthFailure` / `openAIStream403AccountFailure` / `openAIStreamErrorStatusPaths` | ✅ 逐字新建/提升为包级 |
| `newOpenAIStreamFailoverError` 丢失 `ClientStatusCode`/`ClientMessage`/`Stage` | ✅ 复用 `applyOpenAIUpstreamAccessAndCapacityClassification`；类型化故障保留原 payload |
| `IsOpenAICapacityShed` / `openAICapacityShedClientMessage` | ✅ 新建（以 `Scope==Request` 替代 W 的 `RequestScopedTransient`） |
| `OpenAIStreamFailedFrame` + `ApplyOpenAIStreamFailedFrameRule` + `UpstreamFailoverError.StreamFailedFrame` | ✅ 逐字新建；CC / Responses / Messages / 通用 `handleFailoverExhausted` 四处耗尽路径接入 |
| `isOpenAIUpstreamAccessStateError` / `isOpenAIUpstreamAccessStateCode` / `isOpenAIHTTPUpstreamAccessStateError` / `openAIUpstreamAccessUnavailableClientMessage` / `OpenAIUpstreamAccessStateReason` / `OpenAIHTTPContinuationUnsupportedReason` | ✅ 逐字补入 `openai_gateway_upstream_errors.go` |
| `openAIWSSemantic429Headers`（Spark 配额 429 才保留握手 headers） | ✅ 逐字补入 `openai_ws_forwarder_support.go`，并修正 `persistOpenAIWSRateLimitSignal` 的 headers/model 选取 |
| `handleOpenAIAccountUpstreamError` 的 access-state 快路径（`handleAuthError` + `BlockAccountScheduling`） | ✅ 已补（`openai_account_runtime_block_fastpath.go`） |
| `newOpenAIAccountFailoverErrorWithClassificationHeaders` / `SameAccountRetryDeadline` / `RequestScopedTransient` | ⛔ 有意偏离：本地 fork 无该 OAuth-429 同账号重试截止时间体系，以 `Scope` 判据等价 |
| `nonStreamingTerminalFailureFailover` | ⛔ 等价覆盖：本地 `handleOpenAIResponseFailedBeforeOutput` 已承担 stream=false 但上游回 SSE 的终态判定 |
| `openAIResponsesClientToolMapping` 家族（7 个函数：client tool 映射保存/恢复/适配） | ✅ 已补（2026-11-27）：新建 `openai_responses_client_tools.go`（`adaptOpenAIResponsesClientTools` / `needsOpenAIResponsesClientToolAdaptation` / `get·set·clear` / `restoreOpenAIResponsesClientToolPayload`，逐字 W）；接入 CN 原生 Responses（APIKey）请求改写、原生流式字节层还原、以及透传流式/非流式与原生缓冲响应还原。**有意分歧**：W 还会对 OpenAI API-key 透传降级 custom 工具，本地 fork 既有用例 `TestOpenAIResponsesPassthroughPreservesNativeCustomTools` 明确要求透传保留原生 custom 工具（本地 compat 层支持），故保留本地行为并在文档标注 |
| 测试 | ✅ 新增 `openai_stream_terminal_classification_test.go`（14 函数）；`go test ./internal/transport/http/handler/...` 5 包全绿；service 全量仅余既有环境例外 |

**`upstream_models.go` 明细**（2026-11-27 已处置可移植部分）：

| 项 | 状态 |
| --- | --- |
| `fetchVertexGeminiUpstreamModels` / `listVertexGeminiPublisherModels` / `buildVertexPublisherModelsURL` + `vertexPublisherModelsPageSize` / `MaxPages` / `publishers/google/models/` | ✅ 逐字移植；`fetchUpstreamSupportedModels` 按 `IsGemini() && IsVertexServiceAccount()` 分发（此前带 `project_id` 的 Vertex 账号直接报「不支持」） |
| `UpstreamModelSyncError.StatusCode` + `UpstreamModelSyncErrorInternal` + `newUpstreamModelSyncInternalError` | ✅ 已补，两处 HTTP 错误构造处填充状态码 |
| `upstreamModelSyncStatusCode` / `upstreamModelListEndpointUnsupported` / `configuredUpstreamModelsForCapabilitySync` | ✅ 已补 |
| 404/405 配置模型回退（`SyncUpstreamModelCatalog`） | ✅ 已补：返回仅 ID 的 catalog，不覆盖既有 snapshot；翻页中途失败清零状态码 |
| `readUpstreamModelsResponse` | ✅ 已补（Vertex 分页复用；主列表路径保持本地原有分页实现） |
| `fetchModelsDevRegistry` 系列 + 完整性判定 + `capabilitySyncModelIDs` | ⛔ 有意保留：本地以 `modules/modelcatalog`（编译期 `fallbacks.json` + 读取侧 `Fill`）替代在线 models.dev 注册表，元数据模型不同，需单独立项 |
| `GrokCatalogObservation` / `PersistGrokCatalogObservation` / `buildGrokCatalogObservation` | ⛔ 有意保留：本地以 `grok_model_catalog.go` + `modelcatalog.EvaluateGrok` 提供诊断，无「上次尝试」落库；需新增存储字段与 admin DTO |
| 测试 | ✅ `upstream_models_vertex_test.go` 12 函数全 PASS |

**`gemini_messages_compat_service.go` 明细**（2026-11-27 已处置可移植部分）：

| 项 | 状态 |
| --- | --- |
| `buildVertexGeminiAccountURL` / `buildVertexGeminiExpressURL` / `validateVertexGeminiAction` / `setVertexGeminiAuth`（`vertex_service_account.go`） | ✅ 逐字补入；`Forward`、`ForwardNative`、`forwardClaudeBodyAsChatCompletions` 三处 ServiceAccount 分支改用（此前 Vertex API Key 账号拼出空 `projects/` 地址、且不能走 Express 端点） |
| `geminiCachedContentLocationInBody` 区域路由 | ✅ `ForwardNative` 采集 `cachedContentLocation` 并传入 URL 构造与 `VertexUpstreamPriceMultiplier` |
| `cachedContentPassthroughInLoop` | ✅ 逐字移植并接入 `ForwardNative` 重试循环（先于错误策略） |
| `writeGeminiCachedContentNotFound` + `recordGeminiNativeUpstreamError` + `upstreamErrorDetail` | ✅ 逐字移植；缓存不存在统一 403 + `MarkOpsRequestScopedError` |
| `boundCacheUpstreamPassthroughError` | ✅ 逐字移植（`RequestScopedTransient` → `Scope=GatewayFailureScopeRequest`）；并让 v1beta handler 两处 `FailoverExhausted` 改调 `handleGeminiCachedContentFailoverExhausted` |
| `ForwardResult` 计费字段 | ✅ `Forward` 补 `ImageEndpoint`/`UpstreamPriceMultiplier`；`ForwardNative` 补 `ReasoningEffort`/`ImageEndpoint`/`UpstreamPriceMultiplier` |
| `Account.IsGeminiThirdPartyAPIKey` + `handleGeminiThirdParty429` + `parseGeminiRetryDelayResetTime` | ✅ 逐字移植；`handleGeminiUpstreamError` 增加第三方分支 |
| `geminiVertexFallbackCooldown` + Vertex 共享容量 429 保活日志 | ✅ 已补（含 `geminiRetryInfoTypeURL` / `geminiRetryInfoMaxDelay`） |
| `geminiQuotaTierKeyForAccount` 的第三方/Vertex 短路 | ✅ 已补（`gemini_quota.go`） |
| 尾部 `functionResponse` turn 拆分（`convertClaudeMessagesToGeminiContents`） | ✅ 逐字移植 |
| `AntigravityGeminiModelIDs` + service 包 `isAntigravityGeminiModel` | ✅ 已逐字移植（`gemini_messages_compat_service.go` + `model_rate_limit.go`），并接入 ListModels（替换静态 `antigravity.FallbackGeminiModelsList()`，惰性加载）与 GetModel 声明判定 |
| `mergeGeminiModelLists` / `appendUpstreamGeminiModels` / `filterUpstreamGeminiModelsBody` | ✅ 已逐字移植到 handler，上游回退与 200 合并、白名单过滤三条路径全部接线 |
| 绑定缓存请求的转发接线（`resolveGeminiCachedContentBinding` / `WithGeminiCachedContentBound` / `GeminiExplicitCacheExclusions`） | ✅ 已接线：v1beta 循环补引用解析 + body 改写 + 账号硬绑定 + 排除集合并 + 三处耗尽分支。此前 `resolveGeminiCachedContentBinding` 零调用点，缓存引用必然 400/404 —— 该判断成立，现已修复 |
| `writeGeminiCustomCodeSkippedError` / `writeGeminiNativeUpstreamError` | ✅ 已按冻结 W 直接移植至 `gemini_pool_failover.go` 并接入 `Forward`、`ForwardNative` 四个出口；原“语义等价”结论撤销。`recordGeminiCustomCodeSkippedError` 仍由 Chat Completions 调用而保留 |
| `geminiTextDelta` / `cleanToolSchema(Node)` / `extractClaudeToolResultImageParts` | ✅ 已存在于 `gemini_text_delta.go` / `gemini_tool_schema.go` / `extractClaudeToolResultContent`（等价或超集） |
| 测试 | ✅ `gemini_upstream_gaps_test.go` 6 组全 PASS；`-run 'Gemini\|Vertex'` 回归 `ok 5.014s` |

**`openai_gateway_chat_completions_raw.go` + GPT-6 Sol/Luna 明细**（2026-11-26 已处置）：

| 项 | 状态 |
| --- | --- |
| `SetOpsUpstreamModel(c, upstreamModel)`（raw CC 派发前写 Ops 上游模型归因） | ✅ 已补 |
| GPT-6 Sol/Luna 专属门：`isOpenAIGPT6SolOrLunaModel(upstreamModel)` + tools/functions 非空 + `reasoning_effort != "none"` → 400 | ✅ 已补（W `openai_gateway_chat_completions_raw.go:103`；helper 逐字译为本地 `openai_compat_tool_model.go`） |
| `validateGPT61CompatRequest` / `validateGPT61RawEffort`（`reasoning.effort` / `reasoning_effort` / `output_config.effort` 合法性、`thinking.type=disabled`） | ⬜ **D-5 阻塞**：依赖 `openai.ValidateGPT61ReasoningEffort` / `IsGPT61SolModelSpelling` / `GPT62ModelID`，本地均无 |
| `stripRedundantGrokChatViewImageTool` / `bridgeGrokComposerImageInputs` / `grokSameAccountRetryMetadata` / 截断检测（`terminal.IsTruncated`） / 预输出缓冲 | 本地已有（命名与结构不同，行为等价） |
| `UpstreamResponseServiceTier` + `resolvedOpenAIUpstreamServiceTier` | ⛔ 不移植：本地 `OpenAIForwardResult` 用 `Usage.ServiceTier` 走 `resolveOpenAIBillingServiceTier`（等价） |

**D-5 专项：GPT-6.2 模型族（未开始，2026-11-26 识别）**：W 的 `shared/openai/constants.go` 含本地完全没有的 GPT-6.2 族——`GPT62ModelID` / `CodexGPT62SolMetadata` / `CodexGPT62AstraMetadata`（`codex_gpt62_sol.json` / `codex_gpt62_astra.json` 资源）/ `ValidateGPT62ReasoningEffort`，并把 `gpt-6.2-sol` / `gpt-6.2-astra` 加入默认模型列表、`RequiresResponsesForToolCalls`、instructions 模板选择。连带 W 中 9 处 `IsGPT6SolOrLunaModelSpelling` 使用点（cache-write premium 计费、prompt cache key、模型别名、请求校验）。本地 `isOpenAIGPT6Model` 已覆盖 gpt-6-sol/luna / 6.1-sol/terra / 6-astra（仅缺 6.2），故 6.0/6.1 语义已等价；6.2 需整体移植资源文件与模型目录。

**`gemini_chat_completions_compat_service.go` 明细**（2026-11-26 已处置）：

| 项 | 状态 |
| --- | --- |
| 3 处 `OpsUpstreamErrorEvent` 补 `ProxyID` / `ProxyName` | ✅ 已补 |
| 结果补 `UpstreamPriceMultiplier: VertexUpstreamPriceMultiplier(account, mappedModel, "")` | ✅ 已补（**计费**：Vertex 按实际端点计价倍数此前丢失） |
| `ErrorPolicySkipped && IsCustomErrorCodesEnabled` → `recordGeminiCustomCodeSkippedError` + 统一 `geminiCustomCodeSkippedClientMessage` 错误 | ✅ 已补（与 messages 兼容层一致） |
| 新建 `gemini_tool_call_boundary.go`（逐字）：`geminiToolCallBoundary` / `geminiToolCallArgsJSON`，流式同名 tool call 按 id / 字符串参数 / JSON 快照区分独立调用，替代本地仅按函数名切块 | ✅ 已补 |
| `ccReq.ResponseFormat` 传参、`s.httpUpstream.Do`、`checkErrorPolicyInLoop` 返回形态 | 本地签名/结构差异，功能等价 |

**`openai_gateway_chat_completions_anthropic_native.go` 明细**（2026-11-26 已处置 2 项）：

| 项 | 状态 |
| --- | --- |
| `SetActualOpenAIUpstreamEndpoint(c, "/v1/messages")`（函数首行） | ✅ 已补 |
| `ccState.IncludeUsage = ccState.IncludeUsage \|\| anthropicChatStreamHasUsage(&event, payload)` + 新建 `anthropicChatStreamHasUsage`（`gateway_forward_as_chat_completions.go` 逐字） | ✅ 已补（客户端未开 `stream_options.include_usage` 时也能看到 usage；已做红绿验证：注释掉该行 → 用例 FAIL，恢复 → PASS） |
| `syncAnthropicResponsesUsage` / `normalizeAnthropicEventUsageForResponses`（把 billing 口径的缓存明细覆写进对外 usage） | ⬜ 依赖 W apicompat 的缓存明细子系统（`AnthropicUsage.CacheCreationInputTokensPresent` / `CacheCreation{E5m,E1h}` / `cacheCreationInputTokensFromDetails`），本地 `shared/apicompat` 无该子系统；随 apicompat 缺口整体移植，不在此处半途加字段 |
| `validateClaude55Request` 位置：W 校验客户端 body、本地校验 marshal 后的 anthropicBody | ⛔ 本地等价（甚至更贴近实际上游载荷），不改为 W 写法 |
| `newBoundedSSESplit` / `newSSEQueueBudget` | ⬜ 已在 §7.1 排期 |
| 本地独有：`parseChatRequestForBridge`、`IncludeUsage` 来自 stream_options、`extractCCReasoningEffortFromBody`、签名 thinking 收集器、`anthropicCompatStream` 上游错误观测、`anthropicNativeStreamInterval()` 方法 | ⛔ fork 能力，保留 |
| `doOpenAIUpstream` vs `doAccountHTTPUpstream` | ⛔ fork 独有传输能力，保留 |

**`openai_upstream_transport_error.go` 明细**（2026-11-26 已逐行核对 16 行 W 独有差异）：

| 项 | 状态 |
| --- | --- |
| 调用方 context 自身到期时的早退（`errors.Is(err, context.DeadlineExceeded) && errors.Is(ctx.Err(), context.DeadlineExceeded)` → 直接返回、不换号不冷却） | ✅ 已补（唯一实质语义差；此前本地只判 `context.Canceled`，会把客户端超时当成账号故障触发 30s `transport_timeout` 冷却）。新增 `TestHandleOpenAIUpstreamTransportError_CallerDeadlineExceeded_NoFailoverNoEviction`，并保留原 `..._DeadlineExceeded_StillFailsOver`（非调用方到期仍换号）|
| 1 行 import 路径、1 行 `openAITransportErrorTempUnschedDuration` 单常量声明（本地改为 const 块）、7 行注释 | ⛔ 非语义差异 |
| 本地独有 115 行：passthrough 同账号重试预算（`withOpenAITransportRetryCandidate` / `openAITransportTimeoutPending`）、流式响应头超时有界降级（`recordOpenAIStreamResponseHeaderTimeout`）、`openAIOAuthGatewayRateLimitFailover`、`isDistillationGroupRequest`、`scheduleOpenCodeGoUsageActivity`、`globalTempUnschedulableEnabled` 开关 | ⛔ fork 独有能力（W 无），保留；W 的 16 行语义均已覆盖 |

**`gateway_bedrock.go` + 新建 `ratelimit_bedrock.go` 明细**（2026-11-26 已处置；W 的 `gateway_bedrock.go` 依赖整份 `ratelimit_bedrock.go`，本地此前完全缺该文件）：

| 项 | 状态 |
| --- | --- |
| 新建 `ratelimit_bedrock.go`（逐字）：`bedrockAccountBlockedMessage` / `bedrockUseCaseMissingPrefix` / `bedrockContentFilterMarker` / `bedrockThrottlingReason` 常量、`WithGatewaySchedulingModel` / `bedrockSchedulingModelKey`、`handleBedrockUpstreamError`、`applyBedrockModelThrottle`、`normalizeBedrockErrorMessage`、`isBedrockAccountBlockedMessage`、`isBedrockContentFilterError` | ✅ 已逐字移植（0 行差异） |
| `ratelimit_service.go` `HandleUpstreamError` 接入 `account.IsBedrock()` → `handleBedrockUpstreamError` 分支 | ✅ 已补（与 W 同位置：Cline 分支之后、`switch statusCode` 之前） |
| `forwardBedrock` 错误路径改用 `bedrockSchedulingModelKey(ctx, account, reqModel)`（渠道映射后按选号模型记录模型级状态） | ✅ 已补 |
| `handleBedrockUpstreamErrors` 前置 5xx 内容过滤拦截（`isBedrockContentFilterError` → 不换号、按普通错误返回） | ✅ 已补 |
| `ApplyBedrockCCCompat` 先 `ResolveBedrockModelID` 再清洗 body（否则账号映射到 Opus 4.7+ 时 thinking 不会改写成 adaptive） | ✅ 已补 |
| 3 处 `OpsUpstreamErrorEvent` 补 `ProxyID` / `ProxyName` | ✅ 已补 |
| 流中断保留已观测 usage（`partialStreamUsageResult`） | ✅ 已补（函数本地已有，仅漏调用） |
| `handler/gateway_handler_messages.go`：渠道映射命中时 `WithGatewaySchedulingModel(requestCtx, reqModel)` | ✅ 已补（W 在 `handler/gateway_handler.go:918-921`） |
| `s.httpUpstream.DoWithTLS` vs 本地 `doAccountHTTPUpstreamWithTLS` | ⛔ 保持本地：fork 版本带账号级 TLS 指纹/egress，属**有意保留的架构差异** |

**`gateway_systemone.go` 明细**（2026-11-26 已处置）：

| 项 | 状态 |
| --- | --- |
| 账号模型映射（`GetMappedModel(jev-latest)` → `sjson` 改写 body）与 `upstreamModel` | ✅ 已补 |
| `SetOpsUpstreamModel(c, upstreamModel)` | ✅ 已补（同时新增 `ops_upstream_context.go` 的 `OpsUpstreamModelKey` / `SetOpsUpstreamModel` / `ClearOpsUpstreamModel`，并让 `handler/ops_error_logger.go` 复用同一 key、换号时 `ClearOpsUpstreamModel`） |
| Ops 事件补 `ProxyID` / `ProxyName`（3 处） | ✅ 已补 |
| 非 2xx 分支改用上游真实错误体（`extractUpstreamErrorMessage` + `respBody` 交给 `HandleUpstreamError` 与 failover body），替换本地合成的 `TypeSafe upstream returned HTTP %d` | ✅ 已补（同时消除把未转义消息拼进 JSON 的隐患） |
| 结果结构 `UpstreamModel` | ✅ 已补 |
| `s.httpUpstream.Do` vs 本地 `doAccountHTTPUpstream` | ⛔ 保持本地：fork 的 `doAccountHTTPUpstream` 带账号级 TLS 指纹/egress 能力，换回裸 `Do` 会回退 fork 能力，属**有意保留的架构差异** |

**`ops_upstream_context.go` 当前状态（2026-11-28；替代基线末尾旧的“尚余/未做”判断）**：

| 能力 | 当前本地证据 / 边界 |
| --- | --- |
| `OpsUpstreamModelKey` + `SetOpsUpstreamModel` / `ClearOpsUpstreamModel` | ✅ 已接入；handler 与 service 共用 key，见上方 2026-11-26 处置记录 |
| `OpsStreamError` 上下文快照、WS `Turn`/`SkipMonitoring` 去重、`BeginOpsStreamTurn`、`GetOpsStreamErrors` 与 64 条上限 | ✅ 当前实现已具备；`handler/ops_error_logger.go` 读取多条错误并逐条记录 Ops |
| `opsUpstreamWSProxyAttribution` | ✅ 当前实现已存在，作为 OpenAI WS 代理归因变体；此项不是“缺实现” |
| `normalizeOpsUpstreamErrorsJSON` | ✅ 当前实现已存在，`OpsService.GetErrorLogDetail` 在读取详情时调用；归一化失败时保留原值 |
| 正式 OpenAI WS 成功故障转移/切换账号 | ⚠️ 未验证。代理报告的 `TestOpenAIWebSocketCredentialFailoverExhaustionSendsCloseAndQueuesOpsFailure` 仅断言故障转移耗尽后的 close 与 Ops 失败入队，不覆盖成功切换；该 WSL 测试与 `-run "Ops\|CaptureWriter"` 分组通过记录来自代理运行，未在此复跑。 |

**`openai_gateway_messages_anthropic_native.go` 明细**（2026-11-26 已处置 4 项）：

| 项 | 状态 |
| --- | --- |
| `SetActualOpenAIUpstreamEndpoint(c, "/v1/messages")` | ✅ 已逐字补上 |
| `NormalizeGLM53AnthropicThinking` + `normalizeEffortToken` + `isGLM53Model` | ✅ 已逐字补上（`gateway_request.go`），并把 `NormalizeGLMOpenAIReasoningEffort` 的 glm-5.3 分支改为 W 写法 |
| `filterSonnet55ToolsetBetaHeader` + `filterSonnet55ToolsetBeta` | ✅ 已逐字补上（`gateway_upstream_request.go`） |
| 结果结构 `UpstreamResponseModel` / `UpstreamResponseModelConflict` | ✅ 已补（本地字段与 helper 早已存在，仅漏赋值） |
| `UpstreamResponseServiceTier` 字段 + `observedUpstreamResponseServiceTier` | ✅ **非缺口（本地已有完整等价实现，实证核过）**：W 把上游回传档位经 observer（`ObserveOpenAI/ObserveAnthropic` 读 `service_tier` / `usage.speed`）落到 `OpenAIForwardResult.UpstreamResponseServiceTier`，计费时用 `ApplyOpenAIServiceTierBillingResolution` 降档。本地走**等价的不同数据通路**：`extractOpenAIUsageFromJSONBytes`（`openai_gateway_response_handling.go:1258-1273`）+ raw CC `openai_gateway_chat_completions_raw.go:518` 把上游档位解析进 `OpenAIUsage.ServiceTier`，再由 `resolveOpenAIBillingServiceTier(billingAccount, result.ServiceTier, result.Usage.ServiceTier)`（`openai_gateway_usage.go:163-196`，**rank 表与 W `serviceTierCostRank` 逐项相同**、同样「只降不升」、同样 OAuth/Codex default 不可采信）在 `RecordUsage` 里降档并落 `billingServiceTier`。测试 `openai_service_tier_billing_test.go`（17 子例 + 2 端到端）显式声明「与源仓库 ResolveBillingServiceTier 同语义」。故**不重复移植**，避免双份降档逻辑。**唯一窄差（纯观测，无计费影响）**：W 的 observer 从 Anthropic `usage.speed` 观测 fast/standard 并落到结果结构；本地 native Anthropic 直通链的 `claudeUsageToOpenAIUsage` 未回填 `Usage.ServiceTier`。但该链本就不设置请求档位（`openai_gateway_messages_anthropic_native.go` 无 `ServiceTier` 赋值），故 `resolveOpenAIBillingServiceTier` 两侧皆空 → 无降档计费差异，仅少一条 usage 观测 |
| `applyOpenCodeUpstreamUserAgent` | ⬜ 待办：依赖 OpenCode session 子系统（见 §5.9 `account_test_service_cn_adaptive.go` 同族依赖） |
| `newBoundedSSESplit` / `newSSEQueueBudget` | ⬜ 已在 §7.1 排期（`sse_transport_limits.go`，缺 83%） |
| `nativeAnthropicMessagesURL` 抽取 | ⬜ 纯重构，本地内联等价，可不做 |

**结论**：按文件清单核对会低估缺口；后续每轮 P4 收尾必须附带本节方法跑一遍，并把新增行计入待办。

---

## 6. 安全类缺口专项（必须优先处理）

> **状态更新（2026-11-26）**：下表 11 项**已全部收口**（P0 安全止血），相关文件在本地均已存在并通过测试：`custom_admin_key_proxies.go`、`custom_admin_key_codex_import.go`、`custom_admin_key_group_models.go`（handler+service+repo）、`scoped_admin_{usage,subscription,content}_response.go`、`custom_admin_key_users.go`、`custom_admin_key_group_capacity.go`、`custom_proxy_{options,search}.go`、`custom_account_proxy_selection.go`。本表保留为历史风险记录；收口细节见 [PORT_PROGRESS](../PORT_PROGRESS.md) 第 3 节 P0。

以下缺口不是「功能少了」，而是**受限管理密钥越权或凭证泄露**，权限目录已放行、后端未裁剪：

| # | 缺口 | 风险 | 修复成本 |
| --- | --- | --- | --- |
| 1 | `custom_admin_key_proxies.go` 未裁剪 | 受限密钥读到代理 `username/password` | 低（先加 `RestrictedFromContext` 分支 + 白名单 DTO） |
| 2 | `custom_admin_key_codex_import.go` 未收口 | 受限密钥跨组导入账号 | 中（需补 `ScopedAdminCodexAccounts`） |
| 3 | `custom_admin_key_group_models.go`（handler+service+repo） | 受限密钥改分组费率等敏感字段 | 中（三件套） |
| 4 | `scoped_admin_usage_response.go` | 读到 APIKey/User 关联内容 | 低 |
| 5 | `scoped_admin_subscription_response.go` | 读到订阅 user_id/usage/notes | 低 |
| 6 | `scoped_admin_content_response.go` | 读到 promo-code 使用者的 User、公告邮箱/余额 | 低 |
| 7 | `custom_admin_key_users.go`（PARTIAL） | 持 `users.read` 拿到完整用户 DTO，无字段白名单 | 低 |
| 8 | `custom_admin_key_group_capacity.go`（PARTIAL） | 返回全部分组容量，超出授权范围 | 低 |
| 9 | `custom_proxy_search.go`（PARTIAL） | 仅名称搜索，未限制范围（配合 #1） | 低 |
| 10 | `service/custom_proxy_options.go` + `repository/custom_proxy_options.go` | 受限密钥经 `/proxies` 拿凭证 | 中 |
| 11 | `repository/custom_account_proxy_selection.go` | 能力缺失（显式 400，非泄露，但列为同族收口） | 低 |

建议动作：**先做 1/4/5/6/7/8 六个低成本的 handler 字段裁剪，再补 2/3/10 的端口与拦截，最后收口 11。**

## 7. 部分缺口（PARTIAL，33 个）

> **状态更新（2026-11-26）**：已关闭的 PARTIAL 项——`gemini_upstream_transport_error.go`（P3）、`usage_billing_batch_repo.go`（P1-3 + P1 收尾，见 7.2）、`openai_json_object_field_edit.go`（P4 D-4）、`custom_admin_key_users.go` / `custom_admin_key_group_capacity.go` / `custom_proxy_search.go`（P0，见下 7.3）。其余仍按原建议排期。

格式：`W 文件` — 缺失率 — 关键缺失点 — 建议。

### 7.1 网关/协议边界（14 个）

| W 文件 | 缺失率 | 关键缺失点 | 建议 |
| --- | --- | --- | --- |
| `service/sse_transport_limits.go` | 15/18 | `sseEventLimits` + `newBoundedSSESplit` 单行上限、`sseQueueBudget` 背压 | 先补纯 SplitFunc 层（风险最低），再评估背压接入 |
| `service/model_protocol_catalog.go` | 17/18 | `parseModelProtocolCatalog`/`modelEndpointProtocol`/`providerProfile` | 作为静态规则增强，保留静态回退 |
| `service/upstream_protocol_routing.go` | 5/7 | catalog 入参 + 统一 `resolveUpstreamProtocol` | 补判定函数或固化边界注释 |
| `service/openai_compact_fallback.go` | 11/14 | compact 失败信号 + 单次换模型重试（`Gateway.OpenAICompactModel` 是死配置） | 新增信号 + 重试编排 |
| `service/openai_gateway_buffered_hosted_items.go` | 13/17 | 槽模型；需先补 `apicompat.ResponsesResponse` 的 `RenderCustomToolCalls`/`XAIServerSideSearch` 字段 | 先补类型字段再移植 |
| `service/gemini_tool_call_boundary.go` | 3/4 | 工具调用续块/新块边界 helper | 以 helper 落地后替换 4 处调用点 |
| `service/gemini_reasoning_effort.go` | 1/6 | 显式 level-only 语义、白名单、snake_case 回退（本地会用 budget 推导） | 补严格语义，或显式记录有意扩展 |
| `service/gemini_upstream_transport_error.go` | 1/2 | failover + 摘号缺失（依赖 §5.6 通用分类 helper） | 先移植分类/摘号再抽公共处理 |
| `service/claude55_thinking.go` | 半覆盖 | `disabled→between_tools` 全缺；`enabled→adaptive` 仅部分覆盖 | 新增 `adaptThinkingToClaude55` |
| `service/openai_codex_account_identity.go` | 6/15 | 每 attempt stage credential source + 全身份字段混 apiKeyID（跨 Key 隔离） | 优先补这两点（安全/计费口径） |
| `service/openai_encrypted_content_lineage.go` | 8/14 | 会话级 invalid encrypted content digest 集合 | 在 `OpenAIWSStateStore` 上加会话集合闭环 |
| `service/openai_ws_search_activation.go` | 3/5 | conn/lease 级 `responseCreateSent`/`initialWebSearch` 跟踪 | 补字段 + 2 方法，判定复用 `gjsonToolsContainWebSearch` |
| `service/grok_stream_idle.go` | 4/4 | Grok 180s 空闲兜底、`empty_upstream` failover；`UpstreamFailoverError` 缺 3 字段 | 接入 Grok 特化 + WS 桥接 ticker |
| `service/antigravity_bare429_scope.go` | 3/4 | 裸 429 逐账号 claim、`handleUpstreamErrorAfterRetryLoop` | 接入三条重试循环后处理 |

### 7.2 计费/落库（4 个，另见 7.1 的 `sse_transport_limits`）

| W 文件 | 缺失率 | 关键缺失点 | 建议 |
| --- | --- | --- | --- |
| `repository/usage_billing_batch_repo.go` | 18/18 | `UsageBillingBatchRepository` 接口存在但 **infrastructure 零实现**，`NewUsageBillingLaneCombiner` 无调用点（死代码） | **已处置（2026-11-26）**：本地批量结算由 PostgreSQL WAL 持久队列 `usage_billing_queue*.go` 承担（`billing.queue.enabled` 默认 true，`applyJobBatchFast` 单事务批结算 + `applyAggregatedUsageBillingEffects` 覆盖含 `UserPlatformQuota` 全通道）；未接线的 `service/usage_billing_lane.go` 与 `UsageBillingBatchRepository`/`UsageBillingBatchOutcome` 已删除。详见 `PORT_PROGRESS.md` 第 3 节 P1-3 与 P1 收尾 |
| `repository/custom_group_usage_rollup_repo.go` | 13/19 | `usage_group_rollup_state` 缺 `expired_before`/`building_until`/`build_dirty_from` 三列 + SQL 函数 `invalidate_group_usage_rollups_at` | 先加前向迁移（含水位回填），再补事务/advisory lock |
| `service/sse_transport_limits.go` | 见 7.1 | — | — |
| `service/openai_images_balance.go` | 1/8 | pool-mode 余额耗尽反复重试、普通账号永久停用而非 5min 冷却 | 改短冷却 + 402 换号 |
| `service/openai_apikey_health_breaker.go` | 等价 0 | 窗口计数 + 临时冷却消费者缺失（本地只有 OAuth 专用永久停用） | 与 §5.8 setting 同族落地，勿用 OAuth 逻辑替代 |

### 7.3 管理端/设置/其他（15 个）

| W 文件 | 缺失率 | 关键缺失点 | 建议 |
| --- | --- | --- | --- |
| `handler/admin/platform_validation.go` | 注册缺失 | 无 `RegisterValidation`，admin 分组请求手写 `oneof` | 补 `group_platform`/`concrete_platform` 标签并迁移绑定 |
| `handler/admin/custom_admin_key_users.go` | 1/1 | 字段白名单缺失（见第 6 节 #7） | 补白名单函数 |
| `repository/custom_admin_key_group_capacity.go` | 1/1 | 未按策略过滤分组容量（见第 6 节 #8） | 补 scoped 分组 ID 查询 |
| `repository/custom_proxy_search.go` | 1/1 | 仅名称搜索，未含 host/端口/ID | 扩展谓词（Ent 已生成） |
| `handler/openai_page_context.go` | 4/5 | 非 page 的 untrusted-context 归一全无 | 扩展 `NormalizeCodexPageContext` |
| `handler/openai_models_handler.go` | 3/5 | service 侧 `FetchPinnedOpenAIModelsList` 缺失 | 连 `openai_models_list.go` 一起移植，或先抽响应辅助函数 |
| `service/openai_responses_item_id.go` | 3/5 | item id 前缀映射、`shouldStripOpenAIResponsesNonPairCallID` | 抽映射并接入现有 sanitizer |
| `service/gateway_profit_control.go` | 2/7 | 观测钩子 `recordInstall`/`recordRefreshFailure` | 随 W `openai_profit_control.go` 归入后续批次 |
| `handler/gateway_web_search.go` | 4/13 | `/v1/web_search` 路由与 `web_search_call` 源分支（x_search 链路已等价覆盖 9 点） | 把 x_search contract 泛化为 web/x 双模式 |
| `service/openai_gateway_grok_model_input.go` | 3/19 | 主转换函数的少量 helper | 移植主函数 + 补测试 |
| `service/grok_observed_models.go` | 3~4/17 | 失败落库、账号级单飞触发、请求路径 TTL 短路 | 在 `OAuthModelSyncService`/`GrokQuotaService` 上补，勿新建双份快照 |
| `service/grok_upstream_headers.go` | 2/7 | TLS/runtime 精确符号 | 能力已达成，无需移植 |
| `handler/seedance.go` | 1/2 | Ark 原生任务端点族 + pending-billing 认领（通用 Seedance 计费已覆盖） | 先确认是否需 Ark 原生协议，否则判形态差异 |
| `service/openai_json_object_field_edit.go` | 1/4 | 通用 helper（主用例已由 `ensureDeepSeekChatReasoningPlaceholders` 覆盖） | 无需单独移植 |
| `handler/admin/grok_media_eligibility_handler.go` | 5/9 | **仅缺薄 HTTP 层**（service 校验/归一化已 EQUIV） | 补 1 个薄 handler + 2 条路由，低风险 |

---

## 8. 成组移植约束（不得单文件落地）

以下文件单独移植会**编译不过或没有调用者**，必须按组做：

| 组 | 成员 |
| --- | --- |
| Scoped 分组模型 | handler + service + repository 三件套 + `GET /groups/:id/model-allowlist-candidates` 路由 |
| Scoped 代理候选 | `service/custom_proxy_options.go` + `repository/custom_proxy_options.go` + `handler/admin/custom_admin_key_proxies.go` + `/proxies/options` 路由 |
| Scoped 响应族 | `scoped_admin_{usage,subscription,content}_response.go` 三个同批，共用 `RestrictedFromContext` 判定 |
| OpenAI API Key 健康熔断 | `setting_openai_apikey_health.go` + `openai_apikey_health_breaker.go` |
| Responses 孤儿清洗 | `openai_responses_input_compat.go` + `openai_responses_orphan_precheck.go` + 本地规范化链路接入点 |
| Ollama Cloud | 5 个文件 + repo `SetRateLimitedIfUnchanged` + probe 调度器 |
| OpenCode Go usage | handler + repository + service 类型 + wire + i18n |
| Claude 重置 | handler + `claude_reset_credits.go` + `claude_reset_redeem.go` + wire + 2 路由 |
| keepalive | `http_upstream_keepalive.go`（常量）+ `_linux.go` + `_other.go` + `newUpstreamDialer` 接线 |
| cyber 白名单 | `service/cyber_policy_allowlist.go` + setting 项 + handler |
| 内容审核多引擎 | engine profile 子系统 + setting/DB 字段 + `typesafe.Evaluate` + 本文件 |
| Codex 固定 manifest | Group 字段/持久化 + admin 接线 + `openai_codex_models_pinned.go` + `group_codex_models_manifest.go` |

## 9. 建议执行顺序

1. **安全止血（低成本、高风险）**：第 6 节 #1/#4/#5/#6/#7/#8 六个 handler 字段裁剪。
2. **计费正确性**：`billing_inflight_cache.go`（透支保护实际不存在）、`grok_search_count.go`（搜索按 1 漏收）、`usage_billing_batch_repo.go`（决定补实现或删死接口）。
3. **上游 400 硬故障**：`ollama_cloud_messages_max_tokens.go` + `openai_gateway_ollama_cloud_max_tokens.go`。
4. **Scoped 族收口**：第 6 节 #2/#3/#10 的端口 + 拦截 + 三件套。
5. **传输可靠性**：keepalive 三文件 + `gateway_upstream_transport_error.go` 通用分类。
6. 其余按第 7 节优先级与第 8 节成组约束排期。

## 10. 证据索引

原始证据已随仓库管理，位于 [upstream-audit-20261125/](upstream-audit-20261125/README.md)：

| 证据 | 路径 | 用途 |
| --- | --- | --- |
| 逐批次甄别原文 | `upstream-audit-20261125/batches/batch-01.md` ~ `batch-10.md` | 每文件 W 能力点、L 对应符号、依赖阻塞、建议动作、置信度 |
| 机器可读判定表 | `upstream-audit-20261125/verdicts.csv` | 82 行 `Batch,Path,Verdict`，脚本复算入口 |
| 一行流摘要 | `upstream-audit-20261125/flat.txt` | `verdict \| 路径 \| 缺失率 \| 依赖 \| 动作`，快速检索 |
| 缺失率原始清单 | `upstream-audit-20261125/w-method-gap.txt` | 缺失数/符号总数 |
| 批次分配与断点协议 | `upstream-audit-20261125/MANIFEST.md` | 复跑与恢复口径 |

- 计划文档入口：[源仓库全量移植计划](UPSTREAM_FULL_PORT_PLAN_20261123.md) §2.1 与附录 D

> 本表结论只做甄别与归位，不改变 F5/F7 已完成项的验收结论。第 5、7 节列出的 76 个文件属**未完成工作量**，需按第 9 节顺序排期补齐。
