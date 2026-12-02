# 任务 7 · batch-05 冻结提交复核

W `328db26f450edbdf9f8d4344a3ea903ac6396842`，L `6b01de95f5894fdce268060df23d6544eca84774`。按 `verdicts.csv` 的 `Batch=batch-05` 和 `Verdict ∈ {REAL_GAP, PARTIAL}` 取出 7 行，原判 3 个 REAL_GAP、4 个 PARTIAL。本次逐行比较指定提交的 Git 对象，沿调用点核对生产入口、数据传递及测试断言。测试证据均为静态审阅。

| W 文件 | 原判 | 本次复核 | 决定结论的生产行为 |
|---|---|---|---|
| `openai_lite_mapped_gpt55.go` | REAL_GAP | EQUIV | 三个最终出站构建点均调用兼容处理 |
| `grok_search_count.go` | REAL_GAP | PARTIAL | 原生计数和结算已接入，两个缓冲桥接路径会丢失上游权威计数 |
| `gateway_web_search.go` | PARTIAL | PARTIAL | 两个 Web 路由、搜索结果及等待槽已接入，独立搜索采用另一分组价格字段 |
| `openai_codex_account_identity.go` | PARTIAL | PARTIAL | 请求改写已消费凭据命名空间，生产 attempt 缺少 shadow 来源写入 |
| `openai_encrypted_content_lineage.go` | PARTIAL | EQUIV | HTTP、WS、回放及桥接均有会话摘要的读写调用 |
| `openai_codex_model_metadata.go` | REAL_GAP | PARTIAL | 分组交集与档位已实现，部分平台在 HTTP 入口被拒绝 |
| `grok_observed_models.go` | PARTIAL | PARTIAL，已记录取舍 | 成功快照由本地目录维护，配额成功触发和失败观测与 W 有差异 |

下文源文件位置均相对于 `backend/internal/`。W 的服务文件位于 `service/`，L 的服务文件位于 `application/service/`。`handler/` 和 `routes/` 在 L 分别指 `transport/http/handler/` 和 `transport/http/server/routes/`。

## 1. `backend/internal/service/openai_lite_mapped_gpt55.go`

- **逐行结果**　W/L 同名文件均为 42 行，正文完全相同。第 17–42 行先检查 OAuth-like、最终 body 的模型及 Lite 标志，再删除出站 Lite 头。若 body 内也有 Lite 标志，则只删相应 metadata，并重建 `Body`、`ContentLength` 和 `GetBody`。
- **生产接线**　W `openai_gateway_forward.go:1556`、`openai_gateway_passthrough.go:702`、`openai_ws_http_bridge.go:539` 分别对应 L `openai_gateway_request_build.go:253`、`openai_gateway_passthrough.go:880`、`openai_ws_http_bridge.go:436`。模型映射后才处理当前 attempt 的出站请求，因此后续改选支持 Lite 的账号仍可使用原始入站信息。
- **测试与判定**　L `openai_lite_mapped_gpt55_test.go:21–66` 对正常与降级组合检查 header、原始 input、reasoning、保留 metadata、长度和重读 body。第 69 行起检查两个 HTTP 构建器和 failover 后的入站头。WS→HTTP 桥另有上述生产调用证据。原缺口已闭合。

## 2. `backend/internal/service/grok_search_count.go`

