任务: 6/8  名称: 管理端、用户端前端映射与后端契约（Grok 授权闭环复验）
状态: doing
已提交: 73b236dec（本地，未推；本轮 Grok 修改未提交）
已通过验收: `cd frontend && pnpm exec vitest run --pool=forks --maxWorkers=1 <6 个 Grok spec>` → Test Files 6 passed (6), Tests 44 passed (44)；`cd frontend && pnpm run typecheck` → EXIT=0；`cd frontend && pnpm exec eslint <本轮 Grok 与双语 locale 文件>` → EXIT=0；Docker `go test -tags unit ./internal/application/service -run 'TestGrokOAuthService(ValidateSSOTokenReturnsOAuthTokensWithoutPersistingSSO|AuthorizePasswordUsesLoginThenSSOAuthorize|AuthorizePasswordDisabledByDefault)$' -count=1` → ok；handler 同组 3 项 → ok；routes `TestGrokOAuthCapabilities` → ok；`git diff --check` → EXIT=0。
当前失败: `docker run ... go build ./... && go vet -tags unit ./... && go vet -tags integration ./... && go test -tags unit -count=1 -p 1 ./...` → `repository: open /tmp/go-build2963039121/b1117/vet.cfg: input/output error`；随后 `error waiting for container: unexpected EOF`（第 1 次）。D 盘仅余 16,707,584 bytes；Docker Desktop 当前返回 500，VM 日志有 `EXT4-fs (sdd): I/O error while writing superblock`。已按历史明确指示尝试 `wsl --shutdown` 并启动 Docker Desktop，仍失败；未删除镜像/卷或清理未知文件。
下一步: 保护现有用户数据并恢复 Docker/WSL 可用空间；再以 `--tmpfs /tmp:size=768m,exec` 重跑全量后端验证。前端全量 582 files / 3976 tests、typecheck、lint、文档检查已通过。
不可回退点: 73b236dec
