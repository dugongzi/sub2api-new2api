# 模型广场被动健康验收

冻结 N `bf5be384a8fe050be86a554b4c9f37468a96f8cc`，本地起点 `aa621e09a6`。RESOLUTIONS.json 中 N 的 reason 以 Plaza passive 开头的 12 项均可闭合。逐项执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，按原始输出字节计算 SHA-256，与台账逐项一致。下表列摘要前 12 位。

已有实现为 `b8a6f6c8e67105851d6a574a358a85f5ae086b7b` 和 `7fd3f9cbabd64095ab3e04568627364fc66fe4e1`，本地提交 82e45a8b98 清除停用后到达的迟到健康快照。本地后端沿用 application/service 类型，冻结 N 采用 modelhealth、domain 和 ports 拆分。仓储聚合 SQL 与冻结版本一致。分区索引创建使用本地 pgsql 标识符转义。

| N 来源 SHA | 净差异摘要 | 闭合依据 |
| --- | --- | --- |
| `96e0ea1c6a473a1ae0f6ca17b0f15993338869a4` | `909457078991` | 被动健康接口、分组与模型状态、成功率、延迟、吞吐、媒体耗时和六小时趋势。服务状态机、可见性、真实仓储聚合、前端健康徽章及指标排序均有测试。 |
| `e7d20af5192c9bae45945038e373db8b1a782caf` | `0675e22a41c1` | 仓储窗口和六小时聚合排除没有模型名的日志。新集成夹具包含无模型的付费成功和 502，组样本仍为 10，未创建空模型。 |
| `fc705fec687df60b412bf7c0ca0a3754b6497ca0` | `c5f6d852496c` | 首字时间大于零才能进入纯生成 TPS。新增 5000 token、TTFT=0 的付费成功，参与成功数但不改变 100 tok/s。 |
| `7356340e9febf206150b935cccddad14aa1c2bfa` | `ae64f4f9324f` | GROUPING SETS 按请求合计组中位数。真实 SQL 断言 1250 ms，UsesGroupRollupMedian 验证跨模型按组中位数 950 ms 而非平均各模型中位数。状态机验证 15/60 分钟回退。 |
| `272aba9f84781cc3eb2aeedd4d03938cbc5e992b` | `62500208b05d` | Ops 关闭时 DisabledDoesNotReadRedisOrLogs 验证缓存和仓储均零访问。补齐前端早到、迟到快照均不覆盖明确关闭标志。 |
| `e44013cccb0a1d1826ca52c0ae673290392325fd` | `fc4847fad910` | 分组工作台过滤不健康及降级组。本次增加组内有健康模型时仍排除整个组、撤销筛选后恢复的断言。 |
| `6d147bb4b749abc2ce30cb4e434acad325401a01` | `0ac345922454` | 目录与工作台共享 ModelPlazaContent 的分组和模型过滤。两种视图用同一组夹具验证，保留 URL healthy 状态。 |
| `d91cb72f2170cbe63f5fb8310ca456fb47b6bcb6` | `628237e161b4` | 新增 NoTTFTLeakIntoShortWindow 验证有无 rollup 两种输入，15 分钟样本足够但无延迟数据时不会回填一小时延迟和 TPS。 |
| `ec52cbe9f8b47e0fc85a4f03bb46453e39892178` | `402825253f14` | Redis 访问经 ModelPlazaHealthCache 接口及基础设施仓储实现。集成测试验证真实序列化往返、不同客户端读取共享快照和租约。 |
| `d3385734a8da45402772dcc784d8a9b34a660609` | `54c456e85562` | 冷启动、单次刷新、失败保留旧快照、租约、分区索引与目录权限均有对应测试。保留组内未上架观察指标，按调用者可见组过滤。集成确认 PostgreSQL 分区父索引和两个叶索引有效。 |
| `93ee854387a8461ad3fc5e32a49f9301e0235ed9` | `c6042917ce22` | 文档来源。按本地布局补充 model-plaza/README.md 及本验收记录，说明窗口、隔离、开关、共享租约和失败处理。未复制上游历史负载基准或其独立台账。 |
| `b90204ce447f19556f356d66b6d5d9fdf370f8c3` | `dc82b07a6e08` | WorkerEnabledResolved 已接入，四份部署 compose 透传开关。真实 Redis 验证 worker=true 和 auto 共享租约、false 仅消费快照。Ops 默认配置与冻结源一致。 |

