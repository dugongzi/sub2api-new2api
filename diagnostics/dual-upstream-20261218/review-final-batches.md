# 最后十条批量提交只读审查

冻结 N bf5be384a8，固定本地快照 14dff12661。静态对照提交净变更、冻结版函数和 git blame，未运行测试。SHA 表示定位到的本地行为或差异行，无法单凭这些证据认定整批功能完备。S/ 为 backend/internal/application/service/，H/ 为 backend/internal/transport/http/handler/，R/ 为 backend/internal/infrastructure/repository/，F/ 为 frontend/src/features/。

| 源提交 | 本地 SHA | 文件 | 行为与待核对边界 |
|---|---|---|---|
| 433abb4614 | b8a6f6c8e6 | S/channel_plaza.go:139、H/model_plaza_handler.go:103、F/model-plaza/presentation/widgets/ModelPlazaContent.vue:79,96 | 已有 45 秒快照与 singleflight、compact 目录和双视图。未验证跨权限失效、并发重建及大目录响应。 |
| 0c7ccc317d | 9d5f199324 b8a6f6c8e6 | S/channel_plaza.go:371、S/billing_context_schedule.go:142、F/model-plaza/presentation/utils/plazaPricing.ts:99、PlazaModelPricingTable.vue:530 | 部分。已有分组峰谷、渠道分时展示。本地 resolvedTimePricingSchedule 依赖渠道卡，未见 N routing/channel_plaza_models.go:426 的 DeepSeek 官方时段注入。前端 utils 未读 time_pricing，不能证明实时计算、排序叠加模型时段倍率。 |
| aa43512a83 | b8a6f6c8e6 6e95a17fbe 4f641208a0 | R/migrations_plaza_health_indexes.go:11、H/openai_gateway_websocket.go:179,349、S/openai_ws_client_read.go:21 | 部分。已有索引迁移及排队，本地读取首帧后使用 acquireUserSlotWithWaitTimeout，未见 N WatchOpenAIWSClient 和 OpenAIWSClientAdmissionContext 在排队期间监听断连。其余缓存控制、SSE 泵及 JSON 性能未逐路径验证。 |
| 3808b10c3b | b8a6f6c8e6 9091fc234d | R/model_plaza_health_repo.go:137、F/keys/presentation/widgets/UseKeyDialog.vue:1123,1144 | 已见付费 usage、错误筛选和 GROUPING SETS。Codex 头及上下文长度有实现，默认模型由目录选择，回退 gpt-6.1-sol，与 N 固定 gpt-5.6-sol 不同。未验证实际目录选择及模板。 |
| 7702378e01 | c08ba25d9e 6e95a17fbe | backend/internal/transport/http/server/routes/prompt_audit_route_coverage_test.go:98–108、H/openai_gateway_websocket.go:278,349 | 已按本地实现检查。用 acquireUserTurnSlot 调用分割首轮并断言审核在前，另查 BeforeRequest。未运行测试。 |
| 6354081a97 | 30e85fb206 ffd5a9518a ad5ffd42eb df2bd34021 d7c9064824 | S/gemini_responses_state.go:128,180、S/openai_gateway_ollama_cloud_pricing_preflight.go:208、S/openai_gateway_ollama_cloud_max_tokens.go:58、S/openai_proxy_stream_circuit.go:42、S/gemini_models_pagination.go:23、backend/migrations/389*、401* | 部分。Gemini 状态归属仅优先判断用户，缺用户才核 key，两项缺失放行。N 要求两者均有效并匹配。已有 Ollama 价格预检、限额和账号代理复合熔断键。未确认 N 384–386 的 v3 索引与平台约束等价，复合池、恢复及 286 文件大批量行为未全部覆盖。 |
| 9a19247857 | 3d617de577 ae78df5c5b 52cb443e2a | S/account.go:220、S/admin_account.go:2640、S/openai_reasoning_effort_policy.go:546 | 部分。账号计费选项与 GPT-6.3 WS 推理上限存在。缺 N config_gateway_types.go:99 的 OpenAIGPT63StrictReasoning 及 opt-in 逻辑，未证明兼容默认与严格模式可切换。批量、OAuth、CRS 及账单未运行。 |
| 448a64f3ba | 0a6094a5b1 30e85fb206 d754be0d8e f07dbcb94e | backend/internal/shared/apicompat/stream_fragments.go:8、responses_to_chatcompletions.go:289、S/gateway_scheduling.go:587、backend/internal/transport/webassets/embed_on.go:231 | 部分。已有片段累积与引用转换，未见 PrepareResponsesChatInput 复用。嵌入页先注入设置再替换品牌，与 N 顺序相反。调度饱和回退、拒绝释放和分配性能未验证。 |
| b99f3c4fba | 641d800587 d9385d9aa0 | S/account_test_service.go:313、S/upstream_models_cline.go:26、S/ratelimit_cn_zhipu_quota_reset.go:28、H/failover_loop.go:352、H/gateway_nonstream_drain.go:48 | 有官方探测判断、Cline 推荐目录、智谱重置、按服务账号强制缓存计费及断连收尾。未验证计量取整、亚秒重试、拒答生命周期和全部转发路径，后续修正见下条。 |
| 353b840954 | 7ac1b62020 f2928be852 a2d794dfbb 641d800587 | S/openai_compact_fallback.go:42,52,105–111,279、S/codex_video_read_stream_rule.go:14、S/openai_chat_stream_idle.go:15、S/upstream_models_cline.go:26 | 部分。本地 Chat、Messages 及透传已通过 handleOpenAIStreamTerminalAccountSideEffects 处理失败，但原先重试分支遗漏映射模型与账号冷却返回值，缓冲重建还丢失原始错误字段。Compact 本地先判断上下文错误再判断状态，N 先限定 400/404/413 并排除策略错误，且本地重试入口未明确包含 NativeCompactionV2。慢客户端尾部 usage、开发者前缀和冷却未验证。 |

## 三项追加修复的独立验证

基准 2fbe01f844，覆盖本轮 26 个 Go 文件。此处仅记录三个指定缺口，不改变上述固定快照的历史结论。没有提交或改台账。

- #279 的 Gemini 续接检查同时匹配非零用户与 API Key，缺失归属的旧记录不再可续接。
- #284 增加 `gateway.openai_gpt63_strict_reasoning`，默认 false。开启时在 HTTP、WS 和转换前按实际模型检查，兼容层不再独立强制 GPT-6.3 限制。示例同步 deploy/config.example.yaml。
- #298 保留本地统一的终态处理函数，Chat 和 Messages 将原始失败帧及映射模型用于冷却。命中后不在原账号重试，Chat 已输出正文后不再触发账号切换。未改 Compact 回退与 #276。

Docker Go 1.27.5 在独立 backend 目录执行 `go test -tags=unit ./internal/application/service ./internal/platform/config ./internal/shared/apicompat -run "ResponseFailed|ForwardAsChatCompletions|ForwardAsAnthropic|GeminiResponses|GeminiForwardAsResponses|GPT63|GPT62|GPT61|CompatTerminal|OpenAIStream|FailedResponse|FailedEvent|ChatStreamingResponse|ChatBufferedStreaming|AnthropicBufferedStreaming|AnthropicStreamingResponse|ReasoningEffort|GatewayDefaults|LoadDefault" -count=1`，service 21.299s、config 0.080s、apicompat 0.034s 均 ok，日志 final-compat-2.log。`make check-docs` 输出 Documentation checks passed.，本批 `git diff --check` 退出 0。未连真实上游或生产数据库，未跑完整套件。
