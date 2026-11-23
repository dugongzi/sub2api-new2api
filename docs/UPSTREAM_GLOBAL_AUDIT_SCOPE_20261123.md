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

按主题分组：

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
