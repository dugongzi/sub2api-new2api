# 源仓库全局审计范围（2026-11-23，第二版）

## 0. 判定基准变更

**W（Wei-Shaw/sub2api）是唯一真理源。no2api 是私人二开扩展，可能删除源仓库的功能，因此 N 不作为基准。**

第一版曾把差异分成 A（落后 N）/ B（源独有）/ C（N 改写）三类并建议二选一。该框架在本次基准变更后作废，替换为单一判据：

> 凡 W 有而 L 没有的，或 W 有而 L 语义不同的，都是缺口，不论 N 是否有。

反过来说，N 独有的能力（1242 个提交）不属于本审计范围的判定对象——它们是私有扩展，保留即可，不需要向 W 对齐。

配套：
- 作业单（怎么移植）：`UPSTREAM_SOURCE_SYNC_PLAN_20261123.md`
- 覆盖度盘点（审了多少）：`UPSTREAM_DIFF_SCOPE_20261123.md`

## 1. 冻结基准

```text
W = 328db26f450edbdf9f8d4344a3ea903ac6396842   Wei-Shaw/sub2api（v0.2.24，2026-11-20）
N = 56cc05d2ff16e5d234dc708b3a85d311c90f0ee2   DR-lin-eng/sub2api-no2api（私有二开，仅作参考）
L = HEAD（sync/from-source-20261123）
祖先 = 530c5e3a4f9c73ca2b0881191d0ef8e0d82c5484
```

```powershell
git rev-parse 328db26f4; git rev-parse HEAD
git merge-base 328db26f4 HEAD
```

## 2. 全局规模

| 指标 | W | L |
| --- | ---: | ---: |
| backend Go 文件（非测试） | 1495 | 2004 |
| backend 顶层导出符号 | 8736 | 9759 |
| frontend 生产文件 | 575 | 1019 |
| 迁移 SQL 文件 | 305 | 326 |

以 W 为基准测得的缺口：

| 缺口类型 | 数量 |
| --- | ---: |
| **W 有 · L 无的顶层导出符号（非生成代码）** | **446** |
| 　涉及 backend 文件 | 165 |
| W 有 · L 无的生成代码符号（ent / plugin proto） | 147 |
| W 前端文件在 L 中找不到同名文件 | 210 |
| W 迁移文件在 L 中找不到同名文件 | 63 |

## 3. 测量方法与它的边界

符号清单的生产方式（可复跑）：

```powershell
# W 侧顶层导出符号（函数 + 类型，排除测试）
git grep -h -E '^func [A-Z][A-Za-z0-9_]*\(|^type [A-Z][A-Za-z0-9_]* ' 328db26f4 -- 'backend/**/*.go' ':(exclude)**/*_test.go'
# L 侧同口径
git grep -h -E '^func [A-Z][A-Za-z0-9_]*\(|^type [A-Z][A-Za-z0-9_]* ' HEAD -- 'backend/**/*.go' ':(exclude)**/*_test.go'
# 差集后按 W 侧定义文件分组
```

这个测量有三个已知偏差，必须连同数字一起看：

**偏差一：命名不同但等价实现会被误报为缺失。**
实例：`service_tier_billing.go` 的 5 个符号（`ResolveBillingServiceTier`、`ApplyOpenAIServiceTierBillingResolution` 等）在差集中被列为缺失，但本地已有等价实现 `resolveOpenAIBillingServiceTier`（`4092ba060`）。因此 446 是**下限偏高的估计**。

**偏差二：同名但语义不同的情况会被漏报。**
符号级比较只看名字是否出现。W 和 L 都有 `CalculateCost`，但内部逻辑可能不同。这类差异只能靠逐 hunk 审计发现，不在 446 之内。这正是档位只降不升当初没被发现的原因。

**偏差三：前端和迁移的文件名比较不可靠。**
本地做过目录重构（`views/admin/*.vue` → `features/*/presentation/*`），同名文件缺失不等于功能缺失。210 与 63 这两个数字不具备判定力，只能作为工作量参考。

**结论：446 是「至少有这么多缺口」的粗略下限，不是完整清单；完整清单必须逐域逐 hunk 得出。**

## 4. 缺口按功能族分布（backend，446 个符号）

按 W 侧定义文件聚类，同一功能族合并：

