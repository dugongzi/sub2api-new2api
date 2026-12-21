# 模型广场、平台路由、搜索与媒体复核

以冻结 N bf5be384a8 为终态核对。每项 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始输出 SHA-256 与台账一致，以下列摘要前 12 位。生产服务保留本站 application/service、现有账号详情查询和人民币价格处理。未调用真实供应商。

| N 来源 | 摘要 | 本地落点与证据 |
| --- | --- | --- |
| 8475aa79a2 | 1f3148b8096f | 63c4f8acb4。Command Code 读取组织钱包，Cline 微积分换算并拒绝无效值，自定义中转不请求官方余额。TestCommandCodeBalanceUsesOrganizationWallet、TestClineBalanceConvertsMicroCredits 与 TestModelRoutedBalanceSkipsCustomRelays。创建及编辑都有供应商设置面板。 |
| 23ef41e467 | 663ae25b0e7e | 63c4f8acb4、9c8ad93bca。Command Code 按模型分流，固定协议和账号规则优先。Cline 走 Chat，OpenCode Go 原有路径保留。补缺的离线候选、复合组和广场目录。TestCommandCodeRoutesByModel、TestCommandCodeAccountRulesOverrideBuiltin、TestClineAlwaysChatCompletions、TestOpenCodeGoRoutingUnchanged、TestPlatformListPredicates、TestCompositeGroupSchedulerHasAllCanonicalPlatformBuckets 和本轮两个 ModelRoutedProviderCatalog/Defaults 用例。 |
| 22b8472150 | db2c19a2cfa0 | 63c4f8acb4。平台常量、账号向导、渠道表单、平台额度和密钥分组支持 Command Code 与 Cline。本站额外保留 Ollama Cloud，额度为 15 个平台乘三个窗口。modelRoutedProvider 测试验证候选目录与显示样式，UserPlatformQuotaModal 与 channelFormCodec 通过。 |
| cfdf330e7f | 3ce5d00c6206 | cb6bbff6e5。TestGrokSearchCountFromDecodedResponseKeepsUsageDetails 验证解码、重编码后服务端搜索计数 0 和 3 仍优先于 output item。 |
| a969137245 | 0a7b9f5ff779 | fa46c42007。DefaultCNModelIDs 供分组和网关共用，覆盖 Kimi K3.1、K2.7、GLM 5.3 FlashX、DeepSeek 视觉实验版与 MiniMax M3.1 Flash。TestCNModelCatalogCandidates、TestGatewayCNModelCatalog 和前端白名单通过，定价见 cn-final-proof.md。 |
| c8f4264f8f | f3dadfb59af1 | f2ce937156。TestGrokMediaUpstreamErrorFields 对平铺、嵌套、未知类型、内容拒绝、敏感参数遮蔽逐项断言。TestGrokMediaErrorRewritesKeepPriority 和 TestGrokMediaRetryableErrorKeepsOriginalBody 验证自定义改写优先级和可重试响应保持原始信息。 |
| 03a489e43e | 6db521e5c8cf | f2ce937156。TestSharedUpstreamErrorExtractorsIgnoreXAIFlatShape、TestGrokTopLevelCodeDoesNotChangeGeneric400Classification 证明 xAI 平铺错误规则限定在 Grok 路径。 |
| 1280006a1f | a349f418bfbd | f2ce937156。TestGatewayUpstreamErrorAfterKeepalive、TestGatewayForwardErrorAfterKeepalive 验证队列保活已提交响应之后使用 SSE 错误。 |
| bf292550a6 | c447cd3b731f | 8398994636。补 Exa 注册、配置校验、管理页选择项、DTO 和导航关键词。模拟 HTTP 检查端点、请求格式、默认条数、结果摘录和 401。设置页验证读取、呈现并保存 Exa 类型及额度。 |
| 2c587f78b0 | eb379f598a4b | eb36462e24、04886a6ce7。8 种用量夹具覆盖 Messages、Chat 和 Responses 的流式及非流式共 48 个子用例，另验 8 个 SSE body。官方统计缺失时回退 item，明确报告 0 时不按 item 收费。测试仅检查转发所得 SearchCount，未产生真实账单。 |
| 92fd567a47 | 6b06c531f511 | 04886a6ce7。TestGrokMediaEditsForwardFiveSources 验证 JSON 和 multipart 的五个来源。冻结 N 的 upstream/grok/grok_media_request_adapter.go 与本站均不含中间提交中的五张硬上限和 GrokMediaInputValidationError，未恢复已撤销的本地六张拒绝分支。上游错误按前述 Grok 错误约定处理。 |
| 8beecca992 | 071e224d4858 | 8185446137。TestClaude52FastTierBilling、TestAnthropicFastModeGating 和 TestParseGatewayRequestAnthropicSpeed 覆盖 Fable/Mythos 5.2 快速计费、排除 Bedrock 和非 Anthropic 请求。TestKimiK31BundledPricing 与 TestKimiK31RemotePricingOverridesBundledDefaults 验证内置价和远程替代。OpenAI 强制 ultrafast 的 JSON 和 WS 测试均通过。 |
| c3027a8e22 | 77c02ad595b1 | 362bf7f157。OpenAI 渠道目录单独生成，ModelWhitelistSelector 与 useModelWhitelist 的 17、24 项用例通过，覆盖自定义选择与默认列表。 |
| 6791aba82e | 7d6224b03710 | 362bf7f157、9c8ad93bca。列表和画布复用 useAccountDetail，详情请求去重，只有最后一次选择可打开弹窗。广场按组获取可调度账号，过滤共享渠道的模型，匹配组白名单、渠道别名及 OAuth 同步目录，更新与删除分组时清理广场快照。详情见 AccountsPage.lite 19 项及 3 项冻结原始广场回归。仓储保留本站 account_repo_list.go 的过滤与排序实现，未照搬中间目录拆分。 |
| 4ce3ba6a6e | 6dcc7787c289 | 账号向导和系统引导见 review229b.md。bd58f19d26 补渠道向导，保留 Ollama Cloud 顺序。channels-2.log 中 16 文件 147 项通过，覆盖迟到模型结果隔离和分组请求失败保留草稿。 |

