# N 网关、计费及扫描优化审查

审查基线为本地 `350af6d1f4`，来源为 N `4598f5701f` 与冻结点 `bf5be384a8`。以下为源码核对，后续适配单列。没有复用上游性能数字作为本地验收结果。整体仍为部分适配。

## 计费与调度

下表中的服务文件位于 `backend/internal/application/service/`，仓储文件位于 `backend/internal/infrastructure/repository/`，HTTP 文件位于 `backend/internal/transport/http/handler/`。

| 项目 | 本地证据 | 结论与下一步 |
| --- | --- | --- |
| 用户倍率写入与缓存 | `2776881904` 的 admin_group.go、admin_user.go、user_group_rate_repo.go、迁移 396 和 TestRateProfileConsistencyAndReplay | 已适配事务、跨实例失效。回归应覆盖清空后保留 RPM、写入失败回滚与重放。 |
| 费率快照 | user_group_rate_resolver.go 的 APIKey.BillingRate 与 RateForKey，gateway_usage_billing.go、openai_gateway_usage.go、openai_gateway_usage_multimodal.go、openai_live_billing.go 和 video_balance_hold.go 的调用 | 主要结算与预留路径已使用快照。profit_control.go 的 resolveProfitControlGate 仍查动态倍率，gateway_key_billing.go 的 resolveKeyBillingRate 及 media_studio.go 的估价也直接查倍率。待验证鉴权后调价时利润过滤、估价和最终扣款能否保持一致。 |
| 计费确认 | gateway_handler_support.go、openai_gateway_support.go 的两类提交函数在 Submit 成功时返回，拒绝时同步执行 | 基线有过载兜底，内存队列受理到仓储确认之间仍有窗口。N 增加 SubmitBilling 及仓储确认通知。需验证任务失败、异常、停止、同步兜底均不会让调用者无限等待。 |
| 粘性选择 | gateway_scheduling.go 的 selectAccountWithLoadAwarenessInGroup 在组回退后先读 prefetch，再读会话缓存 | N 抽取 schedulingStickyAccount 保持该顺序。该局部无需搬移，未据此认定整条调度链等价。 |
| 计数响应体 | openai_gateway_count_tokens.go 两处 io.ReadAll。gateway_count_tokens.go 的另一组接口已限长 | 两个 OpenAI 路径需分别限制无 Content-Length 的响应，并保留各自 502 格式。其他上游客户端的读取限制仍需单独盘点。 |

## 性能差异

- gateway_handler_models.go 按平台调用 GetAvailableModels，gateway_service.go 按 TTL 缓存。N 的 GroupModelCatalog 在请求内复用一次账号读取。要核对冷启动、空组、组合路由及各平台模型归属。
- http_upstream.go 的普通及 TLS 客户端在写锁内调用 evictIdleLocked、evictOldestIdleLocked。N 的 http_upstream_pool.go 引入分段构建锁、账号索引、最小堆和锁外关闭。迁移前需覆盖全忙拒绝、路由切换、连接释放和客户端复用，不能用普通请求通过代替并发验证。
- usage_log_repo_insert.go 仍使用 bestEffortRecent.SetDefault，缺少 N 的 8192 条准入限制。这里只涉及近期日志去重缓存，不能对待结算任务套用淘汰策略。
- 前端 AccountUsageCell.vue 把组件内 _usageCache 传入 useAccountUsageLoader。N 将缓存和进行中的请求提升到页面。应核对重挂载、强制刷新和账号切换时的去重与失效。

## 自动重置扫描

冻结 N 的 `backend/internal/infrastructure/repository/account_repo_auto_reset.go` 使用 ListOpenAIAutoResetAccountIDs，按 ID 游标一次最多读取 100 个 ID。配套 `backend/migrations/387_openai_auto_reset_credit_scan_notx.sql` 并发创建部分索引，仅包含未删除、活跃、可调度、无父账号、OpenAI OAuth 且 JSONB 开关为布尔 true 的账号。

本地 openai_quota_auto_reset.go 的 scanEnabledAccounts 每页调用 ListWithFilters。account_repo_list.go 先 Count，再做 Offset、Limit 和 accountsToService。可调度性和开关留在 Go 中判断，SQL 无法推出部分索引谓词。单独添加该索引没有解决扫描问题。

移植应同时调整查询和迁移编号，保留扫描锁与消费前复核。openai_gateway_scheduling.go 的 resolveAccountExtraBool 兼容字符串和数值，直接使用布尔 JSONB 谓词可能遗漏历史数据。需先验证兼容值、父子账号边界及历史写入，并在隔离库覆盖多页、禁用、删除、并发变更和执行计划。当前未添加索引。

## 基线后的变更

- `c695f5e292` 增加计费提交确认，`b73fb2e40f` 限制两条计数路径的响应体。Docker Go 1.27.5 下执行 `go test -tags=unit ./internal/application/service -run 'TestTokenCountersLimitUnknownLength|TestOpenAIGatewayService_Forward(ResponsesInputTokens|CountTokensAsAnthropic)' -count=1 -v`，输出 `PASS` 和 `ok .../service 0.476s`。两种协议各验证四个无长度边界，覆盖错误结构及关闭响应体。
- 工作区已将利润门、媒体估价和密钥计费信息接入用户及分组匹配的认证倍率。WS 后续轮次采用刷新后的倍率绑定和金额窗口上限，校验密钥、用户、分组、平台与订阅类型。轮次未命中已知倍率时走动态查询，避免回退到连接建立时的旧倍率。
- 工作区的迁移 400 和 ListOpenAIAutoResetCandidates 配套实现游标扫描，保留历史值供 Go 解析。上节描述的是原基线缺口。

## 复核命令

```sh
git show 4598f5701f:docs/reviews/project-optimization-20261212.md
git diff 4598f5701f^ 4598f5701f -- backend/internal/application backend/internal/infrastructure/repository backend/internal/transport/http/handler
git show 2776881904 --stat
git show bf5be384a8:backend/internal/infrastructure/repository/account_repo_auto_reset.go
git show bf5be384a8:backend/migrations/387_openai_auto_reset_credit_scan_notx.sql
```
