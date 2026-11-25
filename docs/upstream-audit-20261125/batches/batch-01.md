# Gap Audit batch-01

源仓库 W = `C:\Users\mkbk\AppData\Local\Temp\sub2api-w`（冻结 SHA 328db26f450edbdf9f8d4344a3ea903ac6396842）
本地仓库 L = `f:\Programming_projects\IdeaProjects\sub2api-new2api`

### backend/internal/handler/admin/platform_validation.go
- verdict: PARTIAL
- W 能力点：
  - `init()`：向 go-playground validator 注册 `group_platform` 标签，委托 `domain.IsGroupPlatform`
  - `init()`：注册 `concrete_platform` 标签，委托 `domain.IsConcretePlatform`
  - 目的：把平台校验单一事实源收敛到 `domain/platforms.go`，替代请求结构里手写 `oneof` 白名单
- 本地对应：
  - PARTIAL → 已覆盖领域谓词：`backend/internal/domain/platforms.go::IsGroupPlatform`、`IsConcretePlatform`（第 77-86 行，平台清单驱动）
  - 缺失：校验标签注册本身——L 的 `backend/` 下全量检索 `RegisterValidation` 无任何命中，`concrete_platform` 亦无命中；请求结构仍手写 `oneof`：`backend/internal/transport/http/handler/admin/group_handler.go:102`（GroupCreateRequest.Platform）、`:172`（GroupUpdateRequest.Platform）、`:241`（TargetPlatform），未使用 `group_platform` / `concrete_platform`
- 依赖阻塞：无包级阻塞。W import `.../internal/domain`，L 对应 `.../internal/domain`，所需符号已存在；仅包前缀不同（`Wei-Shaw/sub2api` vs `DR-lin-eng/sub2api-no2api`）
- 建议动作：补注册 `group_platform` / `concrete_platform` 校验标签，并把 admin 分组请求的 platform 绑定从 `oneof` 迁移到新标签
- 置信度: high

### backend/internal/service/gemini_reasoning_effort.go
- verdict: PARTIAL
- W 能力点：
  - `extractGeminiReasoningEffortFromBody`：仅从显式 `thinkingLevel` 提取计费档位；`thinkingBudget` 或省略 level 都不构成计费档位
  - 支持 camelCase 与 snake_case 键回退：`generationConfig`/`generation_config`、`thinkingConfig`/`thinking_config`、`thinkingLevel`/`thinking_level`
  - 仅接受 `minimal`/`low`/`medium`/`high`（小写 + trim），其它值返回 `nil`
- 本地对应：
  - PARTIAL → 已覆盖同名函数：`backend/internal/application/service/gemini_compat_thinking.go:206::extractGeminiReasoningEffortFromBody`，读取 `generationConfig.thinkingConfig.thinkingLevel`，调用点为 `gemini_chat_completions_compat_service.go:222` 的计费档位
  - 缺失：① 显式-only 语义——L 在缺 `thinkingLevel` 时会用 `thinkingBudget` 推导 `none`/`low`/`medium`/`high`（W 明确不把 budget 当计费档位）；② 允许值白名单——L 对任意非空 level 直接返回，不做 `minimal/low/medium/high` 限定与小写规范化；③ snake_case 键回退
- 依赖阻塞：无（gjson 已在用）
- 建议动作：补 W 的严格语义（显式 level-only + 白名单 + snake_case 回退）；若本地 budget 推导是有意扩展，需显式记录差异再决定
- 置信度: high

### backend/internal/service/openai_json_decode.go
- verdict: EQUIV
- W 能力点：
  - `decodeOpenAIJSONUseNumber`：用 `UseNumber` 解码，并拒绝多个顶层 JSON 值（解码后再次 Decode，非 `io.EOF` 即报错）
- 本地对应：
  - EQUIV → `backend/internal/application/service/openai_deepseek_compat.go:334::decodeOpenAIJSONUseNumber` —— 同样 `UseNumber` 解码后再次 Decode 尾随值，非 `io.EOF` 返回错误；仅错误文案（`multiple JSON values` vs `multiple JSON values are not allowed`）与 EOF 判断写法（`err != io.EOF` vs `errors.Is(err, io.EOF)`）有差异，行为等价
- 依赖阻塞：无
- 建议动作：无需动作
- 置信度: high

### backend/internal/handler/request_body_read_log.go
- verdict: EQUIV
- W 能力点：
  - `requestBodyReadFailure`：把 body 读取错误映射为状态码 + 客户端消息；`max_bytes` 类型不记日志
  - `logRequestBodyReadFailure`：记录 payload-free 的 Warn 诊断
