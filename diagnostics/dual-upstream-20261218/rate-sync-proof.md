# 分组倍率和 RPM 同步

N #216 的 93e66aaeec5cc52a0f407c85d018af3083e73b0e 对应净差异 e65fffadcc5b7b89aac406ad6d10770bd7daae70582bb10a2ef8465377f993c6。本证据只覆盖 user_group_rate_repo.go 和 user_group_rate_repo_sync_test.go。该提交的其他模块需分别核验。

本地 2776881904a1c149c8fdd43d20e7b93b723f5b13 已实现两个同步方法。与冻结 N bf5be384a8 比较，仓储实现仅存在接口和数据类型归属及对应导入差异。每个方法独立开启事务，在其中清空本列、删除两列均为空的行、批量写入并提交。失败时回滚。每个用户以最后一条输入为准。

恢复与冻结 N 一致的测试文件。以 7d36901a61 导出的 backend 叠加该文件，在 Docker golang:1.27.5 内运行，GOMAXPROCS=3。

```sh
go test -tags=unit ./internal/infrastructure/repository -run 'TestSyncGroup|TestDedupeGroup' -v -count=1
```

```text
--- PASS: TestSyncGroupRateMultipliersCommitsInOneTransaction (0.00s)
--- PASS: TestSyncGroupRateMultipliersRollsBackOnInsertFailure (0.00s)
--- PASS: TestSyncGroupRPMOverridesCommitsInOneTransaction (0.00s)
--- PASS: TestSyncGroupRPMOverridesRollsBackOnInsertFailure (0.00s)
--- PASS: TestDedupeGroupRateMultiplierEntriesKeepsLastValue (0.00s)
--- PASS: TestDedupeGroupRPMOverrideEntriesKeepsLastValue (0.00s)
PASS
ok  github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository  0.028s
```

sqlmock 验证两种同步的提交与插入失败回滚，另有两项去重测试。未验证并发隔离或跨方法共用事务。gofmt -l 无输出，make check-docs 返回 Documentation checks passed.
