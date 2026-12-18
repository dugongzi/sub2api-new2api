# 双上游同步验收记录

## 1. 来源

本地 c0c7121fcda033db5e46a84cc825c13395de5aa7，冻结 W bbdd6de93857a7c3c1a678488f9a963ba4406896、N bf5be384a8fe050be86a554b4c9f37468a96f8cc。
[来源盘点](inventory/README.md)记录了 57 个 W 和 973 个 N 普通提交。共同项关联只说明来源重复，能力覆盖仍需审查。

## 2. 网关

共享协议修复见 ee8b32dc7e。Gemini、Vertex、Cline、余额告警等专项见 remaining-5.log。取消与透明重试须覆盖发送前和发送后两种时序。

## 3. 视频

检查上传、删除、Responses 透传和解析、账号及渠道策略、资源释放及多轮计费。最终验收待完成。

## 4. 计费与调度

断连和部分输出后错误的 handler 专项在 drain-recheck-2.log 返回 ok 1.971s。绑定计费回归见 remaining-recheck-1.log。

## 5. 前端及通知

前端第三轮 make test-frontend、pnpm run typecheck、pnpm run lint:check、pnpm run build 和 pnpm run test:run 均 exit=0。611 个测试文件、4296 项通过。构建有超过 500 kB 的资源包警告。

## 6. 配置和迁移

测试仅使用独立网络 dual-upstream-test-20261218 及专用 PostgreSQL 和 Redis。repository 集成测试在空库通过，耗时 60.756 秒。复用该库导致全量测试读到前轮账号，后续每轮使用新数据库。基线升级、混合版本与回滚尚待验证。

## 7. 全量验收

早期失败保留在本地 unit-full-1.log、unit-full-2.log、unit-full-3.log 和 integration-full-1.log。布局脚本修复 CRLF 处理并拆分超长文件后，make-test-backend-3.log 已进入 go test。原始日志仅保留在本地，避免提交敏感数据。

## 8. 最终验收清单

以下均为待执行条件。日志记录工作目录、精确源码 SHA、命令、退出码、关键输出和环境。失败首次记录必须保留，基线存在的失败另列影响范围，不能记为 PASS。

- [ ] 两个来源窗口全部入账，共有项关联到唯一实现，所有未完成能力明确列出。未完成项存在时整体不能宣称完整合并。
- [ ] `make check-docs` 通过，新增专题加入 docs/README，修改目录的职责与契约文档同步。
- [ ] 根目录 `make test-backend` 通过。该目标包含后端测试及 lint，不能用小范围测试替代。
- [ ] 在 backend 运行 `go test -tags=unit ./...` 通过，确保带 unit build tag 的配额等用例实际执行。
- [ ] 根目录 `make test-frontend`，frontend 下的 `pnpm run typecheck`、`pnpm run lint:check` 和 `pnpm run build` 通过。
- [ ] 在 backend 运行 `go test -tags=integration ./...`，使用隔离 PostgreSQL/Redis 验证迁移、结算、并发和缓存。先读仓库测试环境说明，禁止借用生产或共享库。
- [ ] 使用仓库部署流程完成后端和前端生产构建。涉及 Ent/Wire 时执行 `cd backend` 后 `make generate`，审查并提交应有生成结果。
- [ ] 对新增及受影响功能分别验证 JSON、SSE、WebSocket，无法适用的组合注明协议原因。视频默认关闭、开关继承、断连计费、重放与额度释放均有证据。
- [ ] 迁移完成空库安装、基线升级、幂等重跑及混合版本兼容验证。失败回滚演练使用隔离数据，回退二进制不盲目执行 Down SQL。
- [ ] 本地保留项回归通过，包括 Ollama Cloud 保存设置、多模态监控、支付恢复和渠道错误统计。
- [ ] `git diff --check` 通过，没有未解决冲突、密钥或临时日志误入提交。
- [ ] PORT_PROGRESS 按本轮单独追加记录，保留历史事实。验收后的集成 SHA 已合入确认的目标分支，报告中列出实际 SHA 和逐项命令输出。

Windows 宿主无 Go 时使用仓库 Docker 流程及 Go 1.27.5。不要把本次已通过的旧测试当作合并后验收。本轮推送和发布不包含在“编写合并文档”中，后续执行时按用户授权范围处理。

## 9. 交付

集成分支 sync/dual-upstream-20261218。尚未合入目标分支，未推送或部署。参见 [进度](PROGRESS.md)。
