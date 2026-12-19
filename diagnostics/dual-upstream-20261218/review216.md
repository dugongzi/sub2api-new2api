# N #216 未关联提交复核

冻结 N bf5be384a8，合并点 721f9df017，本地 ac86b935ef。清单共 86 条，已关联 062b6078e7 的三个 Vertex 提交 b32ad6dfe1、68071ddde1、2164ea4878 不在下表。其余 83 条各列一次，含 82 条 previous-W-unreviewed 和 1 条 N-unreviewed。

本地 SHA 为 git blame 在复核快照上给出的实现行或差异行归属。仍有缺口的行仅定位基线，不能据此认定已移植。S/ 指 backend/internal/application/service/，B/ 指 backend/internal/，F/ 指 frontend/src/features/。本轮仅检查源码和历史，未执行行为验收。

| 行为 | 源 SHA | 本地提交及文件行 | 结果和待核对内容 |
| --- | --- | --- | --- |
| Fable | c115dc27ab 4114fedd18 | b3f796972e S/account_usage_service.go:503、b72e611d84 S/ratelimit_service.go:2315 | 已有 7d_oi 恢复。缺 N account_usage_service.go:1796 的 weekly_scoped 限额读取。 |
| 支付宝退款 | 43511b40e9 | b83123d9da B/modules/payment/provider/alipay.go:357 | 本地以订单和最小货币单位生成稳定请求号，重复退款需联调。 |
| 组倍率与 RPM | 37a0f3870b 98a44ba3f3 | c7124076aa S/billing_cache_service.go:1071、2776881904 B/infrastructure/repository/user_group_rate_repo.go:33 | 已按组识别覆盖值，事务同步需验证失败回滚。 |
| 流式 JSON 与请求清理 | 1546c0c18e 71ef577054 a8481f0dec ade20f4e47 | dcb14a4328 S/gateway_upstream_response.go:727、097fcde0f2 S/gateway_tool_rewrite.go:322、11f7b83522 S/bedrock_request.go:393 | 存在事件解析分支和局部改写，基准、errcheck、载荷等价未重跑。 |
| Gemini Chat | 5846bfbbfa | 3a4a4c3b6b S/gemini_compat_response_format.go:16 | 已有结构化输出转换，缺跨入口验收。 |
| Codex 分叉 | 74ba91aa6b | 3938fcb491 S/openai_codex_account_identity.go:214 | 已有缓存键种类判断，父子会话一致性需回归。 |
| Antigravity | e055d7bafc 8480cb0cd9 | 568f19aa7e S/antigravity_gateway_compat_stream.go:121、cbe0418fc8 B/shared/antigravity/schema_cleaner.go:359 | 流开始独立计时，已有 items 补全。非数组清理和思考流需专项。 |
| Bedrock | 23ac69a021 | 75f060f873 S/gateway_bedrock.go:133、75f060f873 S/ratelimit_bedrock.go:16 | 已有上游错误分类，过滤和中断后的用量留存待验。 |
| 并发排队 | fe40612b80 | d22154e02b B/platform/config/validate_ops.go:28 | 缺 ping_interval=0 禁用分支。N 允许零，本地只接受 5–30 秒。 |
| 协议保真 | 4584dcb392 6c79fdfc7a d085bb1a37 | 8e02119075 B/shared/apicompat/responses_to_chatcompletions.go:642、ff1f114989 B/shared/apicompat/anthropic_to_responses.go:197、5fcbe7e307 B/shared/apicompat/response_format.go:25 | 缺函数调用 encrypted_content 流式保留、中途 system 转 developer、json_schema 省略 strict 时补 false。 |
| 邮箱身份 | 197109ebce | ea27ac6fd7 S/auth_service_identity_sync_test.go:411 | 存在身份同步回归，缺失败返回空对象路径验收。 |
| 用量聚合 | 829bf2cdb9 | a8e08c1fe1 B/infrastructure/repository/usage_log_repo_group_rollup.go:17、8004ff72e3 B/infrastructure/repository/dashboard_aggregation_repo.go:267 | 有原始尾段及聚合边界，重建期间写入保护待查。 |
| 时间窗口 | fa910c1c38 c829317fc5 | 30525bc056 B/infrastructure/repository/account_repo_scheduling.go:782、b3f796972e S/ratelimit_service.go:2225 | 本地仅更新结束时间，缺 N 同文件:717 的起点回推 5h。新窗口仍清理 7d_reset，需区分周窗口。 |
| 粘性写回 | 733722f8c7 | 2d9834e652 B/transport/http/handler/gateway_sticky_writeback_test.go:48 | 已有断连回归，实际 Redis 断连后写入待验。 |
| 响应观测 | d30179f4b5 ac981240cc 6d7e6b9d84 b9d02c31a5 de34f50c1a c487b215fa 90f1151324 | add7554af6 S/openai_gateway_messages_anthropic_native.go:602、5c0e580fbe S/openai_gateway_messages_chat_fallback.go:318、8ee2a6ea0f S/gateway_forward_as_chat_completions.go:397、8ee2a6ea0f S/gateway_forward_as_responses.go:618 | 原生路径记录模型冲突及端点。Chat 和 Responses 回退下的流与非流观测需分开验证。 |
| 调度快照 | 636981b28b 39bac35a37 9c32800986 cca745e8be | 8edad3a455 S/scheduler_snapshot_service.go:2044、88fa72eba8 B/infrastructure/repository/scheduler_cache.go:1641 | 投影含 openai_capabilities。冷却过期后无重建恢复和按桶合并回源待验证。 |
| OAuth 元数据 | 203de719c3 4f8e9ae2f1 | 9132fe71c4 S/openai_gateway_request_body.go:568 | 已有输入遍历，复制次数及测试夹具错误处理待查。 |
| 账号白名单 | 97705d147e 24d77b3306 346a7dac02 7e75ee4b65 | fb86002ef9 F/admin-accounts/presentation/widgets/ModelWhitelistSelector.vue:296、827764d7bd F/admin-accounts/presentation/composables/useModelWhitelist.ts:653 | 提交阶段有过滤，输入时缺冻结 N 的星号拒绝、双语提示和修正后重试。 |
| Claude 令牌轮换 | b0f6f83911 | 8185446137 S/gateway_forward.go:60 | 已有轮换检查，需补并发重试验收。 |
| 账号刷新 | 849aa593d4 e95e9eb748 1772430165 | d0726e464e F/admin-accounts/presentation/widgets/CNProviderUsageCell.vue:176、8e02119075 F/admin-accounts/presentation/widgets/AccountUsageCell.vue:11 | 快照变化会清旧探测，加载时保留已有用量。CI 是否覆盖本地更名用例待核。 |
| 推理强度 | d850b8e3a2 bd89d3d943 | ffd5a9518a B/transport/http/handler/gateway_handler_chat_completions.go:450、932c3d2881 S/gateway_request.go:962 | 有选中账号后策略和 beta 条件，兼容入口及每轮 output_config 留存仍需验。 |
| 峰时计费测试 | fc8af440ed | 1034f576d7 S/gateway_record_usage_test.go:346 | 需要确认全部使用固定 PricingAt。 |
| Claude 默认测试模型 | 734b922bd8 | fa1d5a1c54 B/shared/claude/constants.go:208 | 可见默认常量，待核对前后端默认值。 |
| additional_tools | fd64877581 8dcdfff22a | 39dbf5951e S/openai_codex_transform.go:1692 | 本地存在通用 ID 清理，需确认保留声明 ID 并归一 UUID。 |
| Kimi 新月度计划 | c54ebd4f12 694d09379b | b4675ae5d3 S/cn_provider_quota_service.go:409 | 本地按 limits.detail 和 usage 解析，需补新月度结构及消失窗口清空验证。 |
| Codex 额外上下文 | a0a03be96d b46b3cbabc | 21356276a2 B/shared/apicompat/codex_page_context.go:34 | 本地已拆解析，需核对 HTTP Responses 调用和旧测试名。 |
| Go 工具链 | a293214977 ddb7eac633 | 3de6e59600 backend/go.mod:3 | 本地 1.27.5 已高于源 1.27.4。不回退，CI 镜像需另验。 |
| 注入设置 HTML | f1394a1ab4 | f07dbcb94e B/transport/webassets/html_cache_headers.go:10 | 有缓存响应头保护，代理路径待验。 |
| WebSearch | a0340d4dde | c36801d30b S/account.go:2852 | 冻结 N domain/account_transport_options.go:50 和本地均仅放行 Anthropic/OpenAI，原扩大范围已撤回。 |
| 远程价卡与 DeepSeek | c45ef4116f b7878328b6 | 50288e6b01 S/pricing_service.go:360、9d5f199324 S/billing_service.go:129 | 后台检查和显式价格字段可见，显式零覆盖及远端延迟待验。 |
| Anthropic 请求 | 2b86d2f6a0 1f22424362 | 084d26cbd2 S/gateway_count_tokens.go:619、e7427852fd S/chat_completions_metadata.go:28 | 已有原始头设置和客户元数据解析，重复头及 user_id 转发待回归。 |
| TCP | 5854a1db43 94e56dd192 | 7222fc851b B/infrastructure/repository/http_upstream_keepalive.go:23、b72e611d84 B/infrastructure/repository/http_upstream_keepalive_linux.go:30 | 有保活和超时设置失败告警，内核不支持时真实拨号未验。 |
| 复合路由 | aee71b85b9 7349750c01 | 91315e865c S/composite_platform.go:183 | 有上游模型解析，需证实只改写 message_start，保留其他事件。 |
| 账号筛选 | d05e8ef033 | 90b2b2a757 B/shared/usagestats/usage_log_types.go:225 | 区分成本字段，模型与端点分布的权限投影待验。 |
| 首输出与失败 | 82cd13d1ec 38eb97bd7a c1c9d195b3 975b2807d1 f1013f177f | fc4089f292 S/openai_first_output_timeout_test.go:871、f9aa286542 S/openai_gateway_messages.go:2542、4d23ad4bac S/openai_gateway_response_handling.go:1129 | 已有首输出测试和终止事件账号处理，需覆盖临时文件失败、心跳后耗尽和首内容前切号。 |
| 按用户合并结算 | 2101f4f940 | 611fd884bd B/infrastructure/repository/usage_billing_repo.go:705 | 本地 a6bc68717c 移植后由 c82e7c0420 删除未接线实现，冻结 N 未找到同名组合器，不直接恢复，吞吐等价未证实。 |
| Gemini 粘性 | b6c21cd5e7 8d57f461ca | 0170d19fa7 B/transport/http/handler/gemini_v1beta_handler.go:603、98ccda7831 B/transport/http/handler/gemini_v1beta_handler.go:1007 | 已有 ForceCacheBilling，缺冻结 N handler:435 按密钥、模型和首轮稳定内容生成散列。 |
| 空流 | d3716a1730 5cbcb1b591 | 568f19aa7e S/antigravity_compat_committed_no_content_test.go:17、568f19aa7e B/transport/http/handler/gateway_handler_chat_completions.go:589 | 已有已提交无内容回归与释放粘性调用，跨入口待验。 |
| Gemini 工具 | b0d60a8c86 27a61be4c9 ce026a2cbf | 3950a7905b S/gemini_tool_call_boundary.go:21、3950a7905b S/gemini_tool_call_boundary.go:36、3950a7905b S/gemini_chat_completions_compat_service.go:818 | 存在同名并行边界和累积字符串识别，分片终态待回归。 |
| Bedrock 渠道 | 5c96ee4d29 | b0ca8cc6aa F/admin-channels/presentation/channelFormCodec.ts:225 | 已有 some 布尔序列化，保存后读回待验。 |
| Hydrogen | 32e70f3d40 | 547e31ea66 S/billing_gemini_argon.go:11、547e31ea66 S/billing_service.go:1149 | 存在 Gemini 4 Hydrogen 价卡，缓存存储计价需独立验证。 |
| N 汇总适配 | 93e66aaeec | e7427852fd S/chat_completions_metadata.go:28、3950a7905b S/gemini_tool_call_boundary.go:21、b3f796972e S/account_usage_service.go:503 | 前述改动由多个本地模块承接。缺口按各行追踪，不能按一次汇总提交判定整批完成。 |
