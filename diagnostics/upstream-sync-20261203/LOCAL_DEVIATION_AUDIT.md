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
| `ported_focused_checks` | 53 | 移植并有重点检查记录，不代表全量测试或端到端验证 |
| `covered_local` | 1 | 冻结本地已有相应依赖/行为 |
| `cancels_within_upstream_range` | 2 | 上游范围内原变更被撤销，不按原补丁重复移植 |
| `not_ported` | 0 | 无 |
| `superseded_in_range` | 2 | 早期版本被冻结点版本覆盖 |
| `metadata_aligned` | 1 | 冻结版本已对齐 |
| `local_documentation_differs` | 1 | 本地 README 赞助信息布局不同 |

因此，“113 项审过”不等于 113 项都已合入：当前已核对 4 条元数据的最终状态，四条元数据的复核结果已归档。发布 GitHub Actions 完整构建 dry-run 与真实签名上传待验收。

## 已补入工作区的上游差异

- **#9171 Codex 配置：**OpenAI 普通及 WS 生成配置新增 `[sandbox_workspace_write]` 下的 `network_access = true`。`UseKeyDialog.vue` 与对应断言已提交为 `80f7ccf0c`。定向测试 19 项通过，文档检查通过。
- **#8839 Antigravity：**冻结净补丁仅把首段内容前的重复心跳测试切到 `synctest`。工作区还有来自更早上游 #8673 和 #8826 的运行时适配，涉及首段内容超时和粘性会话解绑。定向测试通过（service 1.430s，handler 0.077s）。从冻结上游补入 #8673 的慢响应头和思考分片两项回归，用例重跑通过（1.443s）。核对了响应头后的首段内容期限、已提交空流的错误类型及粘性解绑调用。流结束仍沿用本地 `FinishEvents` 的资源预算检查。
- **#9211 发布矩阵：**从上游冻结点恢复 `.github/release-tools/`，工作流已切到确定 source SHA、按 GoReleaser 目标矩阵分别构建、校验产物和 dry-run。保留本站更新器所要求的 Ed25519 `checksums.txt.sig`：正式完整发布保持 draft，只有签名密钥与公钥匹配、签名上传成功后才公开；dry-run 跳过登录、推送、签名、Release 发布和外部通知。按本仓库配置保留 Go 1.26.11、pnpm 11.17.0、仓库自身 GHCR 镜像名。尚未在 GitHub Actions 上实际运行 workflow。
- **版本文件：**`backend/cmd/server/VERSION` 对齐冻结上游 `0.2.27`，本地提交 `f6ead62c6`。

- **#9241：**将已验证 JSON 的压缩触发器无变化快路径及 Responses 顺序归一调用补到本地。保留现有请求视图重建与代码路径；定向 service 测试通过（4.953s）。

- **#9232：**已比对冻结补丁与本地代理列表和选择器。名称或主机名/IP 搜索及空白处理已有对应实现。SQL mock 测试和前端两份测试共 11 项通过。独立 PostgreSQL 与 Redis 容器中的 `TestProxyRepoSuite/TestListWithFilters_Search` 通过（2.821s）。
- **#9241 回归：**`205bcf5f4` 在实际 Responses 转发测试中加入重复触发器，验证上游请求仅保留末尾一项。四条现有转发测试路径均通过。

## 复核结果与剩余差异