| 序 | 功能族 | 符号数 | 代表文件 |
| --- | --- | ---: | --- |
| 1 | ChannelMonitorV2 | 40 | `channel_monitor_v2.go`(33)、`_aggregator.go`(2)、`_error_taxonomy.go`(2)、`_handler.go`(2)、`_repo.go`(1) |
| 2 | Grok 系列扩展 | 35 | `pkg/xai/models.go`(10)、`grok_media.go`(7)、`grok_model_catalog.go`(6)、`_diagnostics.go`(3)、`_audio.go`(2)、`_catalog_store.go`(2)、`grok_oauth_service.go`(2)、`_upstream_failure.go`(2)、`_free_quota_gate.go`(1) |
| 3 | 插件系统 | 28 | `plugin_manifest.go`(10)、`plugin_host_services.go`(5)、`_manager.go`(2)、`_package.go`(2)、`_compatibility.go`(2)、`_runtime.go`(1)、`plugin_handler.go`(2)、`plugin_kv_store.go`(1)、`plugin_repo.go`(1) |
| 4 | Gemini 缓存内容 | 26 | `gemini_cached_content.go`(25)、`gemini_cached_content_repo.go`(1) |
| 5 | 平台目录与领域常量 | 16 | `domain/platforms.go`(11)、`platform_catalog.go`(5) |
| 6 | OpenCode Go | 12 | `opencode_go_usage.go`(10)、`opencode_go.go`(2) |
| 7 | 推荐 / 返利 | 9 | `openai_referral_service.go`(4)、`openai_referral_client.go`(2)、`affiliate_service.go`(1)、`affiliate_handler.go`(1)、`repository/openai_referral_client.go`(1) |
| 8 | 在途计费预留 | 9 | `billing_inflight_reservation.go`(9) |
| 9 | OpenAI 配额自动重置 | 9 | `openai_quota_auto_reset.go`(4)、`_config.go`(2)、`_reset_workflow.go`(2)、`openai_quota_service.go`(1) |
| 10 | 请求体内存预算 | 9 | `pkg/httputil/body_budget.go`(7)、`middleware/request_body_memory.go`(2) |
| 11 | 推理强度策略 | 8 | `openai_reasoning_effort_policy.go`(8) |
| 12 | 自定义管理员密钥 | 8 | `custom_admin_keys.go`(3)、`_transaction/_statistics/_proxy_selection/_accounts/_codex_import`、`repository/custom_admin_keys.go` |
| 13 | adminaccess | 8 | `pkg/adminaccess/policy.go`(5)、`catalog.go`(3) |
| 14 | OpenAI 常量 | 9 | `pkg/openai/constants.go`(9) |
| 15 | Codex 模型清单 | 7 | `openai_codex_models_service.go`(6)、`domain/codex_models_manifest_config.go`(1) |
| 16 | Claude 版本同步与 CLI 运行时 | 5 | `claude_code_version_sync_service.go`(2)、`pkg/claude/cli_version_runtime.go`(3) |
| 17 | Claude 重置额度 | 5 | `claude_reset_credits.go`(4)、`claude_reset_redeem.go`(1) |
| 18 | 配置项 | 8 | `config/config.go`(8) |
| 19 | 验证码服务 | 4 | `aliyun_captcha_service.go`(2)、`tencent_captcha_service.go`(2) |
| 20 | 视频计费 | 4 | `video_billing.go`(3)、`video_billing_resolution.go`(1) |
| 21 | 上游模型目录 | 4 | `upstream_models.go`(4) |
| 22 | Provider Profile | 4 | `provider_profile.go`(4) |
| 23 | 设置视图 | 4 | `settings_view.go`(4) |
| 24 | 订阅批量操作 | 3 | `subscription_bulk_action.go`(3) |
| 25 | WS 会话抢占 | 3 | `openai_ws_session_preemption.go`(3) |
| 26 | 用量计费通道 | 3 | `usage_billing_lane.go`(3) |
| 27 | 内容审核引擎 | 3 | `content_moderation_engines.go`(3) |
| 28 | 注册邮箱策略 | 3 | `registration_email_policy.go`(3) |
| 29 | 请求字段冲突检测 | 3 | `pkg/requestmodel/conflict.go`(3)、`middleware/request_field_conflict.go`(1) |
| 30 | 上游请求 ID | 3 | `upstream_request_id.go`(3) |
| 31 | 网络工具 | 3 | `pkg/httputil/{read,write}_timeout.go`、`upstream_drain.go` |
| 32 | Web 搜索 Exa | 2 | `pkg/websearch/exa.go`(2) |
| 33 | 调度阈值原因 | 5 | `account_scheduling_threshold_reason.go`(5)、`_eval.go`(2) |
| 34 | 其余单点 | 约 30 | 见下 |

