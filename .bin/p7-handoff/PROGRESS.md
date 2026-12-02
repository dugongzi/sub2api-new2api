任务: 8/8  名称: 技术债与回溯审计（含任务 6 收尾复验）
状态: done
已提交: bd9211605（本地目标分支验收交付点，含全部 8 项任务和收尾复验记录）
已通过验收: `cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=1 <6 个 Grok spec>` → Test Files 6 passed (6), Tests 44 passed (44)；`cd frontend && pnpm run typecheck && pnpm run lint:check` → EXIT=0；`cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=2` → Test Files 582 passed (582), Tests 3976 passed (3976), Duration 376.27s；`sh ./tools/check-docs.sh`（Git Bash）→ Documentation checks passed.；Docker 定向 service 3 项 → ok；handler 3 项 → ok；routes `TestGrokOAuthCapabilities` → ok；`git diff --check` → EXIT=0。
已通过验收: 2026-12-02，在 p7/int（6f6862e6a）执行 sh ./tools/check-docs.sh → Documentation checks passed. 从该提交 git archive 导出的源码在 WSL Ubuntu 离线复测，go test -tags unit -count=1 -p 4 -v -run '^(TestPgDumperHoldsMigrationLockThroughReaderClose|TestPgDumperReleasesMigrationLockWhenProcessFails|TestPgDumperReportsUnlockFailureAndDiscardsConnection|TestCodexExperimentalDiagnosticIsRateLimitedAndRedacted|TestCodexExperimentalTLSHandshakeConcurrentConnections1600)$' ./internal/infrastructure/repository → 5 PASS，ok 0.962s；原始日志 E:\p7-linux-verify-6b2defab\repository-posix.log。Windows 工作树构建及 unit、integration 两组 vet 退出 0，全量 unit 退出 1。
已通过验收: WSL Ubuntu，p7/int 6f6862e6a，go test -tags unit -count=1 -p 1 ./internal/application/service → ok  	github.com/DR-lin-eng/sub2api-no2api/internal/application/service	291.301s (exit=0)。原始日志 E:\p7-linux-verify-6b2defab\service-all.log。
历史故障: Docker 首轮因磁盘 I/O 中断，恢复后的运行结果如下。
已通过验收: p7/int 6f6862e6a，Docker Go 1.26.11 构建、unit/integration 两组 vet 均 EXIT 0。pnpm 11.17.0 锁定安装、typecheck、lint、Vitest 均 EXIT 0，582 文件、3976 用例通过，439.64s。`go test -count=1 ./ent/schema/` 在可写副本通过，29.029s。
已通过验收: `bf0cc45f9` 只改异常恢复测试，离线 Docker 定向复验 `TestGrokSSOImportWorkerRecoversPanic` → `ok …/handler/admin 0.028s`。
历史失败: `6f6862e6a` 的异常恢复测试返回配置错误，显式注入 panic 后已通过复验。
已通过验收: `bf0cc45f9` 整仓后端 unit 于 20:15:07 结束，退出 1，79 个包通过，仅 README §5 只读 Ent 例外。相同代码可写副本 `go test -count=1 ./ent/schema/` → `ok …/ent/schema 15.601s`。日志 E:\p7-unit-bf0cc45f9。
当前失败: 无待修复项。只读 Ent 用例按 README §5 在可写副本复验通过。
下一步: 无。逐任务命令与实际输出见 .bin/p7-handoff/evidence/p7-delivery-and-acceptance.md。
不可回退点: bd9211605
