# OAuth 刷新与大请求内存复核

基线 a9d8f077b5，冻结 N bf5be384a8。重新执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，原始字节 SHA-256 均与 RESOLUTIONS.json 匹配。所有上游交互均使用测试替身。

## fb52c6e136 刷新超时和并发更新

摘要前缀 f88b38190d6c。oauth_refresh_api.go 在刷新成功后使用独立限时上下文，按凭据和代理状态判断原始账号能否更新。token_refresh_service.go 的统一刷新与直接刷新均沿用同一逻辑。本轮补上超时与跳过结果同时出现时的短路判断，避免重授权覆盖、锁竞争或已刷新被重新判为普通超时。测试仓库记录持久化上下文、截止时间和条件更新次数。

- unit-proof-163.log 中 UpdateOpenAIOAuthCredentialsIfUnchanged 三项通过，包含条件不匹配和 outbox 失败。已有 RefreshIfNeeded 的锁租期、迟到成功、归属变化、并发重授权和持久化失败检查。
- openai_refresh_boundaries_test.go 通过模拟客户端令补充信息查询耗尽时限。统一和回退两条路径均验证刷新已成功但单次超时、持久化失败以及父上下文取消。另覆盖超时后管理员已经重授权的情形，要求跳过并且只调用一次上游。

## bcb22d4de8 请求内存所有权

摘要前缀 f6fd0870ea1c。Coordinator 已按借用方式调用 Enqueue。PromptService 在复制正文前检查模式、分组和可用端点，正式入队时仍重新校验。仅在允许异步处理时复制请求，并在交给其他处理器前完成。SplitRunes 以字节下标切分，TrimRunes 最多保留所需前缀，非法 UTF-8 沿用原替换规则。RedactPreview 保持完整输入的匹配顺序，仅在命中时替换。

Chat Completions 和 Messages 经 Responses 序列化后清除仅供请求使用的 Input。日志持有独立的 UserAgent 和 IPAddress 字段地址。请求视图已通过 strings.Clone 脱离正文，新增覆盖原字节被覆写的断言。

focus-342.log 中 securityaudit 9 项通过，0.779s。1 MiB 测试包含超范围分组不复制大正文、截取前缀与分块的总分配上限、脱敏顺序与固定随机语料对照。另验证旧引擎与处理器修改入参不影响已入队快照，以及 8 个并发请求全部入队。该内存断言不等同于生产内存压测。

focus-342.log 同一轮的 service 返回 0.951s，两包共 261 个顶层 PASS。TestRefreshIfNeeded_OpenAIEnrichmentTimeoutKeepsRotatedCredentials、TestTokenRefreshService_OpenAIRotationSurvivesAttemptDeadline、TestTokenRefreshService_OpenAIPersistenceFailureDoesNotRetryUpstream、TestTokenRefreshService_OpenAIParentCancellationStillPersists、TestOpenAIRequestView_FieldsDoNotAliasBody 均通过。后追加的重授权与超时交叉用例不计入这轮。

focus-344.log 另行复跑 163 个顶层 PASS，service 7.411s。TestTokenRefreshService_OpenAIReauthorizationAfterTimeoutDoesNotRetry 的 unified=false 与 unified=true 均通过，旧结果未覆盖重授权，也未再次触发刷新。