其余单点（每个 1–2 个符号）：`service_tier_billing.go`(5，实为命名差异)、`ops_upstream_context.go`(8)、`openai_gateway_request_body.go`(4)、`openai_cyber_session_block.go`(3)、`openai_cyber_transcript.go`(2)、`upstream_billing_probe.go`(1)、`ratelimit_bedrock.go`(1)、`vertex_locations.go`(1)、`anthropic_tool_search.go`(1)、`responses_server_side_search.go`(1)、`responses_web_search_sources.go`(1)、`pkg/claude/sampling.go`(1)、`image_generation_intent.go`(1)、`gateway_request.go`(2)、`gateway_usage_billing.go`(2)、`settings_view.go`(4)、`dto/*`(3)、`ip/ip.go`(2) 等。

## 5. 迁移缺口（63 个 W 迁移在 L 无同名文件）

任务书 `task-5-migrations-ent.md` 沿用了下表的 63 项主题估算。下表没有逐文件清单，无法从中唯一还原与实际 65 个文件的两项差额。任务 4 按 §5.1 的完整 W 文件名逐项核对，当前结论见最右列和 §5.4。

| 主题 | 迁移编号 | 数量 |
| --- | --- | ---: |
| ChannelMonitorV2 | 194–206 | 13 |
| 分组定价与计费 | 217–221、225、228、232（cache_write_1h）、234、239、248、250 | 12 |
| 分组 Fast / UltraFast / 推理上限 | 232（force_openai_fast）、233（free_openai_fast）、234（max_reasoning_effort_multiplier）、239、251（force_openai_ultrafast）、252（ultrafast_multiplier） | 6 |
| 插件系统 | 229、230 | 2 |
| Gemini 缓存内容 | 243、244、245、246 | 4 |
| usage_log 字段扩展 | 194、195、226、231（×2）、232（upstream_request_id）、233、249 | 8 |
| 平台新增（minimax / opencode_go / typesafe / cn providers） | 224、227、237、238、241、242 | 6 |
| 利润控制 | 192、193 | 2 |
| 其他（affiliate、payment、mcp oauth、scoped admin keys、content moderation、group_i18n、purge 等） | 240、241、242、247、249、238b、236、238（purge）、231（restrict） | 10 |

注意：编号同名不等于内容相同。本地已有 267/268 对应 W 的 232/233（分组 Fast），所以上表 232/233 两行属「已覆盖」。逐个核对必须按 DDL 内容而非文件名。

### 5.1 阶段 6：冻结端点复核（2026-11-28）

上表保留为历史快照，不作为当前待搬数量。本节的 W 唯一指 `328db26f450edbdf9f8d4344a3ea903ac6396842`，L 指 `3df36816bdf33ba18db511d8911a86060940a178`。只比较 Git 树中的 `.sql`。文件身份为完整文件名；同编号不等于同一迁移。

```text
W_SQL=305 L_SQL=335 same_path_blob=236 same_path_diff=4 no_same_name=65 alias_blob=13 freeze_named=14
```

305 = 236 同名同 blob + 4 同名不同 blob + 65 无同名。65 = 13 异名同 blob + 14 具名冻结 + 38 需按行为比较。故 51 个非冻结无同名项不是 51 个待新增文件。65 项中有 59 项的编号段在 L 已占用；六个空号是 `217–221`、`238b`。L276、L277 已存在，若按最大整数编号续排，首个候选是 **278**。计划正文「276 起」已过时；正文统一重编与附录 C 允许复用空号是两种策略，本审计不替计划选择。阶段 6 所写的 13 项冻结少算 W226，F2 具名表实际为 14 项。

**异名同 blob（13 对）**。下表省略共同后缀 `.sql`，两侧均为 `backend/migrations/` 下的精确文件 stem。

| W | L |
| --- | --- |
| `194_add_usage_log_upstream_response_model` | `202_add_usage_log_upstream_response_model` |
| `195_add_usage_log_upstream_model_mismatch_index_notx` | `203_add_usage_log_upstream_model_mismatch_index_notx` |
| `228_channel_pricing_multipliers` | `266_channel_pricing_tier_multipliers` |
| `229_plugins` | `274_plugins` |
| `230_plugin_artifacts` | `275_plugin_artifacts` |
| `233_add_usage_log_upstream_request_id_index_notx` | `277_add_usage_log_upstream_request_id_index_notx` |
| `241_add_payment_order_bonus_amount` | `247_add_payment_order_bonus_amount` |
| `242_group_i18n` | `248_group_i18n` |
| `243_gemini_cached_contents` | `269_gemini_cached_contents` |
| `244_gemini_cached_contents_channel_usage` | `270_gemini_cached_contents_channel_usage` |
| `245_gemini_cached_contents_mutation_lease` | `271_gemini_cached_contents_mutation_lease` |
| `246_enable_gemini_image_generation_groups` | `250_enable_gemini_image_generation_groups` |
| `247_scoped_admin_api_keys` | `272_scoped_admin_api_keys` |

