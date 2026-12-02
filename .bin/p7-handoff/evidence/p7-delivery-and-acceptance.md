# P7 八项交付及总验收复核（2026-12-02）

以下为 Grok 收尾前的阶段快照。当时本地 `sync/from-source-20261123` 和 `p7/int` 均为 `73b236dec7ba177feba1b48f33d54ea8ef2e77bd`。8 个阶段提交均进入目标分支。README 第 8 节总验收尚未通过。

| README 条款 | 核实结果 |
| --- | --- |
| 8.1 汇总表 | 未通过。看板第 21 行的前端阶段仍为 🟡。 |
| 8.2 功能族 | F1–F10 中九族完成、F2 冻结。F10 范围外八行均有处置记录。 |
| 8.3 后期移植及未合入 | 后期移植表零条，未合入为“无”。TypeSafe、Seedance、风控白名单三个功能工作树干净，分支相对目标的独有提交数均为 0。 |
| 8.4 前端映射 | 未通过。管理端有两条“部分完成”，另有三条关联条目留在用户侧映射表。两张表的未核对项均为零。 |
| 8.5 附录 D | 76 个唯一路径有逐文件结论，包括 43 个 REAL_GAP 和 33 个 PARTIAL。 |
| 8.6 技术债 | 十项均有处置记录或保留原因。端到端测试用真实后端和隔离数据库，上游使用本地 mock。 |
| 8.7 集成和验证 | 两分支已快进对齐。全量验证按相同源码树复用，最终文档检查已在 73b236dec 重跑通过。详细命令及仓储三项已知例外见任务 8。 |
| 8.8 完成日期及 hash | 总验收仍开放。看板记载 2026-12-02 和最终受验代码点 2e713c712。含证据的本地分支头为 73b236dec。尚无总验收通过日期。 |

以下沿用各次验收的命令和输出。各交付点已逐一执行 `git merge-base --is-ancestor <交付点> sync/from-source-20261123`，八次退出码均为 0。

## 任务 1/8　F1 统一计费主链与 F10 的八项缺口

**改动**　`9b11cffcc` 将 `backend/internal/application/service/billing_token_cost_request.go` 接到同目录 `gateway_usage_billing.go`、`openai_gateway_usage.go` 和 `billing_context_schedule.go`。`89b9b6c2f` 补无 resolver 时的时点价与倍率，`38fdd2a17` 补搜索费，`42c143f5d` 补成功缺 usage 告警。`b367b8a2c`、`d59402e6f`、`e681cfe40`、`e5ca03944` 等接通 Anthropic 分组策略、`none` 映射、模型精确/前缀/后缀匹配及管理端编辑。账号统计分时价校验复用了 `763ccda1e`。逐调用点、金额与回归提交见看板第 957–1007 行及第 2 节 F10 缺口表。

**验收**

| 验收提交 | 命令 | 实际结果 |
|---|---|---|
| `45e0c8a31` 初次集成 | `go build ./...`、`go vet -tags unit ./...`、`go vet -tags integration ./...`、`go test -tags unit -count=1 -p 1 ./...` | 构建、两组 vet 通过。unit 唯一失败 `mkdir .entc: read-only file system`。可写归档 `go test -tags unit -count=1 ./ent/schema/` → `ok .../ent/schema 4.430s`。 |
| `797e836ba`、补验集成 `74207985a` | 前者 `go test -tags unit -count=1 -p 1 ./internal/application/service/... ./internal/transport/http/...`，后者全包 unit 同上 | 前者 service `296.656s`、handler `79.018s`。后者 79 包通过，命令退出 1。可写归档 `go test -count=1 ./ent/schema/` → `ok .../ent/schema 4.476s`。 |
| 前端树 `ad6e73f33` | `pnpm install --frozen-lockfile`、`pnpm run typecheck`、`pnpm run lint:check`、`pnpm exec vitest run --pool=forks --maxWorkers=1` | 前三条退出 0，全量 472 文件、2924 用例通过。此轮 `sh ./tools/check-docs.sh` → `Documentation checks passed.` |

