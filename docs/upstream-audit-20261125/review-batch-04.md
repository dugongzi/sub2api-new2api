# 任务 7 · batch-04 冻结版本复核

`verdicts.csv` 第 26–33 行共 8 项，原判为 6 项 REAL_GAP、2 项 PARTIAL。以 W `328db26f450edbdf9f8d4344a3ea903ac6396842` 对照 L `6b01de95f5894fdce268060df23d6544eca84774`，复判为 **7 项 EQUIV、1 项 PARTIAL**。确证缺口集中在 Bedrock 对 Sonnet 5.5 的 thinking 转换。L 的复合平台路径已具备该转换。

逐行比较两个 Git 对象中的候选文件，并追踪生产调用、关键依赖和测试断言。下表的行数按 `git show` 输出分行计。冻结版本的测试证据来自静态核读。第 29 项另附修复后工作树的专项测试结果。

| CSV 行 | W 文件 | 原判 | W / L 行数与差异 | 复判 |
|---:|---|---|---|---|
| 26 | `backend/internal/repository/http_upstream_keepalive_linux.go` | REAL_GAP | 28 / 28，逐行一致 | EQUIV |
| 27 | `backend/internal/service/anthropic_models_list.go` | REAL_GAP | 47 / 47，逐行一致 | EQUIV |
| 28 | `backend/internal/service/chat_completions_metadata.go` | REAL_GAP | 32 / 32，逐行一致 | EQUIV |
| 29 | `backend/internal/service/claude55_thinking.go` | PARTIAL | 27 / 27，仅 `claude` 包导入路径变化 | **PARTIAL** |
| 30 | `backend/internal/service/gemini_compat_response_format.go` | REAL_GAP | 50 / 50，逐行一致 | EQUIV |
| 31 | `backend/internal/service/gemini_upstream_transport_error.go` | PARTIAL | 56 / 56，逐行一致 | EQUIV |
| 32 | `backend/internal/service/ollama_cloud_messages_max_tokens.go` | REAL_GAP | 28 / 28，逐行一致 | EQUIV |
| 33 | `backend/internal/service/ollama_cloud_usage_reset.go` | REAL_GAP | 65 / 67，L 多一行来源注释和一行空行 | EQUIV |

下文默认引用同一层目录内的文件。W 的 `service/`、`repository/`、`handler/` 位于 `backend/internal/` 下，L 分别对应 `backend/internal/application/service/`、`backend/internal/infrastructure/repository/`、`backend/internal/transport/http/handler/`。

## 26 · Linux 上游 TCP keepalive

`http_upstream_keepalive_linux.go:12–28` 在建连前设置 `TCP_USER_TIMEOUT`，设置失败记告警并继续拨号。两端共享的 `http_upstream_keepalive.go` 指定 idle 15 秒、interval 5 秒、count 3，传给内核的超时为 30,000 毫秒。`http_upstream_keepalive_other.go:7–9` 提供其他平台的空控制回调。

W `http_upstream.go:1364–1374,1398` 将回调和 keepalive 配置挂到 `Transport.DialContext`。L `http_upstream.go:1676–1681,1702–1714,1816–1824` 同时覆盖默认 dialer 和按路由构造的 egress dialer。两端 `http_upstream_keepalive_linux_test.go:19,77` 分别读取真实 Linux socket 选项、验证设置失败仍可拨号。L `backend/internal/platform/egress/dialer_keepalive_test.go:12,23` 另覆盖结构化配置的优先级和旧配置回退。

## 27 · Anthropic 模型列表的 `[1m]` 变体

两端 `anthropic_models_list.go:9–47` 均从可调度账号中筛选 Anthropic 账号，再检查模型支持情况和分组路由。用映射后的模型名读取账号元数据，`ContextWindow >= 900_000` 时为公开名称添加 `[1m]`。已有变体按大小写去重，通配符跳过，账号查询出错时保留原列表。

W `handler/gateway_handler.go:1198–1217` 和 L `handler/gateway_handler_models.go:80–101` 均在 `/v1/models` 的 Anthropic 分支先扩展后按允许列表过滤。W `handler/gateway_models_test.go:26` 对应 L `handler/gateway_models_anthropic_long_context_test.go:16`。L 测试直接调用 `h.Models`，核对 HTTP 状态、返回 ID 的包含与排除、去重、路由排除元数据账号、跨平台账号和只允许变体的情形。