**F2 冻结（14 项）**。只冻结以下文件，不冻结同号的 UsageLog 文件；冻结不表示能力已实现。

```text
194_channel_monitor_v2.sql
195_channel_monitor_mode.sql
196_channel_monitor_v2_ignored_error_categories.sql
197_channel_monitor_v2_seed_popular_models.sql
198_channel_monitor_v2_health_thresholds.sql
199_channel_monitor_v2_fixed_rollups.sql
200_channel_monitor_v2_rollup_permissions.sql
201_channel_monitor_v2_refresh_5m.sql
202_channel_monitor_v2_full_table_permissions.sql
203_channel_monitor_v2_default_ignore_and_cache.sql
204_channel_monitor_hide_throughput.sql
205_channel_monitor_v2_reset_factory_cache_thresholds.sql
206_channel_monitor_v2_privacy_defaults.sql
226_channel_monitor_quota_mode.sql
```

**异名语义映射（38 项）**。W 列同样省略 `.sql`。L 以编号和对象定位；「未检出」仅指冻结 L 的迁移源码，不断言线上数据库没有对应对象。源码注释不执行，`COMMENT ON` 则会改变数据库元数据。

| W | 冻结 L `3df36816b` 的落点或缺口 | 任务 4 复核至 `3a94178c2` 的处置 |
| --- | --- | --- |
| `192_group_profit_control` | L198，仅源码注释不同。 | L198，执行语句一致。 |
| `193_group_profit_control_auth_cache_invalidation` | L199，仅源码注释、空行不同。 | L199，执行语句一致。 |
| `217_group_video_model_prices` | 未检出模型族和分辨率两级 `video_model_prices` JSONB；L170/172 只有旧分辨率价格。 | L281，异名同 blob。 |
| `218_group_audio_voice_pricing` | 未检出 realtime、TTS、STT 三个 `DECIMAL(20,8)` 价格列。 | L282，异名同 blob。 |
| `219_group_search_price_per_1k` | 未检出每千次价格；`web_search_price_per_call` 是每次价格。 | L283，异名同 blob。 |
| `220_clear_non_grok_video_generation_config` | 未检出先备份至 `groups_video_price_backup_220` 再置空四档价格的行为；W 两步均排除 grok/composite 且要求至少一档非空。 | L284，有意分叉，备份和清空均额外排除 multimodal。 |
| `221_group_model_pricing` | L206 最终默认真、非空；W 的 `IS DISTINCT FROM TRUE` 会重写历史 FALSE，L 的 `IS NULL` 保留显式关闭。 | L206，保留 L，只回填 NULL。 |
| `224_user_platform_quotas_add_cn_providers` | L243 合入配额 CHECK，支持 kimi/zhipu/deepseek，同批还加入 minimax。 | L243，配额约束合并，值域含本地扩展。 |
| `225_backfill_codex_fingerprint_seed` | 未定位 W 的回填：限未删除的 OpenAI OAuth 账户及 device/session/full 模式，保留有效的非零规范 UUID。 | L286，执行语句一致。 |
| `225_channel_model_time_pricing` | L233，仅新增源码注释。 | L233，执行语句一致。 |
| `226_add_usage_log_effective_model_indexes_notx` | L191 只有 requested 表达式，TRIM/BTRIM 均回退 model，后接 `created_at DESC, id DESC`，均无部分谓词。未检出 upstream 表达式索引；L076/078 时间列在前，L277 则索引请求 ID。 | L287，异名同 blob。 |
| `227_composite_routes_add_cn_providers` | L243 合入复合路由目标平台 CHECK。 | L243，路由约束合并，值域含本地扩展。 |
| `231_add_usage_log_native_compaction_v2` | L276，`BOOLEAN NOT NULL DEFAULT FALSE`。 | L276，并入三列迁移。 |
| `231_add_usage_log_requested_reasoning_effort` | L276，可空 `VARCHAR(20)`。 | L276，并入三列迁移。 |
| `231_user_restrict_public_groups` | 未检出 `users.restrict_public_groups BOOLEAN NOT NULL DEFAULT false`。 | L288，异名同 blob。 |
| `232_add_usage_log_upstream_request_id` | L276，可空 `VARCHAR(128)`；L277 并发索引限定 `upstream_request_id IS NOT NULL`。 | L276，并入三列迁移。 |
| `232_channel_cache_write_1h_pricing` | L264，仅源码注释不同。 | L264，执行语句一致。 |
| `232_group_force_openai_fast` | L267 列定义相同，数据库列注释不同。 | L267，列定义一致，保留本地数据库注释。 |
| `232_group_reasoning_effort_over_limit` | 未检出 `max_reasoning_effort_over_limit VARCHAR(20) NOT NULL DEFAULT 'downgrade'`。 | L280，异名同 blob。 |
| `233_group_free_openai_fast` | L268 列定义相同，数据库列注释不同。 | L268，列定义一致，保留本地数据库注释。 |
| `234_channel_max_reasoning_effort_multiplier` | 未检出可空 `NUMERIC(10,4)` 倍率及正值 CHECK。 | L278，异名同 blob。 |
| `234_group_codex_models_manifest_config` | 未检出 `codex_models_manifest_config JSONB NOT NULL DEFAULT '{}'::jsonb`。 | L285，异名同 blob。 |
| `236_group_model_allowlist_repair` | L235 只覆盖部分历史状态。W236 处理仅旧列、双列、均无、NULL、默认值及非空约束；L 保留展示列。 | L290，执行语句一致。 |
| `237_add_minimax_platform` | L243 已加 minimax；W 有条件重建两项监控约束且含 antigravity，L 直接重建且两处均缺该值。 | L243，平台已接入，保留左列监控约束差异。 |
| `238_opencode_go_platform` | L244 已加 opencode_go；两项监控约束的重建条件和值集差异同上。 | L244，平台已接入，保留左列监控约束差异。 |
| `238_purge_unlimited_user_platform_quotas` | 未定位清理行为；W 只删除日、周、月三项限额全为 NULL 的行。 | L291，执行语句一致。 |
| `238b_content_moderation_engine_meta` | 未检出对应可空 JSONB 元数据列。 | L292，异名同 blob。 |
| `239_channel_reasoning_effort_multipliers` | 未检出渠道价、账户统计价和分组 model_pricing 的倍率迁移；W 首次引入列时才从旧倍率回填，以保留后续显式空映射。 | L279，异名同 blob。 |
| `240_affiliate_ledger_operation_id` | 未检出 `user_affiliate_ledger.operation_id VARCHAR(64)` 及非空部分唯一索引；L181 的 `groups.duplicate_operation_id` 属于另一张表。 | L293，执行语句一致。 |
| `241_add_typesafe_platform` | L246，SQL 语句一致，仅一行前置迁移路径的源码注释不同。 | L246，执行语句一致。 |
| `242_drop_platform_check_constraints` | W 删除配额、复合路由两个 CHECK；L273 重建两个 CHECK，扩展至 multimodal/command_code/cline，仍限制值集。 | L273，有意分叉，保留平台白名单 CHECK。 |
| `248_group_image_count_billing` | L251 列定义相同，排版及数据库列注释不同。 | L251，列定义一致，保留本地数据库注释。 |
| `249_add_usage_logs_api_key_cost_index_notx` | L257 键同为 `(api_key_id, created_at)`，INCLUDE 除 actual_cost 还含四个 token 列。 | L257，保留左列的本地扩展。 |
| `249_mcp_oauth` | L252 保留 grants/codes/credentials 三表及索引，增加在用户状态、权限或凭据变化时撤销授权的函数和触发器。 | L252，保留左列的本地扩展。 |
| `250_openai_cache_write_ttl` | L265，仅源码注释和空行不同。 | L265，执行语句一致。 |
| `251_group_force_openai_ultrafast` | 未检出 `force_openai_ultrafast BOOLEAN NOT NULL DEFAULT FALSE`。 | L294，异名同 blob。 |
| `251_group_usage_rollup_nonblocking_build` | 未检出 `expired_before`、`building_until`、`build_dirty_from`、`invalidate_group_usage_rollups_at`；L222/223 不能证明覆盖 W 的过期下界及重建期间记脏行为。 | L295，部分移植，仅取 expired_before。当天仍走 advisory lock，未移植 W 的重建期记脏机制。 |
| `252_channel_pricing_ultrafast_multiplier` | 未检出可空 `NUMERIC(12,6)` 倍率及正值 CHECK。 | L296，执行语句一致。 |

