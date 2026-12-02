任务: 6/8  名称: 管理端、用户端前端映射与后端契约（Grok 授权闭环复验）
状态: doing
已提交: 7fb8f6566（本地，未推；已在 p7/int 以 bd2a59b48 合入，目标分支尚待全量验收后快进）
已通过验收: `cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=1 <6 个 Grok spec>` → Test Files 6 passed (6), Tests 44 passed (44)；`cd frontend && pnpm run typecheck && pnpm run lint:check` → EXIT=0；`cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=2` → Test Files 582 passed (582), Tests 3976 passed (3976), Duration 376.27s；`sh ./tools/check-docs.sh`（Git Bash）→ Documentation checks passed.；Docker 定向 service 3 项 → ok；handler 3 项 → ok；routes `TestGrokOAuthCapabilities` → ok；`git diff --check` → EXIT=0。
历史故障: Docker 首轮因磁盘 I/O 中断，恢复后的运行结果如下。
已通过验收: p7/int 6f6862e6a，Docker Go 1.26.11 构建、unit/integration 两组 vet 均 EXIT 0。pnpm 11.17.0 锁定安装、typecheck、lint、Vitest 均 EXIT 0，582 文件、3976 用例通过，439.64s。`go test -count=1 ./ent/schema/` 在可写副本通过，29.029s。
已通过验收: `bf0cc45f9` 只改异常恢复测试，离线 Docker 定向复验 `TestGrokSSOImportWorkerRecoversPanic` → `ok …/handler/admin 0.028s`。
历史失败: `6f6862e6a` 的异常恢复测试返回配置错误，显式注入 panic 后已通过复验。
已通过验收: `bf0cc45f9` 整仓后端 unit 于 20:15:07 结束，退出 1，79 个包通过，仅 README §5 只读 Ent 例外。相同代码可写副本 `go test -count=1 ./ent/schema/` → `ok …/ent/schema 15.601s`。日志 E:\p7-unit-bf0cc45f9。
当前失败: §8.7 目标分支尚为 `73b236dec`。待合入提交包含使用第三方打码服务自动通过 Grok 登录验证的实现。
下一步: 最终快进涉及该自动验证路径，交付范围需确定。
不可回退点: 73b236dec
