# Ultra Fast 档位与 GPT-6.2 复核

N 冻结点 bf5be384a8。逐条执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，五条原始字节 SHA-256 均与 RESOLUTIONS.json 一致。下表仅显示前 12 位。

| 来源 | SHA-256 | 对照结果 |
| --- | --- | --- |
| 330198321f | 2387161a34ad | 本地 Ent 字段与迁移 294 默认关闭。group_handler.go 在创建和更新时传递配置，管理 DTO 返回字段，分组复制和 API Key 鉴权快照保留档位。unit-proof-163.log 的 TestGroupFromServiceAdminMapsEntPricingFields、TestDuplicateGroupCopiesGroupMediaPricingAndUltrafast、TestAPIKeyService_RoundTripsGroupMediaPricingAndUltrafastInAuthSnapshot、TestForwardGroupForcedUltrafastSendsUltrafastUpstream、HTTP 和 WS 的 TestApplyOpenAIFastPolicyToBodyForcesGroupUltrafast 与 TestApplyOpenAIFastPolicyToWSResponseCreateForcesGroupUltrafast 均通过。两档互斥的旧规则已被下一条取代。 |
| ad9eeedebb | c6dccc1b7336 | openai_group_forced_service_tier.go 在兼容分组与 OpenAI 账号上优先采用受支持的 Ultra Fast，否则保留 Fast 回退。GPT-6.2 OAuth 还需套餐或上游元数据授予能力。tier-226.log 的 TestGPT62SubscriptionUltrafastInManifestAndForcedRequests、TestOpenAIUltrafastGateMatchesBilling 通过。front-317.log 中 GroupsPage.openaiForcedTier 7 项和 groupsOpenAIFast 4 项通过，包括双开、单开及重置。 |
| 6107cf1748 | 7eedc69a47f1 | 本地支持 Sol、Astra 的目录、套餐及别名。unit-proof-163.log 的 TestGPT62DefaultModels、TestCodexKnownModelFallbackGPT62Metadata、TestNormalizeKnownOpenAICodexModel_GPT62Models、TestMappedGPT62RejectsUnsupportedEffort、TestMappedGPT62AllowedEffort、TestD5MessagesMappedEffort 通过。账号及请求计费时间的 TestAccountStatsCostUsesBillingInstant、TestCalculateTokenCostForRequestWithoutResolverUsesPricingAt 也通过。该来源拒绝不支持的推理强度，和另一条来源的转换行为有差异。 |
| 1bde1e0013 | 2a4bc9dcbe8f | TestGPT62FrozenPricingSourcesAndContextBoundary 在 unit-proof-163.log 通过，涵盖价格来源、272000 与 272001 的长上下文边界。无解析器时以 2027-03-01 08:00 UTC 为倍率从 3 到 6 的切换点。front-317.log 的 useModelWhitelist 24 项通过。**策略仍有差异**。冻结 N 的 application/gateway/gpt62_models_test.go 要求 Chat、Responses 形状的 Chat 及 Messages 在不支持 none、minimal 或禁用思考时转换到 low。本站 shared/openai/gpt62.go、upstream_sync_20261027_test.go 要求拒绝，部分场景确认返回 400 且不发出请求。未变更该策略，不能宣称两者行为一致。 |
| b36cb244f3 | 46bf55944e61 | 见 ui-check-3.md 的渠道定价和双计费路径证据。unit-proof-163.log 另有 TestPricingRequestAndResponse_UltrafastMultiplier 通过。此次补齐下列数据库用例，执行结果待独立集成验收。 |

unit-proof-163.log 来源为 7390b662fd 的 `go test -tags=unit -p 2 -count=1 -v ./...`。front-317.log 来源为 9c8649745b 的前端 644 文件、4498 项通过。历史测试仅说明对应行为。

## 后端集成专项

在隔离测试库中从 backend 运行以下命令。

```sh
go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository -run 'TestChannelUltrafastPricing(MigrationPreservesExistingCards|CreateUpdateReplace)$'
```

- TestChannelUltrafastPricingMigrationPreservesExistingCards 使用事务内同名临时表模拟升级前价卡。直接执行嵌入的 296 迁移两次，验证 Fast 2.5 保留、新字段为 NULL。写入 1.25 后再次执行，验证配置不丢失。临时表避免给共享正式表加排他 DDL 锁。
- TestChannelUltrafastPricingCreateUpdateReplace 通过真实渠道仓库在迁移完成的表中依次创建、修改、清空、替换，分别以列表和批量读取验证。对 0 和负值要求事务失败后保留旧卡。测试以唯一渠道名隔离，结束后清理自身渠道。

2351b94daa。integration-full-335.log 的测试名大小写错误，未运行用例。修正为 go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository -run ChannelUltrafastPricing 后，integration-full-337.log 明确记录迁移 0.01s、创建更新替换 0.05s，repository 5.393s，退出 0。
