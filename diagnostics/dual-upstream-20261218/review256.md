# N #256 未关联提交复核

本地 7f0788faba 对照冻结 N bf5be384a8。取 git log --no-merges --oneline ad57666030^1..ad57666030，剔除复核开始时 RESOLUTIONS.json 中已有 SHA 前八位的记录。以下按最终行为归并 49 个源 SHA。服务文件默认在 backend/internal/application/service，其余按文件名定位。只读源码审查，未运行行为测试，未改变台账状态。

## 缺口和语义差异

| 来源 | 本地证据与差异 |
| --- | --- |
| #7752 5fd817439a 82561e304e f54bd06faa 1fe49a72f0 | N deploy/config.example.yaml:939 配置 api_key_create.max_active_per_user、max_per_user_per_hour。L 配置缺失，api_key_service.go:699 只限制错误次数。需先查活跃数，再扣小时额度，排除 Media Studio，覆盖并发与 Compose。 |
| #7478 9e16bf5657 dedc71fb12 | N deploy/config.example.yaml:181 的 simple_mode.key_rate_limit_enabled 在本地缺失。需仅启用密钥 5h、1d、7d 消费窗口，含 WS 后续轮。 |
| #6254、#7579 94c62f62a2 e42d819a19 a40e29f5b8 | N domain_constants.go:443 的 openai_images_oauth_unavailable_cooldown_settings 缺失。L openai_images_balance.go:16 固定余额冷却。gateway_scheduling.go:1048 有 Claude Code 限制与降级，仍需验证回退组承担调度与粘性、密钥组保留渠道映射与计费。 |
| #6303 7d73f87004 ff31dd874a | user.go:89、admin_user.go:347、api_key_service.go:1510 有公开组限制。admin_group.go:1577 仅自动授权独享非订阅组。N application/admin/admin_group.go:1258–1264 还处理受限用户改绑公共非订阅组。 |
| #7212 f557e338f3 274acbffb9 | redeem_service.go:741 和 redeem_code_repo.go:494 有分页。billing/presentation/pages/RedeemPage.vue:348、407 固定 20/50/100 和默认 20。N 同文件:421 按配置过滤至 100 并恢复持久化偏好。 |
| #6590、#7595 174455cd64 2ad276a9bc 191188361b 55f6c6a9da | group_model_allowlist.go:122、144、172 有任意位置星号、别名候选及列表。openai_codex_models_service.go:839–845、1064 按账号推断搜索能力。N application/gateway/openai_codex_models_service.go:857 排除图片 slug，:873 将搜索桥接计入缓存键。需补图片与别名测试，并核对 L 原始缓存命中后重建。 |
| #7412 a6cea23e7b be22b7d4f4 6036635f4a 20376b5ec2 | billing_service.go:1653、1678、1731 已结算倍率，channelFormCodec.ts:103、345 有序列化和校验，groupsModelPricing.ts 有分组字段。N 删除 none，L channel_service.go:726 和 channel_reasoning_pricing_test.go:20 明确允许，billing_service.go:260 特判。计费语义冲突需保留本地依据。 |

## 已有实现与验证边界

| 来源 | 本地证据 |
| --- | --- |
| #9008 4b08414caf | upstream_billing_probe.go:747–793 同时检查探测与同步，repository/account_repo_extra.go:196–199 按条件更新名称和备注，空值保留旧内容。 |
| #9052 06d3b014fa | account_header_override_vars.go:30–40、67、227 有用户、密钥、组、请求 ID 和请求上下文。回退组与模板展开另有已关联修正。 |
| #7091 d080924865 89793cfc02 0bb6a3b33b 1b4d4e2d5f 8d0586fbe0 | subscription_bulk_action.go、subscription_bulk_action_replay_test.go 和本地 d82a541318 有逐项回执。bulkSubscriptionOperation.ts:57 有 randomUUID 缺失回退，adminSubscriptionsDatasource.ts:51 传幂等键，idempotency.go:420、451 给持久化独立 5 秒。静态翻译键待查。 |
| #6691 f67b6984ff | keysDatasource.ts:162、BulkEditKeysDialog.spec.ts、KeysPage.spec.ts 覆盖选择、部分字段提交和结果。 |
| #6555 f748d64463 | upstream_request_id.go:14、upstream_request_id_forward_test.go、本地 b8f99e1b0b 处理账号响应头、无效 UTF-8 及显式清空。 |
| #6283 ad66dda9be a584e02da2 ec6772fdbe 6a3e093ea7 0695957907 | openai_gateway_usage.go:117、601 含策略拒绝和普通日志，server/api_contract_test.go:604 已含字段。UsageFilters.spec.ts:309、UsagePage.spec.ts:729 有筛选用例，清理弹窗与共享翻译待回归。 |
| #6188 9cf9fd85c3 c0255fd3a9 a69d36833a | openai_gateway_usage.go:600 合并请求及实际 effort，openai_gateway_messages_anthropic_native.go:77、openai_ws_http_bridge.go 有传递。需验证未改写时不重复标记。 |
| #7684、#7726 c78b6c3c1c | 本地 95f8397f3f 已适配 Claude 重置查询出口及兑换后缓存，见同目录 README。无真实兑换验收。 |
| #7378 554ed8e1b8 9f041726f6 534e9300ac | handler/openai_gateway_websocket.go:226–253 有首帧复合路由和改名，:808、813 拒绝不支持的切换。强制图片及透传别名先于策略的顺序待验证。 |
| #7646 208c900a53 | adminDashboardDatasource.ts:244 支持 tokens 和 actual_cost，dashboard_handler.go:512 传递指标，usage_log_repo_trend.go:85 执行趋势查询。 |
| #6434、#7038 ff52ada916 08dfc419f6 | 断连排空见本地 970f46d7fc。openai_lite_mapped_gpt55.go:35–38 同步 Body/GetBody，openai_gateway_request_build.go:272 和 openai_gateway_passthrough.go:910 调用。压缩恢复是否复用清理后内容需专测。 |
| #7615、#7643 f307b8c146 2634fdda62 | openai_ws_forwarder_ingress.go:834、2098 处理窗口变化，antigravity_gateway_compat_stream.go:107–126 分开 TTFT 起点和流开始时间。 |
| #7380、#7427、#7526 4d36991cb9 89d5183efa | gateway_forward_as_chat_completions.go:658 和 openai_gateway_chat_completions_anthropic_native.go:538 区分零用量与未收到用量。openai_account_scheduler.go:3078、3094 有粘性命中及上一响应路由，获取槽位前的所有者校验仍需验证。 |