## 复验

- 5220a37de0 归档叠加本批 10 个 Go 文件，即 9c8ad93bca 中的广场与目录差异。在 backend 目录执行以下命令，provider-plaza-1.log 退出 0，91 个顶层 PASS。service 0.370s，handler 0.098s，websearch 0.007s。gofmt -l 无输出。三个冻结广场回归分别为 TestListPlazaGroups_SharedChannelIsolatesModelsByGroupAccountSupport、TestListPlazaGroups_OAuthSyncedSnapshotFiltersUnsupportedChannelModels、TestListPlazaGroups_RespectsGroupAllowlistAndChannelAliasMapping。

```sh
GOMAXPROCS=2 GOMEMLIMIT=3500MiB go test -tags=unit -p 1 -count=1 -v ./internal/application/service ./internal/transport/http/handler ./internal/shared/websearch -run 'Plaza|ModelRouted|Cline|CommandCode|CNModelCatalog|CompositeModels|GrokSearch|GrokMediaEdits|ExaProvider|AcceptsExa'
```

- focus-288.log 中 Exa 五项、配置校验及相邻用例共 95 个顶层 PASS。focus-291.log 中 6 个顶层 PASS，service 0.326s。历史身份、错误、计价测试另核 7390b662fd 的 unit-proof-163.log，命令为 `go test -tags=unit -p 2 -count=1 -v ./...`。用例集合有交集。
- frontend 目录使用现有依赖运行下列六个文件，provider-ui-2.log 返回 93 passed，12.06s。ESLint 检查 Exa 涉及的四个前端文件、vue-tsc --noEmit 均退出 0，见 provider-ui-lint.log 和 provider-ui-type.log。Vitest 有 localStorage 环境提示。8d57c1dcf6 的 full-front-255.log 另有 AccountsPage.lite 19 项、modelRoutedProvider 2 项、CNProviderUsageCell 24 项通过。该版本到广场修复前，admin-accounts 源码无差异。

```sh
./node_modules/.bin/vitest run --maxWorkers=2 src/features/admin-settings/__tests__/SettingsNavigationAndLazyLoad.spec.ts src/features/admin-settings/__tests__/adminSettingsQueryActions.spec.ts src/features/admin-accounts/presentation/composables/__tests__/useModelWhitelist.spec.ts src/features/admin-accounts/__tests__/ModelWhitelistSelector.spec.ts src/features/admin-channels/__tests__/channelFormCodec.spec.ts src/features/admin-users/__tests__/UserPlatformQuotaModal.spec.ts
```
