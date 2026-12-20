# N #227 行为复核

以本地 ac86b935ef 和源合并点 39763a27e9 核对 inventory/n-introductions.json。68 笔中，61 笔 previous-W-unreviewed 和 3 笔 N-unreviewed 在下表列出，另 4 笔 direct 沿用原关联。表中本地提交用于定位相关实现或差异基线，不推定功能全部完成。此次仅核查源码及已有测试，未执行回归。

| 源 SHA | 本地提交 | 实现证据及缺口 |
| --- | --- | --- |
| bf292550a6 | b2718e2b5d | Exa 提供者 exa.go 实现搜索请求。未实测网关配置及外部请求。 |
| aa5a020bd1 30152d1b16 | 395a47c95d | 搜索来源。gateway_web_search.go 有 sources 校验，但 responses_to_anthropic.go 流式和非流式都写 emptyResults。缺来源回填、异常 URL 与未完成搜索的配套验证。 |
| 5e322694e7 3f1a7c6d9d | cbf7ecf6df 3938fcb491 | responses_client_tools.go 支持 Responses 客户端工具，尚未找到 Messages 到 Codex OAuth 的原生 ToolSearch 及强制工具保留验证。 |
| e2631bbb38 833cfcc2fb | 64295f9fc0 9097f542fb | gateway_compaction_cache_ttl_test.go 覆盖压缩请求 5m，未证实无 1h 断点时完全跳过遍历。 |
| f72ef07097 00b09b892d fbe8c39a90 49ef5f6909 5279823757 7f1ecfaa2d 413f1cb08a | 900c1f335a 6a182b052b | openai_gateway_buffered_hosted_items.go 及测试按索引重建空终态、工具参数和分段结果，区分 xAI 搜索。未重跑流式与缓冲差分。 |
| 2c587f78b0 | eb36462e24 6a182b052b | grok_search_count.go 使用官方成功次数，缓冲桥接保留权威计数。未联调结算。 |
| fa796b309a f358f0a41a | 0ac0390d3f d7c9064824 | AccountUsageCell.spec.ts、account_usage_admin_batch_test.go 有快照与窗口成本断言。Claude、Gemini 被动刷新时序仍待逐路径验证。 |
| f42dad9b71 | 91315e865c 5fe4efddde | 复合路由及 Claude 5.5 映射后 thinking 适配，见 composite_platform_test.go。未重测全部映射。 |
| 59645b7bea 487d42c964 62765bb4e7 | 6bb4d4423d 79827567a7 | image_generation_intent.go、gateway_handler_responses.go 有请求解析复用。各声明扫描器的前置快速过滤仍待确认。 |
| 0c571e9e27 844459e785 8d962ba494 09840b8027 | 79827567a7 3de6e59600 | gateway_request.go 和 Chat Completions 入口支持已校验解析。未找到同名根对象单次扫描与基准等价证明。 |
| fb52c6e136 | 3a18c3cba2 f9ed33d3b2 | oauth_refresh_api_test.go 有轮换凭据检查，未验证补充资料超时与并发写入。 |
| 049e0f41b8 596696356e | 94081323ef | openai_responses_namespace.go 和基准存在，未证明移除命名空间时的分配次数或等价测试覆盖。 |
| e7c587e14d | 2f59fb25df cbe0418fc8 | openai_responses_tool_schema.go 有兼容清洗，未证实全请求遍历已消除。 |
| bcb22d4de8 | 76355b67be 6bb4d4423d | openai_gateway_request_body.go 有 parseRawJSONView。请求结束后大缓冲区释放未做内存验证。 |
| 570d59e9ac | 43725e638c 4f6e6096ab | anthropic_models_list.go 按路由和元数据扩展长上下文别名，可关闭。保留本地组范围过滤。 |
| f66984fc5d | fa345614e8 ddc77a93d4 | openai_images_responses.go 的 usageRaw 直接写入 JSON，未证实带换行的 usage 在所有 SSE 出口压成一行。 |
| 18c42a29d2 | aa5ac8b1d0 b5161c1514 | scheduler_cache.go 保留 AccountGroups 和 GroupIDs。旧缓存读取与紧凑行兼容仍需回归。 |
| 77ba3346d1 3b95559788 | 3938fcb491 0fd1e2b7b6 | openai_oauth_model_support_test.go 和 BulkEditAccountModal.spec.ts 有跨厂商过滤及透传设置。批量修改是否仅显式选择时生效需复核最终策略。 |
| 65be27787c | 17e7be87ff 10a1f85fa9 | AccountActionMenu.vue 显示 refreshTokenHint。未找到一分钟内重复刷新提示 refreshTokenFrequentWarning。 |
| 75290a9f26 | b2718e2b5d 641d800587 | sampling.go 有拒绝温度的模型族表，未逐个验证账号测试发出的负载。 |
| a4b72bef09 | d7c9064824 | admin_service_create_user_test.go 有管理员创建配额测试。本地保留配置开关及仅注册生效的默认值。 |
| 44db3dd72b 735bcb0573 | 1020152db9 4f7b911d73 | gemini_messages_compat_service.go 处理末轮工具结果，gemini_tool_result_images_test.go 有断言。Antigravity 注释帧原样转发尚未确认。 |
| e3872e1615 | 3938fcb491 | Codex 名称及身份处理已存在，未找到对应 VS Code 独立上下文归一与空输出验证。 |
| e52bc308bb 75de2de480 | 76355b67be 4bfe0aa8f4 | openai_gateway_request_body.go 有按轮 effort，openai_codex_model_metadata_test.go 有原生音频断言。未验证跨轮长连接。 |
| e2148a1813 | acaa503632 39ea477467 | ops_repo_openai_token_stats.go 仍对单次速率取 AVG。与总输出量除以总有效时长的上游算法不同。 |
| 26e0be3392 | 58841de9a6 | openai_gateway_deepseek_anthropic_thinking_test.go 覆盖工具历史补 thinking 占位。未联调官方接口。 |
| 155b83badb | bba4e9b14b | overview.ts 有 Ultrafast 提示和模型适用范围。未逐语言核对文案。 |
| 92fd567a47 | 5580dd1b5b 672a61f66b | grok_media.go 有媒体输入适配，未确认五张编辑来源及同步异步错误分类等价。 |
| fec3de4a73 | ee8b32dc7e 6bbe2b0e51 | chatcompletions_responses_bridge.go 有桥接适配，stop 透传与 Kimi 动态工具跨协议仍需专项验证。 |
| 4480cd90a4 | e177d5f99f 39bf075646 | openai_images_test.go 有错误映射测试。尚未确认 408 切换与自定义错误码优先级。 |
| 3e190f7e05 | 1831936e89 cc1c632bfa | gateway_systemone.go 支持模型改写和上游归因。未联调 TypeSafe。 |
| 2b67d1ede2 d270d6434f ce86c1b306 263a13f160 88d5a20b73 a436766de3 | b2718e2b5d | conflict.go 有嵌套冲突、深度、编码和 multipart 扩展名称处理。各入口是否全部接入尚未逐项验证。 |
| 747d228a21 26b68da5c5 e0328a62ac | 70a2cb15c6 cf6ba5aadc | antigravity_bare429_scope.go 和两套裸 429 测试限制请求内重复冷却。未重跑多账号用例。 |
| f2386f9b2d | 6b54f8358a | PlazaModelPricingTable.spec.ts 校验复制点击行的原始 ID。未做浏览器剪贴板验证。 |
| 7ded9ffb46 | 53f7a99191 e47cf46bcf | antigravity_quota_fetcher.go 调用 FetchAvailableModels，需追踪实际转发端点和 daily 失败回退。 |
| 6cfc422529 d5c31b059c 6b3c92d711 | 900c1f335a 70a2cb15c6 3938fcb491 1020152db9 | N 聚合适配、协议测试及后续透传策略修订。复用上面对应行为，尚未证明来源回填、上下文及升级行为全部等价。 |

## 后续复测

0dd6419166 增加 gateway_request_fields.go、等价回归、随机用例和基准。Chat、Responses 两个入口均调用 ParseGatewayRequestValidated。gateway-86.log 中 ParseGatewayRequest 等专项通过，未声称性能增幅。冻结 N 的 docs/UPSTREAM_SYNC_20261120.md 仍将原生 ToolSearch 历史协议列为独立边界。