**偏差与修复**　按 §6 采用 W 的计价结果。`fb751277d` 锁定 Gemini 目录长上下文示例的实扣 `$0.6618 → $0.6318`。`4fc4d5888` 补缓存写入总数缺失时的阶梯选择，`a49b616d6` 分开计价 5m/1h 缓存写入，示例实扣 `$0.05735 → $0.08735`。OpenAI 继续传实际响应模型与独立图片倍率。早期任务分支 Vitest 因动态词条门禁仅通过 2852/2853，静态化词条后原命令 `pnpm exec vitest run` 通过 455 文件、2853 用例。

**合入**　`45e0c8a31`、`74207985a` → `3a94178c2` → `f31306939`。**下一个**　2/8，F9 单点。

## 任务 2/8　F9 单点与订阅批量操作

**改动**　`docs/p7-f9-inventory.md`（`04dff8a52`）及看板第 2 节逐项处置 22 个文件/工作单元。`b26e63265` 接入账号凭据写入清洗，`9eadaf25c` 在 `backend/internal/shared/apicompat/` 补转义字符判定。`448297c40` 接入 `backend/internal/transport/http/handler/admin/subscription_handler.go` 和 `backend/internal/transport/http/server/routes/admin.go`。`a3ea0afd7`、`32708f5c6`、`e76d51b35`、`789f0675e` 补 `frontend/src/features/admin-subscriptions/` 的批量分配、延期、配额重置、撤销/恢复和双语界面。

**验收**　`04e20c7be` 的 `pnpm exec vitest run src/features/admin-subscriptions --pool=forks --maxWorkers=1` → `Test Files 5 passed (5)`、`Tests 36 passed (36)`。最终 `e11a73ed8` 的 `go test -tags unit -count=1 -p 1 -v -run ^TestSubscriptionBulk ./internal/transport/http/handler/admin` → 五组通过，`ok .../handler/admin 0.048s`。该点 `go build ./...` 与 unit/integration 两组 vet 退出 0，`go test -tags unit -count=1 -p 1 ./...` 退出 1，79 包通过，仅只读 Ent 失败。可写归档 `go test -count=1 ./ent/schema/` → `ok .../ent/schema 5.880s`。前端锁定安装、typecheck、lint 均退出 0，`pnpm exec vitest run --pool=forks --maxWorkers=1` → `476 passed (476)`、`2958 passed (2958)`，`753.50s`。`sh ./tools/check-docs.sh` → `Documentation checks passed.`

**偏差与修复**　旧批量写入在断连时返回 `503 IDEMPOTENCY_STORE_UNAVAILABLE`、`cause=context canceled`。`bddf55543` 把超时交给幂等协调器，重放只写一次。前端曾报 `expected { …(85) } to deeply equal { …(81) }`，`31533168b` 登记动态词条后原用例通过。L 保留 OpenAI 观测档位只降不升及模型目录缓存适配。跨层的 transcript、WS 抢占、月备份、生图回填开关先登记，后由任务 5 交付。完整判定及历史输出见看板第 1008–1037 行和 F9 清单。

**合入**　`4d0afe2d8`、`e11a73ed8` → `740ecd934` → `f31306939`。**下一个**　3/8，F4/F6/F7/F8。

## 任务 3/8　Grok 调度、受限管理、额度重置与平台阈值

**改动**　`32179f55a` 在 `backend/internal/application/service/grok_team_rate_limit.go`、`openai_account_eligibility.go`、`openai_account_scheduler.go` 接入团队/账号按模型限流，覆盖粘性选择、等待槽位、排除和释放。`b82c419ae` 接通额度查询、成功请求及 429 后的自动重置和调度投影。`a0d7d2be7` 将受限导入的令牌缓存清理推迟至提交后，`2ee521d32` 对余额响应及重放按当前权限投影。逐族路径和冻结依据见 `docs/upstream-fam-inventory.md` 及看板第 1038–1078 行。

