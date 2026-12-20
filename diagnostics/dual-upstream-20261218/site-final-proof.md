# 冻结 N 站点迁移复核

冻结 N `bf5be384a8fe050be86a554b4c9f37468a96f8cc`，本地只读快照 `da4d682290`。逐条取 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 的原始输出计算 SHA-256，与 RESOLUTIONS.json 九个摘要全部匹配。四个合并提交与对应第二父树无差异。表内摘要列为前 12 位。

**九条冻结来源均有对应实现与定向验收，可闭合。** 609f11528b 与包含它的 a52ac36bb2 追加了 PostgreSQL 选组认领专项。

| N SHA | 净摘要 | 对照与验收 |
| --- | --- | --- |
| `a77a11edbc5fe73fe506878f433e4acb0ff3a65a` | `d378753fd097` | PR 224，净差异覆盖 ff1613cd29 与 218d3a5432 的资源释放及游标错误处理。CLI 入口、导入导出、断点续传与冲突报告在本地保留，迁移模块集成通过。 |
| `46a48c9da254c4208925563717069dc78598a732` | `6e6269e52912` | PR 225，包含 782843e7bf 及 d3c1e7ce61 文案枚举。冻结控制台页面与本地无差异，前端恢复、确认、明文输入清理、HTTP 显式选择以及不安全来源禁用均通过。 |
| `a52ac36bb296ab75fbab43d5b240648695359b53` | `3d6423d554b4` | PR 226，净差异等于 8018474f54 加 609f11528b。普通用户、角色排除、额度及可认领记录验证通过。选组认领与并发复用在追加专项中通过。 |
| `da993d9abd5fdf1c13c66886acb4a906f8a4220b` | `3fffedc4f60b` | PR 228，第一父净补丁哈希与 758fd8aa89 相同。明确选择 HTTP 对端的前后端校验及原有协议功能测试通过。管理控制台仍需管理员会话和安全来源。 |
| `ff1613cd29a9f413f38d9826a53d11a6223a70cf` | `bfb3091bdaf0` | 迁移主流程。TestMigrationTransportHandshakeAndReportPages、TestMigrationTransportSnapshotSingleConnection、TestMergeForwardReferencesAndSourceConflictCSV、页面分块重试和越界文件保护通过。 |
| `782843e7bf57635d08a3cd534489142690631819` | `80dbed238f8a` | 面板任务与报告。TestPanelReportOwnerAndAttempt、TestPanelPeerTrust、TestMigrationConsoleRequiresHumanAdministratorOverTLS、SiteMigrationPage.spec.ts 通过。 |
| `8018474f54a61be7f2460d3fb54add74274cb619` | `252d9f3b35b5` | 普通用户密钥与额度。TestOrdinaryUserKeysQuotaAndAdminBoundary、TestCloneSourceAndDestinationExcludePrivilegedPrincipals、TestOldCloneWriterRejectedByDatabase、TestUserKeyGrantIsExplicit、TestLegacyPeerCannotStartAdminBearingClone 通过。 |
| `609f11528bfa81280be6d0cafef81de971880f24` | `6f5b01b2a807` | Media Studio 托管密钥。沿用冻结源码实际测试范围，PostgreSQL 验证仅合格记录进入重新绑定表。服务选组时先找已绑定项，再尝试认领并使认证缓存失效，最后才创建新密钥。两个服务实例并发选择同组复用原密钥，第二组认领另一条记录。 |
| `758fd8aa89881baa029aa19ac61a12f7f00c3264` | `3fffedc4f60b` | 显式 HTTP 对端。TestPanelHTTPRequiresExplicitOptIn、TestPinnedHTTPRPC、TestSiteMigrationOnlyExplicitCredentialAndTLS 及前端显式开关用例通过，控制台的 TLS 约束未放宽。 |

## 既有证据与本地差异

- 本地 `0d0a13f148` 集成站点迁移，`41a780bbd2` 记录兼容边界，`f5048739ef` 整理迁移记录处理。冻结 N 的 260–264 五个站点迁移 SQL 在本地为 391–395，Git 对照仅文件名变化。既有 README.md 第 26、37 行与 site-integration-2.log 记录旧库升级、重复初始化及两个包 5.275s、0.011s。此轮另以当前基线重跑，未将旧日志视为本次逐例证明。
- 本地保留 application/service 的类型和适配层。cmd/server/main.go 与 migrate.go 提供 CLI。cmd/server/wire_gen.go 中装配仓储和控制台，server/router.go 与 routes/admin.go 注册迁移和 /migration-console/jobs、resume、report。api_key_migration_studio.go 的仓储使用同一用户、目标组、未删除、未过期、额度可用及待重新绑定条件。应用层 media_studio.go 在新建前调用 ClaimMigratedMediaStudioKey。
- 仅核对版本、接口、数据范围与现成测试，不涉及密码分析、真实站点、实际凭据或生产数据。未运行跨主机推拉、进程级断网恢复、生产证书或部署环境测试。没有对安全强度作推论。

## 本次实跑

在仓库根目录 PowerShell 创建临时内部网络与无宿主机映射的 PostgreSQL 18，使用只读挂载与 git archive。测试完成后已清理临时环境。