- 本地对应：
  - EQUIV → `backend/internal/transport/http/handler/request_body_read_failure.go::requestBodyReadFailure` / `logRequestBodyReadFailure` —— 同样调用 `shared/httputil.DescribeRequestBodyReadFailure`；`max_bytes` 分支返回 `buildBodyTooLargeMessage(MaxBytesLimit)` 且不记日志，其余记录 `Warn("read request body failed", failure.LogFields()...)`，语义一致
- 依赖阻塞：无（W 的 `internal/pkg/httputil` 在 L 为 `internal/shared/httputil`，`DescribeRequestBodyReadFailure`/`RequestBodyReadFailure`/`RequestBodyReadErrorMaxBytes` 均在 `body_read_error.go`）
- 建议动作：无需动作
- 置信度: high

### backend/internal/service/openai_request_raw_input.go
- verdict: EQUIV
- W 能力点：
  - `replaceOpenAIRawInput`：单次分配重建 `input` 数组，未变元素保留 raw 字符串
  - `hasDuplicateJSONObjectKeys`：检测单个对象内的重复键（GJSON 取首值 vs encoding/json 取末值的差异保护）
- 本地对应：
  - EQUIV → `backend/internal/application/service/openai_raw_input_replace.go::replaceOpenAIRawInput` / `hasDuplicateJSONObjectKeys` —— 逻辑一致；L 额外带 `input.Index` 边界保护与 `object.IsObject()` 判断，不影响 W 能力覆盖；调用点含 `openai_gateway_request_body.go:311/318/339/349`、`openai_oauth_replay_history.go:80`
- 依赖阻塞：无
- 建议动作：无需动作
- 置信度: high

### backend/internal/service/custom_channel_time_pricing.go
- verdict: EQUIV
- W 能力点：
  - `ChannelTimePricing.MultiplierAt`：按 IANA 时区与分时段返回倍率，脏配置安全降级为 1
  - `validateChannelTimePricing`：校验时区与 periods
  - `loadChannelTimePricingLocation`：带 sync.Map 缓存与时区校验
  - `parseChannelTime` / `parseChannelTimePeriods`：解析 `HH:mm[:ss]`、校验倍率有限/≥0.01/两位小数/区间不重叠
  - 类型 `parsedChannelTimePeriod`、包级缓存 `channelTimePricingLocations`
- 本地对应：
  - EQUIV → `backend/internal/application/service/channel_time_pricing.go` 与 W 文件近乎逐行一致：`ValidateChannelTimePricing`（第 21 行，即 W 私有 `validateChannelTimePricing` 的导出版）、`(*ChannelTimePricing).MultiplierAt`（33）、`loadChannelTimePricingLocation`（62）、`parseChannelTime`（88）、`parseChannelTimePeriods`（103）、`parsedChannelTimePeriod`（14）、`channelTimePricingLocations`（12）；类型 `ChannelTimePricing` / `ChannelTimePricingPeriod` 在 `channel.go:117/123`，字段一致
- 依赖阻塞：无
- 建议动作：无需动作
- 置信度: high

### backend/internal/service/gateway_profit_control.go
- verdict: PARTIAL
- W 能力点：
  - `(*GatewayService).withGatewayProfitControlGate`：仅对显式标记的 token 请求安装利润门
  - `(*GatewayService).clearForeignProfitControlGate`：清理属于其它分组的旧门
  - `(*GatewayService).resolveProfitControlGroup`：ctx 命中 / `schedulerSnapshot.GetGroupByIDLite` / `resolveGroupByID`
  - `(*GatewayService).GatewayProfitControlVetoLatest` + `profitControlVetoLatest`：终检，快照读取失败 fail-open 且可观测
  - `isGatewayAccountProfitEligible`、`gatewayProfitControlGateActive`
  - 观测钩子：`openAIProfitControlObserverInstance.recordInstall` / `recordRefreshFailure`