**验收**　`a22a305be` 初验 `go test -tags unit -count=1 -p 1 ./internal/application/service/...` → service `297.229s`，ws_v2 `3.022s`。`b82c419ae` 的 `go test -tags integration -count=1 -v -run 'TestSchedulerCacheOpenAIAutoResetProjection|TestResetQuotaUsed' ./internal/infrastructure/repository` → 三项通过，repository `26.315s`。最终后端 `c4c2adedf` 的 `go build ./...` 和两组 vet 通过，`go test -tags unit -count=1 -p 1 ./...` 有 79 包通过，service `295.856s`、handler `76.709s`，只读 Ent 失败后在 Linux 可写归档 `go test -count=1 ./ent/schema/` → `4.244s`。隔离库的调度缓存、自动重置、代理绑定和 outbox 回滚四项专项 → `ok .../repository 1.099s`。前端沿用 `d96599de4` 的 `pnpm exec vitest run` → `476 passed (476)`、`2958 passed (2958)`，最终仅 `PORT_MAP_G8.md` 有前端差异。

**偏差与修复**　事务测试曾报 `Should be empty, but was [7]`，`a0d7d2be7` 修后七例通过（admin `0.078s`）。入口复核再修同账号重试预算、等待后额度复查、分页候选、粘性空账号回退及 20% 阈值舍入（`ab02a3251` 至 `233b68d65`）。Windows 附加试跑有环境敏感失败，规定的 Linux 验收覆盖相关包。L 以 modelcatalog/OAuthModelSyncService 处理已观测模型，`grok_model_catalog_store`、`grok_model_diagnostics`、`platform_catalog` 继续冻结，额度和阈值的前端展示转任务 6。

**合入**　`a22a305be`、`c4c2adedf` → `a3d9df6a3` → `f31306939`。**下一个**　4/8，迁移与 Ent。

## 任务 4/8　迁移逐项处置与九个非冻结 Ent 字段的读写链路

**改动**　按当前树重算 W 的 305 个 SQL，65 个在 L 无同名文件，其中 24 个异名同 blob、14 个 F2 冻结、27 个语义映射。沿用 `backend/migrations/` 既有 SQL 和 `backend/ent/schema/` 既有字段。`704356faf`、`ad25aed3e`、`9d608c9ae`、`cdc7d2b8d`、`13a79ff61` 补授权缓存、`backend/internal/application/service/admin_group*.go`、`backend/internal/transport/http/handler/admin/group_handler.go`、DTO、媒体价格和 Ultrafast 转发。`a50d0087d` 补 `frontend/src/features/admin-groups/` 的固定 Manifest 账号编辑。完整 65 项及九字段逐行处置见看板第 1079–1203 行。

**验收**　`b0ca8a605` 的 `go test -tags integration -count=1 -p 1 -run TestMigrationsRunner ./internal/infrastructure/repository/` → `ok .../repository 7.518s`。补验 `7db6fcf67` 在独立 PG18 执行 `psql -X -q -f /migrations/testdata/w219_240_dml.psql` → 七组 PASS，迁移触发器/回填重放及 runner 五项通过（repository `8.852s`）。可写归档 `go generate ./ent` → 4812 对文件零差异，`go test -count=1 ./ent/schema/` → `ok .../ent/schema 104.978s`。构建、两组 vet 通过，`go test -tags unit -count=1 -p 1 ./...` 的 79 包通过，唯一失败为只读 Ent。`pnpm exec vitest run --pool=forks --maxWorkers=2` → 477 文件、2960 用例通过，`558.71s`。

**偏差与修复**　保留 L 的 multimodal 视频价格、管理员显式关闭的定价设置、advisory lock 刷新屏障。W251 只取 `expired_before`。W238b 与 L292 同 blob。公开 Group DTO 新增四字段后旧 fixture 失败，更新后 `go test -tags unit -count=1 -run '^TestAPIContracts/GET_/api/v1/groups/available$' ./internal/transport/http/server` → `ok .../server 0.032s`。`7db6fcf67` 仓储 integration 整包退出 1（`87.388s`），README 三个已知用例各用新库通过，依次 `14.723s`、`6.799s`、`10.872s`（名称见任务 7）。

**合入**　`b0ca8a605`、`7db6fcf67` → `df765b1d9` → `f31306939`。看板早期「尚未快进」记录对应初验时点。**下一个**　5/8，整功能移植。

