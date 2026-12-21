# 订阅批量操作与到期分页后端复验

2026-12-21，以本地 df509b46bc 的 backend 归档叠加 `internal/infrastructure/repository/user_subscription_repo_integration_test.go`。Go 1.27.5，GOMAXPROCS=4。临时 Docker 内部网络中单独启动 PostgreSQL 18 和 Redis 8，未发布端口，测试后已移除容器和网络。用 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始输出核对两条 SHA-256，均与 RESOLUTIONS.json 一致。

| 冻结 N | 第一父净差异 SHA-256 | 验证范围 |
| --- | --- | --- |
| d080924865748294d2cc9c5286e0e1a6d7c82c4b | 392a7a83832581c64d7550d19a094f2e7c7b4c10a7a871c9a2468c95ac716cf7 | 批量 API 已适配。验证路由、执行前整体校验、去重、部分成功、取消后重放及失败回滚。 |
| 1450b7f131daca97c12e5eb2f71f1bea4b18fb3a | 8931ec4968749a1c76145684117673cecfc148e35097dffa8dae92b8a5628709 | 后端通过。该提交还修改前端，整项结论需合并前端验收。 |

管理端 POST /api/v1/admin/subscriptions/bulk-action 支持 extend、reset_quota、revoke、restore，单批限制 100 条。沿用本地强制幂等键、两分钟执行窗口和事务内逐项回执。TestSubscriptionBulkActionReceiptsSurviveRetryAndRollBackFailures 在重建服务后重试，确认续期只增加一天，失败项不会留成功回执。HTTP 测试另覆盖部分成功重放和客户端断连。

本地保留 `status=expiring_soon` 作为仓储筛选参数。先要求有效状态和未来七天内到期，再计数并分页。新增相同到期时间的第二条记录，每页一条，升序和降序均验证到期时间与 ID 的稳定排序。过期、已暂停和十天后到期的记录均未进入结果。TestSubscriptionListQuotaResets 验证列表 JSON 中日、周、月重置字段，未设日限额时日字段为空，已过期时省略所有重置时间。

## 执行记录

在 backend 执行，集成测试通过 SUB2API_TEST_EXTERNAL_POSTGRES_DSN 和 SUB2API_TEST_EXTERNAL_REDIS_ADDR 连接上述专用实例。

~~~sh
gofmt -l internal/infrastructure/repository/user_subscription_repo_integration_test.go
go test -p 2 -tags=integration ./internal/infrastructure/repository -run TestUserSubscriptionRepoSuite -count=1 -v
go test -p 2 -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/transport/http/handler/admin ./internal/transport/http/server/routes -run 'SubscriptionBulk|BulkSubscription|SubscriptionExpiryService|SubscriptionListQuotaResets|BulkAssignSubscription|Subscription.*Idempotency|Subscription.*Expiring' -count=1 -v
go test -tags=integration ./internal/infrastructure/repository -run TestSubscriptionBulkActionReceiptsSurviveRetryAndRollBackFailures -count=1 -v
~~~

首次运行 sub-resume-1.log 中的容器命令未保留正则引号，sh 把竖线识别为管道，退出 127。修正命令转义后，sub-resume-2.log 与 sub-resume-3.log 均退出 0。gofmt 无输出，仓储套件 48 个子用例，四包单测 21 个顶层用例，另有一个事务回执集成用例。

~~~text
--- PASS: TestUserSubscriptionRepoSuite/TestList_ExpiringSoonFiltersBeforePagination (0.03s)
ok  github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository  0.509s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service  0.624s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler  0.103s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin  0.205s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/routes  0.048s
--- PASS: TestSubscriptionBulkActionReceiptsSurviveRetryAndRollBackFailures (0.16s)
ok  github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository  0.302s
~~~
