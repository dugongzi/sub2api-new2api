# 双上游同步验收记录

当前结果见[双上游本地交付记录](delivery.md)。下方各日期记录对应当时源码，历史失败和待办保留供复查。

## 1. 来源

本地 c0c7121fcda033db5e46a84cc825c13395de5aa7，冻结 W bbdd6de93857a7c3c1a678488f9a963ba4406896、N bf5be384a8fe050be86a554b4c9f37468a96f8cc。
[来源盘点](inventory/README.md)记录了 57 个 W 和 973 个 N 普通提交。共同项关联只说明来源重复，能力覆盖仍需审查。

## 2. 网关

共享协议修复见 ee8b32dc7e。Gemini、Vertex、Cline、余额告警等专项见 remaining-5.log。取消与透明重试须覆盖发送前和发送后两种时序。

## 3. 视频

上传、删除、Responses 透传、账号与渠道策略、断连结算及多轮计费见 [协议验收](protocol-audit.md)。

## 4. 计费与调度

断连和部分输出后错误的 handler 专项在 drain-recheck-2.log 返回 ok 1.971s。绑定计费回归见 remaining-recheck-1.log。

## 5. 前端及通知

前端第三轮 make test-frontend、pnpm run typecheck、pnpm run lint:check、pnpm run build 和 pnpm run test:run 均 exit=0。611 个测试文件、4296 项通过。构建有超过 500 kB 的资源包警告。

## 6. 配置和迁移

仅在专用 Docker 网络中使用 PostgreSQL 18、Redis 8，每轮仓储测试创建空数据库。基线 c0c7121fc 的迁移初始化产生 363 条记录；0d0a13f148 执行 391–395 后为 368 条。重复初始化和旧版初始化后仍为 368 条，原 363 条的文件名、校验值和执行时间摘要均为 21f213a22ab2f68f9930393affdcd6cd。upgrade-3.log 中的 no tests to run 是有意仅运行 repository TestMain 和 SQL 复核，单独的混合版本演练见下。

## 7. 全量验收

后端代码 f5048739ef686b4297a6fa04a8b2d1f405353296，Docker Go 1.27.5。前端和生成输入自 0d0a13f148 后未变。表中命令均退出 0。原始日志仅保留在本地。

| 工作目录 | 命令 | 日志及关键输出 |
| --- | --- | --- |
| 根目录 | `make test-backend` | make-test-backend-15.log，service 173.729s，golangci-lint v2.14.0 返回 0 issues |
| backend | `go test -tags=unit ./...` | unit-full-13.log，service 319.214s，repository 14.189s |
| backend | `go test -tags=integration ./... -timeout 20m -count=1` | integration-full-10.log，service 171.814s，repository 50.682s |
| backend | `go test -tags=integration ./internal/modules/sitemigration ./internal/shared/migrationhttp -count=1 -timeout 10m` | 独立测试库启用 SITE_MIGRATION_TEST_BOOTSTRAP，site-integration-2.log，5.275s、0.011s |
| 根目录 | `make test-frontend` | migration-make-front-1.log，lint、类型检查及 31 文件 343 项通过 |
| frontend | `pnpm run test:run` | migration-front-2.log，612 文件 4301 项通过 |
| backend | `make generate` | generate-3.log，忽略行尾差异后 Ent、Wire、go.mod、go.sum 均一致 |
| 根目录 | `docker build --progress=plain -t sub2api-dual-verification:f5048739ef -` | production-build-5.log，输入为 Git 归档的 Dockerfile、.dockerignore、backend、frontend、docs/legal 和 deploy/docker-entrypoint.sh，#45 DONE 6.0s |
| 根目录 | `git diff --check c0c7121fc HEAD` | 无输出 |

历史失败包括 unit-full-1.log、integration-full-1.log、migration-front-1.log 和 make-test-backend-13.log。静态分析例外只用于固定可执行文件降权及 NewGCMWithRandomNonce 的空 nonce 参数，见源码。未推送镜像。来源语义审查仍待完成。

### 混合版本和故障回退

在仓库根目录挂载为 /src 的 Go 1.27.5 临时容器中运行 `sh diagnostics/dual-upstream-20261218/mixed.sh`。脚本要求专用的 dual_mixed_ 测试库和 Redis。仅在容器临时目录注入 mixed_test.go.txt。基线 c0c7121fc 和 f5048739ef 两个进程交叠运行，使用真实 SettingRepository 读写合成配额 JSON，并校验 Redis 键。故意让 999_dual_fault.sql 在建表后执行除零，验证表和迁移回执均未残留。随后重新启动基线进程并复查双向读写。mixed-1.log 和 mixed-2.log 的三个 TestDualRolling 分别 PASS，退出码 0。范围限于仓储进程，不涉及部署环境。

### 2026-12-19 复验

最新代码检查点 `9282fd4301`。此前并行运行时 TLS 1600 并发握手、大帧和前端 locale 用例发生超时，保留 unit-full-18、unit-full-19 和 deep-front-1 日志。复跑限制包并行度，断言未改。

| 工作目录与命令 | 真实输出 | 本地日志 |
| --- | --- | --- |
| 根目录 `make test-backend` | 0 issues. | make-test-backend-21.log |
| backend `go test -p 1 -tags=unit ./...` | service 331.021s，repository 14.397s | unit-full-21.log |
| backend `go test -tags=integration ./... -timeout 20m -count=1` | service 173.020s，repository 57.194s | integration-full-18.log |
| frontend `pnpm run test:run --maxWorkers=5` | 612 files，4302 passed | pricing-front-all.log |
| 根目录 `make test-frontend` | 31 files，343 passed | pricing-make-front.log |
| 根目录 `docker build --progress=plain -t sub2api-dual-verification:9282fd4301 -` | #45 DONE 7.4s | production-build-6.log |
| backend `make generate` | 忽略换行差异，Ent、Wire、go.mod、go.sum 一致 | generate-4.log |

新增迁移 396–399 覆盖倍率失效、分组峰谷定价、订阅回执和图片价格继承。mixed-3.log 在 af9988569f 和基线之间复跑双向读写、失败迁移回滚和基线重启，三阶段均 PASS，数据库含 372 条迁移。其后两次提交仅涉及 WebSocket 处理和测试。方舟媒体协议已在 672a61f66b 适配，350af6d1f4 拆分响应处理。与冻结 N 对比 mediaprotocol 包无差异，网关仍保留本地路由。方舟专项四包通过，完整协议边界和历史差异继续核验。

| 源码 | 命令 | 实测结果 | 日志 |
| --- | --- | --- | --- |
| 672a61f66b | backend `go test -p 1 -tags=unit ./...` | service 342.763s，repository 17.581s | unit-full-22.log |
| 350af6d1f4 | `make test-backend` | 0 issues. | make-test-backend-23.log |
| 350af6d1f4 | backend `go test -tags=integration ./... -timeout 20m -count=1` | service 175.716s，repository 77.186s | integration-full-19.log |
| 350af6d1f4 | backend `make generate` | Ent、Wire 与模块文件一致 | generate-5.log |
| 350af6d1f4 | `docker build --progress=plain -t sub2api-dual-verification:350af6d1f4 -` | #45 DONE 10.7s | production-build-7.log |

### 12 月 19 日后续修复

以下为增量专项，完整回归仍需在最终代码上执行。

