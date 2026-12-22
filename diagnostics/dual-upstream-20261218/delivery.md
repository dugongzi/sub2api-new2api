# 双上游本地交付记录

## 范围和已有功能

本地基线 `c0c7121fc` 已包含 Ollama Cloud 设置保存修复、Command Code、Cline、Claude 兑换、GPT-6.2、Ultra Fast、30 分钟与 12 小时分价、模型广场、管理密钥、风控和 Exa。本轮没有将它们全部计为新增。新增能力包括 Codex 视频读取桥、WebSocket 图片压缩预算、管理员通知、独立文档站与地区资源、创建向导、通用 SSE 读取和转发。已有功能的变更包括密钥并发校验、模型广场快照隔离、分组限速、批量扣费、平台约束以及断连清理。

集成分支在 `f26b05f875` 快进到本地 main。后续提交截至 `30de0c3a5a`。自 `cf3ec87cd7` 后后端只增加 HTML 缓存头测试和流式读取器关闭断言。自 `89b92a183d` 后前端目录未变。构建镜像只存在本机，未替换现有服务。

## 来源统计

| 来源 | 冻结提交 | 普通提交 | 适配记录 | 共享复用 | 本地策略或版本差异 |
| --- | --- | ---: | ---: | ---: | ---: |
| Wei-Shaw/sub2api | bbdd6de938 | 57 | 56 | 0 | 1，保留本地版本 |
| DR-lin-eng/sub2api-no2api | bf5be384a8 | 973 | 526 | 57 引用 W，其中 56 适配、1 保留版本 | 37 条本地策略、24 条版本 |

[归属表](inventory/n-introductions.json)将 N 的 973 个普通提交分为直接 599、共享 57、两次历史 PR 163 和 141、合并证据 13。按第一父净差异记录的 664 项包含 W 57 项和 N 607 项。N 另有 19 条上游审查记录及 1 条空差异。两种口径不能相加。未分类条目为 0。适配记录包含既有功能复用，不能按数量推算新增功能。[台账](RESOLUTIONS.json)保留每项的净差异摘要、判定和证据。上游独有测试名仍有 293 个，包含异名覆盖、历史撤回和策略差异，未将名称匹配视为行为证明。

## 未照搬的行为

保留本地人民币定价、管理密钥分离及更严格的资源授权、恢复已验证迟到款、本地平台和监控开关、版本及品牌。未把传统管理密钥自动转换成自定义权限密钥，未切换所有上游默认值，也未逐页复制全部样式。未验证线上吞吐量等价或每一种浏览器授权组合。台账的全量能力等价标志保持 false，以下差异不作为已实现上游功能计数。