## 任务 5/8　风控白名单、TypeSafe、Seedance 与分组残留

**改动**　`5ef97f15e`、`c9823d584` 接通白名单、仅记录模式和会话拦截。`637f2b9cf`、`124c4d3b7` 接入 `backend/internal/application/service/content_moderation*.go` 和 `backend/internal/infrastructure/repository/content_moderation_repo.go`，使用迁移 292 保存引擎元数据。`690251cea`、`69884ca43`、`082516c3a` 接通 `seedance.go`、`seedance_balance.go`、`video_balance_hold.go` 及仓储 `usage_billing_video.go`，创建时预留，终态按任务 ID 结算或释放。`f0f4b625d` 补 WS 会话抢占，`0f5b812ed` 补国产账号余额检测。`c54e61e6f` 等补月度备份，`c8831386f`、`a18b7f48a` 补生图 URL 回填开关，`05bd55ecc` 补受限分组可见性。G1/G4/G5/G6 的 WS、探测、熔断、失败事件和大图响应改动见看板第 1204–1242 行。

**验收**　`c54710fa9` 在专属 PG18/Redis 执行 `go test -tags integration -count=1 -p 1 -v -run 'TestSeedanceBillingLifecycle|TestVideoBalance' ./internal/infrastructure/repository/` → 7 个顶层测试通过，`8.667s`，竞争用例 `terminal=released captures=0 releases=1`。同一后端 Linux 构建、两组 vet 通过，可写归档 `go test -count=1 ./ent/schema/` → `5.476s`。前端与 `d2ce9198c` 同源码，安装、typecheck、lint 退出 0，`pnpm exec vitest run --pool=forks --maxWorkers=2` → 478 文件、2978 用例通过，`387.60s`。

**偏差与修复**　历史 `TestBuildSystemSettingsUpdatesGolden` 期望 249 键，实际 250，`7ee322fcf` 校验新增键默认值与旧键摘要后专项通过（`0.076s`）。最终 `go test -tags unit -count=1 -p 1 ./...` 在 Docker 记录 75 包通过、只读 Ent 失败，随后 Docker API 返回 500。WSL 默认缓存校验不匹配后，同提交可写归档用离线缓存执行 `go test -tags unit -count=1 -p 1 ./internal/transport/http/server/routes ./internal/transport/webassets ./migrations ./pkg/pluginapi/v1` → `7.755s`、`0.009s`、`0.007s`、`0.007s`。合计 79 个普通包加可写 Ent 分段通过。TypeSafe live test 需显式启用，本轮默认跳过。L 月备份复用既有存储，生图回填仅接受有界公网 HTTPS 下载，通用批量 API 可提交 extra。冻结目录维持原决定。

**合入**　`c54710fa9` → `d3a147298` → `f31306939`。**下一个**　6/8，阶段 8 前端。

## 任务 6/8　管理端、用户端前端映射与后端契约

**改动**　`frontend/PORT_MAP_G8.md`、`frontend/PORT_MAP_USER.md` 分别核对 304、683 项。`b96e253ba` 补代理部分导入后的刷新与重试，`eb3434226` 补桌面支付宝待支付查单，`2564d05dc` 补用量筛选，`d15d57edc` 补普通用户兑换历史分页，`1a16b1961` 补授权回调一次性状态校验。关键目录包括 `frontend/src/features/admin-accounts/`、`admin-groups/`、`affiliate/`、`frontend/src/core/i18n/locales/`。后端契约回归在 `backend/internal/transport/http/handler/redeem_history_test.go`。622 个路径对应 `git diff --name-status d3a147298..dd1e14437`。见[完整路径](task-6-files.tsv)及[阶段验收](task-6-progress.md)。

