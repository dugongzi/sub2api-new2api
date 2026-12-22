# 第二上游后段十五项复核

本地基线 c0c7121fcd，复核点 413bed833e，第二上游冻结点 bf5be384a8。逐项对第一父运行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --` 并对原始字节计算 SHA-256，与 RESOLUTIONS.json 的完整值全部匹配。下表列摘要前 12 位。对每条来源另取 backend 新增的顶层 Test 函数，与 7390b662fd 的 unit-proof-163.log 中顶层 PASS 对照。U 列为同名命中数与新增数。该日志是历史单元测试，不含本次工作区改动。名称未匹配时按功能追查，不据名称单独判定。

下表 S 为 backend/internal/application/service，R 为 backend/internal/infrastructure/repository。对照命令为 `git diff --name-status c0c7121fcd 413bed833e -- 路径`，其余来源和路径见 [批量复核](review-final-batches.md) 与 [历史复核](review-history-final.md)。

| N | 摘要 | U | 本地证据及边界 |
| --- | --- | --- | --- |
| 6354081a97 | ada224f0d1ea | 45/64 | 部分。S/gemini_responses_state.go 基线已存在，fcb3c47e11 后的归属检查同时要求有效用户和密钥且两者匹配，修正了早期报告所列问题。Ollama 价格预检和账号代理熔断见批量复核。db-next-proof.md 仅验证迁移 401 三个 v2 索引，不能确认 N 384–386 的 v3 索引、平台约束及所有复合池切换。 |
| 9a19247857 | 8acc3733e897 | 22/38 | 部分。基线无 OpenAIGPT63StrictReasoning 字段。现已由 config_gateway_types.go 和 S/openai_gateway_request_body.go 接线。U 的 GPT63StrictReasoningPreservesLegacyDefaultAndCanBeEnabled、GPT63StrictReasoningUsesLatestUpdateAndModelSuffix 及 IgnoreDefaultServiceTierDowngrade 的创建、更新、复制、批量与 CRS 同步均通过。仍需按原始输入验证非法字段拒绝及 OAuth 凭据更新矩阵。 |
| 448a64f3ba | 7a5174c362de | 0/20 | 部分。shared/apicompat/stream_fragments.go 在基线和复核点无差异。responses_to_chatcompletions.go 有 0208a9215e 的更新，未找到 PrepareResponsesChatInput 同名复用路径。多工具乱序配对、长并行历史、嵌入页面设置与品牌替换顺序，以及调度饱和时拒绝与释放仍需对照。 |
| b99f3c4fba | 5d98d8ece381 | 0/19 | 部分。3e87e65643 新增 S/upstream_models_cline.go，其他平台的模型读取不能据此推断。智谱重置与非流式断连路径见批量复核。仍需逐条确认拒答事件生命周期、计量取整及亚秒重试。 |
| 353b840954 | 0bcfe8333ebe | 8/29 | 部分。基线已有 S/openai_compact_fallback.go，a53bb480fd 后已覆盖 NativeCompactionV2、400/404/413 状态限制、业务错误排除和输出后停止重试。U 中 PrepareOpenAICompactFallbackRetryDoesNotHideSpecificBusinessFailure、OpenAIGatewayForwardRetriesExplicitNativeCompactHTTPFailureOnce 和 ExplicitNativeCompactSSEFailureBeforeOutput 对应测试通过。仍需补齐慢客户端尾部 usage 和开发者前缀的组合验证。 |
| 2d942457c6 | 084add6618af | 5/5 | 已适配。S/openai_images_request_current.go 基线已有，后经 ddc77a93d4 调整。U 中 ChatGPTAppImagesRejectStalePrepare、ChatGPTAppImagesCurrentCheckPreservesPrincipal、OpenAIRequestCurrentCheckRunsAtSend、OpenAIIdentityEncodingRequestSnapshot 和 OpenAIHTTPCompressionFramesAreIndependent 均通过。S/openai_tls_profile.go 调用 checkOpenAIRequestCurrent，设备注册保留主体变更和取消错误。R/http_upstream_body.go 支持 zlib 与原始 DEFLATE，U 中 TestDecompressResponseBodyExistingEncodings 通过。属本地传输与主体一致性测试，未访问真实图像服务或桌面设备。 |
| b1e93ec1c8 | b63abad29171 | 20/22 | 部分。两个未在 U 命中的用例是 R/redeem_reduction_lock_integration_test.go 中的 RedeemConcurrentReductionsBothApply 和 RedeemReductionPreservesRenewal，该文件与基线一致。需核实隔离数据库验收及该批涉及的管理端设置。Gemini 重试和工具兼容已有独立验证。 |
| 641b484f58 | 998d41722eee | 1/1 | 已适配。基线已有 S/openai_upstream_client_error.go，fcb3c47e11 后保留顶层优先，并回退到 response.error 的 message、type、param。U 中 TestHandleErrorResponseDeterministic400PreservesResponsesErrorEnvelope 通过。保留本地依赖版本。 |
| 570e181a1b | 5927e2c1e1aa | 0/22 | 部分。S/gateway_tool_rewrite.go 在基线已有，c8f4725d96 进一步减少工具遍历开销。U 中 ToolNameStreamRestorer 的分片、交错、UTF-8、幂等用例均通过。管理代理延迟检查时间、渠道响应模型选项和用量错误统计未逐项验证。 |
| 9494105c7e | 06ba6b81226a | 0/0 | 保留本地。该提交回退校验，但冻结 N 的 application/update/update_service.go 与基线及当前 S/update_service.go 均要求 checksums.txt 和签名。基线至复核点此文件无差异，无需重放中间回退。未执行升级。 |
| fa392150a3 | e398fcd48942 | 16/18 | 部分。U 中 ChatBridgeTerminalEvent 的终止原因回写已验证。ContentModerationRepositoryCountFlaggedByUserSince 有 ExcludesHashBlock 和 ExcludesLogOnlyModes 两项通过，未确认合并排除图像安全记录及 Gemini Studio 并行签名批次的等价断言。 |
| e73e93c4c9 | 9a363b698fad | 9/11 | 部分。fcb3c47e11 新增 S/history_final_regression_test.go，覆盖重复与转义的安全错误、过期额度回退、Vertex 的 propertyNames 与 anyOf。focus-348.log 中 TestVertexToolSchemaRetainsPropertyNamesAndExistingAnyOf 通过。U 有 ResponsesWSBridgeHistoryConcurrentProcessBudget，但跨连接预算和截断历史拒绝的两项原始回归仍需比对。 |
| 98814c1f36 | e519df8c1c1d | 8/9 | 部分。0934a36ecf 新增 transport/http/handler/admin/account_security.go。U 的委派端点与账号自定义中转等用例通过。S/openai_generated_image_proxy.go 的 mapGeneratedImageURL 先校验地址再生成并存储映射。未命中 TestOpenAIGeneratedImageRejectsPrivateURLBeforeMapping，仍需证明拒绝时无映射写入。 |
| df29b06fc1 | 105785f72a89 | 0/0 | 部分。S/gateway_scheduling.go 已检查 SessionLimitLeaseCache 能力，U 中 ChannelMonitorUserRanking 的范围、缓存、脱敏与管理员查询通过。focus-308.log 覆盖 SchedulerDecodeMemoConcurrentReaders。设置键数量和监控被动采样默认值尚需按本地设置结构对照。 |
| 2e9fd60612 | d6c156ca672c | 0/0 | 已补文档。只涉及两个 README。S/README.md 已写方舟取消、视频 token、Gemini 存储计价和模型目录。后续补齐 Command Code 与 Cline 官方余额入口，以及 frontend/src/features/admin-accounts/README.md 中刷新旧值、平台说明和编辑器开关归属。 |

两份 README 已补齐本地实际入口。integration-full-354.log 中 TestRedeemReductionPreservesRenewal 和 TestRedeemConcurrentReductionsBothApply 分别通过，均为 0.08s。

## 五项专项补验

- b1e93ec1c8。U 覆盖 20 个新增 Go 用例，integration-full-354.log 命中另两个。front-333.log 中 DateRangePicker、ModelTagInput.keyboard、announcementsStore、MonitorDetailDialog 各 4、11、3、3 项通过。逐项核实了取消编辑与跨午夜、输入法组合输入、会话重置后丢弃旧请求、监控切换后忽略晚到响应。UserEditDialog 4 项、UsersPage 16 项、RegisterViewCredentialStorage 1 项及用户 UsagePage 13 项同轮通过。此处指来源新增测试覆盖情况，不代表 93 个路径完全一致。
- df29b06fc1。本地 channel_monitor_user_ranking.go 检查类型断言结果，gateway_scheduling.go 在检测到租约能力后才启用。schedulerDecodeMemo.stats 仅定义于仓储单测，设置键数量按本站 Golden 测试维护，未硬套 N 的 254。U 中 TestPassiveCheckReadsMinimumSamplePolicy、TestSessionSlotLeaseSelectionPreservesExclusionsAndConcurrency、TestBuildSystemSettingsUpdatesGolden、TestSchedulerDecodeMemoCapacityBound 均通过。
- fa392150a3。基线已有 risk_control_log_only 排除规则，本轮显式排除历史 image_safety 记录，并保留 hash_block、仅记录和 cyber_policy 规则。Gemini 并行回放存在双来源冲突，W 和基线要求全无签名时逐个补齐，N 只补第一个。保留 W 对全无签名批次的行为；批次内已有任意供应商签名时保留整批原始内容，覆盖签名出现在后续项的情形。front-333.log 中 PendingOAuthCreateAccountForm 9 项含关闭公开注册验证后仍发送邮箱验证码，UsageStatsCards 4 项覆盖键盘焦点。
- e73e93c4c9。新增连接间总预算及截断回归。保留本地 ResponsesWSBridgeHistory 的 64 MiB 单连接和 512 MiB 进程限制。本地带预算的回放流截断时清空全部历史及工具项，N 仍可单独保留工具项。按本地完整性要求验证，未放宽重放边界。
- 98814c1f36。基线中公开图片映射校验仍可继承管理员上游私网设置。改用 ValidatePublicHTTPURL，保留下载与访问映射时的 WithHTTPUpstreamPublicDestination 检查。测试校验无论通用开关取值如何，均不存入私网图片地址和路由。

主代理合并执行的 focus-360.log 已记录上述五项新增回归全部通过。service 8.754s，repository 0.153s，同轮包含其他包，共 280 个顶层 PASS。下列命令可在 backend 单独复验对应子集。

```sh
go test -tags=unit -p 1 -count=1 -v ./internal/application/service ./internal/infrastructure/repository -run 'OpenAIGeneratedImage|GeminiStudioChatHistory|GeminiChatThoughtSignatures|OpenAIWSBridgeHistoryBudget|OpenAIWSBridgeReplayCollector|ResponsesWSBridgeHistory|ContentModerationRepositoryCountFlagged|SessionSlotLease|BuildSystemSettingsUpdatesGolden|ChannelMonitorRunCheckPassive|ChannelMonitorUserRanking|SchedulerDecodeMemo|OpenAIHTTPCompressionFramesAreIndependent|ChatGPTAppImages|OpenAIRequestCurrentCheck|IdentityEncodingRequestSnapshot'
```
