# N #240、#257 未关联提交复核

冻结 N 为 `bf5be384a8`，本地检查点为 `f43f68f49c`。按 inventory/n-introductions.json 的 PR 和 kind 筛选，共 71 条，其中 43 条已有 direct 关联，以下逐组列出剩余 28 条 N-unreviewed。对照源提交净变更、冻结版本和本地源码，列出的本地提交是追溯入口，并非补丁完全相等的证明。本轮未运行功能测试。

优先复核 #240 的账号成本时间、Messages 缓存分桶、WS 继承模型和回退档位，以及 #257 的缓存账号渠道限制。

## #240

| 源 SHA | 本地提交 | 实现与缺口 |
| --- | --- | --- |
| b08b8ad1fe a2288dbd45 | 9d5f199324 0d9f14c8b9 712dcaeda3 | 部分。channel_time_pricing.go 判断 WeekdaysOnly，openai_gateway_usage.go 使用 PricingAt，分组免费 Fast 有独立测试。冻结 N 的 billing/account_stats_pricing.go 将同一时间传给 tryModelFilePricing，本地同名函数未接收时间。上下游模型不同且跨峰谷边界时的统计成本和免费 Fast 仍需回归。 |
| 6a7e6c0b23 fa6f68c649 | 0d9f14c8b9 712dcaeda3 c9b010396b | 已有分组强制档位、免费 Fast 和按模型推理强度策略。源 upstream_billing_capabilities_test.go 的组合断言未逐条复跑，WS 和 Messages 差异另列。 |
| 5e2a1b171e 7dc1a5c3df | 9d5f199324 1e51a11f87 13bb974d51 | 部分。openai_gateway_response_handling.go 及 openai_gateway_usage.go 读取和结算 30m、12h。冻结 N 的 gateway/openai_gateway_messages.go 在累加与转换时保留两个桶，本地同文件 1969、3170 附近仅传 CacheCreationInputTokens。透传相关文件也未找到分桶字段，需要分别补验 WS、流式与缓冲。 |
| 51a4c78b2c 53c098a538 6e8ff2f7d7 5eca9fac54 | 78b2ecd67b b0ca8cc6aa af9988569f d0630242e5 | model_pricing_resolver.go 在基础和区间定价均复制渠道倍率，ChannelsPage.vue 仅给普通规则启用倍率输入，PricingEntryCard.vue 默认关闭，统计规则不显示。PlazaModelPricingTable.vue 展示工作日与时段倍率。未复跑多档价格覆盖、缓存寿命及空值回退组合。 |
| f6ace1cea3 | d0630242e5 9d5f199324 | 上游更新仓库测试、接口契约及历史台账。本地计费字段和测试基线独立演进，未证明 usage_log_repo_request_type_test.go、api_contract_test.go 断言逐条一致。 |
| c7bca78484 | c9b010396b fab525bf50 | 缺口。冻结 N 的 gateway/openai_ws_forwarder_ingress_frame.go 先把继承的模型写入 policyPayload。本地 openai_ws_forwarder_ingress.go 先执行 applyOpenAIWSReasoningEffortPolicy，后恢复 originalModel。后续轮次省略模型时，按模型规则可能失效。 |
| 2b95ab76dc | 0d9f14c8b9 52cb443e2a | 缺口。冻结 N 的 gateway/openai_gateway_messages_chat_fallback.go 应用分组强制档位与全局限制。本地同名文件明确跳过 Fast 策略。需回归强制、阻断以及实际出站档位。 |
| 3a2913c67f | 6385e647e6 | useCreateGroupController.ts、useEditGroupController.ts 均对不支持该策略的平台回退 downgrade。尚未验证切换平台后再切回时的表单值。 |

## #257

