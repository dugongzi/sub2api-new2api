# N 工作区及 OAuth 复核（2026-12-21）

冻结点 `bf5be384a8`。逐条执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，对原始输出计算 SHA-256，与 RESOLUTIONS.json 的 net_diff_sha256 比对，9/9 一致。以下 7 项可按各自范围验收。

| N | 本地 | 验收范围和证据 |
| --- | --- | --- |
| dcdc88b734 | ddc77a93d4 | 工作区停用按 OAuth 认证失败处理。unit-proof-163.log 包含 5/5 个新增顶层测试通过，workspace-3.log 两包通过（0.404s、0.178s）。 |
| 378cef090c | d09f9c2e5a | 持久开关及逐账号 Lenovo 归因。unit-proof-163.log 有 13 项同名通过，含独立安装。integration-full-257.log 的 repository 包通过（58.941s），包含 PostgreSQL CAS、重读、旧编辑冲突测试 TestLenovoAttributionPostgresCASRestartAndStaleEdits。该日志仅给包级结果。 |
| 8f60e86436 | f00b227e51 | 同一单测日志 TestAPIContracts 两个 settings GET 子例通过。full-front-255.log 中 SettingsPage.spec.ts 87 项通过，包含两开关保存、重读。 |
| ebd3d93c09 | 5483a1861b | 归因传输与模型证明状态分离。与上两条均有相同历史补丁，回归见上述单测的 TestOpenAILenovoAttributionIndependentPersistentInstallations 及 focus-296.log 的 TestOpenAIOAuthProofUsesPersistedGatewayAttestationSwitch。 |
| fe5e7fa404 | d29af59848 | Alpha Search 工具级 403 不处罚账号。unit-proof-163.log 2/2 同名通过，usage-alpha-2.log 0.598s。 |
| 501ba60b5a | 8ac204b963 | 独立撤销开关。workspace-501-it-1.log 的跨组及影子账号、并发变更保护、outbox 失败回滚三例通过（包 5.049s）。workspace-501-front-1.log 两文件 85 项通过，revocation-unit-1.log 服务及管理端通过（0.205s、0.052s）。 |
| a7be371d49 | 8ac204b963 | 清理条件静态修正已在 ratelimit_oauth_401_delete.go 合并，沿用上一行撤销回归。 |

## PR #293 补充验收

`6149a44761` 与 `659fa9e05b` 的业务改动相同，合并差异涉及 .github/workflows/cla.yml。两行共用下列证据，测试数只算一次。

- `e98073da44` 覆盖缓存主体、锁内重读、用量发布前复核、重试提示与脱敏。workspace-more-2.log 的 reset 失败已由 focus-296.log 中 TestOpenAIAuthenticatedErrorPreservesRetryAfter/reset 通过覆盖。
- `937c5e97f9` 覆盖分发前超时与工作区策略错误响应。focus-296.log 共 530 个顶层 PASS，logredact、service、admin 和 handler 依次为 0.003s、9.962s、0.061s 和 1.270s。
- `e07dcbdb6f` 限定成功且连接未断的 WS 续接。focus-298.log 共 381 个顶层 PASS，service 16.004s，handler 0.081s。TestOpenAIOAuthWSOnlyFinalResponseCanBind 覆盖流式及非流式的 completed、done、incomplete、cancelled、failed。TestOpenAIOAuthWSContinuationRejectsFailedAndDisconnectedTurns 覆盖失败与断连判定。仍需区分此判定与完整多轮父 ID 推断。

对以下历史日志的顶层 PASS 名称取并集，与冻结差异新增 Test 函数名相交，命中 26/42。不同名可能已由本地适配测试覆盖，未逐项确认等价前保留复核。历史日志跨多个提交，并非当前 HEAD 全量重跑。

focus-296.log, focus-298.log, auth-173.log, dispatch-181.log, issuer-177.log, ws-174.log, unit-proof-163.log, gateway-182.log, protocol-140.log, ws-next-2.log, drain-final-proof-4.log, routing-probe-4.log, ws-more-4.log

- TestForwardAsAnthropic_UpstreamRequestDrainsAfterDispatch
- TestForwardAsChatCompletions_UpstreamRequestDrainsAfterDispatch
- TestOpenAIAuthErrorCarriesOnlyKnownFields
- TestOpenAIAuthRetryAfterValidation
- TestOpenAIGatewayService_OAuthLegacy_UpstreamRequestDrainsAfterDispatch
- TestOpenAIGatewayService_OAuthPassthrough_UpstreamRequestDrainsAfterDispatch
- TestOpenAIOAuthDesktopRotationAcrossProviders
- TestOpenAIOAuthDesktopSettingsUpgrade
- TestOpenAIOAuthWSFailedTurnClearsInferredParent
- TestOpenAIOAuthWorkspaceIPPassthroughWebSocket
- TestOpenAIOAuthWorkspaceIPRequiresStructuredEvidence
- TestOpenAIOAuthWorkspaceIPStopsRecovery
- TestOpenAIOAuthWorkspaceIPStreamBoundary
- TestOpenAIRefreshRespectsRetryAfterWithoutDisablingAccount
- TestOpenAIRefreshWorkspaceDenialDoesNotTripProvider
- TestOpenAIWorkspaceIPDenialNeverDeletesOrDisablesCredentials

c1786b2978 对上列 16 项逐名补验。workspace-more-4.log 暴露流式边界、错误恢复与误删问题，随后修复。focus-309.log 的 go test -p 1 -tags=unit -count=1 -v ./internal/application/service -run 'OpenAIAuthErrorCarriesOnlyKnownFields|OpenAIAuthRetryAfterValidation|UpstreamRequestDrainsAfterDispatch|OpenAIOAuthWSFailedTurnClearsInferredParent|WorkspaceIP|RefreshWorkspaceDenial|RefreshRespectsRetryAfter' 顶层 16 项 PASS（含上述 14 项），0.456s。另两项由 workspace-more-it-1.log 的隔离 PostgreSQL 和 Redis 仓库集成测试通过，5.945s。工作区策略拒绝后不会换号、删除账号或判定共享发行方故障。前轮失败后清空推断历史，断连后执行必要收尾。沿用本地 CI，未启用上游 CLA 工作流。
