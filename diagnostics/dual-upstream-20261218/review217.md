# N #217 与 #220 未关联提交复核

本地 f43f68f49c 对照冻结 N bf5be384a8。按 inventory/n-introductions.json 中 pr 包含 217 或 220 且无 resolution 的记录筛选。共 27 条，其中 25 条 previous-W-unreviewed、2 条 N-unreviewed。以下按最终行为归并，每个源 SHA 只计一次。

优先补齐五项运行时差异。#217 涉及 Grok 媒体错误码、排队心跳后的 SSE 错误以及透传模型过滤在调度快照和管理端的缺失。#220 涉及原生 Responses 闲置超时和原生 Chat 性能模式的刷新边界。

S/ 指 backend/internal/application/service/，B/ 指 backend/internal/，F/ 指 frontend/src/features/。本地提交为 git blame 在该快照定位的实现或差异行归属，缺口行的提交仅表示当前基线。本轮仅核对源码和历史，未运行行为测试，未改变台账。

## #217（16 个提交）

| 行为 | 源 SHA | 本地提交及文件行 | 已有实现与缺口 |
| --- | --- | --- | --- |
| Gemini 4 Carbon | d70a23f84b | 93f63f3612 S/billing_gemini_argon.go:5、93f63f3612 S/billing_service.go:1154、fa1d5a1c54 F/admin-accounts/presentation/composables/__tests__/useModelWhitelist.spec.ts:36 | 已有正式模型回退和 Gemini、Antigravity 白名单断言。优先价格、思考级别及实时发现仍须回归。 |
| Grok 媒体错误 | c8f4264f8f 03a489e43e | 42e471f59a S/grok_media.go:925、42e471f59a S/grok_media.go:942、084d26cbd2 S/gateway_upstream_response.go:288 | 缺口。L 错误体只有 type 和 message，N application/upstream/grok/grok_media.go:425 还保留 code。需限定 xAI 扁平错误解析范围，验证同步、异步及透传规则优先级。 |
| 排队心跳后的异常 | 1280006a1f | 084d26cbd2 S/gateway_upstream_response.go:455、084d26cbd2 S/gateway_upstream_response.go:515、084d26cbd2 S/gateway_upstream_response.go:624、084d26cbd2 S/gateway_upstream_response.go:643 | 缺口。四处直接写 JSON。N application/gateway/gateway_upstream_response.go:601、607 按已开始的 SSE 流发送错误事件。需覆盖普通错误与转发错误，未开始时仍保留 JSON。 |
| OpenAI 额度观测时间 | e677462549 c4ff9b90a9 bf3951a59e | 65f357c6c2 S/account_usage_service.go:927、b82c419ae3 S/account_usage_service.go:944、65f357c6c2 S/account_usage_service.go:1218、13bb974d51 S/channel_monitor_quota_fetcher.go:626 | 已有观测值判断和刷新失败免报监控错误。需核对 Spark 空返回、旧快照的时间戳类型和失败后新鲜度，不能据监控豁免推断刷新成功。 |
| 透传模型过滤 | 9d5fb150b9 121a4cca17 b3ab8cccd7 | 4fcc5acf80 S/account.go:1178、4fcc5acf80 S/account.go:2639、88fa72eba8 B/infrastructure/repository/scheduler_cache.go:1699、ca3b1d713e F/admin-accounts/presentation/accountCreateOpenAIExtra.ts:52 | 部分实现。L 账号识别过滤字段，但快照和前端无 openai_passthrough_model_filter。N scheduler_cache_codec.go:290、accountCreateOpenAIExtra.ts:67、accountBulkUpdatePayload.ts:141 保留此项。需补创建、编辑、批量、窄屏及缓存命中验证。 |
| 工具正则兼容 | dd6329b983 e0cf4984f0 af187f9a50 6613ced573 | 2f59fb25df S/openai_tool_schema_patterns.go:63、2f59fb25df S/openai_tool_schema_patterns.go:92、2f59fb25df S/openai_tool_schema_patterns.go:130、2f59fb25df S/openai_tool_schema_patterns.go:161 | 已有不支持的模式判断与 patternProperties 清理。需覆盖封闭对象退化、additionalProperties 为 schema 和同起点嵌套修改，以最终 N 的保留行为为准。 |
| xAI 服务端搜索 | 70ad8365d9 | eb36462e24 B/shared/apicompat/responses_server_side_search.go:19、900c1f335a B/shared/apicompat/responses_to_anthropic.go:63、900c1f335a B/shared/apicompat/responses_to_chatcompletions.go:74、eb36462e24 S/grok_search_count.go:275 | 有 xAI 标志、服务端调用识别与计数。还需检查流式结束原因、客户端自定义工具混合以及非 xAI 兼容路径。 |
| 赞助资料 | 9cd1a1eb21 | 642842c29e README.md:1 | 文档历史。源提交改动三语 README 及图片。冻结 N 和 L 的根 README.md 均无 DataEyesAI 标识，不依据历史差异恢复推广内容。 |

