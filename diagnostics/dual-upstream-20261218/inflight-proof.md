# 在途余额预留与搜索估算验收

基线 `25f0694cc4`，冻结 N `bf5be384a8`。本轮可闭合下列两条提交在服务层的回归缺口。能力按本地接口适配，不代表全部批次逐字相同。

| 源 SHA | 本地历史实现 | 复核 |
|---|---|---|
| 941d45f386161323e82872953e62bd5b0e544d19（#257） | 9e4ea2cd80649f33b064a930280a96d10a658d67 | 补 5 条同名测试，含禁用、零金额、透支、释放幂等、宽限期、容量与 Redis 失败放行、订阅绕过、32 个并发请求仅准入 5 个；另验证 handler 先结束时仍保留异步结算引用。 |
| adf9da5b86c75ae434e1b75a21d50ff2a5898907（#259） | 2ef6b601d343bddde3d1b0b7054ef4451199bd8c | 补 5 条同名估算测试，覆盖 token 上限、免费/未计量/未定价、映射回退、图片、视频、网页搜索和单请求预留上限。对照实际结算修复搜索单位与倍率。 |

N 的 ReserveInflightBalance 直接取配置金额，本地先由 inflightEstimateDeps.estimate 计算，传给带金额参数的 ReserveInflightBalance。N 的 DisabledByDefault 用零值配置测禁用，未加载启动默认。保留本地 defaults_billing.go 的 enabled=true、model、TTL 900 秒、释放宽限 0 秒。N 对应为 false、fixed、600、5。并发上限两侧均 256。实际 Redis 过期与延迟释放由仓储测试覆盖，服务测试替身只记录参数和释放次数。

## 搜索计价

- 首轮 inflight-proof-1.log 中，网页搜索 2 次单价 0.25 应预留 0.50，原实现按 Grok 千次价只预留 0.01。检查非测试 SearchCalls 调用点，只有 openai_alpha_search.go:120 和 openai_x_search.go:156。后者已显式标记 GrokStandaloneSearch。
- 冻结 N 的两个入口均带 SearchCalls 和默认 token 模式。billing_inflight_estimate.go 在 tokenCost 上再加 CalculateWebSearchCost，使用含峰谷的 textRate。第一次修正通过同名测试，但仍会对单独搜索多预留。最终依据本地 openai_gateway_usage.go:364、432–441、767–780 的结算路径修正，独立 Alpha 使用 WebSearchPricePerCall，独立 X 使用 SearchPricePer1k，均不叠加 token 或渠道费用。正常对话中的 Grok SearchCount 附加计费不变。
- 两个独立端点均用基础倍率，RateForKey 优先使用已绑定的用户费率。峰谷倍率为 0、0.4、3 时，绑定费率 1.5 的网页每次 0.25 预留 0.375，X 每千次 10 预留 0.015。显式零价视为已定价，固定模式保留配置金额。

## 复验

Docker Go 1.27.5 在基线 backend 独立快照覆盖 billing_inflight_reservation.go、billing_inflight_reservation_test.go、billing_inflight_estimate_test.go 和 openai_x_search.go 后执行。

```sh
go test -tags=unit ./internal/application/service ./internal/infrastructure/repository ./internal/transport/http/handler -run "Inflight|AlphaSearch|GrokSearch|XSearch|SearchCost|SearchCount|ReserveFixedCharge|WrapUsageRecordTaskContext|ReserveInflight" -v -count=1
```

inflight-proof-3.log 退出 0，83 个顶层测试 PASS、无顶层 SKIP。service 0.240s、repository 5.549s、handler 0.063s。未连接真实上游、生产数据库或 Redis。未提交。

冻结 N 同名测试逐项结果

- PASS `TestReserveInflightBalanceDisabledByDefault`
- PASS `TestReserveInflightBalanceRejectsOverdraftAndReleasesOnce`
- PASS `TestReserveInflightBalanceCapacityAndFailOpen`
- PASS `TestReserveInflightBalanceSkipsSubscriptionMode`
- PASS `TestReserveInflightBalanceConcurrent`
- PASS `TestInflightEstimateTokenUsesModelPriceAndLimits`
- PASS `TestInflightEstimateSkipsFreeAndUnmeteredAndReportsUnpriced`
- PASS `TestInflightEstimateBillingModelCandidates`
- PASS `TestInflightEstimateImageVideoAndSearch`
- PASS `TestReserveInflightAmountAppliesCap`

## 入口与释放路径

71a3953ea3 对照 adf9da5b86 的入口，通用 Chat、Responses、Messages（现为 gateway_messages_forward）、Gemini、Grok 媒体、OpenAI Chat、Messages、Responses、WebSocket、图片、向量、Alpha 和 X 搜索均有预留调用与 defer 归还。静态检查覆盖 19 个 handler 文件的 20 个调用点，含本地扩展。WebSocket 首轮成功后先释放，外层 defer 兜底，失败切换期间仍持有预留。

`go test -tags=unit ./internal/transport/http/handler ./internal/platform/config -run "Inflight|Reservation|RequestMaxOutputTokens" -count=1 -v` 退出 0，15 项通过，handler 0.059s、config 0.005s，见 admission-183.log。新增用例模拟余额 10，异步结算持有 6，取消并两次归还 handler 引用后下一笔 6 仍被拒，任务完成后再次准入。媒体状态和内容查询不预留，图片按数量，视频按分辨率和秒数。此处使用缓存替身，未逐入口执行真实渠道请求。
