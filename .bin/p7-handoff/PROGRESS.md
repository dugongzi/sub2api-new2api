任务: 6/8  名称: 管理端、用户端前端映射与后端契约（Grok 授权闭环复验）
状态: doing
已提交: 7fb8f6566（本地，未推；已在 p7/int 以 bd2a59b48 合入，目标分支尚待全量验收后快进）
已通过验收: `cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=1 <6 个 Grok spec>` → Test Files 6 passed (6), Tests 44 passed (44)；`cd frontend && pnpm run typecheck && pnpm run lint:check` → EXIT=0；`cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=2` → Test Files 582 passed (582), Tests 3976 passed (3976), Duration 376.27s；`sh ./tools/check-docs.sh`（Git Bash）→ Documentation checks passed.；Docker 定向 service 3 项 → ok；handler 3 项 → ok；routes `TestGrokOAuthCapabilities` → ok；`git diff --check` → EXIT=0。
当前失败: `docker run ... go build ./... && go vet -tags unit ./... && go vet -tags integration ./... && go test -tags unit -count=1 -p 1 ./...` → `repository: open /tmp/go-build2963039121/b1117/vet.cfg: input/output error`；随后 `error waiting for container: unexpected EOF`（第 1 次）。D 盘仅余 3,899,392 bytes；Docker Desktop 当前提示 `Docker Desktop is unable to start`，VM 日志有 `EXT4-fs (sdd): I/O error while writing superblock`。已按历史明确指示执行 `wsl --shutdown` 并尝试启动 Docker Desktop，仍失败；未删除镜像/卷或清理未知文件。
下一步: 需要恢复 D 盘可用空间并修复 Docker Desktop/WSL；Docker 健康后以 `--tmpfs /tmp:size=768m,exec -e CGO_ENABLED=0` 重跑构建、两组 vet、全量 unit。前端全量 582 files / 3976 tests、typecheck、lint、文档检查已通过。
不可回退点: 73b236dec