- **逐行结果**　W/L 均为 283 行，仅 `apicompat` 的 import 路径不同。第 19–85 行优先读 `usage.server_side_tool_usage_details` 中 web、X、document 三类调用，显式零也有效。第 95–283 行处理跨事件去重、没有 ID 的输出项和服务端工具识别。L `shared/apicompat/responses_server_side_search.go:19` 提供分类函数。
- **生产接线**　L `openai_gateway_response_handling.go:666–667,1760,1908` 分别处理实时 SSE、原始 JSON 和缓冲 SSE 文本。`openai_gateway_grok.go:249–283` 将结果带入 `SearchCount`，`openai_gateway_usage.go:752–762` 按搜索次数计算附加费。Chat 和 Messages 流式分支也消费原始事件并接受终态覆盖，见 `openai_gateway_chat_completions.go:828–829`、`openai_gateway_messages.go:2457–2458`。
- **确证缺口**　Chat 和 Messages 的缓冲分支先把终态解为类型化响应，再 `json.Marshal(finalResponse)` 后计数，见 L `openai_gateway_chat_completions.go:660–664`、`openai_gateway_messages.go:935–939`。W `pkg/apicompat/types.go:634` 特意使用 `json.RawMessage` 保存 `server_side_tool_usage_details`。L `shared/apicompat/types.go:666–679` 的 `ResponsesUsage` 缺该字段。经过这一来回转换，权威数字会退化为 output 项计数。上游报告 3 次而仅返回 1 个搜索项时会少计，显式报告 0 而仍有搜索项时也可能多计。
- **相邻消费点**　W 的管理端账号连通性测试还有独立搜索模式，`account_test_service.go:1033,1588,1653–1674` 用工具次数和来源数报告探测结果。L `account_test_grok.go:16` 是普通账号连通性入口，检索其生产调用方和计数函数的引用，没有找到对应的搜索探测消费者。
- **测试边界**　L `grok_search_count_test.go:119–160` 给原始 JSON 测三类之和、权威零和 output 回退，第 161 行起测终态 SSE。`search_count_billing_test.go:61–95` 给已填入的 `SearchCount` 测附加费。两组断言之间缺少“类型化 Chat/Messages 缓冲响应 → 权威计数 → 结算”的覆盖。

## 3. `backend/internal/handler/gateway_web_search.go`

- **逐段映射**　W `handler/gateway_web_search.go:30–279` 的请求与计费编排在 L `handler/openai_x_search.go:26–253,308–341`。W 第 284–333 行的并发控制映射到 L `handler/openai_gateway_responses_scheduling.go:94–162,212`，支持立即取得、限长等待、超时、等待计数清理及释放。W 第 335–382 行的 web/X 分流和第 382 行起的结果归一，对应 L `handler/openai_x_search_contract.go:32–98,100–251`。两种 `*_search_call.action.sources` 及引用均可提供来源，结构化结果必须匹配真实 URL。
- **生产接线**　L `routes/gateway.go:355,478` 注册 `/v1/web_search` 和 `/web_search`，检查 Grok 分组后进入 `WebSearch`，与 X 搜索共用额度、账号选择、failover 和记录链。`handler/openai_x_search.go:166,209–249` 每次调用生成 UUID、取得并释放账号槽，再提取结果。`openai_x_search.go:41–43,141–149`（服务层）根据请求工具决定模型标签。另一个可观察差异是审核协议，W handler 第 111 行使用 OpenAI Chat，L handler 第 118 行使用 OpenAI Responses。
- **确证计费差异**　W handler 第 230–254 行写 `SearchCount: 1` 并识别 `GetSearchPricePer1k()==0`，`gateway_usage_billing.go:1084` 使用每千次价格。L 独立端点写 `WebSearchCalls: 1`，`openai_gateway_usage.go:653–661` 立即采用 `CalculateWebSearchCost`，其价格来自 `media_price_config.go:45–55` 的 `WebSearchPricePerCall`。两边都能设置免费，但字段不同。例如分组只设每千次价为零、单次价留空时，W 搜索费为零，L 在倍率 1 下按默认单次价 0.01 计算。L 的两种公式见 `billing_service.go:2135–2179`。这是本地已有支付契约与 W 的差异，直接改价会影响现有分组。
- **测试边界**　L `routes/gateway_test.go:200,210` 检查两个路由和非 Grok 拒绝。`handler/openai_x_search_contract_test.go:89–120` 检查工具、include、结果上限、来源白名单与非数组来源。服务层 `openai_x_search_test.go:21` 锁定独立按次的结果契约。原审查列出的路由、来源、WaitPlan 三类缺口均已闭合。

## 4. `backend/internal/service/openai_codex_account_identity.go`