- c695f5e292 的 `go test -timeout 120s ./internal/application/service ./internal/transport/http/handler -run 'SubmitBilling|UsageRecord|UsageBilling'` 返回 ok 0.712s、0.115s。仓储确认后允许日志异步完成，拒绝入队沿用同步兜底。
- a379a3d40f 的 `go test -p 1 -tags=unit ./internal/shared/adminaccess ./internal/application/service -run 'Test(CreateAccountAuthorizesEffectiveGroups|ScopedAdmin|ScopedCodex)'` 返回 ok 0.021s、0.095s。保留本地 policy.rules，不能直接导入 N resource_policy。
- b73fb2e40f 的两条 token 计数路径均限制响应大小，TestTokenCountersLimitUnknownLength 等专项返回 service 0.476s。
- 4a523fabb5 的 `go test -tags=integration ./internal/infrastructure/repository -run TestAccountRepoSuite/TestAutoResetCursorAndLegacyFlags -v -timeout 20m -count=1` 返回 PASS 7.092s。隔离库 dual_run_20 在关闭顺序扫描时显示 Index Scan using idx_accounts_openai_auto_reset_scan。该结果只验证索引可用。迁移 400 已在 mixed-4.log 复验。
- 9fda6b1616 的 `go test ./internal/infrastructure/repository -run 'RecentUsageBound|UsageLog'` 返回 ok 0.067s。只限制近期日志去重缓存。
- 2f3fcaf032 的 `go test ./internal/transport/http/server/middleware -run 'Video|Seedance|Ark'` 返回 ok 0.046s。四个原生任务路由保留 GET 和 DELETE 的归属校验，POST 仍按新请求准入。

- 8074498550 的 `go test -tags=unit ./internal/transport/http/handler -run Gemini -count=1` 返回 ok 0.211s，覆盖 PATCH 和 DELETE 冲突及释放。
- `sh diagnostics/dual-upstream-20261218/mixed.sh` 在隔离环境 dual_mixed_4 使用 c0c7121fc 和 2f3fcaf032。新旧驱动双向读写、失败 DDL 回滚无回执、基线重启三次 TestDualRolling 均 PASS（0.52s、0.12s、0.01s）。schema_migrations 共 373 条，确认 idx_accounts_openai_auto_reset_scan 存在。

- e8c35c19e9 的 `go test -tags=unit ./internal/application/service ./internal/platform/config ./internal/transport/http/handler -run Gemini -count=1` 返回 20.872s、0.070s、0.077s。隔离库 `go test -tags=integration ./internal/infrastructure/repository -run GeminiCachedContentConcurrentCapacity -count=3 -v` 返回 ok 0.519s，未对真实上游发请求。
- e24d8bb024 的 `go test -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'ProfitControl|BillingRate|KeyBilling|WSTurn|MediaStudioBaseRate' -count=1` 返回 ok 0.249s、0.071s。

### 2781de4126 全量复验

Windows 工作区使用 Docker Go 1.27.5 和 Node 24。以下命令退出码均为 0。集成使用独立 dual_run_21 和专用 Redis。

| 目录 | 命令 | 输出摘录 |
| --- | --- | --- |
| 根目录 | `make test-backend` | 0 issues.，make-test-backend-24.log |
| backend | `go test -tags=unit ./...` | service 312.777s，repository 15.185s，handler 72.193s |
| backend | `go test -tags=integration ./... -timeout 20m -count=1` | service 173.293s，repository 61.809s，handler 38.475s，integration-full-21.log |
| backend | `golangci-lint run --timeout=30m ./...` | v2.14.0，0 issues. |
| 根目录 | `make test-frontend` | lint、typecheck 通过，31 files、343 passed，verify-front-24.log |
| frontend | `pnpm run build` | built in 1m 16s，存在分块大小警告，verify-build-25.log |
| 根目录 | `git archive 2781de4126` 的 tar 交给 `docker build --progress=plain -t sub2api-dual-verification:2781de4126 -` | #45 DONE 9.5s，production-build-8.log |

首次用纯 Go 镜像执行 make test-backend，常规测试通过后找不到 golangci-lint。独立 lint 首次报两个 count_tokens 文件格式错误，gofmt 后 Git 内容与 HEAD 一致。verify-front-24.log 中 make 通过后单独构建失败，第一次快照漏掉 docs/legal，完整快照复跑通过。历史 108 项来源核对见 [盘点说明](inventory/README.md)。

### b000cdfbb1 增量复验

- 2c04b6d35d 调整 HTTP 连接池。普通专项和竞态检查各连续通过三轮，分别耗时 0.618s 和 2.834s。
- ef0a97ca38 在账号页面共享用量缓存。frontend 下 `pnpm.cmd exec vitest run src/features/admin-accounts --maxWorkers=4` 返回 96 files、977 passed。
- 6e1c61e74d 让同一请求内每组只读取一次账号。模型目录专项 service 0.390s，handler 0.097s。
- b000cdfbb1 补充 Astra Healthcare 及长上下文价格。price63-2.log 的日期别名断言失败，按请求保留版本、计费使用基础型号的约定修正后，`go test -tags=unit ./internal/shared/openai ./internal/application/service -run GPT6` 返回 ok，service 10.319s。
- 固定上述最终提交执行根目录 `make test-backend`、`make test-frontend` 和 frontend 的 `pnpm run build`，退出码均为 0，lint 为 0 issues，构建耗时 57.30s。见 make-test-backend-25.log 和 verify-front-26.log。

- backend 目录 `go test -p 1 -tags=unit ./...` 退出 0，service 313.226s、repository 14.562s、handler 70.947s，见 unit-full-25.log。
- backend 目录 `go test -tags=integration ./... -timeout 20m -count=1` 使用独立 PostgreSQL 数据库 dual_run_22 和测试 Redis，退出 0，service 173.943s、repository 61.055s、handler 39.071s，见 integration-full-22.log。
- 根目录 `git archive b000cdfbb1` 的 tar 交给 `docker build --progress=plain -t sub2api-dual-verification:b000cdfbb1 -`，退出 0，#45 DONE 9.9s，见 production-build-9.log。仅构建本地镜像。

### 12 月 19 日历史补漏

- 7531f4d2ae 在隔离快照运行 `go test -tags=unit ./internal/application/service -run Backup -count=1`，ok 0.169s。0de136c5d7 的 TestSimpleModeGroupSeeding 返回 ok 0.008s。
- 756986779f 的监控六包与 API 契约专项通过。独立数据库排行测试 4.298s，make generate 只改变 Wire 装配。da48517deb 的监控与设置 331 项通过，0ac0390d3f 的成本估算 53 项通过。公开分享不显示排行，默认最少 5 个样本。
- 92d79ce529 的价格覆盖测试 service 1.370s、config 0.106s。1616d28ad1 的 Sol 专项 service 0.683s、handler 0.120s。fa1d5a1c54 账号页 986 项通过。547e31ea66 的 cards-5.log 返回 service 44.077s、modelcatalog 0.028s。两份 JSON 目录与冻结 N 相同。
- 547e31ea66 的 `make test-frontend` 返回 31 files、343 passed，`pnpm run build` 耗时 1m 41s。make-test-backend-27.log 常规测试通过，lint 报 channel_monitor_user_ranking.go:198 未检查类型断言，455076a18c 已修正。
- 4bf9b69456 的可信用户四包专项均通过。b72e611d84 的 Fable 单测 0.573s、独立数据库 CAS 4.234s，默认关闭。TCP 配置、出口和仓储测试分别 0.048s、0.008s、0.371s，沿用本地 15 秒空闲、5 秒间隔和 3 次探测。
- ec4c4d15c4 的 `go test -tags=unit ./internal/application/service -run 'Keepalive|MessagesPrelude|MessagesInterruption|Ranking|StreamReplaySafe' -count=1` 返回 ok 23.670s。

- ec4c4d15c4 的 `make test-backend` 退出 0，lint 返回 0 issues，见 make-test-backend-28.log。
- a9f33f6413 的 `go test -tags=unit ./internal/application/service -run 'HeaderOverride|Anthropic.*Beta|CountTokens|NativeAnthropic' -count=1` 返回 ok 0.341s。回退后分组和模板缺少身份时的请求头与过滤值一致，见 header-identity-1.log。