## #220（11 个提交）

| 行为 | 源 SHA | 本地提交及文件行 | 已有实现与缺口 |
| --- | --- | --- | --- |
| 依赖版本 | 7b879c56a6 | 2f4a41cb8e frontend/pnpm-workspace.yaml:9、2f4a41cb8e frontend/pnpm-lock.yaml:8 | L 和 N 的锁文件均将低于 1.16.2 的 follow-redirects 固定为 1.16.2。未执行全量依赖安装。 |
| Responses 读取闲置和切号 | 189b336f47 29809eef09 | 4d23ad4bac S/openai_gateway_response_handling.go:209、4d23ad4bac S/openai_gateway_response_handling.go:1058、5580dd1b5b S/openai_gateway_response_handling.go:1081、a61b6921be S/openai_gateway_cc_pipeline_idle_timeout_test.go:161 | 缺口。L 原生 Responses 轮询整周期，超时前切号分支只见 Grok。N openai_stream_idle_timeout_test.go:18 要求最后读取后精确计时，无模型输出时安全切号且受首输出预算约束。L 原生 Chat 的测试不能代替 Responses。 |
| 在途预留测试 | 8a1315e8cc | 9e4ea2cd80 S/billing_inflight_fixed_mode_test.go:10 | 测试差异。源改动让预估复用用户组倍率解析器并隔离堆检查。L 没有同名 billing_inflight_reservation_test.go，当前固定预留豁免测试未证明堆回归已覆盖。 |
| Chat 性能模式刷新 | 2c67844964 | 2bcfa5f1b7 S/openai_gateway_chat_completions_raw.go:339、2bcfa5f1b7 S/openai_gateway_chat_completions_raw.go:445、6381f9e37d S/openai_gateway_chat_completions_raw.go:518 | 缺口。L 性能模式跳过逐行刷新，未见按上游 Read 边界刷出。N 同文件:342–351 跟踪待刷新状态，测试 TestStreamRawChatCompletionsPerformanceModeFlushesAtReadBoundaries。需覆盖同批合并和下次阻塞前刷新。 |
| 推理字段批量改写 | d867299264 | 36e4bb59bc S/openai_deepseek_compat.go:131、9a69d7e491 S/openai_gateway_ollama_cloud_cc_reasoning.go:90、9a69d7e491 S/openai_json_object_field_edit.go:25 | DeepSeek reasoning_content 与 Ollama reasoning 共用批量改写函数，需用随机输入核对回退及大整数精度。 |
| GPT-6.2 权益 | 6107cf1748 2d20707f16 | 547e31ea66 S/gpt62_price_cards_test.go:14、3938fcb491 S/openai_codex_model_metadata.go:63、cdc7d2b8d6 S/openai_group_forced_service_tier.go:26、3938fcb491 S/billing_openai_ultrafast.go:23 | 已有价格边界、套餐判定及强制档位检查。需复验 Sol 与 Astra 的禁用推理请求、采样参数、权益和最终结算档位。 |
| 渠道 Ultra Fast 价格 | b36cb244f3 | af9988569f B/infrastructure/repository/channel_repo_pricing.go:96、78b2ecd67b F/admin-channels/presentation/widgets/PricingEntryCard.vue:170、89b9b6c2f5 S/billing_service.go:2198 | 有编辑字段和持久化更新。需确认默认倍率、显式覆盖、旧价卡升级以及按量与分层两条计费路径。 |
| Go 升级 | 202e23b2b8 | 3de6e59600 backend/go.mod:3、f431f5ed72 .github/workflows/backend-ci.yml:32、3f0017d1f1 .github/workflows/release.yml:145 | L Go 1.27.5，CI 和发布读取 go.mod。源要求的 1.27.4 已被后续版本取代，未运行远程 CI。 |
| N 汇总适配 | 0c4f0acee6 | fe4a418bde S/gateway_forward_as_responses.go:432、d9385d9aa0 S/gateway_usage_billing_costs.go:413、fe4a418bde S/billing_service.go:1977、fe4a418bde S/account_stats_pricing.go:245、fe4a418bde S/anthropic_prompt_total_test.go:67 | 本地已有 Anthropic 总量规范化、缓存读取存在性用例、TTL 分配及账号成本共用逻辑。尚需对照原生 OpenAI 及兼容流式终态的互斥计数。上文所述 Responses 闲置与 Chat 刷新缺口也属于此汇总。 |