## 真实 PostgreSQL 和 Redis

使用新建的内部网络，不对宿主发布端口。两名候选 worker 和一名 API 专用节点为同一测试进程中的独立服务实例，使用不同 Redis 客户端以及真实 PostgreSQL 仓储。验收覆盖一次窗口扫描、API 专用节点零次扫描、租约和快照正 TTL、可读取共享结果。不声称做过跨物理机压测或长期故障转移验证。

仓库根目录 PowerShell 执行以下命令，验收后已移除本次临时容器和网络。

```powershell
docker network create --internal plaza-proof-aa621e
if ($LASTEXITCODE -ne 0) {exit 1}
docker run -d --rm --name plaza-proof-pg-aa621e --network plaza-proof-aa621e --network-alias pg -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=plaza postgres:18-alpine
docker run -d --rm --name plaza-proof-redis-aa621e --network plaza-proof-aa621e --network-alias redis redis:8-alpine
docker run --rm --network plaza-proof-aa621e -e SUB2API_TEST_EXTERNAL_POSTGRES_DSN=postgres://postgres@pg:5432/plaza?sslmode=disable -e SUB2API_TEST_EXTERNAL_REDIS_ADDR=redis:6379 -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'cp -a /repo/backend /tmp/backend && cd /tmp/backend && gofmt -l internal/infrastructure/repository/model_plaza_health_repo_integration_test.go && go test -p 1 -tags=integration ./internal/infrastructure/repository -run ^TestModelPlazaHealth -count=1 -v'
docker stop plaza-proof-pg-aa621e plaza-proof-redis-aa621e
docker network rm plaza-proof-aa621e
```

```text
--- PASS: TestModelPlazaHealthIndexMigration_PartitionedUsageLogs (0.04s)
--- PASS: TestModelPlazaHealthRepository_Integration (0.17s)
--- PASS: TestModelPlazaHealthRepository_SharedWorkerSnapshot (0.03s)
PASS
ok  github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 3.788s
```

## 单元和前端

仓库根目录执行：

```powershell
docker run --rm -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'cp -a /repo/backend /tmp/backend && cd /tmp/backend && gofmt -l internal/application/service/model_plaza_health_service_test.go && go test -p 2 -tags=unit ./internal/application/service ./internal/transport/http/handler ./migrations -run ''Plaza|FilterSnapshotByVisibleGroups'' -count=1 -v'
```

47 个顶层 Test 通过，未见跳过，三包返回如下。

```text
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.079s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler 0.034s
ok  github.com/DR-lin-eng/sub2api-no2api/migrations 0.003s
```

在 frontend 下执行，新增停用场景修复前为 `Tests 2 failed | 2 passed (4)`。明确返回 health_enabled=false 后清空已到的快照，忽略迟到快照，保留价格和旧节点兼容。修复后结果如下。

```powershell
.\node_modules\.bin\vitest.cmd run src/features/model-plaza --maxWorkers=3
.\node_modules\.bin\vue-tsc.cmd --noEmit
.\node_modules\.bin\eslint.cmd src/features/model-plaza
```

```text
Test Files  6 passed (6)
     Tests  73 passed (73)
  Duration  3.34s
```

类型与 ESLint 退出 0，gofmt -l 两个变更文件均无输出。定向 git diff --check 退出 0，README 有换行转换提示。Docker golang:1.27.5 下 make check-docs 输出 Documentation checks passed.
