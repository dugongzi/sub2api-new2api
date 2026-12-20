# 冻结 N 数据库、月度备份复验

后端使用 ebce8050c4 的 git archive，Go 1.27.5。前端使用同一工作区的 admin-backup、affiliate 模块。本次只补这两个模块 README，分别说明月末折算、归档独立保留与删除，以及提现登记和重试。下表十个来源按首父 git diff --no-ext-diff --no-renames --binary --abbrev=10 重算，SHA-256 全部与 RESOLUTIONS.json 相符。

| 来源 | 核查结果 |
| --- | --- |
| caed54441b5ac9fc4e9d1f5d6e9028f17e46e303 | #268 合并结果见下两项，沿用本地 c9fde89e18。 |
| 90a938148d93cf7357f583de861770d5486da718 | pgx/v5 stdlib，冻结 N 与本地 shared/pgsql 无差异。backend Go 源码和 go.mod 未发现 lib/pq 引用。数组、时间、驱动兼容和审计、系统日志 COPY 通过。 |
| 9981c29c3f55024b981759432bc3d878532664f4 | user_repo_last_used_unit_test.go 与 N 相同。LateralProbe、NoUsageRows 等四例通过。上游历史验收说明由本地复验记录替代。 |
| 0a3a574f4cad33863c6836af34cba90a3d183e87 | 沿用 c54e61e6ff、7531f4d2ae 和 38e16f63f8。8 项映射见 backup-proof.md，保留本地超过 100 条时的可发现性。 |
| ae31313b74c9c235c946fe290659bbc5cad63385 | 记录与检查点共用写锁。ArchiveEnableCheckpoint、ArchiveEnableFailuresAreAtomic、CrossInstanceRecordUpdates 通过。 |
| ef93eebeeb317254656590891c185f885a1712eb | BackupPage 的日期、零值、旧配置、永久保留和显式删除通过。提现由 AffiliateOfflineWithdrawDialog 覆盖超额阻止和按可用额度成功登记。 |
| 2d908589291f9ee2b8e9334d35413781552974c9 | 两个模块 README 已补足本地操作边界。 |
| 6b18a05b3883e6797331ad7d19d49a1d123d7057 | 仅数据库子项，自动重置扫描索引 400。 |
| 6354081a971a01c28acf84fba46b02dd6e195151 | 仅数据库子项，401 的三个 v2 索引。 |
| aa43512a833a16f7ccce7aaef9549accedf4adbc | 仅数据库子项，广场健康两个索引及分区测试。 |

## 验收

后端在 backend/ 执行。集成测试使用独立 Docker 内部网络、全新 PostgreSQL 18.7 和 Redis 8，通过 SUB2API_TEST_EXTERNAL_POSTGRES_DSN 和 SUB2API_TEST_EXTERNAL_REDIS_ADDR 指定，无宿主端口。测试后容器、网络已删除。

~~~sh
go test -p 2 -tags=unit ./internal/shared/pgsql ./internal/application/service ./internal/transport/http/handler/admin ./internal/infrastructure/repository ./migrations -run 'Array|NewConnector|ErrorHelpers|Quote|Backup|UserRepositoryGetLatestUsedAtByUserIDs|Migration|MigrationsRunner' -count=1 -v
go test -p 1 -tags=integration ./internal/infrastructure/repository -run 'Pgsql|BatchInsertUsesCopy|BatchInsertSystemLogsUsesCopy|MigrationsRunner|MonitorProviderMigration|ModelPlazaHealthIndexMigration|Migration.*Index' -count=1 -v
~~~

- 单测 200 个顶层 PASS，五包 ok，pgsql 0.006s、service 0.354s、admin 0.058s、repository 0.089s、migrations 0.015s。含 TestBackupDeleteArchiveRequiresExplicitConfirmation。
- 集成 16 个顶层 PASS，repository 7.795s。含迁移会话锁串行、幂等、MonitorProviderMigrationUpgrade、ModelPlazaHealthIndexMigration_PartitionedUsageLogs。两组均无跳过。
- frontend/ 执行 node_modules/.bin/vitest.cmd run src/features/admin-backup src/features/affiliate --maxWorkers=3，10 passed (10)，44 passed (44)。
- 根目录 make check-docs 在 golang:1.27.5 容器输出 Documentation checks passed. 两个 README 的 git diff --check 通过。

~~~sql
select count(*) from schema_migrations;
select indexrelid::regclass,indisvalid,indisready from pg_index
where indexrelid::regclass::text ~ 'ollama_cloud|auto_reset_scan|plaza_health' or not indisvalid;
~~~

~~~text
374
idx_usage_logs_plaza_health_created|t|t
idx_ops_error_logs_plaza_health_created|t|t
idx_accounts_openai_auto_reset_scan|t|t
idx_accounts_ollama_cloud_usage_due_v2|t|t
idx_accounts_ollama_cloud_usage_group_v2|t|t
idx_accounts_ollama_cloud_usage_legacy_v2|t|t
~~~

未对 400/401 注入索引创建中断，未连接真实 S3 或执行生产库恢复。最后三项的其他业务行为不在本次结论内。
