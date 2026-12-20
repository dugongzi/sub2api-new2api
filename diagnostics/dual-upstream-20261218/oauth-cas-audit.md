# OpenAI OAuth 成功刷新条件写入

核对 N `659fa9e05b` 及冻结 `bf5be384a8` 的 upstream/refresh/oauth_refresh_api.go、tokenrefresh/token_refresh_service.go 和 account_repo_credentials.go。本地独立验证基线 `c86f9c2e17`。仅记录本次变更与本地测试，不代表该上游提交的其他功能全部验收。

## 条件写入边界

- 原有 Grok 使用 UpdateGrokOAuthCredentialsIfUnchanged。OpenAI 原先经 persistAccountCredentials 直接替换凭据。现在统一 RefreshIfNeeded、强制 RefreshNow 及后台旧直刷共用 OpenAI 条件写入，成功获得非空 access_token 和 refresh_token 的普通 OpenAI OAuth 轮换才进入。PAT、缺少完整轮换结果和其他平台保留原有策略。影子账号在刷新前跳过。
- 每次按调用前的完整 JSON 凭据、账号 ID、平台、OAuth 类型、未删除状态和可空代理匹配。OpenAI 还要求 parent_account_id IS NULL。凭据更新与 scheduler_outbox 写入在同一 SQL 语句中完成，命中后才同步调度快照。Grok 仍按自身平台匹配。
- 落库后重读持久化账号。若未命中且访问令牌、刷新令牌、版本、平台、类型或归属已变，保留最新状态，不重新调用提供商。仅代理或非令牌配置变化时，在最新快照上合并此次刷新差异，最多三次。写入或重读不确定时终止该提供商周期，避免再次消费旧令牌。
- 上游成功轮换后允许限时 10 秒脱离请求取消保存。分布式锁为保存、调度同步、缓存失效、释放及安全余量保留时间，过短时不消耗刷新令牌。401 恢复先清理被拒凭据，持久化后再次失效访问令牌缓存。
- 测试替身 refreshAPIAccountRepo、tokenRefreshAccountRepo 和 tokenRefreshCandidateRepo 已支持条件写入。新增 oauth_refresh_rotation_test.go 和 account_repo_credentials_refresh_test.go。覆盖并发重授权、凭据版本变化、代理与配置合并、重复冲突、强制刷新、父请求取消、影子、后台直接调用、SQL 未命中及 outbox 错误。

## 本地证据

独立 Docker Go 1.27.5 容器内解包基线 backend，仅覆盖本批 8 个文件。首轮 oauth-cas-1.log 中 TestTokenRefreshService_ProcessRefreshUsesOAuthRefreshCandidates 失败，原因是旧候选仓储替身未实现条件更新和重读，已补齐。

```sh
go test -tags=unit ./internal/application/service ./internal/infrastructure/repository -run 'Refresh|OAuth|TokenExpired|Unauthorized|WorkspaceRouting|CredentialShadow|PersistAccountCredentials|OpenAIAuthRecovery' -v -count=1
```

oauth-cas-2.log 退出 0，864 个顶层 PASS，另有 TestOpenAIOAuthAlignmentLiveSuppliedAccount 和 TestOpenAIOAuthGatewayRateLimitCacheAgainstRedis 两个顶层 SKIP，service 21.339s、repository 0.181s。`git diff --check` 限本批跟踪文件退出 0，Docker `make check-docs` 输出 Documentation checks passed.

本轮仓储测试使用 recordingSQLExecutor，未连接生产数据库或真实 OAuth 服务。隔离 PostgreSQL 验证见 cas-pg-162.log，成功写入并发布调度状态 0.02s，并发重授权跳过写入 0.01s，均 PASS。CRS 导入后刷新在 crs_sync_service.go:700、731 有独立 persistAccountCredentials 调用，未在此批修改。本地提交 7390b662fd、3a35469ae2。
