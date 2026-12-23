# HTTP Handlers

handler 负责协议边界：校验请求、提取调用上下文、调用 application service，并将结果写为 HTTP/SSE/WS 响应。

## 文件索引

状态板压力测试只使用独立、空白、可销毁的 PostgreSQL 和 Redis。依次加载迁移 404、405 与 `testdata/board_snapshot_load.sql`，设置 `BOARD_LOAD_FIXTURE_DSN` 和 `BOARD_TEST_REDIS`，从 backend 执行 `go test -tags=unit -count=1 -v ./internal/transport/http/handler -run TestBoardSnapshotLoad -timeout 210s`。该用例会独占锁定测试库 usage_logs，模拟 100 个并发读取。模拟目录模型，真实执行数据库、缓存和 Gin handler，不含公网耗时。

| 前缀/目录 | 职责 |
| --- | --- |
| `admin/` | 管理端 handler |
| `dto/` | API 输入输出 DTO 和映射器 |
| `quotaview/` | 配额展示投影 |
| `auth*` | 登录、OAuth、会话和当前用户接口 |
| `oauth2_provider*` | OAuth2 provider 协议响应、授权审批和资源接口 |
| `gateway*` | Anthropic/Claude 网关入口 |
| `gateway_systemone.go` | TypeSafe 原生 System One：审计、槽位、失败转移和请求结束后的结算 |
| `openai*`, `codex_bootstrap*` | OpenAI/Codex/Responses/Images/WS 入口及合成首轮输入适配 |
| `payment*`, `batch_image*`, `image_task*` | 支付和图片任务接口 |
| `chat*`, `admin/chat*` | 用户在线客服与管理员客服收件箱接口 |
| `ops*`, `usage*`, `channel_monitor*` | 运维、用量和监控接口 |
| `wire.go`, `handler.go` | handler 聚合与依赖注入 |

`gateway_handler.go` 只保存 handler 状态与构造器，端点和协议辅助拆在 `gateway_handler_messages.go`, `gateway_handler_models.go`, `gateway_handler_usage.go`, `gateway_handler_errors.go`, `gateway_handler_count_tokens.go`, `gateway_handler_billing_errors.go` 和 `gateway_handler_support.go`。

`openai_gateway_handler.go` 只保存 handler 状态、构造器和共享映射辅助；Responses、Messages、WebSocket、调度、错误处理及网络安全策略分别位于同名前缀的 `responses`, `messages`, `websocket`, `responses_scheduling`, `support` 和 `cyber_policy` 文件。

本包不得导入 repository、Ent、GORM 或 Redis。长 handler 应把协议写入器、失败映射和子流程拆到同名前缀文件。

## Messages 与视频

`gateway_handler_messages.go` 完成准入和安全审查后调用 `gateway_messages_forward.go`。非流式等待和日志由 `gateway_nonstream_drain.go` 负责。视频文件操作和帧审核接入见 `openai_video_files.go`。
