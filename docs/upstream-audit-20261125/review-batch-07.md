# 任务 7 · batch-07 逐文件复核

W `328db26f4`，L `6b01de95f`。`verdicts.csv` 第 50–57 行共 8 项，原判 6 个 REAL_GAP、2 个 PARTIAL。8 个对应文件均已存在。按生产行为复核，5 项一致，1 项实现一致但管理写路径缺专项测试，2 项在调用方仍有可定位的行为差异。以下为固定提交的源码及测试断言审查，未执行 Go 测试或构建。

路径约定：服务文件在 W 的 `backend/internal/service/`、L 的 `backend/internal/application/service/`。管理 handler 在 W 的 `backend/internal/handler/admin/`、L 的 `backend/internal/transport/http/handler/admin/`。L 的仓储与路由分别在 `backend/internal/infrastructure/repository/`、`backend/internal/transport/http/server/routes/`。以下行号归属所标版本，可用 `git diff 328db26f4:<W路径> 6b01de95f:<L路径>` 复核整文件。

### 1. `backup_restore_state.go` — REAL_GAP → 一致

- 逐行比较 W 1–85 与 L 1–87，差异为错误包路径及两行来源注释。`beginBackupRestore` 在记录锁内检查备份已完成、拒绝已有恢复，持久化开始时间。`saveRestoreRecord` 校验恢复所有权，失败回写只动恢复字段。成功恢复可重新登记被整库恢复移除的记录，保留现有月归档保护。
- 生产入口在 W `backup_service.go:1026`、L `backup_service.go:1040`。W 1047–1111 与 L 1061–1131 的异常、中断和完成分支均回写 `saveRestoreRecord`。
- W `backup_recovery_test.go:29–203` 的八个测试在 L `backup_restore_state_test.go:30–221` 有对应。L 185–191 断言另一实例无法二次恢复或删除，194–201 断言失败回写不能复活记录，204–221 断言旧结果不能释放新恢复的保护。

### 2. `custom_admin_key_group_models.go` — REAL_GAP → 一致

- 复核对象是服务文件。W 1–56 与 L 1–57 仅 import 和列表方法注释有差异。两条操作均先做 simple-mode 检查。更新限制模型条数及 ID 长度，归一化后交仓储，只有写成功才失效分组鉴权缓存。列表把分页、平台、状态和搜索参数交给受限仓储。
- W/L 管理 handler 同名文件 122、154 行分别调用更新、列表。L `routes/admin.go:489` 注册受限 handler，仓储同名文件 21、55 行分别处理事务写入和按授权范围查询。
- W 服务测试第 27 行、L 服务测试第 28 行核对归一化与成功后才清缓存。L 仓储 `custom_admin_key_group_models_test.go:18,47,85` 覆盖回滚、跨页规则配对和平台不符。L 管理 handler 同名测试 78–183 行覆盖列表投影、模型读权限、混合写入和允许字段。

### 3. `custom_proxy_options.go` — REAL_GAP → 一致

- 全文件仅分页包 import 不同。`ListProxyOptions` 传页码、大小及去空白的检索词，回传仓储总数。`SampleProxyOptions` 调用独立抽样查询。两者在仓储未实现所需接口时显式返回错误。
- W/L `custom_admin_key_proxies.go:122–132,157–162` 分别接入无分页抽样及分页查询。L 仓储 `custom_proxy_options.go:17–36,38–55` 只读取候选展示字段，抽样先筛选有效代理，再数据库随机排序、限 50 个。handler 同名 DTO 投影见 `custom_admin_key_proxies.go:17–29`。
- L `custom_proxy_options_integration_test.go:17,54,87` 分别检查字段投影、搜索匹配、有效期及 50 条上限。`custom_account_proxy_selection_test.go:17` 另查大池分页和搜索范围。

### 4. `grok_stream_idle.go` — PARTIAL → 核心已接入，超时 SSE 仍有协议差异

- W 1–47 与 L 1–48 仅一处新增，L 42 行显式赋 `GatewayFailureScopeRequest`。默认 180 秒、正配置覆盖、两分钟冷却、502、同账号最多重试一次及截止时间均保留。W/L `grok_stream_idle_test.go:12–35` 检查超时取值、错误、重试预算与非 Grok 账号。
- W `openai_gateway_response_handling.go:186,1018–1025` 对应 L 同文件 201、1026–1034。两边在 Grok 分支做短冷却，可切换时关闭上游并返回 failover，已有输出时发送流内错误。
- **确证差异**在已经开始输出后的错误事件。W 同文件 318–325 的 SSE JSON 顶层含 `code`、`message`、`param`，超时调用传入 `stream_timeout` 和人类可读消息。L 363–370 将 `code/message` 放在嵌套 `error` 内，二者都取 `stream_timeout`。使用 W 顶层字段的消费者读到的数据不同。前述 helper 测试只断言提交输出前的错误对象或超时值。

### 5. `group_codex_models_manifest.go` — REAL_GAP → 生产一致，缺管理写入专项回归