### 继续核对 #256 和 #257

- b8f99e1b0b、010383a512 处理请求 ID、复合组 Live 配置和密钥限制。ids-1.log 返回 service 0.261s、admin 0.436s，前端 keys 和 admin-groups 57 个文件 364 项通过。
- 4c0d4bec47 的粘性会话比较删除专项返回 service 2.962s、repository 0.541s。5fe4efddde 复合路由四包测试均通过，见 composite-257-3.log。
- 970f46d7fc 的 WS 断连测试 service 1.700s、handler 2.074s。79827567a7 的会话租约专项 service 27.316s、handler 21.683s、config 0.021s，独立 Redis 集成 7.279s。JSON 校验复用专项 service 0.069s。
- 79827567a7 的 make test-frontend 通过 343 项，生产构建耗时 1m 51s。make-test-backend-29.log 在 lint 阶段报 QF1001，4fc7289c0c 将断连条件提为具名变量。流式错误和断连专项 cc-end-1.log 返回 ok 2.050s。
- a383934923 的 Alpha Search 读取失败专项通过 0.114s。72ac04670c 的 Gemini 专项 service 20.431s、handler 0.251s。39bf075646 的图片专项 service 5.749s、handler 0.552s，仅按结构化余额标识识别。
- 95f8397f3f 的 Claude 重置 Wire 已重新生成，专项 service 0.485s、admin 0.209s，前端 32 项通过。未向真实上游兑换。

### 历史补丁和缓存计费

- 4fc7289c0c 的 `make test-backend`、`make test-frontend` 和前端 `pnpm run build` 均退出 0，lint 0 issues，31 文件 343 项，构建 1m 33s。见 make-test-backend-30.log 和 verify-front-30.log。
- 4ae04ee826 独立库 `go test -tags=integration ./internal/infrastructure/repository -run Payment -count=1 -timeout 12m -v` 通过 22 项，0 跳过，耗时 8.207s。支付和券权限单测、前端三项通过。依本地支付契约保留已核实迟到付款恢复。
- fe4a418bde 缓存计费专项 apicompat 0.031s、service 1.013s，见 cachettl-5.log。
- ddc77a93d4 的 workspace-3.log 返回 service 0.404s、handler 0.178s。首轮发现 OpenAI 访问失败误用 Grok 提示，第二轮发现工作区停用被提前拦截。修复后复验通过。OAuth 图片取消专项 service 7.586s、repository 0.141s、handler 0.113s。管理员启用自动清理后，明确的 OpenAI 402 deactivated_workspace 同样触发凭据比较清理，普通余额不足和 IP 拒绝不触发该规则。

### 8ac204b963 工作区策略与兼容性

- 旧支付方式开关的 #215 补丁与本地 a2ad4a04cc 和 172827e4e7 按上游路径逐字节相同。payment215-unit.log 记录三组配置测试均通过，前端 payment215-front.log 为 31 文件 242 项通过。
- 996127e8a5 的普通测试在缓存字段存在标志与 TTL 覆盖断言失败。1e51a11f87 保留双零默认增量，明确清零和缺失分别测试。含 Alpha Search 的 usage-alpha-2.log 返回 ok 0.598s。工具参数预筛选专项 schemaonly-1.log 返回 ok 0.216s。
- 1e51a11f87 的 make-test-backend-32.log 普通测试通过，lint 报 ratelimit_oauth_401_delete.go:54 QF1001。8ac204b963 已改写条件，重新运行完整检查。
- 联动停用默认关闭，旧客户端省略字段时保留现值。revocation-unit-1.log 的 service 和 admin 分别通过 0.205s、0.052s。workspace-501-it-1.log 独立数据库三项通过 5.049s。前端 85 项、类型检查和 ESLint 通过，Chrome 组件夹具在 1280 和 390 像素宽下无横向溢出。未连接共享服务。

### 调度与余额预留复验

- 8ac204b963 的 make-test-backend-33.log 返回 0 issues，verify-front-33.log 中 31 文件 344 项通过，构建 1m 21s。unit-full-33.log 暴露已退役默认型号和 Gemini 上游取消的断言冲突，0616f88253 修正后 `go test -p 1 -tags=unit ./...` 返回 0，service 317.839s，见 unit-full-34.log。
- a919bc16ea 和 9e4ea2cd80 增加调度倍率回退、固定金额预留和容量控制。默认保留估算金额与即时释放。inflightonly-3.log 的 service、handler、repository、config、server 均通过，覆盖第 257 个预留请求拒绝和释放。
- 9e8d6dfd3a 的独立库提现回归通过 5.939s，前端 41 项通过。b5161c1514 的调度缓存竞态测试两轮通过 1.711s，账号列表前端 33 项通过。选择器显式申请 projection=compact，保留旧 lite=1 返回契约。
- bba4e9b14b 的 Ultrafast 专项返回 service 0.809s。keys-legacy-1.log 的密钥配置和分组推理策略共 39 项通过。compat-34.log 中区域路由等专项返回 service 0.423s。
- N 099ea2f53 的管理员全权模式在本地通过 policy.full_access 和首次确认实现。保留本地可访问范围及独立密钥管理保护，权限范围比上游更宽，配置不可直接互换。

### 账号配置与缓存结算

- bba4e9b14b 的 make-test-backend-35.log 返回 0 issues，verify-front-35.log 返回 344 passed、built in 46.20s。设置页访问未模拟接口，3eed1d5507 补齐模拟后单文件 83 项通过，settings-network-2.log 无连接错误。
- TypeSafe 审核引擎配置隔离与文本审核专项 service 0.668s，单独执行 `go test -tags=unit ./internal/modules/typesafe -count=1` 返回 ok 0.017s。
- 898240d9d1 以创建时实际获准的过期时间预付，延期仅计新增存储时长。geminicacheonly-2.log 返回 service 0.224s、handler 0.053s，gcache-fe2.log 8 项通过。
- 2a4aeddd85 追加默认关闭的 Ollama Cloud 429 快照冷却。独立快照 `go test -p 1 -tags=unit ./internal/application/service ./internal/platform/config ./internal/transport/http/handler/admin -run 'Ollama|PlatformQuota' -count=1` 返回 1.535s、0.022s、0.032s。frontend 的 `pnpm exec vitest run src/features/admin-settings/__tests__/settings.authSourceDefaults.spec.ts` 18 项通过，覆盖 ollama_cloud 配额保存载荷。未向运行实例写设置。

### 迁移 401 与账号页面

- 63c4f8acb4 的 Command Code 和 Cline 专项 service 0.083s，账号前端 98 文件 990 项，余额使用模拟上游。根目录 make test-backend 返回 0 issues，make test-frontend 返回 344 passed，前端构建 47.73s。
- 09f5a43b57 的套餐标识和密钥配置专项 234 项通过。93dc9f321b 补齐路由方案模拟后密钥域 126 项均通过。4f6e6096ab 的模型显示开关与积分测试五包通过，前端 35 项通过。
- d7c9064824 的 adminq-2.log 五包和设置页 83 项通过。临时 PostgreSQL 18 库顺序执行 193、401、401 后三项索引均有效。隔离 dual_mixed_5 使用 mixed.sh 在 c0c7121fc 和 d7c9064824 之间双向读写、失败 DDL 回滚和旧版重启，三阶段 PASS，分别 0.71s、0.11s、0.01s。schema_migrations 共 374 条，三个 Ollama Cloud v2 索引均存在。

- d7c9064824 的根目录 `make test-backend`、`make test-frontend` 及前端 `pnpm run build` 均退出 0。make-test-backend-37.log 中 lint 返回 0 issues，verify-front-37.log 中 31 文件 344 项通过，构建耗时 45.65s。

### d7c9064824 全量验证和后续修复