- **4 条非 PR 元数据已核对：**`0f667145` 的 `0.2.25` 和 `f53641e5` 的 `0.2.26` 均被 `4f41f253` 的 `0.2.27` 覆盖，最终版本文件已对齐。`ce7940a9` 更新上游三语 README 的赞助商列表并删除旧标识。已核对本地三语 README 没有该列表，旧标识也未被 Git 跟踪，记录为无对应修改。
- **#9004：**补齐粘性会话写回回归测试。仅在测试中补上本地 `RateLimitService` 依赖。`go test -tags=unit ./internal/transport/http/handler -run '^TestGatewayMessagesStickyWritebackAfterForward$' -count=1` 通过（1.240s）。
- **#9080：**队列惰性初始化和契约回归测试已补入工作区。`go test -tags=unit ./internal/application/service -run TestContentModeration.*Queue -count=1` 通过（0.073s）。全量测试覆盖未被该筛选式选中的用例。
- **#9087：**已复核现有 HelpTooltip.spec.ts。覆盖窗口滚动、容器滚动和窗口缩放，10 项测试全部通过。
- **#9239：**补齐 WS 每轮等待用户并发槽位回归测试。`go test -tags=unit ./internal/transport/http/handler -run TestOpenAIResponsesWebSocket_WaitsForUserSlotOnEveryTurn -count=1 -v` 通过（0.736s）。
- **#9211：**本地提交 `a1b5083f3`。工具测试 12 项及 actionlint 通过。Docker 本地非发布构建对冻结应用提交 `0b7a994bf` 的前端生产构建成功（273 个资源文件）；Linux 容器中按 5 个 GoReleaser 目标配置、Go 1.26.11、embed tag 和 release ldflags 完成交叉编译。5 份归档通过本仓库 `collect`、SHA256、提交/版本 manifest 校验，镜像 contexts 验证通过；Docker Buildx 的 linux/amd64 与 linux/arm64 OCI 镜像构建成功，未推送。Docker 内 GoReleaser 2.20.4 对当前提交 `efcc95163` 实际执行五个目标的 snapshot 构建和归档（linux/amd64、linux/arm64、windows/amd64、darwin/amd64、darwin/arm64）；5 份归档的 SHA256 与 commit/version provenance 校验通过，Docker contexts 成功生成。最终仅文件清点命令因容器 BusyBox 不支持 `find -printf` 返回 1；单独重跑 GoReleaser `verify` 和 `contexts` 成功（10 个归档/manifest 文件、12 个 context 文件）。配置 `check` 报上游归档字段弃用（退出 2），snapshot 构建成功（退出 0）。GitHub Actions workflow、签名上传和正式发布仍未运行。
- **#9085：**已按冻结上游净补丁移植到模块化路径。默认 UA 为 `opencode/1.19.6`，支持 `OPENCODE_USER_AGENT_VERSION` 的三段数字版本覆盖，非法或空值回退默认。新增三组上游测试及 OpenCode/Command Code 相关回归均通过。

## 审查时点已发现的纠正项

- #9213 的 8192 是 message-limit registry 的条目上限，不是消息字节限制。
- #9191 原提交已在本地历史中。复核发现 Grok WebSearch 和 XSearch 共用的入口缺少选中账号后的审核，已在获取并发槽前接入现有审核逻辑（`b35379c0a`）。`go test -tags=unit ./internal/transport/http/handler -run 'Moderation|XSearch|WebSearch' -count=1` 通过（0.080s）。
- #9231 对应提交已在冻结本地 main 的提交历史中。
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
| 后端全量 unit `go test -tags=unit ./...` | PASS，干净临时工作树 `a3455f210` 可写挂载运行退出码 0；service 301.074s，handler 72.339s，repository 15.647s。 |
| 发布 workflow GitHub Actions dry-run / 真正签名上传 | NOT RUN |
| `git diff --check` | PASS |

## 冻结清单完整性

冻结区间的 Git 第一父链共 113 个提交，与清单顺序逐项一致，无重复。按 `git diff --binary <sha>^1 <sha>` 重算 SHA-256，113 项全部匹配，包括删除二进制赞助商标识的 `ce7940a9`。此检查验证上游补丁来源，本地实现仍须逐项复核。

在独立工作树检出 `568f19aa7` 后，Antigravity、粘性写回、WS 槽位等待和内容审核队列的后端定向回归通过（service 2.952s，handler 0.474s）。

## 工作区边界

回归测试、#9171、版本文件和 #9211 已合入本地 main。工作区其余改动仍待逐项复核。全量后端 unit 测试可写挂载通过。尚未完成全部上游 PR 逐项终审与 manifest 状态核对。