- W/L 全 86 行仅错误包路径不同。21–48 行对非 OpenAI 平台清零，剔除非正 ID 并按原序去重。55–86 行对启用配置要求 1–10 个账号，且均为组内活跃 OpenAI 账号。
- W `admin_group.go:413,639,1085–1087` 对应 L `admin_group.go:500,734,1194–1196`，覆盖创建时拒绝立即启用、创建归一化和更新时校验。L 管理 `group_handler.go:766,918` 接入创建和更新，运行时 `openai_codex_models_handler.go:60–94` 读取配置及回退开关。
- L `group_repo_integration_test.go:1142–1177` 和 `new_group_fields_projection_integration_test.go:27,64` 检查入库、清零和鉴权投影，`openai_models_handler_test.go:49,112,143` 以已配置组检查消费端。W `admin_service_group_test.go:2170,2280,2302,2319,2337` 还直接调用管理服务检查更新校验、非 OpenAI 清零、字段省略保留、创建启用拒绝和禁用接受。在 L 的后端测试中按配置字段、校验函数和错误码检索，未找到这组写入边界的对应断言。

### 6. `openai_responses_orphan_precheck.go` — REAL_GAP → 一致

- W/L 全 133 行相同。14 行预检只在能确定无需孤立工具输出清理时跳过完整解码。109 行的字段遍历保留对重复键、转义键及无法判定输入的保守处理。
- W `openai_gateway_request_body.go:1740–1748` 的 WS 预检/清理在 L `openai_responses_input_compat.go:95–109`。L `openai_ws_forwarder_ingress.go:440` 和 `openai_ws_v2_passthrough_adapter.go:751,1222` 处理入口、首帧及后续帧。HTTP 路径 W `openai_gateway_forward.go:720` 调清理器，L 同文件 622–641 先预检，对移除前序响应 ID 的数组输入强制重判，再调用清理器。
- W/L `openai_responses_orphan_precheck_test.go:16,78,118,133` 对照原清理器的结果、解码错误、输入不被修改及大转义字符串的分配数。两边均有 `openai_responses_orphan_precheck_benchmark_test.go:13`。结论限本文件的 orphan 预检。

### 7. `scoped_admin_subscription_response.go` — REAL_GAP → 订阅投影已接入，两个授权边界有缺口

- W/L 全 65 行仅 adminaccess 包路径不同。11、18、29 行实现只写判定、响应投影与递归字段白名单。W `subscription_handler.go:97,115,160,187,235,267,304,328,350` 的列表、单条、批量和续期响应在 L 同文件 97、115、162–171、198、248、281、318、342、364 行调用投影。L 也对幂等分配结果做投影。
- **额度写响应**。W 管理 `user_handler.go:908,994` 在更新与重置后调用 `scopedAdminWriteOnly`，没有读取权限时只确认操作。L 对应调用缺失，`user_handler.go:1018–1027,1099–1108` 写后重新查询并返回额度明细。L `shared/adminaccess/catalog.go:61–62` 将读写能力分开，`routes/admin.go:475–477` 注册相应处理器。W `scoped_admin_subscription_response_test.go:56,145` 专门断言这两个权限边界，L 未见对应断言。
- **续期重放的授权身份**。W 管理 `idempotency_helper.go:74–84` 将受限密钥 ID 和策略摘要纳入 actor。L 同文件 57–75 仅按用户主体生成 actor，L 服务 `idempotency.go:241` 将该值送入请求指纹。L 续期响应会按当下权限投影，但对同主体的密钥或策略变化缺少 W 的指纹区分。W `scoped_admin_subscription_response_test.go:76–126` 明确断言授权变化返回冲突，且仅执行一次写入。L 的 `subscription_mcp_idempotency_test.go:43` 针对分配重放，未覆盖该续期契约。
- W 同测试文件 31、129 行还检查关联实体及定价字段裁剪、批量保留 ID。这些投影规则在 L 文件中可逐项对应，本次未找到同范围的 L 专项测试。

### 8. `antigravity_bare429_scope.go` — PARTIAL → 一致

- W/L 全 67 行仅 logger import 不同。22–30 行以 429、无 `error.details` 且无可解析重置时间识别裸 429。38–49 行在请求上下文记录第一个可冷却账号。56–67 行在重试循环返回后再次检查同一归属。
- 重试循环 W `antigravity_gateway_retry.go:646` 对应 L 638。循环后的 Claude、兼容和 Gemini 三入口，W `antigravity_gateway_claude.go:395`、`antigravity_gateway_compat.go:502`、`antigravity_gateway_gemini.go:358`，对应 L 381、428、339，均传入当前 gin 上下文。
- W/L `antigravity_bare429_request_scope_test.go:95,107,116` 分别断言同请求只冷却首账号、新请求可独立冷却和带重置信息的 429 正常冷却。`antigravity_bare429_after_loop_test.go:45,61,70` 在兼容入口再次覆盖第二账号、首账号和有原因的 429。