| 源 SHA | 本地提交 | 实现与缺口 |
| --- | --- | --- |
| 95c9edfd22 | 672a61f66b 2f3fcaf032 | 文档记录媒体任务决策。本地已有 Ark 任务所有权、取消、余额预留与结算。未逐项核对其他媒体协议的文档一致性。 |
| f82620f3d9 | a379a3d40f 4bf9b69456 | 管理资源范围和可信用户只留证行为已有对应实现。未以历史生命周期记录代替完整权限矩阵验证。 |
| d41a8f1718 | ec4c4d15c4 55d1fc2a2d | 网关协议说明。本地有流开始前心跳处理、派发超时和工具结果恢复，未逐条核对 c02 所有历史记录。 |
| 8bd035293a | 9e4ea2cd80 547e31ea66 | 计费配置说明。本地保留有界在途预留和模型阶梯价格。未验证 c06 每个选项与部署示例一致。 |
| 964d85c0d7 b426408008 | 062b6078e7 1020152db9 e8c35c19e9 | gemini_cached_contents_handler.go 处理显式缓存，gemini_v1beta_handler.go 绑定账号并禁用换号。已具备容量与存储收费代码，未做真实上游生命周期回归。 |
| 2d90858929 | 756986779f 455076a18c | 监控说明。本地有用户可见范围、被动排名及共享结果类型检查。未复核全部 c09 运维流程。 |
| 02daf33f46 | e7f71e4bd6 d6ea31d46f | 平台数据驱动文档。本地平台清单已用于分组校验，未逐一核对 c11 的 CODE_MAP 路径。 |
| 22eb8ea724 | 4bf9b69456 d0630242e5 | setting_update_equivalence_test.go 校验 SettingKeyCyberPolicyUserAllowlist 存在及空值，当前总数为 265。源提交时计数为 249，后续还曾变化，不能直接使用旧基数。 |
| 8451bbd49e 1ee39d9ad9 | ba387472c7 d9d44abe75 | 源仅简化 payment_fulfillment_test.go 的返利测试替身并格式化。本地测试文件有拆分，未断言替身逐行相同。不据此认定支付链路通过。 |
| e9e4a1c38f | 1020152db9 d0630242e5 | 本地 gemini_cached_content_mutations.go 在创建及访问对象时调用 vertexAPIHost，源使用单独的主机校验辅助函数。区域非法值及设置响应快照仍需专项验证。 |
| df29b06fc1 | 455076a18c 756986779f d0630242e5 | 合并后静态检查与设置计数修正。已定位监控排名结果类型修复，未验证全部调度租约、缓存及设置断言。 |
| 980790fd1e | 1020152db9 e8c35c19e9 | 待验证。冻结 N 在 gemini_v1beta_handler.go 对固定账号显式调用 IsAccountModelRestrictedByChannel。本地通过 Gemini 缓存排除集合和常规调度绑定账号，未见同名显式检查。应验证绑定后渠道禁用模型时拒绝且不切换账号，不能仅据函数名认定绕过。 |

另有两条 direct 的 local_commit 为空，均为历史文档。#240 的 1f5a223a70 记录计费能力审查，#257 的 20ee324cf2 更新 C 批台账。沿用各自 resolution，不计入缺失功能。

## Gemini 固定账号渠道限制专项回归

独立快照 09915d253c 添加 TestGeminiExplicitCacheBoundChannelRestriction。请求模型和账号映射后的上游模型两种计费基准各验证允许与拒绝，排除集合仅保留缓存绑定账号，禁止换到另一个可用账号。现有 SelectAccountWithLoadAwareness 已在预检查和逐账号候选检查执行渠道限制，无需修改生产代码。

命令为 `go test -tags=unit ./internal/application/service -run "GeminiExplicitCache|ChannelPricingRestriction|UpstreamModelRestrictedByChannel|GeminiCachedContent" -count=1`，输出 `ok service 0.170s`。日志为 `diagnostics/dual-upstream-20261218/gemchannel-1.log`。这是服务层调度回归，未模拟真实 Gemini 上游缓存生命周期。