**同名不同 blob（4 项）**：

| 文件 | 核实的行为差异 |
| --- | --- |
| `188_allow_live_usage_request_type.sql` | 两端范围均为 0–5；L188 先 `NOT VALID`，L197 再验证，检查历史行的时点不同。 |
| `222_group_usage_daily_rollups.sql` | W 使用状态行 `FOR UPDATE` / `FOR KEY SHARE`；L 当前日走 `pg_advisory_xact_lock_shared(1398096434, 1196576853)`，历史日有条件回退水位。 |
| `223_group_usage_rollup_timezone.sql` | 两端均处理时区日桶；L 在配置时区下继续区分当前日 advisory lock 分支。并发等价性无法验证。 |
| `235_group_model_allowlist.sql` | W 在只有旧列时重命名；L 新增 model_allowlist、保留 models_list_config，仅在新值为 `{}` 且旧值非空时回填；不能替代 W236 的全部历史修复。 |

### 5.2 阶段 7：Ent 字段映射

范围为 `backend/ent/schema/`，含 mixins，排除 `*_test.go`。W 的 41 个 Go 路径在 L 全部存在，L 共 53 个。按同路径字段构造器名全扫，W 有 L 缺 **12 个字段：9 个非冻结，3 个 F2**。

| 文件 | W 有、L 缺的字段及约束 |
| --- | --- |
| `group.go` | `video_model_prices`：Optional JSONB，`map[string]map[string]float64`。`audio_realtime_price_per_min`、`audio_stt_price_per_hour`、`audio_tts_price_per_million_chars`、`search_price_per_1k`：Optional、Nillable、Min(0)、decimal(20,8)。`force_openai_ultrafast` 默认假；`codex_models_manifest_config` 是结构体零值默认的 JSONB；`max_reasoning_effort_over_limit` 最大长度 20、默认 downgrade。 |
| `user.go` | `restrict_public_groups` 默认假。 |
| `channel_monitor.go`（F2） | `account_id`、`check_mode`；后者默认 probe，最大长度 32。L 自有 monitor_mode、channel_id、group_id。 |
| `channel_monitor_history.go`（F2） | `quota`：Optional JSON，`MonitorQuotaSnapshot`。 |