- 后端 Go 1.27.5 执行 `go test -p 1 -tags=unit ./...` 返回 0，service 316.517s，见 unit-full-37.log。
- 隔离 PostgreSQL dual_run_38 和专用 Redis 执行 `go test -tags=integration ./... -timeout 20m -count=1` 返回 0，service 172.049s，repository 53.330s，handler 37.679s，见 integration-full-38.log。
- 前端 `pnpm run test:run --maxWorkers=5` 返回 0，616 文件、4330 项通过，194.98s，见 front-full-39.log。
- 生产镜像 sub2api-dual-verification:d7c9064824 构建返回 0，#45 DONE 6.0s，见 production-build-10.log。
- 后续 9421a5c732 修复审计中大小写混合的 Base64 标记，`go test -tags=unit ./internal/modules/securityaudit` 返回 ok 0.387s。上述全量结果不覆盖此修复。
- 另核对五笔源提交的全部变更文件，与 d7c9064824 的对应文件 Git blob 相同，保留跨模块复核。参见 [图像审核等差异](review258.md) 和 [计价差异](review259.md)。另见 [密钥限额等差异](review256.md)。

### 密钥、模型和费用专项

以下各项使用独立快照，尚未在合并后的同一版本重跑全部检查。

- 6a5914c2b8 图片安全识别。unit 标签 service 过滤 ImageSafety|ImagesSafety|SevenDayWindowStats 返回 ok 0.125s，handler 过滤 Images_Safety|Images_NonSafety 返回 ok 0.251s。
- cb6bbff6e5 的 `go test -p 1 -tags=unit ./internal/application/service -run 'UpstreamModel|GrokSearch' -count=1` 返回 ok 0.303s，见 deepseek-sync-41.log。覆盖中转路径和解码后搜索数 0、3。
- e99e196eda 的 CNModelCatalog|GatewayModels|ModelsListCandidate 在 service 和 handler 返回 ok 0.144s、0.062s。Vitest 的 useModelWhitelist.cnCatalog 和 ModelWhitelistSelector 共 15 项通过。
- 5b9eadacde 的创建限额默认均为 0，媒体工作室豁免。单测 config 2.097s、service 15.280s、repository 0.637s、server 0.056s。独立库集成 3.473s，8 请求并发争取 2 个名额，仅 2 个成功。四套 Compose 和两套 IPv6 覆盖验证了 25 和 7 的透传。
- fa46c42007 的 cnfallback-1.log 暴露两条旧美元回退价断言。对照冻结 N 的 billing_cn_official_pricing_test.go 后，Kimi K2.7 Code 输入和输出每百万美元价为 0.95 和 4，MiniMax M3 为 0.30 和 1.20。cnfallback-2.log 返回 ok 0.593s。人民币开关另行处理。

### 人民币计费与简单模式

- b68ae2ebd4 的简单模式密钥消费窗口默认关闭。含 WebSocket 后续轮的定向单测 config 0.017s、service 0.338s、handler 0.077s，四套 Compose 透传通过。
- d0630242e5 按冻结 N 默认启用国产模型人民币价卡，旧实例未配置时也生效。关闭 cn_model_cny_pricing_enabled 可恢复美元回退。渠道显式价格保持原单位。修正测试分组后，切换币种复用了旧缓存，已将开关加入广场缓存键。cnyonly-4.log 中 service 0.327s、handler 0.067s 均通过。
- `go run -mod=mod github.com/google/wire/cmd/wire` 返回 0。unit 标签以 CNY|BuildSystemSettingsUpdates|APIContracts|UpdateSettings 过滤，cny-contract-2.log 中 service 0.111s、server 0.029s、admin 0.066s 全部通过。Vitest 设置与渠道展示 160 项通过，vue-tsc --noEmit 通过。前端使用模拟接口，未进行真实浏览器联调。

- 5bb489c1cf 拆分后续轮限额检查和设置文案。verify-front-43.log 中 `make test-frontend` 347 passed，`pnpm run build` 45.08s，仍有 500 kB 分块警告。46f832db71 更新审计覆盖测试以匹配后续轮准入调用，make-test-backend-44.log 中 `make test-backend` 返回 0，golangci-lint 输出 0 issues.

### #256 后续修复

- f5d3be2db7 的 AdminUpdateAPIKeyGroupID 单测返回 ok 0.032s，见 restricted-45.log。a8a6d9119b 的 RedeemPage.spec.ts 和 redeemDatasource 共 16 项通过。
- e32691b56a 的模型搜索桥接、别名与通配符回归返回 ok 0.555s，见 searchbridge-1.log。
- fa345614e8 增加图片 OAuth 工具不可用冷却，默认 30 分钟，范围 1–120。模拟仓储专项 service 1.721s、admin 0.119s、routes 0.052s，前端设置 235 项通过。未连接真实上游。
- review256.md 中已有实现按静态证据关联，未据此认定能力全部完成。

### 降级调度和统计