## 28 · Chat Completions 到 Anthropic 的 `metadata.user_id`

两端 `chat_completions_metadata.go:19–32` 读取原始 JSON 字符串，调用 `ParseMetadataUserID`，在 session 有效时仅拷贝 `user_id` 的原始 token。其他元数据键被剔除。类型错误或解析失败时返回转换前的 Anthropic body。L `metadata_userid.go:35` 同时处理 JSON 和旧格式。

两条出站路径都有生产调用。通用桥接见 W `gateway_forward_as_chat_completions.go:99`、L 同文件 `:85`。原生 Anthropic 桥接见 W `openai_gateway_chat_completions_anthropic_native.go:97`、L 同文件 `:106`。W `chat_completions_metadata_test.go:37,53,64` 对应 L `:38,54,65`，覆盖有效输入、转义字节和无效输入。L 同文件 `:165,193,220` 核对两条转发路径实际发送的数据及 OAuth 账号已有的合成元数据行为。

## 29 · Claude 5.5 thinking 转换仍缺 Bedrock 接线

两端 `claude55_thinking.go:13–27` 的函数体一致。签名思考模型上的 `enabled` 转为 `adaptive` 并删除 `budget_tokens`，Sonnet 5.5 的 `disabled` 转为 `between_tools`。W `gateway_request.go:739–740` 和 L `gateway_claude55_policy.go:12–14` 的模型族判断一致。复合模型改写已接线，W `composite_platform.go:63`、L `composite_platform.go:62` 均把映射后的模型传入转换函数。L `composite_client_model_test.go:49,71` 覆盖转换和复合模型改写。

**确证缺口**出现在 `sanitizeBedrockThinking`。W `bedrock_request.go:767–769` 为 Sonnet 5.5 调用同一转换函数。L `bedrock_request.go:703–738` 依次判断 Fable、Opus，再走通用规则。L 的 Bedrock 请求准备和兼容路径都使用这个函数，见 `bedrock_request.go:259`、`gateway_bedrock.go:32`。对 `global.anthropic.claude-sonnet-5-5`，按静态控制流可得以下差异。

| 进入 Bedrock 清洗函数的输入 | W 结果 | L 结果 |
|---|---|---|
| `thinking.type=enabled`，带 `budget_tokens` | `adaptive`，移除预算 | 保留 `enabled` 和已有预算 |
| `thinking.type=disabled` | `between_tools` | 保留 `disabled` |

W `bedrock_request_test.go:813–824` 直接断言这两种 Sonnet 5.5 输入。L `bedrock_request_test.go:806,919` 有 Bedrock 清洗测试，但该文件缺少这两个用例。L 已有的复合平台断言覆盖另一条入口。完成此项所缺的是 Bedrock 清洗分支及对应的两条回归断言。

### 工作树修复及验证

`bedrock_request.go:725` 在 Sonnet 5.5 的 Bedrock 模型 ID 上调用 `adaptThinkingToClaude55`，两个既有请求准备入口共享该逻辑。`bedrock_request_test.go:806` 新增 `TestSanitizeBedrockThinking_Sonnet55`，用 `global.anthropic.claude-sonnet-5-5` 检查带预算的 `enabled` 和 `disabled` 两种输入，并断言完整 JSON 保留其他请求字段。

在 `backend/` 执行 `go test -tags unit ./internal/application/service -run '^TestSanitizeBedrockThinking' -count=1 -v`，新增的两个子用例和已有 Bedrock 清洗测试均通过，包结果为 `ok github.com/DR-lin-eng/sub2api-no2api/internal/application/service 3.308s`。

## 30 · Gemini Chat Completions 的 `response_format`

两端 `gemini_compat_response_format.go:16–50` 对 `json_object` 写 JSON MIME，对 `json_schema` 额外原样写入对象型 `responseJsonSchema`。空值、非法 JSON、文本格式、非空工具列表及图片输出模型走原请求路径。W 的图片模型识别委托 `openai_images.go:586–590`，L `gemini_image_generation_gate.go:51` 内联了相同的名称判断。

