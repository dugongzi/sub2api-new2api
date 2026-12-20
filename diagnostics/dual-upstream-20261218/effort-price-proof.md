# 推理强度倍率复核

冻结 N 为 bf5be384a8。净差异取自 inventory/n-introductions.json。现有本地实现包括 633d5176b9、bde85480a7、89b9b6c2f5。

| N 提交 | SHA-256 | 决策与范围 |
| --- | --- | --- |
| a6cea23e7bae1db235a8a0de111277cd7687e6aa | 249304fdd2c365f144b94add39c775291656c6a3a4c61d25cc5cc65c0ef066e7 | 适配。渠道价、账户统计规则和分组价保存校验统一限制在 (0, 1000]。区间单独计价时保留倍率。 |
| be22b7d4f4e4092634eada87060932792f938fa9 | 6bcd4d9424b4f066141ab047805aaa452a052d61acd4bd2f765c459bd275c884 | 保留本地差异。上游无法区分 none 与未指定，本地请求体提取和计费已区分。显式 none 可以使用已配置折扣，未指定仍为 1 倍。未采用上游删除 none 的行为。 |
| 6036635f4adf799448163007f06bb42d864190a0 | c1f6c2bb6fbeaa26505301cd8b10e5d7bfe7c56da755676ae3b59d506bde1cea | 适配。表单在保存前提示非法倍率，拒绝非正数、非有限值与超过 1000 的值，避免静默丢弃。 |
| 20376b5ec2d6a94308c9de7461f9898123790709 | b75061a2e0e58c5da21c638d0b702ef8d8ef075293674d38421c4d466aeff577 | 适配。分组编辑时复制倍率表，保存时保留用户填写的倍率，清空后显式传 null。 |

## 复核与修复

请求用量在 gateway_usage_billing_costs.go 和 openai_gateway_usage.go 传递实际转发强度。渠道仓储和迁移 279 已有倍率字段。后端 channel_service.go 与前端 adminChannelSignals.ts、groupsModelPricing.ts 补齐上界，同步中英文 channels.ts 和 types.spec.ts。

首次运行 channel_reasoning_pricing_test.go 中的 TestIntervalPricingKeepsReasoningMultipliers，期望 3，实际 0。此前仅在 GetIntervalPricing 复制倍率，没有基础价时直接取首档可能遗漏。将复制移入 model_pricing_resolver.go 的 intervalToModelPricing，测试同时检查修改原表不会影响转换结果。

## 测试

导出 633cee8b1e 的 backend，叠加上述 3 个 Go 文件，在 backend 下用 Docker golang:1.27.5、GOMAXPROCS=3 复验。

```sh
go test -tags=unit ./internal/application/service -run 'ReasoningEffortMultiplier|ReasoningMultiplier|ReasoningEffortBilling|GroupReasoning|IntervalPricing|ModelPricingResolver|ReasoningEffortMultipliers|FirstTokenTier' -count=1 -v
```

```text
--- PASS: TestValidatePricingEntries_ReasoningEffortMultipliers (0.00s)
--- PASS: TestReasoningEffortBillingMultiplier (0.00s)
--- PASS: TestChannelModelPricingCloneCopiesReasoningMultipliers (0.00s)
--- PASS: TestIntervalPricingKeepsReasoningMultipliers (0.00s)
--- PASS: TestCalculateCostUnified_ChannelPricingAppliesReasoningEffortMultiplier (0.00s)
--- PASS: TestReasoningEffortBillingSameUsage (0.00s)
--- PASS: TestReasoningEffortBillingFromRequestBody (0.00s)
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service  0.262s
```

在 frontend 下 pnpm exec 因 ERR_PNPM_ABORTED_REMOVE_MODULES_DIR_NO_TTY 退出。直接执行已安装的 Vitest，保留原有依赖目录。

```sh
node node_modules/vitest/vitest.mjs run src/features/admin-channels/__tests__/types.spec.ts src/features/admin-channels/__tests__/channelFormCodec.spec.ts src/features/admin-channels/presentation/widgets/__tests__/PricingEntryCard.reasoningEffort.spec.ts src/features/admin-groups/__tests__/groupEditorControllers.spec.ts
```

```text
Test Files  4 passed (4)
Tests  78 passed (78)
```

根目录 make check-docs 返回 Documentation checks passed. 8 个改动文件的 git diff --check 无输出。本轮未跑真实数据库或浏览器端到端测试。
