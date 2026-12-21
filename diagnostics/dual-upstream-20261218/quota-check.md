# 配额、重置和客户端配置复核

本地检查点 d91f347a11，N 冻结点 bf5be384a8。对下列七个来源逐项执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，原始输出 SHA-256 均匹配 RESOLUTIONS.json。表内只列前 12 位。复用不同检查点的日志，本次未运行 Docker、外部兑换或远程服务。

| 来源 | 摘要 | 结论与证据 |
| --- | --- | --- |
| 55a5827225 | bcc5cc8271ce | 95f8397f3f。wire.go 的 ProvideClaudeResetCreditService 注入账号、代理与用量缓存。focus-313.log 中 UsesAccountEgressThroughout、FinalizesAfterClientCancel、SuccessClearsLocalCooldownAndUsageCache、DoesNotClearOnUnconfirmedOrReplayedClaim 均通过。front-306.log 的 dynamicLocaleMapping 3 项通过。 |
| c78b6c3c1c | 00eb8c529e23 | admin.go 注册查询和兑换，服务端挑选下一笔授权。focus-313.log 的 TestClaudeReset 系列覆盖查询权限、不可用不提交、幂等重放、同组织并发只提交一次、结果未知与崩溃后的保护、响应脱敏。unit-proof-163.log 的 TestClaudeResetHandlerRedeemContract 通过。front-306.log 的 ClaudeResetCreditsCell 29 项通过。使用测试替身，未消费真实额度。 |
| 4e21017c0c | e0f758ca5970 | 2588698988。openai_quota_auto_reset_test.go 的 TestAdminUpdateAccountAutoResetLegacyNullExtra 覆盖 Extra 为空的历史 OAuth 账号。通用 UpdateAccountExtra 过滤托管字段，显式 UpdateAccount 可启用重置。legacy-76.log 返回 service 0.028s，unit-proof-163.log 同名测试 PASS。 |
| c8593160d2 | 48f46dba3931 | 9097f542fb。以冻结版默认注入为准，见 review267b.md。unit-proof-163.log 的 TestForwardAsChatCompletions_TopLevelAutoCache、TestForwardChatCompletionsViaNativeAnthropic_TopLevelAutoCache 及 AccountAndModelGuard 覆盖 Claude API Key、显式 TTL、null 和 false 禁用、非 Claude、OAuth 与 setup-token。另有 NormalizeCacheControlTTLOrder、CountsTopLevelBreakpoint 和 AnthropicRequest_TopLevelCacheControlJSON 均通过。 |
| 104abfa06e | f8b4f31b521b | d7c9064824。admin_user.go 和 auth_service.go 读取默认配额。unit-proof-163.log 三项 CreateUser 覆盖默认关闭、开启后快照、跳过管理员，另有 AccountUsageSevenDayWindowStats、三项 GrokMediaEligibilityHandler、OllamaCloudUsageGroupSharesAcrossPlatformsURLVariantsAndDynamicSiblings、OllamaCloudUsageCNPlatformIndexesMigration 以及三个 ProxyUpdate 原子失效测试。front-306.log 中 SettingsPage 注册额度标记读写、EditAccountModal.grokMediaEligibility 4 项、UsageProgressBar 18 项、usageWindowCost 2 项通过。保留本地表单和迁移编号。 |
| 84a4daf0bc | 1b36f1b8ca6a | 61dc2d3297、c97271b27a 见 review271.md。GetClientIP 已设置 private, no-store。buildKeyExpirationPayload 对未改日期不发字段。KeysPage 对旧创建接口补写并发限制，补写未保存时重开编辑器并保留用户值。front-306.log 的 KeysPage 30 项、UseKeyDialog 20 项、clientTemplatesResolver 4 项、keysDatasource 6 项、keysModularization 4 项通过。本轮已补齐旧节点和路由组合回归。下方为复验。 |
| 6b18a05b38 | b3098c8e92bc | 部分。README 第 81 行附近的 TestAutoResetCursorAndLegacyFlags、迁移 400 及 mixed-4.log 验证扫描和混合版本。unit-proof-163.log 的 AssessesIndependentWindows、ConcurrentInstancesConsumeOnce、TimeoutRetryReusesRequestBody、CancelsRedeemWhenTriggerWindowDisabledMidFlight、TestOpenAICapacityShedModelRule_NextSelection 均通过。model_rate_limit.go 兼查映射键和 canonicalOpenAIAccountSchedulingModel。未找到来源 TestOpenAICooldownMatchesForwardedModel 的 OAuth 归一化、历史键、API Key 透传及映射四种场景同时校验剩余时间和诊断的等价测试。跨域提交仍需复核。 |

focus-313.log 使用 `go test -p 1 -tags=unit -count=1 -v ./internal/application/service -run 'Rollover|SessionWindow|WeeklyUsage|PassiveUsage|Fable|ClaudeReset|QuotaSnapshot|AccountUsage'`，service 0.938s。unit-proof-163.log 来自 7390b662fd 的 `go test -tags=unit -p 2 -count=1 -v ./...`。front-306.log 来自 afaa22d1da 的 `pnpm --dir frontend exec vitest run --maxWorkers=3`，644 个文件 4496 项通过。上述历史命令不替代最终全量验证。

## 84a4daf0bc 客户端回归

- KeysPage 模拟旧节点创建后未保存并发上限，分别检查更新成功、更新被拒和更新返回成功但忽略字段。后两种情形保留目标值，关闭连接说明，重试更新同一个密钥。
- UseKeyDialog 覆盖 9 个分组的 Messages 和 Responses 配置、模型目录范围及 OpenAI 分组的 Messages 授权变化。keys-quota-2.log 首次失败 1 项，禁用后仍显示已选的 Claude 指令。修复后重置为默认标签，多模态分组也不再提供额外的通用文本 GUI、IDE 和 SDK 示例。Gemini 保留本地 Codex 入口，现有 GeminiForwardAsResponses_PreviousResponseID_NonStreamingAndStreaming 在 unit-proof-163.log 通过。
- 在 frontend 执行 `vitest run src/features/keys/__tests__/KeysPage.spec.ts src/features/keys/__tests__/UseKeyDialog.spec.ts --maxWorkers=2`，keys-quota-3.log 为 2 文件 63 项通过。再执行 `eslint src/features/keys/__tests__/KeysPage.spec.ts src/features/keys/__tests__/UseKeyDialog.spec.ts src/features/keys/presentation/widgets/UseKeyDialog.vue` 退出 0，`vitest run src/features/keys --maxWorkers=2` 在 keys-quota-4.log 中为 18 文件 163 项通过。未连接真实旧节点。

## 补充验收

6b18a05b38 的四种冷却匹配与诊断已补入 72dd3ffe95，focus-324.log 的 TestOpenAICooldownMatchesForwardedModel 通过。保留对跨域其余项的核对。