| 来源 | 原提交 | 保留理由 |
| --- | --- | --- |
| W | bbdd6de938 | retain local fork version, no release requested |
| N | c643c748c7 | 保留默认关闭及部署方 HTTPS 白名单，不内置第三方来源或采用其分块脚本。 |
| N | 5a42788b5e | 保留本地策略，具体差异及未覆盖范围见 admin-scope-check.md 中 5a42788b5e 对应条目。 |
| N | b735da0b83 | 保留本地缓存和存储预付默认开启、每 Key 不限和现有 TTL 配置 |
| N | 28cf6079aa | 保留本地默认最少 5 个样本，可显式配置为 1，最近 15 分钟健康判定为 10 |
| N | 31104645b7 | 保留本地默认最少 5 个样本，可显式配置为 1，最近 15 分钟健康判定为 10 |
| N | 27afc6ef0d | 保留本地默认启用 TCP 探测；支持显式关闭 |
| N | 9e7d776df8 | 仅原上游触发 CLA，保留固定 action 和评论过滤 |
| N | a59919cae4 | 保留本地默认恢复已验证迟到款，退款与凭证权限有回归 |
| N | 099ea2f538 | 保留本地策略，具体差异及未覆盖范围见 admin-scope-check.md 中 099ea2f538 对应条目。 |
| N | 8356e95126 | 保留本地缓存和存储预付默认开启、每 Key 不限和现有 TTL 配置 |
| N | 746ed533b3 | 保留本地策略，具体差异及未覆盖范围见 cross-2.md 中 746ed533b3 对应条目。 |
| N | 56b0096369 | 保留本地策略，具体差异及未覆盖范围见 admin-scope-check.md 中 56b0096369 对应条目。 |
| N | 06f878f5e6 | 保留本地策略，具体差异及未覆盖范围见 admin-scope-check.md 中 06f878f5e6 对应条目。 |
| N | e30744bc80 | 保留本地策略，具体差异及未覆盖范围见 admin-scope-check.md 中 e30744bc80 对应条目。 |
| N | 4114fedd18 | 7d_oi 恢复检查新鲜度、独立模型与 CAS，见 fable-unit-2、fable-int-1。本地保留默认关闭的提前恢复开关 |
| N | ade20f4e47 | 接入 Bedrock 等热点优化，保留本地工具规则和部分独立扫描。未逐处验证性能等价。 |
| N | a0340d4dde | 冻结 N 已撤回原六平台扩展，保留 Anthropic 和 OpenAI API Key 范围。 |
| N | 570d59e9ac | 阈值与冻结来源相同，保留本站默认开启长上下文别名。 |
| N | 78a96a6a6d | 保留本地更严格的错误恢复条件，成功读取额度也不清除刷新错误 |
| N | b0e0c3122d | 保留本站设置卡片划分和模型目录优先回退策略。 |
| N | 1bde1e0013 | 保留本地拒绝不支持推理强度的行为，不自动转换为 low。 |
| N | 64113ee7ba | 接入 Bedrock 等热点优化，保留本地工具规则和部分独立扫描。未逐处验证性能等价。 |
| N | 9cd1a1eb21 | 上游赞助专属改动，保留本地品牌 |
| N | 6b3c92d711 | 保留本地策略，具体差异及未覆盖范围见 cross-2.md 中 6b3c92d711 对应条目。 |
| N | be22b7d4f4 | 保留显式 none 的既有倍率配置，未指定时按 1 倍 |
| N | 93d72004dc | 仅原上游触发 CLA，保留固定 action 和评论过滤 |
| N | 4ec5728811 | 保留本地独立管理密钥规则及页面布局，覆盖关键页面、资源范围、价格与风控转发。未引入传统密钥与自定义密钥的隐式转换。 |
| N | 3808b10c3b | 保留本站设置卡片划分和模型目录优先回退策略。 |
| N | 9494105c7e | 保留本地策略，具体差异及未覆盖范围见 late-check.md 中 9494105c7e 对应条目。 |
| N | fa392150a3 | 保留本站 Gemini 无签名批次逐项填充及截断后清空历史策略。 |
| N | e73e93c4c9 | 保留本站 Gemini 无签名批次逐项填充及截断后清空历史策略。 |
| N | ce7940a900 | 上游赞助专属改动，保留本地品牌 |
| N | fa5fcab5f0 | 上游赞助专属改动，保留本地品牌 |
| N | 87d122ded6 | 上游赞助专属改动，保留本地品牌 |
| N | 704e2aa7a8 | 保留本地分层、目录和台账结构，未逐文件照搬。 |
| N | 147516ecfe | 保留本地分层、目录和台账结构，未逐文件照搬。 |
| N | 27f8f07cee | 保留本地分层、目录和台账结构，未逐文件照搬。 |

其余 24 条版本差异统一保留本地版本。[管理权限](admin-scope-check.md)、[协议和前端差异](cross-2.md)、[广场和密钥](plaza-last.md)、[计费](billing-last.md)、[批量适配](batch-last.md)、[流式转换](late-stream.md)、[数据库和代理](late-db.md)、[重试和额度](early-last.md)提供具体核对过程。

## 八项验收

后端 go test 在 backend 执行，前端 pnpm 在 frontend 执行，make test-* 在根目录执行。日志保存在本地诊断目录，不提交原始运行日志。下表中的路径为主要改动，完整清单可运行 `git diff --name-only c0c7121fc 30de0c3a5a`。

