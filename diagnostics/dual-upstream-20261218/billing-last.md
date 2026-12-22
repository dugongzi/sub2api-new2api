# 计费与并发的冻结版本复核

对照第二上游 `bf5be384a8` 以及本地原有实现，以下哈希为来源净差异 SHA-256 前 12 位。四个历史提交都在冻结版本祖先链内，但中间实现与最终实现存在差别。

| 来源 | 本地原有行为和本轮变化 |
| --- | --- |
| 829bf2cdb9 / 96725cfb903f | 冻结版和本地的 `group_usage_rollup_repo.go` 都先等待短插入屏障，释放后开事务，锁定状态行后重建。冻结版无历史的 251 分事务构建迁移。本地额外保留 `expired_before`。新增集成测试用独占锁暂停日桶表发布，通过 `pg_blocking_pids` 确认重建已进入锁等待，再提交当日写入，取消重建并连续同步两次，核对昨日、今日和累计值。历史补录仍可等待状态行。 |
| 2101f4f940 / d49912aca033 | 冻结版使用 `usage_billing_queue_consumer.go` 的持久化队列。原先本地已有按用户加总、请求去重和失败后回滚并隔离单条的机制。移植冻结版 `deductQueuedUsageBalances`，多用户按 ID 排序持锁并单语句扣费，核对受影响行数，单用户复用原扣费函数。新增临时表事务测试覆盖同一用户多笔、透支、软删除、缺失用户和回滚。没有恢复冻结版已删除的进程内 lane，也未据此推断吞吐提升比例。 |
| 8a1315e8cc / a791058f9bfa | 新增 `billing_inflight_heap_test.go`，复用共享倍率解析器和本地调度快照替身。在单独测试进程内用 100 次已定价请求预热，再检查 2 万个不同无价模型名的快照读取次数、直接查库次数和存活堆增长低于 8 MiB。 |
| c357e20449 / fbf564eed06f | 本地 `idleClientHeap.Push` 已检查类型和空指针，取堆首直接使用强类型元素。连接池基准、测试与倍率集成测试已有类型检查。`getSSEScannerBuf64K` 已对异常类型或空指针重新分配。本地使用 `http_upstream_gzip_request_test.go` 的解码辅助函数，新增压缩流和外层读取器两个 Close 错误检查。 |

主线验收结果

- `focus-375.log` 中 `TestInflightEstimate_AccountMappingNoDBAndBoundedMemory` 通过，0.35s。
- `integration-full-377.log` 中 repository 包通过，14.720s。七项分组日汇总顶层用例全部通过，含中断重建时写入和恢复 0.13s。队列多用户扣款与回滚 0.01s、并发消费者仅结算一次 6.92s、用户倍率一致性及重放 1.29s 均通过。
- 同期移植的 `internal/shared/httpbody/limited_test.go` 中，`TestLimitedDecodedBodyAndCancel` 亦检查解码器关闭结果。连接池与压缩读取测试结果由主线补录。

focus-379.log 中 repository 0.129s、httpbody 0.005s 通过，包含 gzip、连接池并发及全忙上限、解码取消。该次 service 因测试使用错误的方法名编译失败，未将整轮计作通过。