- **逐行结果**　W 292 行，L 315 行。两侧都有 shadow 凭据解析、上下文暂存、按 API key 与凭据派生、header、map/raw body、内嵌 turn metadata 和 prompt-cache-key 处理。L 增加 UUID seed 校验与本地派生适配，raw metadata 使用保留数字精度的解码器。L 第 89–134 行已包含账号命名空间和 `apiKeyID`。
- **生产接线缺口**　W 在 `openai_gateway_forward.go:38`、`openai_gateway_chat_completions.go:118`、`openai_gateway_messages.go:62`、`openai_alpha_search.go:33`、`openai_ws_forwarder_ingress.go:90` 为每次选中账号调用 `prepareCodexAccountIdentitySource`。L 的该符号在非测试 Go 文件仅命中注释和定义。唯一向 `codexAccountIdentitySourceContextKey` 写值的代码也在该函数。L `openai_gateway_forward_prepare.go:33`、`openai_gateway_request_build.go:187–192`、`openai_gateway_passthrough.go:796,836–839`、`openai_ws_forwarder_payload.go:141–162` 都读取该来源。缺少写入时会走 `codexAccountIdentitySource` 的 fallback，使用选中账号，而无凭据字段的 shadow 不能从此路径取得父账号的命名空间。取 token 时的父凭据解析并不向这个上下文写值。
- **第二个边界**　对于缺 ChatGPT ID 的可刷新 OAuth 账号，W `openai_codex_fingerprint.go:139–170` 在创建或更新时生成或保留 `codex_fingerprint_seed`。L 全部非测试 Go 中该键仅在同名身份文件第 19、71 行声明和读取。已有合法 seed 可消费，新账号缺少 W 的自动补种来源。
- **测试边界**　L `openai_codex_account_identity_test.go:33,71,137,177,241` 覆盖命名空间、请求头和 fork cache key。第 100–135 行的 shadow/failover 测试在调用 builder 前手动执行 prepare，并在换账号后再次手动执行。该测试证明 helper 能覆盖旧值，生产入口是否调用需由上列调用点判定。

## 5. `backend/internal/service/openai_encrypted_content_lineage.go`

- **逐行结果**　W 353 行，L 357 行，差异仅为文件头新增的注释与空行。实现按摘要识别 invalid encrypted content，支持数组及单项输入，对命中项清理密文、保留可用内容，处理空骨架和 replay 项。
- **生产接线**　L `openai_gateway_forward.go:738–739,864,1220` 在重试前后查、写同会话的无效摘要。WS ingress `openai_ws_forwarder_ingress.go:793–804,1431,1880` 同时处理当前请求与 replay/failover 输入。WS→HTTP 桥 `openai_ws_http_bridge.go:470,668` 从失败请求登记摘要。L helper 第 270–295 行以 group、session hash 和 sticky TTL 读写 state store。W 的对应调用在 `openai_gateway_forward.go:774,888,1159`、`openai_ws_forwarder_ingress.go:614,1089,1506`、`openai_ws_http_bridge.go:604,858`。
- **测试与判定**　L `openai_encrypted_content_lineage_test.go:20,39,99,135` 分别核对摘要、对象改写、回放及原始 JSON。第 174 行起检查多批摘要合并、跨组隔离、返回副本、到期和容量边界。`openai_ws_protocol_forward_test.go:226,1670,1889,2007` 另覆盖真实 forward 的单次恢复、单对象保留 summary 和工具历史衔接。原“仅整包剥离、无会话记录”判定已闭合。

## 6. `backend/internal/service/openai_codex_model_metadata.go`

- **逐行结果**　W 565 行的主体在 L 同名文件前 566 行，主要差异为包路径、sort import 及 GPT-6.1 Sol 别名谓词。L 后续附加 companion helpers。账号工具能力、第 63 行起的 GPT-6.2 Sol/Astra 套餐 Ultrafast、第 174 行起的分组候选、映射冲突、交集以及 descriptor 投影均已存在。
- **实际生成链**　L `openai_codex_models_catalog.go:31–69,121–132,166–177` 加载组账号，逐模型取交集并应用到 descriptor。Composite handler `handler/composite_codex_models.go:24–49` 按分组过滤后合并。OpenAI 配置模型也经 `openai_codex_models_service.go:1169–1187` 进入同一 accounts builder。OpenAI 固定/实时上游另有其 manifest 路径。
- **确证入口缺口**　W `server/routes/gateway.go:82–87,419,550–555` 将非 OpenAI 请求交给生成式 handler，`handler/gateway_handler.go:1257–1268` 取 effective platform 和组的模型再构造 manifest。L `routes/gateway.go:508` 指向 `handler/openai_codex_models_handler.go:17–30`，该入口在平台既非 OpenAI 也非 Composite 时返回 404。普通 Gemini/Antigravity 等分组的 Codex 客户端无法经此入口读到服务层已能生成的元数据。
- **测试边界**　L `openai_codex_model_metadata_test.go:109–141` 直接对 Antigravity、Composite、Gemini 调用 service，断言别名、上下文、图像输入和 reasoning。第 576、619、682、796、923 行起覆盖交集、不同映射、暂不可调度账号、跨平台歧义和路由约束。第 109 行的测试绕过 HTTP 平台门，解释了服务能力和端点结果为何可以同时成立。