```powershell
docker network create --internal siteproof-proof-da4d68
if ($LASTEXITCODE -ne 0) {exit 1}
docker run -d --rm --name siteproof-proof-pg-da4d68 --network siteproof-proof-da4d68 --network-alias pg -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=siteproof postgres:18-alpine
docker run --rm --network siteproof-proof-da4d68 -e SITE_MIGRATION_TEST_BOOTSTRAP=1 -e SITE_MIGRATION_TEST_DSN=postgres://postgres@pg:5432/siteproof?sslmode=disable -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'git -c safe.directory=/repo -C /repo archive da4d682290 backend | tar -x && cd /tmp/backend && go test -p 2 -tags=integration ./internal/modules/sitemigration ./internal/shared/migrationhttp -count=1 -timeout 10m -v && go test -p 1 -tags=unit ./internal/transport/http/handler/admin -run ''SiteMigration|MigrationConsole|LegacyPeer'' -count=1 -v'
docker stop siteproof-proof-pg-da4d68
docker network rm siteproof-proof-da4d68
```

Go 退出 0。模块 19 项、共享传输包 1 项、管理处理器 3 项，无顶层跳过。

```text
--- PASS: TestPanelReportOwnerAndAttempt (0.03s)
--- PASS: TestSnapshotProjectionPostgres (0.20s)
--- PASS: TestMergeForwardReferencesAndSourceConflictCSV (0.17s)
--- PASS: TestOrdinaryUserKeysQuotaAndAdminBoundary (0.20s)
--- PASS: TestCloneSourceAndDestinationExcludePrivilegedPrincipals (0.49s)
--- PASS: TestOldCloneWriterRejectedByDatabase (0.01s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/modules/sitemigration 5.571s
--- PASS: TestPinnedHTTPRPC (0.00s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/shared/migrationhttp 0.007s
--- PASS: TestMigrationConsoleRequiresHumanAdministratorOverTLS (0.00s)
--- PASS: TestLegacyPeerCannotStartAdminBearingClone (0.00s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin 0.035s
```

在 frontend 执行：

```powershell
.\node_modules\.bin\vitest.cmd run src/features/admin-backup/presentation/pages/__tests__/SiteMigrationPage.spec.ts src/features/admin-settings/__tests__/adminApiKeyVoucherPermission.spec.ts --maxWorkers=2
```

```text
Test Files  2 passed (2)
     Tests  7 passed (7)
  Duration  2.19s
```

其中 5 项为站点迁移控制台测试。另 2 项是相邻管理密钥面板用例，不计作迁移专测。本轮新增一份集成测试并更新本记录，未提交。

## 追加验证：选组认领与并发复用

新增 `backend/internal/infrastructure/repository/api_key_migration_studio_integration_test.go`。以 `da4d682290` 加该测试，建立独立的 PostgreSQL 18 和 Redis 8 测试环境。直接构造导入后的候选记录，使用真实 MediaStudioService.EnsureAPIKey、APIKeyService、用户与分组仓储。原有 TestOrdinaryUserKeysQuotaAndAdminBoundary 验证前半段导入和暂存。本次验证后半段选组认领，二者使用独立测试夹具。

- 未授权私有组拒绝。外用户、无迁移标记、过期和额度耗尽的密钥均不参与认领。
- 两个独立服务实例并发选择同一组得到同一原始密钥 ID，账号组、激活状态及已用额度均保留预期值。
- 选择第二组认领第二条，再选第一组仍复用第一条。数据库仍有 6 条密钥，仅 2 条已激活并写入正确 group_bindings，剩余 3 个不合格候选标记未删除。

```powershell
docker network create --internal studio-proof-da4d68
if ($LASTEXITCODE -ne 0) {exit 1}
docker run -d --rm --name studio-proof-pg-da4d68 --network studio-proof-da4d68 --network-alias pg -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=studio postgres:18-alpine
docker run -d --rm --name studio-proof-redis-da4d68 --network studio-proof-da4d68 --network-alias redis redis:8-alpine
docker run --rm --network studio-proof-da4d68 -e SUB2API_TEST_EXTERNAL_POSTGRES_DSN=postgres://postgres@pg:5432/studio?sslmode=disable -e SUB2API_TEST_EXTERNAL_REDIS_ADDR=redis:6379 -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'git -c safe.directory=/repo -C /repo archive da4d682290 backend | tar -x && cp /repo/backend/internal/infrastructure/repository/api_key_migration_studio_integration_test.go /tmp/backend/internal/infrastructure/repository/ && cd /tmp/backend && gofmt -l internal/infrastructure/repository/api_key_migration_studio_integration_test.go && go test -p 1 -tags=integration ./internal/infrastructure/repository -run ^TestMigratedMediaStudioKeyGroupSelection -count=1 -v'
docker stop studio-proof-pg-da4d68 studio-proof-redis-da4d68
docker network rm studio-proof-da4d68
```

gofmt -l 无输出。测试退出 0。

```text
--- PASS: TestMigratedMediaStudioKeyGroupSelection (0.45s)
PASS
ok github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 11.837s
```