W `gemini_chat_completions_compat_service.go:109` 和 L 同文件 `:108` 均在转发前传入映射后的模型。两端 `gemini_compat_response_format_test.go:20,71,118` 检查格式转换、流式与非流式转发和工具互斥。L 同文件 `:139` 还断言 Code Assist 包装后的 schema 原始字节，覆盖超过 JavaScript 安全整数范围的数值。

## 31 · Gemini 上游传输失败与换号

两端 `gemini_upstream_transport_error.go:27–56` 均区分客户端取消、调用上下文超时、瞬时故障和持久故障。普通传输失败产生状态码为 0 的 Ops 事件。持久故障触发临时摘号，需换号的错误携带 Google 格式 502 响应体交给 handler。

三条生产路径均已接入。Chat Completions 在 W/L `gemini_chat_completions_compat_service.go:148`，Messages 和原生接口分别在 W `gemini_messages_compat_service.go:743,1300`、L `:754,1307`。原生 `countTokens` 对可换号的传输错误返回本地估算。L `handler/gateway_handler_chat_completions.go:400–410` 将类型化错误传给换号流程。W `gemini_upstream_transport_error_test.go:52–144` 对应 L `:66–158` 的测试入口，断言瞬时错误仅发一次、账号仍可调度，持久错误摘号，取消保留原错，换号前响应尚未写出，并覆盖原生计数估算及两个兼容入口。

## 32 · Ollama Cloud Messages 的 `max_tokens` 上限

两端 `ollama_cloud_messages_max_tokens.go:17–28` 按本次 Anthropic 出站地址和转换后的模型判断，仅在 Ollama Cloud 地址且模型属于 DeepSeek 系列时调用共享上限逻辑。地址先去首尾空白及末尾斜杠。L 的共享写入实现在 `openai_gateway_ollama_cloud_max_tokens.go:108`。

| 生产入口 | W | L |
|---|---|---|
| 通用 Messages 请求构造 | `gateway_upstream_request.go:161` | `gateway_upstream_request.go:136` |
| Anthropic API key 透传 | `gateway_anthropic_passthrough.go:330` | `gateway_anthropic_passthrough.go:328` |
| 原生 Anthropic 协议桥接 | `openai_gateway_messages_anthropic_native.go:189` | `openai_gateway_messages_anthropic_native.go:188` |

两端 `ollama_cloud_messages_max_tokens_test.go:63,122,147` 从三个请求构造入口核对实际发送的 body，包括将 256000 降到默认上限 65535。`:169–171,275,299` 覆盖 adaptive 账号分别配置 Anthropic 与 CC 地址、以及末尾斜杠的案例。

## 33 · Ollama 用量耗尽后的恢复时间

W `ollama_cloud_usage_reset.go:30–65` 对应 L `:32–67`。仅接受成功、新鲜且包含数据的快照。5 小时和 7 天窗口使用率达到 100% 才参与判断。任一耗尽窗口缺少未来重置时间，则恢复时间未知。若多个窗口均耗尽，取最晚的 UTC 重置时刻。未耗尽窗口的重置时间不影响结果。

W `ollama_cloud_usage_rate_limit_probe.go:376`、L `:378` 把探测时刻和新鲜度下限传给该函数。L 同文件 `:233,266,367–386` 覆盖复用快照和新抓取快照两条入口，在确认耗尽且上下文有效时回调账号 ID 与重置时间。W `ollama_cloud_usage_reset_test.go:12,215,230` 对应 L `:18,221,236`，覆盖时间窗口组合、缺少观测时刻和恰在新鲜度边界。L `ollama_cloud_usage_rate_limit_probe_test.go:112,137,330` 另验证耗尽回调、未耗尽跳过及慢抓取后的过期重置时间。

## 复核命令

在仓库根目录执行。第一条列出本批纳入的原始行，第二条直接比较候选文件。后两条复查唯一 PARTIAL 的调用方和 Bedrock 测试。

```powershell
rg -n '"batch-04".*"(REAL_GAP|PARTIAL)"' docs/upstream-audit-20261125/verdicts.csv
git diff 328db26f4:backend/internal/service/claude55_thinking.go 6b01de95f:backend/internal/application/service/claude55_thinking.go
git grep -n 'adaptThinkingToClaude55(' 328db26f4 6b01de95f -- '*.go' ':!*_test.go'
git grep -n 'sonnet-5-5' 328db26f4 6b01de95f -- '*bedrock_request_test.go'
```