## 7. `backend/internal/service/grok_observed_models.go`

- **按职责映射**　W 第 18–110 行提供每账号单飞、15 秒后台超时、同 scope 的 6 小时新鲜度判断和 `/v1/models` 拉取。第 111–191 行构造请求及持久化 attempt，第 192–末尾解析 ID、范围、成功/失败、错误分类及时间。L 改由 `grok_model_catalog.go:17,84,96` 解析列表、计算范围并读取诊断，`upstream_models.go:865` 调用解析器。`oauth_model_sync_service.go:223,360–429` 定时筛选并刷新，手动同步经 `upstream_model_catalog.go:107` 写入。`infrastructure/repository/account_repo_model_catalog.go:14–44` 将成功的模型快照与 OAuth ID 列表放在同一更新中，并在后续写入校验身份和刷新代际。
- **确证差异**　W `grok_quota_service.go:97,125` 在取得权威 billing 结果或成功 probe 后调度刷新，同账号后台去重。L `grok_quota_service.go` 的 `QueryQuota` 直接返回 billing/probe 结果，模型刷新由定时或手动路径触发。W `grok_observed_models.go:169–190,218–238` 记录最近失败的时间、scope 和错误码。L `oauth_model_sync_service.go:394–410` 失败或空列表时记录日志并返回，保留上次成功快照，不能从这份快照读回本次失败。两处差异已在冻结 L 的 `docs/PORT_PROGRESS.md:925` 记录为本地取舍。
- **测试与判定**　L `oauth_model_sync_service_test.go:70,109` 断言按资格刷新和失败保留旧结果。`upstream_sync_20261027_test.go:211` 检查畸形 Grok 响应不落库，`modules/modelcatalog/grok_test.go:10` 检查诊断信任及只读行为。成功目录刷新与诊断已有生产接线，按 W 的精确触发时机及失败观测能力仍为 PARTIAL。

## 复核与复算

以下 PowerShell 命令在仓库根目录执行。前两项限定冻结输入，第三项可复核 shadow 的调用边界。文档结论为 **EQUIV 2 项，PARTIAL 5 项**，其中独立搜索价格与目录刷新各自标明本地契约或已记录取舍。

```powershell
Import-Csv docs/upstream-audit-20261125/verdicts.csv | Where-Object { $_.Batch -eq 'batch-05' -and $_.Verdict -in 'REAL_GAP','PARTIAL' } | Group-Object Verdict
 git diff '328db26f4:backend/internal/service/openai_lite_mapped_gpt55.go' '6b01de95f:backend/internal/application/service/openai_lite_mapped_gpt55.go'
 git grep -n prepareCodexAccountIdentitySource 6b01de95f -- 'backend/**/*.go' ':!*test.go'
```

## 初审之后的修复 `df0b27156`

- 对应第 4 项，OAuth 缺少可验证的上游身份时，L 按本地账号行和调用方隔离会话与提示缓存。`TestCodexLocalOAuthSessionCacheIsolation` 覆盖同调用方换账号、同账号换调用方以及同一组合重试。`TestCodexLocalOAuthSessionCacheFallbackBoundaries` 覆盖缺少账号和空会话的情况。W 的父账号身份投射仍是分叉项。
- 对应第 6 项，单组 Codex 目录使用当前密钥获准查看的分组与模型，并复用普通模型列表的可见范围。`TestSingleGroupCodexCatalogSharesVisibility` 核对两个目录返回的模型 ID，含仅其他组可见的别名与空列表。`TestSingleGroupCodexCatalogGuardsBeforeRead` 核对读取前的准入检查。管理写入参见 `TestGroupCodexManifestCreate`、`TestGroupCodexManifestUpdate`。