**验收**　前端 `74829bb78` 的 `pnpm install --frozen-lockfile` → `Already up to date`，`Done in 589ms using pnpm v11.17.0`。`pnpm run typecheck`、`pnpm run lint:check` 均 `EXIT=0`，`pnpm exec vitest run --maxWorkers=2` → `Test Files 580 passed (580)`、`Tests 3950 passed (3950)`。后端 `dd1e14437` 的 `go build -p 2 ./...`、`go vet -p 2 -tags unit ./...`、`go vet -p 2 -tags integration ./...` 均 `EXIT=0`，`go test -count=1 ./ent/schema/` → `ok .../ent/schema 22.293s`，`go test -tags unit -count=1 -p 1 ./...` → `EXIT=0`，service `289.547s`、handler `75.587s`。`sh ./tools/check-docs.sh` → `Documentation checks passed.`

**偏差与修复**　`352dbd16f` 全量曾报 `TestRedeemRecentHistoryContract: nil pointer dereference`。`dd1e14437` 区分未知参数的旧数组契约与显式分页，`go test -tags unit -count=1 -p 1 -run 'TestRedeem.*History.*Contract' ./internal/transport/http/handler` → `ok .../handler 0.494s`。`352dbd16f` 仓储整包 `FAIL 45.919s`，`dd1e14437` 对三个已知用例逐一新库复验 → `3.302s`、`3.232s`、`2.931s`。前端此前 `4106e260f` 有 1 个词条测试失败，`bb6a832cf` 补登记，随后 `bb6217d76` 全量 3780/3780，再到最终 3950/3950。

管理端完成 300、部分完成 2、冻结跳过 2，用户端部分完成 3、冻结 29。两表均无未核对行。五条部分完成分别是管理端 `admin/grok.ts`（第三方密码授权、单账号 SSO 转换）和 `ReAuthAccountModal.vue`（单账号 SSO 重授权），用户端台账 `admin.grok.spec.ts`（密码传递/超时测试）、`OAuthAuthorizationFlow.vue`（密码授权及 SSO 转换）、`useAccountOAuth.ts`（密码授权）。现有能力查询返回 `password_auth_enabled=false`。完整映射、冻结项及后端契约差异见两张台账和看板第 1243–1317 行。

**合入**　`dd1e14437` → `6b01de95f` → `f31306939`。阶段记录中的快进输出为 `Fast-forward`。**下一个**　7/8，附录 D。

## 任务 7/8　附录 D 的 76 个文件逐行复核

**改动**　以 W `328db26f4`、L `6b01de95f` 为起点，按生产调用方与测试逐行复核 43 个 REAL_GAP、33 个 PARTIAL。`docs/upstream-audit-20261125/verdicts.csv` 为输入，`review-batch-01.md` 至 `review-batch-10.md` 和看板第 1329–1411 行列出每项结论、偏差与对应提交。`19d6d1b5f` 区分模型探测与端点失败，`ff9ef37ee` 在受限 WS 下一轮复查权限，`df0b27156` 补单组模型元数据及账号隔离。关键路径为 `backend/internal/transport/http/handler/single_group_codex_models.go`、`openai_gateway_websocket.go`、`backend/internal/infrastructure/repository/custom_admin_key_group_capacity_isolation_integration_test.go`。实际改动 60 个路径。见[完整路径](task-7-files.tsv)及[阶段验收](task-7-progress.md)。

**验收**　`4fdbbe051` 的真实数据库分组容量隔离专项 → `3.301s`。阶段验收记录的 `go build -p 2 ./...`、`go vet -p 2 -tags unit ./...`、`go vet -p 2 -tags integration ./...` 均 `EXIT=0`。`go test -count=1 ./ent/schema/` → `ok 14.812s`。`go test -tags unit -count=1 -p 1 ./...` → `EXIT=0`，service `287.980s`、handler `74.345s`、admin `1.092s`。前端锁定安装、typecheck、lint、全量 Vitest 均退出 0，580 文件、3950 用例通过。`git rev-parse f31306939:frontend` 实测 `8d536bda36ef244698c08ca2036d0190098c9ff8`，与验收记录一致。文档门禁输出 `Documentation checks passed.`

**偏差与修复**　保留 L 的 multimodal 平台校验和按账号隔离会话缓存。`df0b27156` 全量暴露两个 WS 会话头旧断言及一个降权后余额重放旧断言，`3d7280a90`、`6df5e5dad` 校验出站头、缓存隔离和降权后的 409。专项 service `ok 0.608s`、admin `ok 0.901s`，随后阶段全量 unit 通过。仓储 integration 整包只命中 README 三个已知共享数据用例。下表为各自独立新库的复验结果。

