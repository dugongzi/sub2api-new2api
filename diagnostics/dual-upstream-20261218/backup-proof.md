# 冻结 N 月度备份归档验收

核对 `bf5be384a8:backend/internal/application/backup/backup_monthly_archive_test.go` 的 8 个测试。工作区起点 `3a35469ae2`。本地逻辑来自 `c54e61e6ff` 与 `7531f4d2ae`，位于 `backend/internal/application/service/backup_retention.go` 和 `backup_service.go`。本次仅补充一个现有测试，不修改生产行为。

| N 测试 | 本地 backup_retention_test.go 的 TestBackupRetention_ 用例与差异 |
| --- | --- |
| TestValidateBackupRetentionMonthlyArchive | ValidationAndRoundTrip，日期去重排序、无效值与零保留策略 |
| TestMonthlyArchiveDatesClampsToMonthEnd | MonthEndAndLeapYears，覆盖平年、闰年和小月 |
| TestBackupServiceMarkMonthlyArchiveUsesDurableCheckpoint | SuccessOnlyFallbackAndMultipleDates、CheckpointSurvivesRecordRemovalAndRestart、PersistenceFailuresFailClosed。成功计划任务才消费日期，普通删除拒绝归档，明确删除并重启也不重复消费 |
| TestBackupServiceCleanupKeepsSeparateArchivePool | CleanupSeparatePoolsAndPermanentProtection、DisabledRuleKeepsPersistedArchivePolicy，独立清理普通与有限池，保留永久归档 |
| TestTrimBackupRecordsKeepsArchives | CleanupSeparatePoolsAndPermanentProtection，未完成任务和永久归档与普通记录独立保留 |
| TestBackupServiceMarkMonthlyArchiveCatchesUpPreviousMonthEnd | MissedMonthEndAcrossRestart，包含跨月补记、连续重试与最长 12 个月回扫 |
| TestTrimBackupRecordsKeepsNewestWhenArchivesFillLimit | 扩展 Over100ArchivesRemainDiscoverable，在 105 个永久归档之后新增运行中任务和最新普通备份，清理后断言 107 条仍可查询，最新排首位，运行中状态未丢失 |
| TestUpdateScheduleEnablingArchiveSkipsEarlierDates | ArchiveEnableCheckpoint、ArchiveEnableFailuresAreAtomic，覆盖首次启用、重复保存、重新启用与当日已经归档的分支 |

本地没有 N 的固定条数元数据截断，保留对象与记录一起按策略清理，避免对象存在但失去访问入口。因此没有照搬固定上限下丢弃旧普通元数据的断言。未执行 N 的 BenchmarkBackupRetentionPlan，也未访问真实对象存储。

## 命令

宿主机无 Go。仓库根目录使用只读挂载，拷贝到临时容器后执行。

```powershell
docker run --rm -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'cp -a /repo/backend /tmp/backend && cd /tmp/backend && gofmt -l internal/application/service/backup_retention_test.go && go test -p 1 -tags=unit ./internal/application/service -run ^TestBackup -count=1 -v'
```

退出码 0。gofmt -l 无输出。54 个顶层测试通过，其中 TestBackupRetention_ 15 个，无跳过。关键输出如下。

```text
--- PASS: TestBackupRetention_Over100ArchivesRemainDiscoverable (0.02s)
PASS
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.095s
```

`git diff --check -- backend/internal/application/service/backup_retention_test.go` 退出 0。