- 本地对应：
  - PARTIAL → 已覆盖核心门控：`backend/internal/application/service/profit_control.go::withGatewayProfitControlGate`（170）、`resolveProfitControlGate`（103，等价于 W 的 resolveProfitControlGroup）、`installProfitControlGate`（156，等价于 W 的 clearForeignProfitControlGate 清理语义）、`GatewayProfitControlVetoLatest`（271）、`profitControlVetoLatest`（253）、`isGatewayAccountProfitEligible`（302）、`gatewayProfitControlGateActive`（307）、veto 判定 `profitControlVetoReason`（234）；门结构 `profitControlGate`（25，对应 W 的 `openAIProfitControlGate`）
  - 缺失：① W 的观测钩子 `openAIProfitControlObserverInstance.recordInstall` / `recordRefreshFailure`——L 的 `backend/` 全量检索 `ProfitControlObserver`/`recordInstall`/`recordRefreshFailure` 无命中；② refresh 失败日志字段——W 带 `group_id`/`platform`，L 只记 `account_id`/`error`（次要）
- 依赖阻塞：观测器类型 `openAIProfitControlObserverInstance` 定义在 W 的 `backend/internal/service/openai_profit_control.go`（不在本批），移植需连带该文件
- 建议动作：核心门控无需动作；补观测钩子，或将观测能力随 `openai_profit_control.go` 归入后续批次
- 置信度: high

### backend/internal/handler/openai_page_context.go
- verdict: PARTIAL
- W 能力点：
  - `normalizeCodexUntrustedContext`：把 Codex 注入的多类 standalone output（page 与非 page）归一为 legacy user message
  - `validCodexUntrustedContext`：按 name 分派——`browser_info`/`goal_objective`/`untrusted_context`/`ide_context` 需非空，`untrusted_content` 任意，`proposed_plan` 非空，其余走 page 校验
  - `validCodexPageContext` / `validCodexPageSnapshot` / `codexSelectedPageName`：page 快照校验
  - `mayContainCodexCallOutputCandidate`：快速预筛
  - 非 page 文本包装为 `<external_name>output</external_name>`（无换行），page 才带换行
- 本地对应：
  - PARTIAL → 已覆盖 page 子集：`backend/internal/shared/apicompat/codex_page_context.go::NormalizeCodexPageContext`（16）、`validCodexPageContext`（82）、`validCodexPageSnapshot`（106）、`codexSelectedPageName`（12）；`hasUniqueJSONMembers` 在 `backend/internal/shared/apicompat/codex_bootstrap.go:303`；调用点 `codex_bootstrap.go:25`
  - 缺失：① 通用 untrusted-context 归一——L 全量检索 `browser_info`/`goal_objective`/`proposed_plan`/`untrusted_context`/`untrusted_content`/`ide_context` 均无命中；② `validCodexUntrustedContext` 分派函数；③ `mayContainCodexCallOutputCandidate` 快速预筛（L 仅内联 `bytes.Contains` 两个 page 名）；④ 非 page 名称的无换行包装格式
- 依赖阻塞：无包级阻塞（`hasUniqueJSONMembers` 本地已有）
- 建议动作：补非 page 的 untrusted-context 归一（扩展 `NormalizeCodexPageContext` 或新增函数并接入调用点）
- 置信度: high

## 本批汇总

| # | W 文件 | verdict | 本地证据（关键） |
| --- | --- | --- | --- |
| 1 | backend/internal/handler/admin/platform_validation.go | PARTIAL | domain.IsGroupPlatform/IsConcretePlatform 存在；无 RegisterValidation，admin 仍用 oneof |
| 2 | backend/internal/service/gemini_reasoning_effort.go | PARTIAL | gemini_compat_thinking.go 同名函数；语义含 budget 推导、无白名单/snake_case |
| 3 | backend/internal/service/openai_json_decode.go | EQUIV | openai_deepseek_compat.go::decodeOpenAIJSONUseNumber |
| 4 | backend/internal/handler/request_body_read_log.go | EQUIV | handler/request_body_read_failure.go::requestBodyReadFailure |
| 5 | backend/internal/service/openai_request_raw_input.go | EQUIV | openai_raw_input_replace.go::replaceOpenAIRawInput / hasDuplicateJSONObjectKeys |
| 6 | backend/internal/service/custom_channel_time_pricing.go | EQUIV | channel_time_pricing.go 逐行等价（ValidateChannelTimePricing） |
| 7 | backend/internal/service/gateway_profit_control.go | PARTIAL | profit_control.go 覆盖门控；缺 observer recordInstall/recordRefreshFailure |
| 8 | backend/internal/handler/openai_page_context.go | PARTIAL | apicompat/codex_page_context.go 覆盖 page；缺 untrusted-context 归一 |

verdict 计数：EQUIV 4 / PARTIAL 4 / REAL_GAP 0 / N/A 0