| 任务 | 改动与本地 main 提交 | 命令及关键输出 | 下一项 |
| --- | --- | --- | --- |
| 1/8 来源核对 | inventory、RESOLUTIONS.json，959f2d295e 后继续更新 | `py -3 diagnostics/dual-upstream-20261218/inventory/verify_acceptance.py` → verified resolutions 664 W entries 57 matched test references 189。附加检查确认所有本地提交引用均在 HEAD 祖先链。 | 2/8 |
| 2/8 协议与重试 | openai_gateway_websocket.go、openai_tool_result_retry.go、shared/apicompat，a51a333356、8c2464bffb | `go test -tags=unit -p 1 -count=1 -v ./internal/application/service ./internal/transport/http/handler -run ToolResult` 所覆盖的 focus-375 用例通过，含普通和透传 JSON、SSE、WS 三模式及输出后停止。focus-389 的 apicompat 包 0.456s。 | 3/8 |
| 3/8 视频 | codex_video_read_bridge.go、gateway_video_read_acceptance_test.go，fcb3c47e11 | `go test -tags=unit -count=1 -v ./internal/transport/http/server/routes -run GatewayVideoRead` 在 focus-400 中通过，客户端 JSON/SSE、断连一次结算和释放、错误实例、冷启动均 PASS。开关及暂存限制见 [视频证据](early-check.md)。 | 4/8 |
| 4/8 计费与调度 | usage_billing_queue_consumer.go、gateway_scheduling_limits_test.go，50fb097dc2、cf3ec87cd7 | `go test -tags=integration -p 1 ./internal/infrastructure/repository -run TestDurableUsageBillingQueueConcurrentConsumersApplyExactlyOnce` 在 integration-full-377 中 PASS 6.92s。unit-393 中同组 RPM 不回源、V2 候选页双限额和三项 GatewayLoadSelection PASS。 | 5/8 |
| 5/8 管理与前端 | admin_notifications.go、SettingsNotificationsTab.vue、CreateAccountWizard.vue、useTableLoader.ts，98f0592a10、89b92a183d | `make test-frontend` 含 `pnpm run lint:check`、`pnpm run typecheck` 和 375 项关键测试。接着 `pnpm run build` → built in 49.61s，`pnpm exec vitest run --maxWorkers=3` → 644 passed、4523 passed。front-374 退出 0。focus-400 中管理员通知二次验证 PASS。 | 6/8 |
| 6/8 迁移与构建 | migrations/402、403、mixed.sh，f9cb339380、319f9f6e24 | `make generate` 后逐项 diff → GENERATED_MATCH。隔离环境 `sh diagnostics/dual-upstream-20261218/mixed.sh` 与 DUAL_FRESH_ONLY=1 两轮均 PASS，升级与空库各 376 条，重跑各自摘要不变。旧版回写、失败 DDL 无回执、回退进程读写均通过。生产构建命令见下。 | 7/8 |
| 7/8 全量复核 | 后端与前端、inventory、mixed.sh，cf3ec87cd7 到 30de0c3a5a | 隔离 PG 17 和 Redis 8 执行 `go test -tags=integration -p 1 ./...` → service 185.334s，repository 81.879s，routes 8.271s，退出 0。其他命令见下。 | 8/8 |
| 8/8 本地合入 | docs/PORT_PROGRESS.md、README.md、本交付记录 | `make check-docs` → Documentation checks passed. `git diff --check c0c7121fc HEAD` 和 `git ls-files -u` 均无输出。集成历史已在 main，未推送。 | 无外部发布操作 |

## 验证说明

- 生产构建在仓库根目录通过 cmd.exe 执行 `git archive 319f9f6e24 Dockerfile .dockerignore backend frontend docs/legal deploy/docker-entrypoint.sh | docker build --progress=plain -t sub2api-dual-verification:319f9f6e24 -`，production-build-392 退出 0，镜像 ID 前缀 ff1397db03e7。
- 30de0c3a5a 的 focus-400 使用 `go test -tags=unit -count=1 -p 1 -v ./internal/application/service ./internal/transport/http/server/routes -run 'PlatformQuota|CancelledPaymentRecovery|AdminNotification|OpenAIPassthroughFinishesAtTerminalEventWithoutEOF|GatewayVideoRead'`，两包 0.525s 和 0.744s。Ollama Cloud 设置写读、迟到付款恢复、首个终态关闭读取器均通过。
- 同提交 integration-full-399 使用 `go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository -run 'TestMonitorProviderMigrationUpgrade|TestOllamaCloudPlatformConstraints|TestUsageLogRepoSuite/TestAccountUpstreamErrorCounts'`，多模态监控升级 3.87s，平台约束 0.02s，上游错误统计 0.01s。
- 首轮失败保留在本地日志。front-373 的 VueUse 类型错误已修复。focus-371 的 HTTP 录制解压和 WS 按轮模型已修复。focus-381 的探测并发与关闭超时见 batch-last.md。integration-full-382 的 unit 专用替身移入带标签的文件，补齐数据库模拟的第 17 列。mixed-394 的 374 条断言未计入新增两条迁移，核对 363 条基线和 13 条新 SQL 后改为 376。make-test-backend-391 的 errcheck 已改为检查 Close 返回值。
- 319f9f6e24 的 unit-393 运行 `go test -tags=unit -p 1 ./...`，service 343.490s、repository 16.737s、routes 7.983s，退出 0。随后 30de0c3a5a 仅改测试清理，focus-400 已在 unit 标签下复验。

30de0c3a5a 的 `make test-backend` 退出 0，service 184.039s、routes 7.959s、golangci-lint 0 issues。