同名字段只做定向核对，**不等于所有修饰器一致**。`PaymentOrder.pay_amount` 从 W `decimal(20,2)` 到 L `decimal(21,3)`，整数容量同为 18 位，L258 有显式类型转换。`UserPlatformQuota.platform` 从 W 的 `domain.IsConcretePlatform` 变为 L 的显式 switch；`CompositeModelRoute.target_platform` 在 L 字段链上没有 W 的 Validate，仍有 MaxLen(50) 和默认值。监控及请求模板 provider 枚举、监控 `api_key_encrypted.NotEmpty()` 存在冻结范围内差异，历史 status 在 L 多 unknown。UsageLog 两端均有 upstream_response_model 和三态 upstream_model_mismatch；L 另有 reasoning_tokens、openai_timing。L276 的三个 SQL 列在 W 也没有对应 Ent 字段，不计入 12 项。

### 5.3 静态证据复跑

在仓库根目录用 PowerShell 执行。第一段逐个输出完整文件名和 blob 分类，可由结果复算上述总数；第二段按 schema 路径重算字段名差集。均不连接数据库。

```powershell
$w = '328db26f450edbdf9f8d4344a3ea903ac6396842'
$l = '3df36816bdf33ba18db511d8911a86060940a178'
function SqlTree($ref) {
  $t = @{}
  git ls-tree -r "${ref}:backend/migrations" | ForEach-Object {
    if ($_ -match '^\d+ blob (\w+)\t(.+\.sql)$') { $t[$Matches[2]] = $Matches[1] }
  }
  $t
}
$a = SqlTree $w; $b = SqlTree $l
foreach ($n in ($a.Keys | Sort-Object)) {
  if ($b.ContainsKey($n)) { $kind = if ($a[$n] -eq $b[$n]) { 'same_blob' } else { 'diff_blob' }; "$kind $n" }
  else { $alias = $b.Keys | Where-Object { $b[$_] -eq $a[$n] }; "no_same_name $n alias=$alias" }
}
"W_SQL=$($a.Count) L_SQL=$($b.Count)"
```

