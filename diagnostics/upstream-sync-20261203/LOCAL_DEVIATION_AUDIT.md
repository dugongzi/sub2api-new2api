# 上游同步审查与收尾记录

日期：2026-12-04（Asia/Shanghai）
本地基线：`e8dbeaec7f13bcf807990736ee66392a37ae6c08`
上游冻结点：`874e1b337a0d3b2c9c476454909cec1df119e8a7`
清单：`UPSTREAM_PRS.json`，共 113 项，其中 108 个 PR 条目、5 个非 PR 提交/版本条目。

## 审查范围与结论

每个 PR 按其上游 merge commit 的第一父提交补丁审查（`<sha>^1.. <sha>`），本地行为以冻结本地提交 `e8dbeaec7` 为准；未把 Git 祖先关系或台账状态当作实现证明。六组审查覆盖清单索引 0–112，分别检查上游改动、当前模块中的实现/调用方和测试。多数业务改动位于本地模块化架构的不同路径，按行为与边界作适配。

清单现有状态汇总：

| 原清单状态 | 条目 | 当前含义 |
|---|---:|---|
| `ported_integrated` | 53 | 代码路径已集成；仍须以实际源码和测试作证 |
| `ported_focused_checks` | 52 | 移植并有重点检查记录，不代表全量测试或端到端验证 |
| `covered_local` | 1 | 冻结本地已有相应依赖/行为 |
| `cancels_within_upstream_range` | 2 | 上游范围内原变更被撤销，不按原补丁重复移植 |
| `not_ported` | 1 | #9085，未移植 |
| `pending_review` | 4 | 版本和赞助信息，最终状态见下文 |

因此，“113 项审过”不等于 113 项都已合入：当前已核对 4 条元数据的最终状态，另有已知差异、测试覆盖差距、完整验收及提交。

## 已补入工作区的上游差异

- **#9171 Codex 配置：**OpenAI 普通及 WS 生成配置新增 `[sandbox_workspace_write]` 下的 `network_access = true`。`UseKeyDialog.vue` 与对应断言已提交为 `80f7ccf0c`。定向测试 19 项通过，文档检查通过。
- **#8839 运行时前提：**补齐上游该测试所依赖的早先运行时行为：上游响应头到达后锚定首内容期限、首段内容前定时心跳、提交空响应后清除失败账号的粘性会话绑定。增加 handler/service 粘性解绑 owner 与回归测试，保留本站的流资源预算。修改：`antigravity_gateway_compat_stream*.go`、committed-no-content owner、Responses/Chat handlers。
- **#9211 发布矩阵：**从上游冻结点恢复 `.github/release-tools/`，工作流已切到确定 source SHA、按 GoReleaser 目标矩阵分别构建、校验产物和 dry-run。保留本站更新器所要求的 Ed25519 `checksums.txt.sig`：正式完整发布保持 draft，只有签名密钥与公钥匹配、签名上传成功后才公开；dry-run 跳过登录、推送、签名、Release 发布和外部通知。按本仓库配置保留 Go 1.26.11、pnpm 11.17.0、仓库自身 GHCR 镜像名。尚未在 GitHub Actions 上实际运行 workflow。
- **版本文件：**`backend/cmd/server/VERSION` 对齐冻结上游 `0.2.27`。

## 尚未等同上游 / 待核验

- **4 条非 PR 元数据：**`0f667145` 的 `0.2.25` 和 `f53641e5` 的 `0.2.26` 均被 `4f41f253` 的 `0.2.27` 覆盖，最终版本文件已对齐。`ce7940a9` 更新上游三语 README 的赞助商列表并删除旧标识。已核对本地三语 README 没有该列表，旧标识也未被 Git 跟踪，记录为无对应修改。
- **#9004：**补齐粘性会话写回回归测试。仅在测试中补上本地 `RateLimitService` 依赖。`go test -tags=unit ./internal/transport/http/handler -run '^TestGatewayMessagesStickyWritebackAfterForward$' -count=1` 通过（1.240s）。
- **#9080：**队列惰性初始化和契约回归测试已补入工作区。`go test -tags=unit ./internal/application/service -run TestContentModeration.*Queue -count=1` 通过（0.073s）。全量测试覆盖未被该筛选式选中的用例。
- **#9087：**已复核现有 HelpTooltip.spec.ts。覆盖窗口滚动、容器滚动和窗口缩放，10 项测试全部通过。
- **#9239：**补齐 WS 每轮等待用户并发槽位回归测试。`go test -tags=unit ./internal/transport/http/handler -run TestOpenAIResponsesWebSocket_WaitsForUserSlotOnEveryTurn -count=1 -v` 通过（0.736s）。
- **#9211：**工具测试与静态工作流检查通过，GitHub Actions dry-run 尚未触发；签名保留步骤尚未通过真实 GH Release 验证。
- **#9085** 未移植。此项通过改写客户端身份规避第三方反机器人检查。已核对相关工作区文件与本地基线一致。

## 审查时点已发现的纠正项

- #9213 的 8192 是 message-limit registry 的条目上限，不是消息字节限制。
- #9191 与 #9231 对应提交均在冻结本地 main 的提交历史中。
- #9211 不是单独改 VERSION 检查：上游新增矩阵工具、固定 source ref、dry-run 与旧标签显式例外；之前本地只核标签属于部分移植。
- 最终上游版本为 `0.2.27`，本地旧 `0.1.247` 是版本落后，不是业务逻辑差异。

## 验收记录

| 命令/检查 | 结果 |
|---|---|
| Antigravity service + HTTP handler 定向测试（`AntigravityCompat\|CommittedNoContent`） | PASS |
| 前端 `UseKeyDialog.spec.ts`、`HelpTooltip.spec.ts` | PASS，29 tests |
| 前端全量 `pnpm run test:run` | PASS，587 files / 4056 tests |
| 前端 `pnpm run typecheck` | PASS |
| 发布工具 `unittest discover -s .github/release-tools` 与 `bash -n release-images.sh` | PASS，12 tests |
| 后端 `go build -o /tmp/sub2api-server ./cmd/server` | PASS，退出码 0；只读挂载源码，二进制写入容器临时目录 |
| 前端 `pnpm run lint:check` | PASS，退出码 0 |
| Actionlint（release workflow） | PASS |
| `make check-docs` | PASS。临时将本地 go.mod 的 CRLF 转为 LF，检查完成后恢复原工作区字节格式 |
| 后端全量 unit `go test -tags=unit ./...` | PASS，可写挂载运行退出码 0；service 304.338s，handler 72.632s，ent/schema 5.948s。 |
| 发布 workflow GitHub Actions dry-run / 真正签名上传 | NOT RUN |
| `git diff --check` | PASS |

## 工作区边界

本地 main 已有回归测试提交 `2d9834e65` 和 #9171 提交 `80f7ccf0c`。尚未推送。其余原有工作区修改均保留，未纳入该提交。全量后端 unit 测试可写挂载通过。尚未完成全部上游 PR 逐项终审与 manifest 状态核对。