| 用例 | 结果 |
|---|---|
| `TestGroupRepoSuite` | `2.888s`，`EXIT=0` |
| `TestProxyAutoAssignmentRebalancesParentsAndKeepsShadowsTogether` | `2.830s`，`EXIT=0` |
| `TestProxyHealthThresholdDeactivatesAndMigrates` | `3.269s`，`EXIT=0` |

**合入**　`4fdbbe051`、`6df5e5dad` → `f31306939`。`git show -s --format='%h %T %P' f31306939 28d021e65` 核实合入提交的两亲本为 `6b01de95f` 和验收记录 `28d021e65`，合入树与第二亲本同为 `5f6bc3177b36dcd2e540c56ca6922ed73e108f6f`。**下一个**　8/8，技术债与回溯审计，并依 README 第 8 节核验最终状态。

## 任务 8/8 技术债与回溯审计

改动: [文件清单](task-8-files.tsv)。F5/F7 回溯共 135 条路径记录、127 个唯一路径。补齐模型准入、客户端断开 499、设置回显、调度原因、账号恢复和缓存事务边界。增加可复验的隔离 E2E 夹具。

验收: 受验集成点 `2e713c712`。最终提交只增加夹具与验收记录，已核对受验 backend、frontend 与交付版本的 Git 树完全相同。

| 命令 | 实际结果 |
| --- | --- |
| `go build -p 2 ./...` | `EXIT=0` |
| `go vet -p 2 -tags unit ./...` 与 `go vet -p 2 -tags integration ./...` | 各 `EXIT=0` |
| `go test -count=1 ./ent/schema/` | `ok …/ent/schema 15.223s` |
| `go test -tags unit -count=1 -p 1 ./...` | `EXIT=0`，`ok …/internal/transport/http/server/routes 8.357s` |
| `go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/` | 整包有 README §5 已知三例失败，各自在新库复跑通过，分别为 3.325s、3.737s、3.017s |
| `pnpm install --frozen-lockfile`、`pnpm run typecheck`、`pnpm run lint:check`、`pnpm exec vitest run --maxWorkers=2` | 各 `EXIT=0`。Vitest 580 个文件、3950 个用例通过 |
| `run.ps1 Validate`、`Start`、`Check`、`Down` | 隔离 E2E 3/3 PASS，`containers=0 networks=0 volumes=0 local_state=False` |
| `sh ./tools/check-docs.sh` | `Documentation checks passed.` |

合入: `git merge --ff-only --no-stat p7/int` → `Updating f31306939..73b236dec`、`Fast-forward`。`git rev-parse HEAD p7/int` 两行均为 `73b236dec7ba177feba1b48f33d54ea8ef2e77bd`。均为本地操作。

下一个: 阶段已合入 8/8。README §8 总验收仍有 5 条前端映射部分完成（管理端 2 条、用户侧清单 3 条）。范围为第三方密码代登录和第三方 SSO 会话凭据转换。正常浏览器授权、一次性回调状态校验和已授权账号刷新已实现。


## 最终验收补充（2026-12-02，本轮 Grok 收尾）

本轮对上游 `328db26f4` 的 `/admin/grok/oauth/password`、`/admin/grok/oauth/sso-token`、能力开关及单账号 SSO 重新授权逐项核对，修复五条前端映射；另更正 `PORT_MAP_G8.md` 中与行级状态相矛盾的过期叙述。实现提交 `7fb8f6566`，已以 `bd2a59b48` 合入 `p7/int`，未 push。前端和文档全量验收通过：

- `cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=2` → `Test Files 582 passed (582)`，`Tests 3976 passed (3976)`，`Duration 376.27s`。
- `cd frontend && pnpm run typecheck && pnpm run lint:check` → 退出码 0。
- `sh ./tools/check-docs.sh`（Git Bash）→ `Documentation checks passed.`
- Grok 定向前端 6 个文件 → `Test Files 6 passed (6)`，`Tests 44 passed (44)`。后端 Grok 定向 service 3 项、handler 3 项及 routes capability 测试分别 `ok`。

