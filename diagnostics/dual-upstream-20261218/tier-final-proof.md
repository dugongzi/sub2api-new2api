# N 渠道阶梯与强制档位复验

冻结 N bf5be384a8。下列 12 条逐项对父提交执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，原始输出 SHA-256 与 RESOLUTIONS.json 一致。基础实现见 [#240 复核](review240b.md)。本地 98723a1542 复跑基础测试，再叠加 a9b7b2befa 的单元回归。

| 来源 | 核对结果 |
| --- | --- |
| 6a7e6c0b23 | HTTP 和 WS 强制档位、免费 Fast 的上游成本和用户实扣分离。新增超限拒绝和默认降级对照，映射覆盖精确、最长前缀、后缀与通用回退。本地 Anthropic 支持 deny，故不支持平台测试使用 Gemini。 |
| 51a4c78b2c、53c098a538 | 普通渠道编辑器、区间、服务端价格与缓存分桶，用户渠道时间价字段及模型广场徽标。 |
| fa6f68c649、f6ace1cea3 | 复验渠道倍率优先级、强制档位、缓存分桶及 APIContracts。迁移用例验证配置字段，历史上游台账不覆盖本地记录。 |
| 6e8ff2f7d7 | model_pricing_resolver.go 在区间缺少基础价格时仍复制渠道倍率。TestCalculateCostUnified_IntervalTierMultiplier 覆盖 100/101 边界与额外分组倍率。 |
| 5eca9fac54 | PricingEntryCard 及区间行仅在 enableTierMultipliers 打开时显示，账号统计规则隐藏。 |
| 3a2913c67f | groupEditorControllers.spec.ts 检查创建和编辑切到不支持平台再切回，拒绝策略已清为 downgrade。 |
| 2b95ab76dc | ChatFallbackGroupFastPolicy 验证 Messages 回退请求发送 priority，策略禁止时 403 且没有上游请求。 |
| 2d20707f16、155b83badb | 九种套餐、模型和目录组合验证 GPT-6.2 的展示与强制路由一致。中英文 overview 的提示明确 Pro 200、Pro 500 与目录授权的边界。 |
| 926d3cd86d | 首轮 tier-223.log 复现历史用例对不支持 Ultra Fast 的 Terra 期望 2 倍。冻结 N 的 billing_service_tier.go 和 billing_service_tokens.go 在没有 Ultra Fast 价卡或覆盖倍率时按 1 倍。保留该行为，测试确认 Fast 单独配置不影响 Ultra Fast，支持的 Astra 和 6.1 Sol 仍为 6 倍。 |

以下在 backend 执行，测试集有重复，不累加为独立用例数。

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/infrastructure/repository ./internal/transport/http/server -run 'AvailableChannel|ServiceTier|TierMultiplier|ChannelUltra|CacheCreationTTL|CacheWriteTTL|OpenAIFast|GroupForced|ReasoningEffort|UsageLogRepositoryCreate|PrepareUsageLogInsert|APIContracts|ComputeCacheCreationCost|ScanUsageLogRequestType' -count=1 -v
go test -tags=unit ./internal/application/service -run 'Ultrafast|UltraFast|GroupForced|TierMultiplier|ReasoningEffortPolicy' -v -count=1
go test -tags=unit ./internal/application/service ./internal/transport/http/handler/admin ./internal/infrastructure/repository ./migrations -run 'ChatFallbackGroupFastPolicy|Channel.*Pric|Channel.*Tier|Group.*Reasoning|FreeOpenAIFast|CacheCreationCostOpenAITTL|GPT62SubscriptionUltrafast|UltrafastGate' -v -count=1
```

tier-221.log 186 PASS，tier-225.log 39 PASS，tier-226.log 96 PASS。frontend 下 `node node_modules/vitest/vitest.mjs run src/features/admin-channels src/features/admin-groups src/features/model-plaza src/features/channels-user --maxWorkers=3`，tier-ui-222.log 71 文件 499 项通过。未调用真实供应商或扣减真实用户余额。
