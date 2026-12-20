# 用户兑换记录分页专项

冻结 N `bf5be384a8`。本地起点 `633cee8b1e`。以下两项用 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 的原始字节重算 SHA-256，均与 RESOLUTIONS.json 匹配。工作区补丁未提交。

| 来源 | 闭合依据 |
| --- | --- |
| `f557e338f3c1c52b18c4e3f9289bf93fa90fb8e5` | 可闭合。已有 `8df2390cca`、`095738f467` 和 `5c261585f6`。未传分页字段返回最近 25 条数组，分页默认 1/20，每页最多 100，拒绝非法参数、重复分页字段和越界偏移。只使用已认证用户。SQL 合并使用记录与该用户无使用记录的旧兑换码，先计数后 LIMIT/OFFSET，保留重复使用。补齐相同时间跨来源按兑换码 ID 降序、同码再按使用记录 ID 降序，空时间最后。SQLite 与 PostgreSQL 复用同一夹具验证逐页、按类型筛选、越界空页、重复码及其他用户隔离。 |
| `274acbffb95f5fa87e2939ac3444a4643373f095` | 可闭合。`a8a6d9119b` 保留小于一页时的选择器，排除超过 100 的选项，恢复可用页大小。切换失败保留原有行和页大小，仅成功请求写入偏好。另验证旧请求乱序到达不会覆盖新页面。 |

相邻 `4ec5728811` 的兑换页失败提示与重试、短码显示已补。首屏失败不会再伪装成空历史。已加载列表翻页失败仍可导航。本批不据此关闭该跨域来源或 `46e6c44ddf`。

## 改动文件

- backend/internal/infrastructure/repository/redeem_code_repo.go
- backend/internal/infrastructure/repository/redeem_history_pagination_test.go
- frontend/src/features/billing/presentation/pages/RedeemPage.vue
- frontend/src/features/billing/__tests__/RedeemPage.spec.ts

## 验证

首轮直接使用并行工作区，遇到无关文件 `internal/application/service/openai_gateway_chat_completions_anthropic_native.go:14:2: "encoding/json" imported and not used`。未改该文件。改用固定基线的 git archive 加本批两个后端文件，在独立 Docker 临时目录验证。PostgreSQL 与 Redis 使用独立内部网络，未访问运行中的业务数据。

仓库根目录 PowerShell 实跑：

```powershell
docker run --rm -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'git -c safe.directory=/repo -C /repo archive 633cee8b1e backend | tar -x && cp /repo/backend/internal/infrastructure/repository/redeem_code_repo.go /repo/backend/internal/infrastructure/repository/redeem_history_pagination_test.go /tmp/backend/internal/infrastructure/repository/ && cd /tmp/backend && go test -p 2 -tags=unit ./internal/transport/http/handler ./internal/infrastructure/repository -run ''RedeemHistory|RedeemRecentHistory'' -count=1 -v'
docker network create --internal redeem-proof-633cee
if ($LASTEXITCODE -ne 0) {exit 1}
docker run -d --rm --name redeem-proof-pg-633cee --network redeem-proof-633cee --network-alias pg -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=redeem postgres:18-alpine
docker run -d --rm --name redeem-proof-redis-633cee --network redeem-proof-633cee --network-alias redis redis:8-alpine
docker run --rm --network redeem-proof-633cee -e SUB2API_TEST_EXTERNAL_POSTGRES_DSN=postgres://postgres@pg:5432/redeem?sslmode=disable -e SUB2API_TEST_EXTERNAL_REDIS_ADDR=redis:6379 -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'git -c safe.directory=/repo -C /repo archive 633cee8b1e backend | tar -x && cp /repo/backend/internal/infrastructure/repository/redeem_code_repo.go /repo/backend/internal/infrastructure/repository/redeem_history_pagination_test.go /tmp/backend/internal/infrastructure/repository/ && cd /tmp/backend && gofmt -l internal/infrastructure/repository/redeem_code_repo.go internal/infrastructure/repository/redeem_history_pagination_test.go && go test -p 1 -tags=integration ./internal/infrastructure/repository -run ^TestRedeemHistory -count=1 -v'
docker stop redeem-proof-pg-633cee redeem-proof-redis-633cee
docker network rm redeem-proof-633cee
```

```text
--- PASS: TestRedeemHistoryHTTPContract (0.00s)
--- PASS: TestRedeemRecentHistoryContract (0.00s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler 0.070s
--- PASS: TestRedeemHistoryEventPages (0.05s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 0.093s
--- PASS: TestRedeemHistoryEventPagesPostgres (0.04s)
--- PASS: TestRedeemHistoryEventPages (0.03s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 3.557s
```

前端在 frontend 执行：

```powershell
.\node_modules\.bin\vitest.cmd run src/features/billing/__tests__/RedeemPage.spec.ts src/features/billing/__tests__/redeemDatasource.spec.ts --maxWorkers=2
.\node_modules\.bin\eslint.cmd src/features/billing/presentation/pages/RedeemPage.vue src/features/billing/__tests__/RedeemPage.spec.ts
.\node_modules\.bin\vue-tsc.cmd --noEmit
```

```text
Test Files  2 passed (2)
     Tests  17 passed (17)
  Duration  3.50s
```

专项、ESLint、类型检查与四文件 git diff --check 均退出 0。gofmt -l 无输出。Docker golang:1.27.5 中 make check-docs 输出 Documentation checks passed. 未在运行实例兑换实际卡密。