Docker 首轮后端全量命令 `docker run ... go build ./... && go vet -tags unit ./... && go vet -tags integration ./... && go test -tags unit -count=1 -p 1 ./...` 未通过：`repository: open /tmp/go-build2963039121/b1117/vet.cfg: input/output error`，随后容器 `unexpected EOF`。Docker VM 日志有 `EXT4-fs (sdd): I/O error while writing superblock`；D 盘仅剩 3,899,392 bytes。重启 WSL 后 Docker Desktop 仍提示 `Docker Desktop is unable to start`。没有清理任何未知镜像、卷或文件。故 README §8.7 最终树全量验证、目标分支快进及 §8.8 最终完成 hash 仍未验收，本记录不宣告总完成。

### Docker 恢复后的复验（2026-12-02）

`6f6862e6a` 使用本机已有的 `golang:1.26.11`，与 `backend/go.mod` 对应。原始输出位于 `E:\p7-20261202-193438-6f6862e6a`。

| 命令 | 实际输出 |
| --- | --- |
| `go build ./...` | `EXIT build 0` |
| `go vet -tags unit ./...` | `EXIT vet-unit 0` |
| `go vet -tags integration ./...` | `EXIT vet-integration 0` |
| `go test -count=1 ./ent/schema/`（可写副本） | `ok …/ent/schema 29.029s` |
| `go test -tags unit -count=1 -p 1 ./...` | `EXIT unit 1`，78 个包通过，2 个失败。只读 Ent 错误为 `mkdir .entc: read-only file system`。`TestGrokSSOImportWorkerRecoversPanic` 实际收到 `GROK_OAUTH_CLIENT_NOT_CONFIGURED`，预期 `internal worker panic`。 |
| `corepack pnpm@11.17.0 install --frozen-lockfile`、`run typecheck`、`run lint:check`、全量 Vitest | 四项退出码均为 0。`Test Files 582 passed (582)`，`Tests 3976 passed (3976)`，`Duration 439.64s`。 |
| `go test -tags unit -count=1 -run '^TestGrokSSOImportWorkerRecoversPanic$' ./internal/transport/http/handler/admin` | 在离线 Docker 中显式注入 panic，`ok …/handler/admin 0.028s`，测试改动提交 `bf0cc45f9`。 |

第 8 节逐项复核：§8.2 功能族、§8.3 后期移植、§8.4 前端映射、§8.5 附录 D、§8.6 技术债的记录满足要求。G8 共 304 项，其中完成 302、冻结 2；用户侧共 683 项，其中非冻结 654、冻结 29。两表的“部分完成”和“未核对”均为 0。该轮复验后的快进及看板核对见下方最终记录。

`bf0cc45f9` 的整仓复验于北京时间 20:03:26 开始，20:15:07 结束，耗时 11 分 41 秒。`go test -tags unit -count=1 -p 1 ./...` 退出 1，79 个包通过。唯一失败为 `ent/schema` 的 `TestAuthIdentityFoundationSchemas`（只读挂载）。管理端包 `ok …/handler/admin 0.676s`，完整服务包 `ok …/application/service 294.265s`。同一源码的可写副本执行 `go test -count=1 ./ent/schema/` → `ok …/ent/schema 15.601s`。原始日志位于 `E:\p7-unit-bf0cc45f9`。`sh ./tools/check-docs.sh` → `Documentation checks passed.`

### 最终验收（2026-12-02）

本地目标分支 `sync/from-source-20261123` 从 `73b236dec` 快进至交付提交 `bd92116056a2680d1a77fbb6a30cf1961a932e36`。`git rev-list --left-right --count sync/from-source-20261123...p7/int` 输出 `0 0`。`bf0cc45f9..bd9211605` 仅修改三份 Markdown 文件，沿用上述整仓复验结果。看板第 1 节已将阶段 8 标为完成，页首已记录完成日期、交付提交和后端复验提交。README §8 八条验收标准全部满足。