```powershell
function SchemaPaths($ref) { git ls-tree -r --name-only "${ref}:backend/ent/schema" | Where-Object { $_ -like '*.go' -and $_ -notlike '*_test.go' } }
function Fields($ref,$p) {
  $src = (git show "${ref}:backend/ent/schema/$p") -join "`n"
  [regex]::Matches($src,'field\.\w+\("([A-Za-z0-9_]+)"') | ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique
}
foreach ($p in (SchemaPaths $w)) {
  $local = @(Fields $l $p)
  $missing = @(Fields $w $p | Where-Object { $_ -cnotin $local })
  if ($missing.Count) { "$p :: $($missing -join ', ')" }
}
```

关键语义可直接对照冻结 blob：

```powershell
git diff "${w}:backend/migrations/226_add_usage_log_effective_model_indexes_notx.sql" "${l}:backend/migrations/191_usage_requested_model_filter_index_notx.sql"
git show "${w}:backend/migrations/251_group_usage_rollup_nonblocking_build.sql"
git grep -n -E 'expired_before|building_until|build_dirty_from|invalidate_group_usage_rollups_at' $l -- backend/migrations
git diff $w $l -- backend/ent/schema/payment_order.go
git show "${l}:backend/migrations/258_payment_order_gateway_precision.sql"
```

其中 rollup 四个标识符在 W251 有定义，在 L 迁移搜索无输出。集成测试源码 `migrations_schema_integration_test.go` 有同号文件共存、Fast 两列、响应模型、三态 mismatch 和索引的断言；不据此推断全仓测试覆盖或测试通过。数据库实际执行水位、存量数据、查询执行计划及并发行为均**无法验证**：本次未执行迁移、数据库测试或 Ent 生成。

### 5.4 P7 任务 4 处置结果（2026-12-01）

**迁移。** 以 W `328db26f4` 对照本次基线 `3a94178c2`，W 有 305 个 SQL，L 有 353 个。按完整文件名对齐，236 个同名同 blob，4 个同名异 blob，65 个无同名。65 个 W 文件与[看板 P7 Task 4 的逐文件表](PORT_PROGRESS.md)逐名吻合，在本次基线上的处置如下。

| 无同名文件的处置 | 数量 | 对应证据 |
| --- | ---: | --- |
| 异名同 Git blob | 24 | §5.1 的原 13 对仍成立。另有 W217→L281、218→282、219→283、226（模型索引）→287、231（公开分组）→288、232（推理超限）→280、234（渠道倍率）→278、234（Codex 清单）→285、238b→292、239→279、251（UltraFast）→294。 |
| F2 具名冻结 | 14 | §5.1 的 14 个完整文件名，含 W226 监控配额。保留冻结决定。 |
| 按 SQL 行为映射 | 27 | §5.1 的 38 行中扣除上述新增的 11 对。逐行列出 L 编号和分叉，包括 W221 保留显式 FALSE、W242 保留平台 CHECK、W251 汇总只取过期下界。 |

任务 4 集成点 `b0ca8a605` 当时是 23/14/28。随后任务 5 在 `7991df4e4` 加入了 TypeSafe 的 L292，W238b 和 L292 的 Git blob 均为 `c01487944165d72f73a9c441eaca1d6cfa6179a6`。`git diff --name-status b0ca8a605 3a94178c2 -- backend/migrations backend/ent/schema` 仅列出 L292 SQL 及配套测试。L289 仍为空位。

**Ent。** 以 §5.3 的同路径构造器扫描复算，历史 12 项中有 9 项已落地，差集只剩 3 项 F2。任务 4 复用已有 schema、生成代码和迁移，改动集中在管理、鉴权和请求路径。各字段的源码落点如下，完整文件及测试记录见[看板 P7 Task 4](PORT_PROGRESS.md)。

| 实体及字段 | SQL | 读写及冻结处置 |
| --- | --- | --- |
| Group `video_model_prices` | L281 | 管理 Create/Edit 写入模型和分辨率价格，仓储读回。视频结算按计费模型匹配，见 `9d608c9ae`。 |
| Group `audio_realtime_price_per_min`、`audio_tts_price_per_million_chars`、`audio_stt_price_per_hour` | L282 | 三个独立可空价格经管理 API、仓储和鉴权快照分别供 realtime、TTS、STT 计价。 |
| Group `search_price_per_1k` | L283 | 管理读写、鉴权快照及按千次搜索结算。 |
| Group `force_openai_ultrafast` | L294 | 补齐管理读写、分组复制和快照。转发按模型能力及账号资格选择档位，见 `cdc7d2b8d`。 |
| Group `codex_models_manifest_config` | L285 | 复用后端管理读写、仓储及 manifest 固定账号与回退路径。`a50d0087d` 新增管理端分组编辑控件，已选账号按选择顺序持久化。 |
| Group `max_reasoning_effort_over_limit` | L280 | 复用管理读写、仓储及推理强度超限准入策略。 |
| User `restrict_public_groups` | L288 | 复用用户管理、仓储、鉴权快照及公开分组绑定限制。 |
| ChannelMonitor `account_id`、`check_mode`，ChannelMonitorHistory `quota` | F2 | 当前对应 schema 均无这三个构造器，保持冻结。 |

**复核与验证边界。** 将 §5.3 的 `$l` 换成 `3a94178c2` 即可复算当前的文件和字段差集。看板记录在 `b0ca8a605` 的一次性 PG18 上执行 `go test -tags integration -count=1 -p 1 -run TestMigrationsRunner ./internal/infrastructure/repository/`，结果为 `ok .../repository 7.518s`。该集成点的可写副本执行 `go test -tags unit -count=1 ./ent/schema/`，结果为 `ok .../ent/schema 5.288s`。任务分支的 repository 整包测试记录了两个已知隔离失败。本次仅复核 Git 源码。上述 runner 结果早于 L292，不能据此确认 L292 已在该轮执行。任务 4 本身没有新增 DML，已有 DML 的逐条受影响行数和生产库迁移水位也无法从本次 Git 对照确认。

## 6. 前端缺口（210 个找不到同名文件）

| 目录 | 数量 |
| --- | ---: |
| `views/admin` | 40 |
| `api/admin` | 26 |
| `components/admin` | 23 |
| `views/user` | 23 |
| `components/account` | 16 |
| `views/auth` | 13 |
| `features/channel-monitor-v2` | 8 |
| `components/user` | 6 |
| `i18n/locales` | 6 |
| `components/payment` | 4 |
| `features/prompt-audit` | 3 |
| 其他 | 45 |

因目录重构，这些数字只能作为工作量参考。真实判定需要在 `features/*/presentation` 下逐个功能对照。

## 7. 审计优先级

| 优先级 | 功能族 | 理由 |
| --- | --- | --- |
| P0 | 分组定价与计费（第 5 节 12 项）、Fast/UltraFast 族（6 项）、视频/音频/搜索定价 | 直接影响收钱 |
| P0 | 计费在途预留（9 符号）、用量计费通道（3 符号） | 结算可靠性 |
| P0 | 推理强度策略（8 符号）、推理上限倍率 | 计费口径 |
| P1 | 调度阈值原因（5+2）、ratelimit_bedrock、平台目录（16） | 影响调度正确性 |
| P1 | Gemini 缓存内容（26 符号 + 4 迁移） | 新持久流程 + 计费 |
| P1 | 注册邮箱策略、验证码、adminaccess（8） | 安全 |
| P2 | Grok 系列（35）、Codex 模型清单（7）、OpenCode Go（12） | 功能覆盖 |
| P2 | 请求体预算（9）、字段冲突检测（4）、上游请求 ID（3） | 健壮性 |
| P2 | 推荐 / 返利（9）、订阅批量操作（3）、Claude 重置额度（5）、配额自动重置（9） | 业务功能 |
| P3 | ChannelMonitorV2（40 符号 + 13 迁移）、插件系统（28 符号 + 52 生成 + 2 迁移） | 独立立项，工作量大 |
| P3 | 前端 210 个文件 | 需先建立路径映射 |

## 8. 已完成的审计

| 项 | 结论 | 提交 |
| --- | --- | --- |
| OpenAI `service_tier` 只降不升 + OAuth 例外 | 已移植并端到端验证 | `4092ba060` |
| 分组 `force_openai_fast` / `free_openai_fast` | 已移植并验证 | `0d9f14c8b` `0e972bcf0` `712dcaeda` `e736b5393` |
| `GetByKeyForAuth` 投影漏字段 | 已修复 | `0e972bcf0` |
| Anthropic `usage.speed` 降档 | **未移植** | — |

覆盖率：446 个缺口符号中，已处理约 6 个（1.3%）。

## 9. 终止条件

- 本文件定义范围，不产出移植顺序；顺序见作业单。
- 446 是符号级下限，不是完整清单；任何「全域已对齐」的说法在逐域 hunk 审计完成前不成立。
- N 独有的 1242 个提交不在本审计的判定范围内。
- 第 4 节各功能族的状态，在对应族审计完成前不得被引用为「一致」。
- 已定决策（不再重开）：以 W 为唯一真理源；不整体还原为 W 版本（本地分层架构与 198 项历史决策需要保留，只做语义移植）。

2026-12-01 在 `b0d39e2f0` 的专属空库 PostgreSQL 18 上复验包含 L292 的迁移集。`TestMigrationsRunner` 的并发、幂等与 schema 三项均通过，`repository 6.418s`。仓储整包的三项隔离例外分别在独立空库通过，详见[看板任务 4](PORT_PROGRESS.md)。