- b18ffeff1c 降级调度专项 service 0.234s、handler 0.054s。09a2ca67e7 的 unit 标签 ReasoningEffort 测试返回 service 0.079s、handler 0.039s，见 effort-46.log。
- 074c2dc891 的 integration 标签 WeightsRateByDuration 在隔离库 dual_run_46 返回 repository 3.503s，见 integration-ops-46.log。两条有效记录合计 200 tokens、5 秒，均速 40。
- [#216](review216.md) 与 [#227](review227.md) 分别复核 83 和 64 条，已核对来源集合。缺口仍待实现，静态定位不作为最终验收。

### #216 和 #227 首批修复

- c15bd78d49 的 ModelWhitelistSelector.spec.ts 14 项通过。4150f1533d 的 unit 标签 Ping 测试 config 0.019s、handler 1.926s，见 ping-47.log。并发排队 ping 设为 0 时禁用。
- 36ea3d8bd4 的 WebSearch|ResponsesToAnthropic|ResponsesEventToAnthropic 回归 apicompat 0.012s、service 4.981s，覆盖 JSON 和 SSE。a4bdf84b03 的 Gemini 单测 service 18.899s、handler 0.041s。两者未接真实上游。

- 1e746711c2 的 `go test -tags=unit ./internal/shared/apicompat -count=1` 返回 ok 0.131s，见 api-48.log。f02b2e1271 的 TestActiveFiveHourResetExcludesPreviousWindowCost 在隔离库 dual_run_49 返回 PASS 0.02s，repository 2.684s，见 integration-five-49.log。

- fcd57e9f6d 的 apicompat 包执行 `go test -tags=unit -count=1`，返回 PASS 0.117s。覆盖中途 system 消息转 developer 和流式函数调用 encrypted_content 补全，已有终态值优先。

### 周额度、压缩和结构化输出

- d9c3a759d4 的 Fable 单测 service 0.482s，ScopedFableRoundTrip 仓储测试 1.364s，见 fable-50.log 和 fable-repo-51.log。覆盖新版周额度中的显式零值。
- 7db9f64208 的 Gemini.*ResponseFormat|Gemini.*ResponseSchema 测试 0.116s。7dc167273b 的压缩重试及断连专项 11.986s，见 lite7038-1.log。
- 1dd0e45c5c 的 UsageFilters、UsageCleanup、UsageDetailDialog、UsagePage 和 UsageTable 测试通过 97 项。清理接口不支持原生压缩筛选，清理弹窗不发送该字段。

### 账号刷新、统计计价与网关错误

- 6bb0aa8dd8 的 make test-backend 返回 0 issues，make test-frontend 350 passed，构建 52.00s，见 make-test-backend-54.log 和 verify-front-54.log。刷新提醒回归 78 项通过。
- [#217 和 #220](review217.md) 中 b4e9dc874f 的 SchedulerMetadataAccount 测试 ok 0.053s。透传模型过滤的管理端仍待补齐。
- [#240 和 #257](review240.md) 的时间点计价与缓存分桶见 a890d08ebb。f2ce937156 补齐 SSE 心跳后错误回写和 Grok 错误码。首次编译发现测试引用不存在的上游函数，后续修正 Sol 价卡别名测试及扁平拒绝识别。合并专项 `go test -tags=unit -p 1 ./internal/application/service -run 'GatewayForwardErrorAfterKeepalive|Grok|Upstream|AccountStats|CacheWrite|MessagesCache|CodexVideo|ModelNotFound' -count=1` 返回 ok 14.968s，见 recover-59.log。未覆盖所有后续变更的全量验收。

### 透传模型过滤

- 23fbfe1596 接入创建、编辑和批量开关。默认关闭，启用后允许配置白名单或映射来源名。前端 `node node_modules/vitest/vitest.mjs run BulkEditAccountModal.spec CreateAccountModal.spec EditAccountModal.spec --maxWorkers=3` 返回 172 passed，见 model-filter-62.log。修正翻译语法及行数后，vue-tsc --noEmit 和变更文件 ESLint 均返回 0。未实测窄屏浏览器。

### 历史定位关联与后续轮策略

- #216、#227 的 119 条已复核记录补充本地提交关联，全部维持 adaptation-under-review、diff_review_closed=false、capability_complete=false。该批仅定位实现与待验证边界，不能作为完整实现证明。剩余未关联项为 W 37、N 176。
- Codex IDE 上下文在 5434d5fae0 已有覆盖。apicompat 的 Codex 定向测试返回 ok 0.014s，见 codex-64.log。此前 review227.md 的未找到描述已被此证据补充。
- WebSocket 省略模型时继承已选择模型执行推理强度策略，Messages 回退沿用强制 Fast 策略。独立快照 09915d253c 加四文件专项返回 service 0.335s。未连接真实上游。

### 原生流式和缓存绑定

- 418ae976b1 修复 WS 继承模型策略和 Messages 回退档位，独立快照专项 service 0.335s。
- 6919d4e693 的 Gemini 显式缓存绑定渠道限制专项 service 0.170s，见 gemchannel-1.log。生产逻辑已有覆盖，未改调度行为。
- a2d794dfbb 的 Responses 闲置超时及 Chat 读取边界刷新专项 23.651s，追加心跳后切号测试 5.283s。该批使用独立快照，尚未覆盖全部并行改动。
- [#267 和 #272 复核](review267.md) 保留未验证边界。未连接真实上游验证缓存生命周期。

- c5c79dddc6 常规检查 make test-backend 通过，lint 输出 0 issues.，make test-frontend 350 passed，pnpm run build 57.04s。日志 make-test-backend-65.log 和 verify-front-65.log。
- 062b515397 服务层 CodexModels|CodexFallback 通过 0.528s。5a995ab6f1 的三文件覆盖 c5c79dddc6 快照，AntigravityCompat 通过 2.708s。AntigravityUsage_AuthenticationStatus 通过 0.045s。以上专项不替代全量验收。

- b370d920b7 根目录 make test-backend 退出 0，lint 0 issues.，见 make-test-backend-89.log。此前 JPEG 缓冲断言和未用函数见 make-test-backend-84.log，凭据限流跨分钟失败见 make-test-backend-85.log。
- 同一提交 make test-frontend 31 文件 350 项通过。verify-front-85.log 缺少 common.restricted 已修正，verify-front-89.log 的生产构建因快照遗漏 docs/legal 失败。补齐同提交 docs 后 pnpm run build 通过 52.30s，见 build-front-90.log。

- 0c5dcfd44a 在 backend 运行 go test -p 1 -tags=unit ./... 退出 0，service 325.224s，见 unit-96.log。早期 unit-92.log 的 Ollama 上限失败已修复。前端首次 full-front-95.log 快照遗漏后端权限目录，完整快照 pnpm exec vitest run --maxWorkers=4 通过 627 文件、4422 项，见 full-front-97.log。CI 分片与发布工具验证见 review275.md。

### 最新交叉核对

- 57 个 W 普通提交在 RESOLUTIONS 中逐一关联。973 个 N 普通提交按 inventory/n-introductions.json 分为 599 个直接、163 个历史 PR、141 个 12 月历史 PR、57 个共享、13 个合并证据。共同提交复用 W 记录。所有 664 个处置记录的 SHA 和净差异摘要与冻结清单一致。历史 #7672 在来源内已撤销。关联覆盖不表示所有功能已验收。
- [综述和差异](review-finish.md)、[历史批次](review-history-final.md)、[汇总批次](review-final-batches.md)、[前端](review-ui-final.md)、[账号](review-account-inspector.md)。
- 4283f086a4 根目录 make test-backend 返回 0，lint 0 issues.，见 make-test-backend-125.log。隔离库 go test -tags=integration ./... -timeout 20m -count=1 返回 0，仓储 48.071s，见 integration-full-126.log。此前 121 未导入 strings、123 未用辅助函数、124 测试代理 DNS 问题均已修复。
- [迁移](migration-audit.md)补验 374 条空库和升级库同库重跑、混合读写及回滚。[保留项](retained-checks.md)补验支付恢复、渠道错误分类、监控迁移与平台额度。[协议](protocol-audit.md)补验视频禁用、重启、断连与单次结算。
- 18869a84d1 前端 641 文件 4461 项全部通过，full-front-116.log。128c08f5a6 通过 make test-frontend 和生产构建 51.21s，verify-front-122.log。9b2b859fcc 的本地生产镜像构建退出 0，production-build-132.log 中 #45 DONE 6.1s。

### 本地 main 集成快照

集成提交 f26b05f8757fc20ff1c9b78003cd3f36d75807bb。Windows 工作区使用独立 Git 归档，Docker Go 1.27.5、Node 24、pnpm 11.17.0。后端 Git 树 79e8ddf0ebaad6059fbd6a4741f0a4352c568cc6 与 48355f27a0 完全一致。下表所有命令退出码为 0。

| 任务 | 工作目录与命令 | 关键输出与日志 |
| --- | --- | --- |
| 1/8 来源 | 根目录 `py -3 diagnostics/dual-upstream-20261218/inventory/map_introductions.py` | direct 599，previous-pr 163，previous-pr-20261215 141，shared 57，merge-evidence 13，未归属 0 |
| 2/8 协议 | backend 下 [协议专项](protocol-audit.md)，追加 ToolSearch、CodexOAuthPreservesDeveloperPrefix、NormalizeCodexAdditionalUntrustedContext 和 apicompat | protocol-140.log 798 顶层 PASS，race-137.log 的视频、JSON、兼容转换均 ok，jsonx_std 两包 ok |
| 3/8 视频 | backend 下 `go test -tags=unit ./internal/transport/http/server/routes -run GatewayVideoRead -v -count=1` | video-accept-3.log 13 项，断连重复 20 次成功。video-accept-4.log 新增 4 项 race 通过。视频服务端暂存仅支持非流式，客户端工具有 JSON 与 SSE，普通管理路由没有 WS 协议 |
| 4/8 计费与调度 | backend 下 `go test -p 1 -tags=unit ./...` | unit-144.log service 331.117s，含账号归属、冷却、预留和计费测试 |
| 5/8 管理端和通知 | 根目录 `make test-frontend`，frontend 下 `pnpm exec vitest run --maxWorkers=4`、`pnpm run build`，backend 下 `go test -count=1 -v ./internal/modules/adminnotify/...` | verify-front-141.log lint 和 typecheck 通过，350 passed，built in 48.89s，存在分块体积警告。full-front-142.log 642 files、4466 passed。notify-146.log 10 PASS，含停止排空、重试及跨天报表 |
| 6/8 部署 | 根目录 `git archive f26b05f875` 输出 tar 为 `docker build --progress=plain -t sub2api-dual-verification:f26b05f875 -` 输入 | production-build-143.log #45 DONE 8.6s。mixed-128 和 mixed-129 空库及升级库重跑摘要一致。迁移树 d2548849c867d3cc86c3b9951e7b1fd179960bb3 未变 |
| 7/8 全量 | 根目录 `make test-backend`，backend 下 `go test -tags=integration ./... -timeout 20m -count=1` | make-test-backend-138.log 0 issues.，integration-full-139.log service 180.765s、repository 51.435s，隔离库 dual_run_139 已清理 |
| 8/8 合入 | 根目录 `git merge --ff-only --quiet sync/dual-upstream-20261218`、`git diff --check c0c7121fc..HEAD`、`git ls-files -u` | 本地 main 到 f26b05f875，差异检查退出 0，无未合并路径。新增文件名和常见密钥模式扫描无命中，未推送 |

首轮失败记录保留在本地。unit-115.log 的重复模型冷却已由 e4fd03a442 修复，make-test-backend-136.log 的测试管道关闭由 48355f27a0 修复。账号侧栏与分时显示见 [账号检查](review-account-inspector.md) 和 [分时定价](review-plaza-time.md)。

### OAuth、模型和断连复验

- `7390b662fd` 下 `go test -tags=unit -p 2 -count=1 -v ./...` 退出 0，见 unit-proof-163.log。邮箱身份冲突回归通过，耗时 0.02s。隔离集成测试 `go test -tags=integration ./...` 退出 0，仓储 51.466s，见 integration-full-165.log 及 [OAuth 条件写](oauth-cas-audit.md)。
- `3a35469ae2` 只调整 401 用例位置。`make test-backend` 退出 0，输出 `0 issues.`，见 make-test-backend-166.log。生产镜像构建输出 `#45 DONE 6.7s`，见 production-build-167.log。
- `py -3 inventory/verify_acceptance.py` 从本目录执行，使用本地 unit-proof-163.log 和 ffmpeg-160.log。核对 664 条冻结摘要和提交祖先关系，W 57 条共匹配 189 次测试引用，见 [测试索引](inventory/w-regressions.json)。替代用例和后续撤销以脚本映射为准。另见 [模型与视频](w-model-proof.md)。
- `py -3 inventory/n_test_delta.py` 按当前 HEAD 生成 [N 测试名称差异](n-test-delta.json)。同名不能证明语义一致，异名也可能来自本地表驱动用例或包拆分。该文件仅用于定位后续审查范围。

### 工作区查询、计数、归档和支付

- c4cc74e5c2 的 `go test -tags=unit ./internal/application/service -run 'WorkspaceRouting|OpenAIDispatch|OpenAIOAuthDispatch' -count=3 -v` 通过，0.280s。首个调用和等待者分别取消，剩余请求能得到路由。见 dispatch-169.log。
- 238ec5c2b3 的 `go test -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'CountTokens|InputTokens' -count=1 -v` 通过，0.102s 和 0.065s。两种入口在取消后均未写响应。见 count-170.log。
- 38e16f63f8 的 [月度归档](backup-proof.md) 54 项通过。a878e1913a 的 [支付恢复](payment-proof.md) 121 项通过。保留本地已验证迟到款默认恢复，环境变量显式设为 false 才启用 30 分钟限制。
- 本轮关闭邮箱身份冲突及四笔月度归档修补的独立验收。剩余 611 条 adaptation-under-review 见 RESOLUTIONS.json，一项功能可能涉及多笔提交。OAuth 共享发现已覆盖，临时刷新错误分类的后续验证见下节。
- 15935d3975 的 `go test -tags=unit ./internal/application/service -run "OpenAI401|Unauthorized|AuthRecovery|TokenExpired|OpenAIWS" -count=1 -v` 通过，297 项，15.317s。见 auth-173.log。共享凭证和影子账户共用同一请求内的刷新次数，独立凭证和下一次请求不受影响。

- 0c0f216cdf 的 `go test -tags=unit ./internal/application/service -run "WSFallbackShares401Budget|WSRefreshPrincipalChange|WSDial401" -count=1 -v` 通过，0.135s。两次 WebSocket 握手和一次 HTTP 发送均返回 401，模拟颁发方只收到一次刷新，见 ws-174.log。

- a878e1913a 的 `make test-backend` 返回 0，lint 输出 `0 issues.`。全量 `go test -tags=unit ./...` 返回 0，service 323.642s、routes 8.050s，见 make-test-backend-171.log 和 unit-172.log。之后 401 改动仅执行上述专项。

### 96d091100d 刷新错误分类

- `go test -tags=unit ./internal/application/service ./internal/infrastructure/repository -run "Refresh|OpenAIOAuth|TokenExpired|AuthRecovery|OpenAIRefresh|WSFallbackShares401Budget" -count=1 -v` 退出 0，414 个顶层 PASS，service 12.029s、repository 0.117s，见 issuer-177.log。首次失败来自旧用例要求错误包含响应原文。现在验证状态码、允许的错误代码、Retry-After 和原文脱敏。
- 普通、透传、两种计数接口分别模拟工作区 IP 拒绝、429 和 503。过期令牌刷新失败不发送计数请求，临时错误中即使出现 invalid_grant 也不当成凭证永久失效。
- 两个跳过项中，单独创建临时 Redis 后运行 `go test -tags=unit ./internal/infrastructure/repository -run ^TestOpenAIOAuthGatewayRateLimitCacheAgainstRedis$ -count=1 -v`，PASS 0.01s，见 redis-178.log。外部账号实测仍跳过。本次没有重跑全量构建。

### 取消、续接与账号变量

- 22e2ce0a11 执行 `go test -tags=unit ./internal/application/service -run "OpenAIOAuthDispatch|DesktopDeviceCheck|OpenAIDispatch|FirstOutputHeaderGuard|Prewarm|WorkspaceRouting" -count=1 -v`，69 项 PASS，0 SKIP，0.835s，见 dispatch-181.log。普通及透传的流式、非流式请求在凭证读取、发送前和发现后取消不再产生 502 或错误的上游耗时。已接收请求保留 4 个输入及 2 个输出 token。401 刷新中取消不重发，未取消时仅重放一次。
- 首轮 dispatch-179.log 复现了取消分类丢失和响应 ID 为空。第二轮 dispatch-180.log 的三个旧测试依赖缺少设置服务时默认改写 user 角色。现与冻结 N、本地设置默认一致，保留 user，并显式开启旧行为测试重连。长对话 189000 字符保持原角色和内容，使用预热 ID 续接，最终 ID 写入 RequestID 和 ResponseID。模拟 WS，未联网。
- 26c57c39d4 的 [账号请求头变量](header-proof.md) 后端 25 项、前端 97 项通过。按源提交分别闭合 06d3b014fa、a47e63b3c8、3d694092fe，跨域提交 23ef41e467 仍在审查。

- 22e2ce0a11 扩展回归 `go test -tags=unit ./internal/application/service ./internal/transport/http/handler -run "OpenAIWS|OpenAIGatewayService|OpenAIPassthrough|OpenAIOAuthDispatch|WorkspaceRouting|CodexPrewarm" -count=1 -v`，842 个顶层 PASS，零 SKIP，service 70.176s、handler 0.098s。见 gateway-182.log。

### W 独立小改动验收

- 068165ae8 新增的七行断言及夹具均已迁入 openai_gpt63_test.go。unit-proof-163.log 的 mapped_OAuth_group_preserves_Astra_presets 子项 PASS，检查 ultra、xhigh 与 v2。
- ec29d716b 新增的六行导入及等待逻辑均在 platform/middleware/rate_limiter_integration_test.go。Redis 等待就绪日志和 6379 内部端口，十秒超时。integration-full-165.log 对应包 4.613s 通过。
- f168dfea4 的 manifest 链接在 frontend/index.html 及本地 webassets/dist/index.html 各出现一次。源码、构建产物的 manifest.webmanifest 均包含根作用域与 standalone 模式。验收范围为静态交付，未在 iOS 真机点按。

### 独立搜索预留

c6c6cc672d 修正 Alpha 每次与 X 每千次的计价差异。两类独立搜索按基础倍率预留，剔除模型 token 费用。固定模式保留固定预留。见 [83 项专项](inflight-proof.md)，含 10 个冻结 N 用例。随后补充入口、真实 Redis 和备用金额回归，详见同一验收记录。

### 额度、用量和预留复验

[国产平台额度](cn-quota-proof.md) 53 项通过，覆盖智谱团队、429 重置与 Kimi 冷却。[用量前端](usage-ui-proof.md) 13 文件 114 项通过，修正旧筛选和页面销毁后提示。[余额预留](inflight-proof.md) 18 项集成与 38 项专项通过。本批闭合 W 六笔、N 两笔，剩余 597 条仍待复核。

### 旧调度器、模型与协议

本轮闭合 W 22 条，剩余 W 25 条、N 550 条。详见[调度和模型](scheduler-model-proof.md)、[协议转换](bridge-proof.md)及[账号探测](provider-proof.md)。ca92c75059 扩展候选快照变化后的排除与释放测试，3e87e65643 将 Cline 推荐模型查询限定为官方 HTTPS 主机。未连接真实供应商。

### W 最后一批能力复核

本轮关闭 25 条 W 审查记录。W 57 条中 56 条适配，1 条保留本地版本。N 仍有 550 条待核对。仅作本地验证，当前补丁尚未重跑最终全量门禁。

- [支付标题、清理范围和导入](frontend-final-proof.md) 91 项。9b65636bb6 保留未识别计费类型数字。
- [推理强度和模型档位](effort-model-proof.md) 后端 51 项、用量表 35 项，2ded1c9785 补入口、出站和用量视图联测。
- [断连和流式中断](drain-final-proof.md) 122 项。bfe86823a2 保持非流式请求的用户和账号槽位直到排空结束。
- [视频与开关](video-final-proof.md) 覆盖此前缺少的调度、逐轮定价、所有者、配置和缓存投影验证。

### 缓冲用量、搜索计费与被动健康

- [缓冲重建](buffered-final-proof.md) 90 个顶层测试通过，八条变更新增的 40 个测试名全部通过。另补 [Anthropic 观测](anthropic-observation-proof.md) 16 个路径与状态组合。
- [缓存 totals](cache-total-proof.md) 在当前服务快照复跑为 88 PASS，包括 44 个源新增测试。xAI 每千次计价与搜索计数另有来源链交叉验证。
- [被动健康](plaza-passive-proof.md) 补上 disabled 配置下迟到快照不再回填的前端回归。12 条来源摘要与机器台账逐项一致。多节点限制已写明。

这批额外关闭 37 条 N 处置记录。仍有 513 条 adaptation-under-review，详见 RESOLUTIONS.json。

- [Anthropic 观测](anthropic-observation-proof.md) 100 个顶层测试通过，补齐原生 Messages 服务档位、Chat 回退响应模型和 CN 兼容端点归因。

本批为七条已映射 Anthropic 来源补充原生路由及 Chat 回退观测证据。

### Bedrock 错误处理

4b78e4d2fc 对照 N 23ac69a021，补齐 15 个源回归。bedrock-218.log 复现两项内容过滤错误返回 502。修复后执行 `go test -tags=unit ./internal/application/service -run Bedrock -count=1 -v`，bedrock-219.log 记录 81 个顶层 PASS、无跳过，0.062s。上游返回 500、502、503、504 且命中 Bedrock 内容过滤标记时，客户端收到 400 invalid_request_error，不换号、不处罚账号。普通服务端故障仍可换号。另覆盖 429 模型冷却、调度键、临时规则优先级与断流用量保留。使用模拟上游，未连接 AWS。

5c96ee4d2 的 Bedrock 兼容开关由 channelFormCodec.ts 写入渠道级布尔值，关闭时明确发送 false，读取时仅接受 true，与 channel.go 一致。frontend 下执行 `vitest run src/features/admin-channels/__tests__/ChannelsPage.bedrockCompat.spec.ts src/features/admin-channels/__tests__/channelFormCodec.spec.ts`，bedrock-ui-220.log 显示 2 文件 27 项通过。使用模拟接口。

### 渠道与服务档位

[渠道价格和服务档位复验](tier-final-proof.md) 记录 12 条 N 来源及对应命令。a9b7b2befa 补套餐授权、计费倍率、推理强度拒绝和模型映射回归。未改变生产费率。剩余 N 499 条待核。

### 额度、管理密钥和计价

[额度和免费 Fast](quota-fast-proof.md) 复核五条来源，[管理密钥策略](admin-policy-proof.md) 复核纯策略及未使用枚举清理。保留显式账号类型要求。[分组倍率与 RPM](rate-sync-proof.md) 只验证 93e66aaeec 的仓储部分，未关闭整个提交。N 余 492 条待审查。

### 国产模型计价

[国产模型计价与高峰例外](cn-final-proof.md) 覆盖 8 条 N 来源。9285baeab4 修复 DeepSeek 账号统计高峰价，debf7fa802 加入低谷日期并同步模型广场。剩余 N 484 条待审查。

### 2026-12-21 网关与迁移复核

本地 main 到 4f6157b961。本批复核 36 条，34 条适配，保留显式 none 计价与 Fable 提前恢复开关两项差异。N 还剩 448 条 adaptation-under-review。证据见 [网关](gateway-245-proof.md)、[工具 schema](schema-final-proof.md)、[推理倍率](effort-price-proof.md)、[兑换](redemption-proof.md)、[站点迁移](site-final-proof.md) 和上文 Fable 日志。

aab4b1af66 生产镜像构建成功。make-test-backend-246 和 integration-full-249 发现旧 WS 回归允许重复续接 ID。4f6157b961 将合法重试和重复字段拒绝放在同一会话依次断言，go test -tags=unit ./internal/application/service -run PreviousResponseNotFoundRecovery -count=3 -v 通过，0.098s。全量复测另记。

### 2026-12-21 流式用量、启动和分组限速

本地 main 到 a96cf67a7c，新增 22 条适配，N 待复核 426 条。查阅 [路由与流式回归](routing-next-proof.md)、[价格与限速](pricing-next-proof.md)。已核验 664 条摘要和祖先，W 测试引用 189 条。仅按测试名统计的差异为 249 文件 499 项，用于定位后续复核。

前端 make test-frontend 通过，关键测试 350 passed，pnpm run build 用时 1m 50s。首次全量测试的临时快照缺后端权限目录，见 verify-front-251.log。以 8d57c1dcf6 完整源码重跑 pnpm --dir frontend exec vitest run --maxWorkers=4，642 文件 4481 项通过，257.04s，见 full-front-255.log。

### 2026-12-21 订阅、媒体和协议复验

本地 main 到 e61fe1658f。本批从 426 条待审查记录降至 357 条，63 条适配，6 条保留本站范围。参见 [界面](ui-next-proof.md)、[订阅事务](subscription-db-proof.md)、[数据库](db-next-proof.md)、[WS](ws-next-proof.md)、[定价](pricing-more-proof.md)、[媒体](ark-next-proof.md) 与 [工作流](workflow-next-proof.md)。

8d57c1dcf6 的 make test-backend 通过，0 issues.。899a8c205c 的单元和集成全量通过。front-264.log 首次未同步动态语言键清单，已由 8f4a847a52 修正。Docker Desktop 无响应，用户授权重启，263、265、266、267、268 日志均为中断记录，退出 125。重启后四个原有服务全部 healthy。codec-270 双模式已通过。中断前的测试结果不计作新代码验收。

### 2026-12-21 用量、Codex 和支付复验

a92386c3d2 的 make test-backend 退出 0，0 issues.。go test -tags=unit -p 1 ./... 退出 0，service 331.336s。go test -tags=integration -p 2 ./... 在仅限内部的网络上仓储通过 69.121s，TLS 测试因 DNS 失败。使用可出网的专用网络和独立 PostgreSQL、Redis 复跑，TLS 5.735s，仓储缓存命中，整体退出 0。见 make-test-backend-275、unit-276 和 integration-full-277、278。首次布局检查超限见 274，已将选项组装移入准备函数。

本轮 53 项复核，N 尚有 304 条待查。参见 [用量](usage-more-proof.md)、[Codex](ws-more-proof.md)、[支付](payment-more-proof.md)、[风控与窗口](policy-more-proof.md)、[前端](ui-next-proof.md)。61ae745e1e 前端全量 4487 passed。随后补充的压缩文案另有 82 项回归。

### 2026-12-21 模型协议、媒体工坊和重试

本地 main 到 f322db3ac1，本批按来源去重后复核 71 条，N 待复核 233 条。详见 [协议](protocol-more-proof.md)、[媒体工坊](studio-more-proof.md)、[监控](monitor-more-proof.md)、[Gemini](gemini-more-proof.md) 和 [容量重试](stream-more-proof.md)。重新比对 664 条摘要及本地祖先。上游单独出现的 456 个测试名用于排查，不能直接等同能力缺口。

43b745805f 前端 643 文件 4485 项通过，关键测试 350 项，构建用时 2m 2s。3cdfcc486a 的 Antigravity 两包 207 项通过。20ec99396f 的容量及 HTTP 408 定向测试 264 项通过。后续批量编辑和多分组修改另行复验。

### 2026-12-21 调度缓存与管理端复验

本地 main 到 25c67bba4b。新增 25 条复核，N 待复核 208 条。见 [调度和请求超时](scheduler-more-proof.md)、[管理权限及审核](admin-more-proof.md)。5220a37de0 全量 go test -tags=unit -p 1 ./... 退出 0，routes 8.237s。937c5e97f9 的网关专项通过 19 项。f322db3ac1 前端全量 643 文件 4489 项通过，后续 Exa 设置需复验。

### 2026-12-21 用量、探测和调度复验

本地 main 到 0e1e659be9。N 待复核 150 条。见 [管理界面](ui-more-proof.md)、[CI](ci-more-proof.md)、[工作区](workspace-more-proof.md)、[探测](account-more-proof.md)、[向导](provider-more-proof.md)。前端全量 4494 项通过后发生页面卸载异常，8e100fc52f 修复后 KeysPage 30 项通过。后端全量在隐私筛选测试替身触发空指针，5e7c22aa17 修复后 legacy 和 advanced 均通过。全量复验尚未结束。

### 2026-12-21 调度、窗口计费与网关解析

本地 main 到 d91f347a11，N 还有 128 条待复核。新增 22 条处置，见 [调度](scheduler-more-proof.md)、[工作区](workspace-more-proof.md)、[网关解析](gateway-review-2.md)、[费用与用量](billing-review-2.md)、[构建](ci-more-proof.md)。9c8649745b 的 make test-frontend、构建及 Vitest 全量 644 文件 4498 项通过。ca396d46cd 的 go test -tags=unit -p 1 ./... 退出 0，make test-backend 在 lint 检出两处类型断言未检查，8c78283175 已修复。d91f347a11 后端全量与隔离集成仍待收取。

### 2026-12-22 协议与费用专项

本地 main 到 e2c5661d9a。N 待复核 70 条。相对 ee22ee109e 新增 58 条处置，其中保留本地策略的条目仍单列。证据见 [成本](cost-check.md)、[协议](protocol-check.md)、[补充协议](protocol-check-2.md)、[配额](quota-check.md)、[图片与流式](image-check.md)、[页面](ui-check-3.md)、[档位](tier-check-3.md)。d91f347a11 的 make test-backend 返回 0 issues，隔离集成 routes 8.088s。2340bb8cff 前端全量 644 文件 4517 项通过。后续全量复验仍在执行。

### 2026-12-22 双上游复核进度（0df4d83c14）

N 的 664 条记录中 565 条适配、18 条待复核。37 条本地策略、24 条版本保留、19 条审查记录及 1 条空补丁单列。模型广场、用量汇总、持久化结算和重试分类在合并前已经存在。此次补强快照隔离、批量扣费、重建中断恢复及跨协议重试。具体见 [计费](billing-last.md)、[网关](early-last.md)、[广场](plaza-last.md)、[管理与协议](late-final.md)。

- backend 下 go test -tags=unit -p 1 -count=1 -v ./internal/application/service ./internal/transport/http/handler 按工具重试、WS、额度和模型过滤，focus-375 两包通过，19.490s 和 14.282s。
- backend 下 go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository 按汇总、结算和分区索引筛选，integration-full-377 通过，14.720s。Gemini 跨实例缓存增量计费 integration-full-380 通过，4.724s。
- 前端 front-373 类型检查暴露 VueUse 无 cancel 方法，89b92a183d 已改为回调执行前检查卸载状态。全量验收仍在进行。

## 8. 最终验收清单

勾选项已在相应源码检查点验证。日志记录工作目录、精确源码 SHA、命令、退出码、关键输出和环境。失败首次记录必须保留，基线存在的失败另列影响范围，不能记为 PASS。

- [x] 两个来源窗口全部入账，共有项关联到唯一实现，所有未完成能力明确列出。未完成项存在时整体不能宣称完整合并。
- [x] `make check-docs` 通过，新增专题加入 docs/README，修改目录的职责与契约文档同步。
- [x] 根目录 `make test-backend` 通过。该目标包含后端测试及 lint，不能用小范围测试替代。
- [x] 在 backend 运行 `go test -tags=unit ./...` 通过，确保带 unit build tag 的配额等用例实际执行。
- [x] 根目录 `make test-frontend`，frontend 下的 `pnpm run typecheck`、`pnpm run lint:check` 和 `pnpm run build` 通过。
- [x] 在 backend 运行 `go test -tags=integration ./...`，使用隔离 PostgreSQL/Redis 验证迁移、结算、并发和缓存。先读仓库测试环境说明，禁止借用生产或共享库。
- [x] 使用仓库部署流程完成后端和前端生产构建。涉及 Ent/Wire 时执行 `cd backend` 后 `make generate`，审查并提交应有生成结果。
- [x] 对新增及受影响功能分别验证 JSON、SSE、WebSocket，无法适用的组合注明协议原因。视频默认关闭、开关继承、断连计费、重放与额度释放均有证据。
- [x] 迁移完成空库安装、基线升级、幂等重跑及混合版本兼容验证。失败回滚演练使用隔离数据，回退二进制不盲目执行 Down SQL。
- [x] 本地保留项回归通过，包括 Ollama Cloud 保存设置、多模态监控、支付恢复和渠道错误统计。
- [x] `git diff --check` 通过，没有未解决冲突、密钥或临时日志误入提交。
- [x] PORT_PROGRESS 按本轮单独追加记录，保留历史事实。验收后的集成 SHA 已合入确认的目标分支，报告中列出实际 SHA 和逐项命令输出。

Windows 宿主无 Go 时使用仓库 Docker 流程及 Go 1.27.5。不要把本次已通过的旧测试当作合并后验收。本轮推送和发布不包含在“编写合并文档”中，后续执行时按用户授权范围处理。

## 9. 交付

集成分支 sync/dual-upstream-20261218 已快进合入本地 main，合入点 f26b05f875，后续修补直接提交到本地 main。未推送、部署或发布。来源复核结果及保留差异见[交付记录](delivery.md)和[进度](PROGRESS.md)。
