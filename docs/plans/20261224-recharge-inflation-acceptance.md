# 充值膨胀验收记录

## 范围

覆盖累计充值奖池门槛、可配置每满金额获得次数、随机比例区间、两种充值来源、原子消耗和入账、跨期失效、后台调整及审计、用户预览和原有主题。原有不带 quota 的活动保持兼容。

## 已验证的命令和真实关键输出

验证在 Windows 工作区和独立 Linux Docker 测试环境执行。数据库为临时 PostgreSQL 17，缓存为独立 Redis 8，不连接现有服务的数据。

| 命令或检查 | 结果和关键输出 |
| --- | --- |
| make check-docs | PASS，Documentation checks passed. |
| sh scripts/run-go-tests.sh unit | PASS，service 10056 tests, 4 shards；handler 1097 tests, 4 shards |
| sh scripts/run-go-tests.sh integration | PASS，internal/infrastructure/repository 81.690s，完整集成套件退出 0 |
| make test-backend | PASS，go test ./... 退出 0，golangci-lint 返回 0 issues. |
| make test-frontend | PASS，lint、vue-tsc --noEmit、32 passed (32)，375 passed (375) |
| pnpm exec vitest run src/features/activity-center src/__tests__/dynamicLocaleMapping.spec.ts --maxWorkers=4 | PASS，8 passed (8)，24 passed (24) |
| pnpm exec vitest run src/features/activity-center src/features/billing src/core/i18n src/core/routes --maxWorkers=4 | PASS，61 passed (61)，426 passed (426)，后续新增的显式语言键另有上行测试 |
| docker build --build-arg GOPROXY=https://proxy.golang.org,direct --build-arg GOSUMDB=sum.golang.org -t sub2api-inflation:verify . | PASS，镜像构建完成 |
| docker run --rm sub2api-inflation:verify --version | PASS，Sub2API 0.2.30-dugongzi.4 |
| 独立镜像 GET /ready | PASS，HTTP 200，{"ready":true} |
| 匿名 GET /api/v1/admin/activity-center/inflation?id=1 | PASS，HTTP 401 |
| 浏览器桌面 1440、手机 390，明暗主题 | PASS，使用固定接口数据真实渲染用户膨胀卡片、后台明细和活动编辑表单，均无页面横向溢出和 JavaScript 错误 |

## 场景

- 并发充值争用最后一次机会，只发放一笔额外奖励。
- 重复兑换和支付重复履约不会重复累计或扣次数。
- 站内订单同时存在阶梯赠金时，只用本金计算膨胀和进度。
- 活动记录写入失败，兑换使用记录、事件、余额和次数全部回滚。
- 上期结束后可用次数归零，下期只计算新区间本金。
- 手工调整独立于真实余额和累计充值，记录操作者、原因和时间。
- 退款仍回收实际到账，兼容旧的充值解析器接口。
- 奖池门槛保留八位精度，用户 DTO 提供门槛，后端在抽奖时复核。
- 动态语言键改为显式映射，中英文覆盖和原有动态键门禁均保留。

## 已修复的验收问题

初轮集成发现兼容解析器返回的金额被错误还原，以及新增支付测试漏清理兑换码。两处已修正，全量集成已在新测试库重新通过。初轮静态检查发现未检查类型断言，已补检查。首轮动态语言键检查未通过，现已使用显式键映射。Windows 源码挂载导致的前端扫描超时通过将同份源码放入容器文件系统解决，没有提高超时或关闭任何检查。

## 边界

首次活动默认使用现存充值流水，可显式设置统计起点。升级前已删除的记录或被修改的旧面值无法精确恢复，支持后台进度和次数调整。历史累计充值不自动追溯重算。

未执行真实支付渠道扣款。浏览器正常凭据加密登录已验证，全新实例的管理员合规确认保留给管理员本人，未代签、关闭或绕过该确认，因此运行中管理端写操作未作为已通过的冒烟项。新活动的结算、调整和数据查询由实际 PostgreSQL 集成测试与组件测试覆盖。

## 最终补充验收与发布

- 提前配置使用次数和金额进度的测试通过，已结束或归档活动拒绝调整。
- 在线本金小数边界通过实际 PostgreSQL 履约测试，100.01 本金加 20.01 阶梯赠金准确使用次数，膨胀部分为 10.001，累计本金保持 100.01。
- 最终 make test-backend 退出 0，golangci-lint 为 0 issues.。
- 最终 make test-frontend 为 32 文件、375 项全部通过。
- 最终活动与 billing 前端测试为 38 文件、269 项全部通过。
- 原有 WebSocket 重连测试在远端出现收尾竞争，仅增加 handler 完成同步，不改业务路径，连续运行 100 次通过。
- 主分支 CI 51617015152、Security Scan 51617015042、Docker Image 51617015290 均 success。
- 标签 CI 51618916909、Security Scan 51618916974、Release 51618917075 均 success。
- 标签 v0.2.30-dugongzi.4 指向 68e1eeb7986a7cd2bcab41af13e1c106acb9ad69，与 sync/from-source-20261123 一致。
- GitHub Release 已发布，沿用仓库 Simple 预发布模式，无附件，发布说明已补充。
- 正式镜像 ghcr.io/dugongzi/sub2api-new2api:0.2.30-dugongzi.4 已拉取，架构 amd64。
- 镜像 digest 为 sha256:421d0061868e58d82a66e584b0eff5a96a9e3b1451a28bb349bd0ebf8d8fd12e。
- 正式镜像 --version 返回 0.2.30-dugongzi.4 和提交 68e1eeb7986a7cd2bcab41af13e1c106acb9ad69。
- 正式镜像在独立 PostgreSQL 和 Redis 自动迁移启动，GET /ready 返回 HTTP 200、{"ready":true}，容器状态 healthy。
- 后续验收记录提交仅更新文档，发布标签保持指向上述已验收代码提交，不移动标签。
