# batch-05 上游能力缺口甄别（OpenAI Codex / Grok 网关行为细节）

- W（只读真源）：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`，冻结 SHA `328db26f450edbdf9f8d4344a3ea903ac6396842`
- L（本地）：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 映射：`backend/internal/service/` → `backend/internal/application/service/`；`backend/internal/handler/` → `backend/internal/transport/http/handler/`
- 口径：N = W 文件内提取的符号/常量/能力点数；M = 其中本地无等价实现的点数。每条结论均来自实际 Read（W 全文）与实际 Grep（L `backend/`），"本地对应" 中列出的是实际执行过的检索模式。
- 环境备注：L 的 module 路径为 `github.com/DR-lin-eng/sub2api-no2api`（非 W 的 `Wei-Shaw/sub2api`），本批符号名在 L 中查不到同名不能直接判缺，已逐一按语义追查。

---

### backend/internal/service/openai_lite_mapped_gpt55.go

- verdict: REAL_GAP
- W 能力点：`applyMappedGPT55LiteCompatibility(req, account, body)`：在**最终上游 HTTP 请求边界**（账号/模型解析之后、failover 可能改选原生账号之前不得改动 ingress）判断 `account.IsOpenAIOAuthLike()` && body `model=="gpt-5.5"` && （`isOpenAIResponsesLiteHeader(responsesLiteHeader)` 或 `isOpenAIResponsesLiteWebSocketPayload(body)`），命中则 `req.Header.Del(responsesLiteHeader)`；WS payload 场景额外 `sjson.DeleteBytes(body,"client_metadata."+responsesLiteWSMetadataKey)` 并重建 `req.Body/ContentLength/GetBody`，保留 `additional_tools`/namespaces/`reasoning.context=all_turns` 与历史。语义：账号 model mapping 改的是模型，不改上游能力 header。
- 本地对应：REAL_GAP。实际检索词：`applyMappedGPT55LiteCompatibility`（0 命中）、`responsesLiteHeader|isOpenAIResponsesLiteHeader|isOpenAIResponsesLiteWebSocketPayload`、`gpt-5.5`、`Header.Del|Del(responsesLiteHeader`。证据：L 已有 lite 基础设施——`internal/application/service/image_generation_intent.go:13-33` 定义 `responsesLiteHeader/responsesLiteHeaderKey/isOpenAIResponsesLiteHeader/isOpenAIResponsesLiteWebSocketPayload`；消费点 `openai_gateway_forward.go:74,331`、`openai_gateway_passthrough.go:209`、`openai_ws_forwarder_ingress.go:387-411`。但全仓对 `responsesLiteHeader` 只有 `Header.Set`，**没有任何按 `model=="gpt-5.5"` 删除 lite header / 删除 WS lite metadata 的分支**；`Header.Del` 全量扫描无 lite 头。L 的 `gpt-5.5` 仅出现在计费/别名/转发表（`billing_service.go:458/1116/1903`、`openai_model_alias.go:97-100`、`openai_codex_transform.go:22,79`），无映射后 lite 降级逻辑。
- 缺失率来源：N=1，M=1（依赖的 4 个 lite 符号本地均已有，无需移植）
- 依赖阻塞：无（`Account.IsOpenAIOAuthLike` 在 `account.go:1629`，lite 符号在 `image_generation_intent.go` 均已存在）
- 建议动作：新增该 helper，并挂到 OpenAI Codex OAuth 出站请求的最终构建点（对照 L `openai_gateway_request_build.go` / `openai_gateway_passthrough.go` 中设置 header 的位置之后），注意只改最终 `*http.Request`，不污染 ingress body/header。
- 置信度：high

---

### backend/internal/service/user_platform_quota_defaults.go

- verdict: EQUIV
- W 能力点：`snapshotUserPlatformQuotaDefaults(ctx, repo, userID, quotas map[string]*DefaultPlatformQuotaSetting)`：新用户创建时把默认平台配额快照写入 `user_platform_quotas`；跳过 `!quota.HasAnyLimit()`（缺行=无限，显式 0=已配置限额）；`repo.BulkInsertInitial(dbent.WithoutTx(ctx), records)` 脱离调用方事务、best-effort。
- 本地对应：EQUIV。`f:\Programming_projects\IdeaProjects\sub2api-new2api\backend\internal\application\service\auth_service.go:1784::snapshotPlatformQuotaDefaults(ctx, userID, plan *signupGrantPlan)`（`plan.PlatformQuotas` 即同构 map）；同样 `q.HasAnyLimit()` 过滤（`:1795`）、`dbent.WithoutTx(ctx)`（`:1792`）、`userPlatformQuotaRepo.BulkInsertInitial`（`:1809`）、失败仅 warn + 返回 nil（`:1810-1812`）。端口 `user_platform_quota_port.go:31-67::UserPlatformQuotaRecord/UserPlatformQuotaRepository.BulkInsertInitial`，`HasAnyLimit` 定义在 `setting_service.go:188`（`DefaultPlatformQuotaSetting`）与 `user_platform_quota_port.go:47`。实际检索词：`snapshotUserPlatformQuotaDefaults|BulkInsertInitial|HasAnyLimit|DefaultPlatformQuotaSetting`。
- 缺失率来源：N=1，M=0
- 依赖阻塞：无
- 建议动作：无需移植；仅在需要复用 W 的"直接传 quotas map"签名时做薄封装（当前调用方已覆盖 OAuth/邮件注册路径，见 `auth_email_oauth_auto_test.go`、`auth_oauth_email_flow_test.go`）。
- 置信度：high

---

### backend/internal/service/grok_search_count.go

- verdict: REAL_GAP
- W 能力点：整套 Grok 原生搜索调用**计数**（用于按次计费）：`countGrokNativeSearchCallsFromJSONBytes`（usage 优先，`response.output` 优先于顶层 `output` 防重复计费）、`countGrokNativeSearchCallsFromSSEBody`（全流生命周期 `seen` 去重 + 终态 usage 覆盖）、`grokSearchCountFromUsage`（读 `usage.server_side_tool_usage_details` 的 `web_search_calls + x_search_calls + document_search_calls`）、`grokSearchCountWithTerminalUsage`（`response.completed/incomplete/done` 用 xAI 上报总数替换累计值）、`countGrokNativeSearchCallsInSSEData`、`countGrokNativeSearchCallsInSSEDataDedup`（仅未见 call_id 递增；无 id 时 `synth:type:name:ordinal` 合成键，避免 item.done+response.completed 双计费）、`collectGrokNativeSearchCallKeys`、`countGrokNativeSearchCallsInSSEDataWithKeys`、`countGrokNativeSearchCallsInOutputArray`、`isGrokNativeSearchOutputItem`（`web_search_call/x_search_call/tool_search_call`，`function_call/custom_tool_call` 且 `apicompat.IsServerSideSearchCall` 或 name 为 web_search/x_search/tool_search）。
- 本地对应：REAL_GAP。实际检索词：`countGrokNativeSearch|grokSearchCountFromUsage|GrokNativeSearch|server_side_tool_usage_details`（均 0 命中）、`SearchCount:|SearchCount =`（0 处赋值）、`SearchCalls`、`IsServerSideSearchCall`（0 命中）。证据：L 只在 `openai_gateway_service.go:290-291` 声明了注释为 "Grok-native web_search / tool search call count" 的 `SearchCount int` 字段，但**全仓从未赋值/读取**（`gateway_service.go:612` 另有一个从未赋值的 `SearchCount`）；`gateway_usage_billing.go:939` 只把它当作"是否 media-only"判断。真实的 Grok 搜索计费是固定 1 次：`openai_x_search.go:146`、`openai_alpha_search.go:133/217` 一律 `WebSearchCalls: 1`；`internal/shared/apicompat` 中也没有 `IsServerSideSearchCall`（无 xs_/as_ call_id 识别）。
- 缺失率来源：N=10，M=10（另含 1 个外部依赖 `apicompat.IsServerSideSearchCall` 缺失）
- 依赖阻塞：需先补 `internal/shared/apicompat.IsServerSideSearchCall`（W 中用于 `custom_tool_call` call_id 前缀 `xs_`/`as_` 判定）；`firstNonEmpty`、`forEachOpenAISSEDataPayload` 本地已有同类工具可直接复用。
- 建议动作：整文件移植到 `application/service/grok_search_count.go`，并把它接到 Grok 非流式/WS/SSE 转发的 `OpenAIForwardResult.SearchCount` 赋值处（当前该字段死字段）；`apicompat` 缺的判定函数一并补，否则搜索次数永远按 1 计。
- 置信度：high

---

### backend/internal/handler/gateway_web_search.go

- verdict: PARTIAL
- W 能力点：`(*GatewayHandler).WebSearch`（`grok_x_search_endpoint` 分流 x_search）——含 `grokStandaloneSearchRequest` 绑定、query/input 兜底、`normalizeGrokWebSearchMaxResults`（默认 5/上限 20）、grok 分组校验、`CheckBillingEligibility`、`reserveInflightBalance(SearchCalls:1)`、安全审计、`SelectAccountWithLoadAwareness` + 最多 4 次 failover、`acquireWebSearchAccountSlot`（含 WaitPlan/等待计数）、`submitMandatoryUsageRecordTask` 按 `SearchCount:1` 记账；执行层 `doGrokNativeWebSearch`（构造 `tools:[{type:web_search}]` + `include:web_search_call.action.sources` + 结构化 JSON prompt）、`doGrokNativeXSearch`、`extractGrokWebSearchSources`（`web_search_call` **和** `x_search_call` 的 `action.sources` + message annotations，模型增强 JSON 结果必须命中真实 source URL）、`parseGrokWebSearchStructuredResults`、`normalizeGrokWebSearchURL`、`usableGrokWebSearchTitle`、`grokWebSearchTitleFromURL`、常量 `defaultGrokWebSearchResults=5`/`maxGrokWebSearchResults=20`。
- 本地对应：PARTIAL。`f:\Programming_projects\IdeaProjects\sub2api-new2api\backend\internal\transport\http\handler\openai_x_search.go::(*OpenAIGatewayHandler).XSearch` + `openai_x_search_contract.go`（`buildGrokXSearchResponsesBody`、`buildGrokXSearchPrompt`、`normalizeGrokXSearchMaxResults`、`extractGrokSearchSources`、`parseGrokSearchStructuredResults`、`normalizeGrokSearchURL`、`usableGrokSearchTitle`、`grokSearchTitleFromURL`、常量 `defaultGrokXSearchResults=5`/`maxGrokXSearchResults=20`）+ `application/service/openai_x_search.go::ForwardGrokXSearch`（返回 `WebSearchCalls:1`）。已覆盖：x_search 的完整调度/计费/审计/source 提取/结构化结果二次校验/URL 归一。缺失：① 无 `/v1/web_search`、`/web_search` 路由（`server/routes/gateway.go:355,457` 只注册 `x_search`，`gateway.go:94` 只挂 `XSearch`）；② 无 `WebSearch` handler 与 `doGrokNativeWebSearch`（web_search 工具 + 无参数 prompt）；③ `extractGrokSearchSources` 只匹配 `x_search_call`，不识别 `web_search_call`；④ 无 `acquireWebSearchAccountSlot` 的 WaitPlan 分支（L x_search 走 `acquireResponsesAccountSlot`）。实际检索词：`doGrokNativeWebSearch|extractGrokWebSearchSources|normalizeGrokWebSearchMaxResults|grokStandaloneSearchRequest`（0 命中）、`web_search|WebSearch|x_search|XSearch`、`websearch.SearchResponse`。
- 缺失率来源：N=13（11 函数 + 2 常量），M=4（WebSearch handler、doGrokNativeWebSearch、web_search_call 源分支、web_search 路由/常量命名族；其余 9 点由 x_search 族等价覆盖）
- 依赖阻塞：`application/service` 需要新增 `DoGrokNativeResponsesJSON` 等价方法（L 的 `ForwardGrokXSearch` 已封装 x_search 版本，可抽出共用）；`websearch.SearchResult/SearchResponse` 本地已存在（`internal/shared/websearch`）。
- 建议动作：把 `openai_x_search_contract.go` 泛化为 web/x 双模式（source 类型集合 + prompt 文案），补 `WebSearch` handler 与 `/v1/web_search` 路由，计费沿用 `WebSearchCalls/SearchCount`。
- 置信度：high

---

### backend/internal/service/openai_codex_account_identity.go

- verdict: PARTIAL
- W 能力点：按**凭据命名空间**隔离 Codex 出站身份：`prepareCodexAccountIdentitySource`（影子账号 `resolveCredentialAccount` 解析后写入 gin context，每次 failover 重写）、`codexAccountIdentitySource`、`codexClientSessionID`、`codexAccountIdentityNamespace`（优先 `chatgpt:<account_id>:user:<user_id>`，否则 `seed:<codexFingerprintSeed>`，SetupToken 用 `sha256("openai-setup-token:"+token)` 前 16 字节指纹）、`isolateOpenAIUpstreamSessionID`（apiKeyID+namespace 混入）、`scopeCodexAccountIdentityValue`（`deriveStableUUIDv4("sub2api:codex-account-identity:v1:user:%d:account:%s:kind:%s:value:%s")`）、`codexAccountIdentityFields`（installation_id / x-codex-installation-id / session_id / session-id / thread_id / thread-id / turn_id / turn-id / window_id / x-codex-window-id / x-client-request-id，各带 kind）、`applyCodexAccountIdentityFields`、`applyCodexAccountIdentityEmbeddedMetadata`（改写 `x-codex-turn-metadata` 内嵌 JSON）、`codexPromptCacheKeyKind`（区分 session 与 prompt-cache，处理 thread/sample 分叉）、`applyCodexAccountIdentityClientMetadataMap`、`applyCodexAccountIdentityClientMetadataRaw`（gjson/sjson 只改写小对象，避免整包 unmarshal）、`applyCodexAccountIdentityHeaders`、常量 `codexAccountIdentityNamespaceVersion`/`codexAccountIdentitySourceContextKey`。
- 本地对应：PARTIAL。L 有一套不同的、更偏指纹模拟的身份体系：`account.go:2118-2132::CodexVirtualClientKey`（`chatgpt:<acct>` / `parent:<id>` / `codex_virtual_client_key` 显式值）、`openai_codex_fingerprint.go:197-224::deriveCodexOutboundSessionUUID/resolveConvergedInstallationID/resolveConvergedSessionID/resolveConvergedThreadID`（seed = `CodexVirtualClientKey`）、`openai_codex_fingerprint.go:341-387::applyCodexFingerprintHeaders`（写 installation/session/thread/window/x-client-request-id）与 `openai_codex_fingerprint.go:399-435::applyCodexFingerprintWSHeaders`、`rewriteCodexTurnMetadataHeader`（内嵌 turn metadata 改写）、`openai_codex_session_headers.go:180-195`（namespace = `account:<virtualKey>`）+ `:265-314::applyResolvedCodexOutboundSessionHeaders`、`credential_shadow.go:13::resolveCredentialAccount`。**已等价**：凭据级 namespace、installation/session/thread/turn/window 的账号级稳定派生、内嵌 turn metadata 改写、影子解析能力。**缺失**：① 没有"每次 attempt 把 credential shadow 解析结果 stage 到 gin context 并让读取侧复用"的 `prepareCodexAccountIdentitySource/codexAccountIdentitySource`（L 在鉴权/取 token 时才 `resolveCredentialAccount`，见 `openai_gateway_service.go:1335`，身份投影阶段不重新 stage）；② L 的收敛 ID 只混 account namespace、**不混 apiKeyID**，多个 API Key 共用同一账号时上游身份相同（W 明确混 apiKeyID 以隔离）；③ 无 `applyCodexAccountIdentityClientMetadataRaw` 式的 `client_metadata` 选择性 sjson 改写与 `prompt_cache_key` 的 session/cache kind 判定（L 的 prompt cache key 在指纹计划内，未做"是否等于 body/header session_id"判定）；④ 无 `x-codex-turn-metadata` 中 identity 字段的 per-kind scoped UUID（L 是 fingerprint 计划整体重写，非选择性 scope）。实际检索词：`applyCodexAccountIdentityHeaders|codexAccountIdentityNamespace|scopeCodexAccountIdentityValue|codexAccountIdentityFields`（0 命中）、`isolateOpenAISessionID|deriveStableUUIDv4|openai_codex_account_identity|installation_id`、`CodexVirtualClientKey`、`resolveCredentialAccount|IsShadow()`、`marshalCodexTurnMetadata|x-codex-turn-metadata`。
- 缺失率来源：N=15（2 常量 + 1 变量表 + 12 函数），M=6
- 依赖阻塞：无（`deriveCodexStableUUID`、`resolveCredentialAccount`、`GetChatGPTAccountID`、gjson/sjson 均在 L）
- 建议动作：优先补"每 attempt stage credential source + 全身份字段混 apiKeyID"两点（跨 API Key 隔离是安全/计费口径）；raw 选择性改写可作为第二优先级，避免影响 L 现有 fingerprint 模式的幂等性。
- 置信度：medium（L 的指纹体系与 W 的身份隔离目标部分重叠但机制不同，需人工确认默认 fingerprint 模式下的实际出站值）

---

### backend/internal/service/openai_encrypted_content_lineage.go

- verdict: PARTIAL
- W 能力点：按**会话记录被上游拒绝过的 encrypted_content 摘要**，后续请求只剥离命中项：`openAIEncryptedContentDigest`（sha256 hex）、`openAIEncryptedLineageItemType`（仅 reasoning/compaction/compaction_summary）、`collectOpenAIEncryptedContentDigestsRaw`（零拷贝 gjson 视图）、`stripOpenAIInvalidEncryptedContentItems`、`openAIRawPayloadHasInvalidEncryptedContent`（先低成本探测）、`stripOpenAIInvalidEncryptedContentFromReplayItems`、`stripOpenAIInvalidEncryptedContentRaw`（探测命中才解码重编码）、`(*OpenAIGatewayService).markOpenAIWSInvalidEncryptedContentLineage`（写 `OpenAIWSStateStore.MarkSessionInvalidEncryptedContent`，带 TTL）、`sessionInvalidEncryptedContentDigests`（`HasAnySessionInvalidEncryptedContent` 为假时零成本返回 nil）、`openAIWSLineageSessionHashFromContext`、`markOpenAIWSInvalidEncryptedContentLineageFromPayload`、`stripSessionInvalidEncryptedContentLogged`、常量 `openAIWSFallbackReasonInvalidEncryptedContent`/`openAIWSIngressSessionHashContextKey`。
- 本地对应：PARTIAL。L 的恢复策略是"整包剥离 + 单次重试"而非"按摘要选择性剥离"：`openai_gateway_request_body.go:423::trimOpenAIEncryptedReasoningItems`、`:503::sanitizeEncryptedReasoningInputItem`（reasoning 仅删 `encrypted_content`，compaction 整项删，与 W 剥离语义同源）；`openai_gateway_forward.go:687-840`（WS 重连前 `drop_encrypted_reasoning_items` 一次）、`:963-1090`（HTTP 400 `invalid_encrypted_content` 单次重试）；`openai_codex_continuation.go:729::markCodexContinuationExternalOnInvalidEncryptedContent`（把 response/root 标记 external tombstone）；`openai_gateway_grok.go:283-310::isGrokInvalidEncryptedContentResponse` + `:409::trimGrokInvalidEncryptedContentRetryBody`。**缺失**：`openAIEncryptedContentDigest`、`collectOpenAIEncryptedContentDigestsRaw`、`stripOpenAIInvalidEncryptedContent*` 系列、`markOpenAIWSInvalidEncryptedContentLineage`、`sessionInvalidEncryptedContentDigests`、`openAIWSLineageSessionHashFromContext` 及 `OpenAIWSStateStore` 的会话级 invalid 摘要存取（Grep `MarkSessionInvalidEncryptedContent|SessionInvalidEncryptedContent|HasAnySessionInvalidEncryptedContent` 全仓 0 命中）。后果：客户端每轮重放同一失效密文时，L 会重复"整包剥离→重试/重连"，而非仅剥命中项。实际检索词：`stripOpenAIInvalidEncryptedContentRaw|openAIEncryptedContentDigest|invalid_encrypted_content|sanitizeEncryptedReasoningInputItem`、`MarkSessionInvalidEncryptedContent|SessionInvalidEncryptedContent|HasAnySessionInvalidEncryptedContent`。
- 缺失率来源：N=14（2 常量 + 12 函数），M=8
- 依赖阻塞：需要给 L 的 `OpenAIWSStateStore` 增加会话级 digest 集合（TTL + 容量自保护）；`openAIWSPayloadStringView`、`decodeOpenAIJSONUseNumber`、`marshalOpenAIUpstreamJSON`、`logOpenAIWSModeInfo`、`truncateOpenAIWSLogValue`、`openAIWSSessionStickyTTL` 等配套符号需确认在 L 存在（部分已见 `openai_ws_forwarder_support.go`/`openai_codex_turn_state_observability.go`）。
- 建议动作：在现有 `OpenAIWSStateStore` 上加 invalid-digest 会话集合，先落地"collect digests → mark lineage → 后续请求选择性 strip"最小闭环，再接 replay items 版本。
- 置信度：high

---

### backend/internal/service/openai_codex_model_metadata.go

- verdict: REAL_GAP
- W 能力点：Codex `/v1/models` 能力声明派生：`codexToolCapabilityFields`（service_tiers/supports_search_tool/apply_patch_tool_type/comp_hash/tool_mode/use_responses_lite/multi_agent_*）、`applyCodexToolCapabilities`（类型校验 + overwrite 语义 + service_tiers null→[]）、`gpt62PlanIncludesUltrafast`（Pro 200 / Pro 500 / Promax 与 gpt-6.2-sol/astra）、`accountCodexToolCapabilities`（上游 metadata 优先；raw chat bridge 补 `supports_search_tool`；官方 baseURL + gpt-6.2/6.1 时给 `apply_patch_tool_type=freeform`、`comp_hash=3000`、OAuth `tool_mode=code_mode_only`+`use_responses_lite=true`；API Key `apiKeyCodexModelsWithoutResponsesLite` 强制关 lite；按 plan/API 注入 Ultrafast service tier）、`codexModelRoutingAccountIDs`、`codexAccountServesPlatformModel`、`groupCodexModelMetadata`（分组级聚合：显式路由集合、conflict 失败即关闭、audo input 判定、`codexModelMetadataOverride`）、`accountCodexModelSupportsAudioInput`、`codexExplicitModelTargetsConflict*`、`intersectUpstreamModelMetadata`（逐字段交集，冲突回落 false/[]/null；reasoning levels/input modalities/context window 取交集）、`applyUpstreamModelMetadataToCodexDescriptor`、`configuredCodexReasoningLevelDescription`、`intersectOrderedStrings`、`stringSliceContains`。
- 本地对应：REAL_GAP。实际检索词：`groupCodexModelMetadata|applyCodexToolCapabilities|codexToolCapabilityFields|intersectUpstreamModelMetadata`（0 命中）、`CodexToolCapabilities`（0 命中）、`apply_patch_tool_type|comp_hash|supports_search_tool|tool_mode`、`gpt-6.2|GPT62|Ultrafast|ultrafast`。证据：L 有**静态/透传式**的近似物——`internal/modules/modelcatalog/descriptor.go:17,41-43` 允许并翻译 `codex_tool_capabilities`（supports_parallel_tool_calls/supports_search_tool/shell_type/apply_patch_tool_type）、`openai_codex_models_metadata.go:47-97::enrichCodexModelsManifest`（用 modelcatalog snapshot + `codexKnownModelFallback` 填充每个模型条目）、`openai_codex_models_service.go:654-673`（`service_tiers:null→[]`、已知模型补 `priority`/Fast 档）、`internal/shared/openai/codex_gpt61_terra.json` 静态清单（自带 apply_patch_tool_type/comp_hash/tool_mode/use_responses_lite）。但**没有**按账号/分组派生与交集：`UpstreamModelMetadata` 类型无 `CodexToolCapabilities` 字段，无 gpt-6.2 sol/astra 与 Ultrafast 订阅档判定，无 `code_mode_only`/`use_responses_lite` 的 OAuth vs APIKey 分支，无分组多账号 capability 交集/冲突降级，也无 `apiKeyCodexModelsWithoutResponsesLite`。
- 缺失率来源：N=16（1 变量表 + 15 函数），M=12（本地仅有 descriptor 透传与 service_tiers 静态补档 4 点，且语义不同）
- 依赖阻塞：需要 `Account.GetUpstreamModelMetadata` / `UpstreamModelMetadata`（L 用 `modelcatalog.Descriptor` 替代，需做适配层）、`configuredCodexServiceTier(s)`、`openAIUltrafastMultiplier`、`OpenAIFastTierUltrafast`（L 有 `billing_openai_ultrafast.go` 与 `channel_tier_multipliers`，可复用但需确认符号名）、`Group.GetRoutingAccountIDs`（`group.go:300` 已存在）。
- 建议动作：先把"分组级 capability 交集 + 冲突降级 + OAuth/APIKey 能力默认值"做成独立文件（可先用 modelcatalog.Descriptor 承载 `codex_tool_capabilities`），gpt-6.2/Ultrafast 档作为第二阶段（L 当前模型代数到 gpt-6.1/6.2 边界，缺 gpt-6.2 常量）。
- 置信度：medium（L 的 manifest 富化路径可能已覆盖部分线上效果，需以实际 `/v1/models` 输出对比确认）

---

### backend/internal/service/grok_observed_models.go

- verdict: PARTIAL
- W 能力点：Grok OAuth 上游 `/v1/models` 观测与持久化：`scheduleGrokObservedModelsSync`（认证/探测成功后 fire-and-forget，`sync.Map` 单飞防重，15s 超时）、`syncGrokObservedModels`（token 预热、baseURL 解析+校验、`grokObservedSnapshotFresh` 6h TTL 命中则跳过、限读 `resolveModelsListReadLimit`、HTTP 非 2xx 分类）、`prepareGrokObservedModelsRequest`（Bearer + Accept + UA + Grok CLI headers + X-UserID/X-Email + `ApplyHeaderOverrides` + proxy）、`finishGrokObservedModelsAttempt`、`saveGrokObservedObservation`、`extractGrokModelIDsFromModelsBody`、`parseGrokObservedModels`、`buildGrokCatalogObservation`（成功/失败都记 `GrokCatalogAttempt`：StartedAt/FinishedAt/Scope/Status/ErrorCode）、`grokCatalogScopeFromRequest`、`grokObservedModelsSyncLogFields`、`grokCatalogErrorCode`、`grokObservedSnapshotFresh`、`parseGrokCatalogTimestamp`、`rememberGrokObservedSnapshot`、常量 `grokObservedModelsExtraKey="grok_observed_models"`/`grokObservedModelsTTL=6h`/`grokObservedModelsTimeout=15s`、类型别名 `grokObservedModelsSnapshot`。
- 本地对应：PARTIAL。L 已有通用的 OAuth 模型目录同步能力：`application/service/oauth_model_sync_service.go`（`oauthModelSyncPlatforms` 含 `PlatformGrok`；小时级 worker + leader lock + 并发 2 + 20s/账号；`syncAccount` 优先 `FetchUpstreamModelCatalog` 并把 `modelcatalog.Snapshot`（含 `DiscoveryScope`/`SyncedAt`/`StartedAt`）写入账号 Extra，退化路径写 `OAuthSupportedModelsExtraKey`）、`grok_model_catalog.go::parseGrokCatalogModelIDs` + `grokModelsScope`（account.ID+type+endpoint 的 sha256 指纹，等价 `GrokCatalogScope`）、`upstream_model_catalog.go::FetchUpstreamModelCatalog/SyncUpstreamModelCatalog`、`modules/modelcatalog/grok.go::GrokCatalogTTL=6h` + `EvaluateGrok` 新鲜度诊断。**缺失**：① 无认证/探测后按账号 fire-and-forget 的 `scheduleGrokObservedModelsSync` + `grokObservedModelsFlight` 单飞（L 只有全局定时轮询）；② 无失败观测落库（`GrokCatalogObservation.Attempt`、`LastAttempt`、`empty_catalog/http_error/too_large/invalid_response/configuration/persistence` 错误码；L 失败只 warn 日志并保留旧快照，见 `oauth_model_sync_service.go:395-406`）；③ 无请求路径上的 `grokObservedSnapshotFresh` 短路（L 的 freshness 只用于诊断 `GetGrokModelDiagnostics`）。实际检索词：`scheduleGrokObservedModelsSync|syncGrokObservedModels|GrokObservedModelsSnapshot|grok_observed_models`（0 命中）、`GrokCatalog|grokCatalog|GrokQuotaService`、`ModelSync|SyncUpstreamModelCatalog|scheduleUpstreamModelCatalog|grok.*Model.*Sync`。
- 缺失率来源：N=17（3 常量 + 1 变量 + 1 类型别名 + 12 函数），M=3~4（失败观测落库、单飞/auth 触发、请求路径 TTL 短路；其余观测/解析/持久化/scope 已由 L 的 OAuthModelSyncService + GrokQuotaService 路径覆盖）
- 依赖阻塞：无（token provider、proxy repo、setting service、httpUpstream、account repo 在 L 的 `GrokQuotaService` 中均已装配，见 `wire_gen.go:227`）
- 建议动作：不新增文件族；在 `OAuthModelSyncService`/`GrokQuotaService` 上补"失败 attempt 持久化 + 账号级单飞触发"，否则 W 的观测诊断能力（尤其失败原因）无法在 L 复现；Extra key 建议沿用 L 的 `upstream_model_metadata`，不要引入 W 的 `grok_observed_models` 双份快照。
- 置信度：medium（L 的 catalog 持久化依赖 fetcher 实现 `upstreamModelCatalogFetcher`，需确认生产装配下 Grok 账号走的是 snapshot 还是纯列表分支）

---

## 本批汇总

| # | W 文件 | verdict | N/M | 关键本地证据 | 依赖阻塞 |
| --- | --- | --- | --- | --- | --- |
| 1 | service/openai_lite_mapped_gpt55.go | REAL_GAP | 1/1 | 有 `image_generation_intent.go:13-33` lite 符号，但全仓无 `model=="gpt-5.5"` 时删 `responsesLiteHeader`/WS lite metadata 的分支 | 无（符号已存在） |
| 2 | service/user_platform_quota_defaults.go | EQUIV | 1/0 | `auth_service.go:1784::snapshotPlatformQuotaDefaults`（HasAnyLimit + WithoutTx + BulkInsertInitial + fail-open） | 无 |
| 3 | service/grok_search_count.go | REAL_GAP | 10/10 | `SearchCount` 仅声明未赋值（`openai_gateway_service.go:290`）；x_search/alpha 固定 `WebSearchCalls:1`；无 `IsServerSideSearchCall`/`server_side_tool_usage_details` | 需补 `apicompat.IsServerSideSearchCall` |
| 4 | handler/gateway_web_search.go | PARTIAL | 13/4 | `handler/openai_x_search.go` + `openai_x_search_contract.go` + `service/openai_x_search.go` 覆盖 x_search 全链路；缺 `/web_search` 路由、`WebSearch` handler、`web_search_call` 源分支 | 需抽出 web/x 共用的 native responses 调用 |
| 5 | service/openai_codex_account_identity.go | PARTIAL | 15/6 | `account.go:2118 CodexVirtualClientKey` + `openai_codex_fingerprint.go:197-387` + `openai_codex_session_headers.go:180-314`；缺 attempt 级 shadow stage 与 apiKey 混入 | 无 |
| 6 | service/openai_encrypted_content_lineage.go | PARTIAL | 14/8 | `openai_gateway_request_body.go:423/503` 整包剥离 + `openai_gateway_forward.go:687-1090` 单次重试；无会话级 digest lineage（`MarkSessionInvalidEncryptedContent` 0 命中） | 需扩展 `OpenAIWSStateStore` 会话 digest 集合 |
| 7 | service/openai_codex_model_metadata.go | REAL_GAP | 16/12 | 仅 `modelcatalog/descriptor.go:17` 透传 codex_tool_capabilities + `openai_codex_models_metadata.go:47` 静态补档；无 `CodexToolCapabilities` 类型、无分组交集/冲突、无 gpt-6.2/Ultrafast 档 | 需 modelcatalog.Descriptor ↔ UpstreamModelMetadata 适配 |
| 8 | service/grok_observed_models.go | PARTIAL | 17/3 | `oauth_model_sync_service.go`（含 PlatformGrok）+ `grok_model_catalog.go::parseGrokCatalogModelIDs/grokModelsScope` + `modelcatalog.Snapshot`；缺失败 attempt 落库与 auth 触发单飞 | 无 |

计数：EQUIV 1 / REAL_GAP 3 / PARTIAL 4 / N/A 0（共 8）。

最高优先级缺口：**#3 grok_search_count.go（REAL_GAP，计费正确性）**——L 的 `SearchCount` 是死字段，Grok 原生多搜索调用一律按 `WebSearchCalls=1` 结算，直接造成按次计费漏收；其次是 **#6 会话级 invalid encrypted content lineage**（重复整包剥离/重试，影响请求成功率与上游配额消耗），再次是 **#7 codex 模型能力派生**（`/v1/models` 能力声明不完整，影响 Codex 客户端工具行为）。
