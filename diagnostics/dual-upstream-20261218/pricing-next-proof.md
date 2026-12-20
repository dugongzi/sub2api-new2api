# N 定价与配置复核

冻结 N `bf5be384a8`。以本地 `da4d682290` 的 backend 归档覆盖 service 下 pricing_service.go、pricing_service_startup_test.go、gateway_record_usage_test.go 和 openai_gateway_record_usage_test.go 后，在 Docker golang:1.27.5、GOMAXPROCS=3 下从 backend 执行。82 个顶层测试通过。未执行 race 或真实远端请求。

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/infrastructure/repository -run 'PricingOverride|ParsePricingPrecorrects|PricingDeriveLongContext|CorrectCatalogPricing|PricingStartup|PricingService_Corrects|Gemini.*(Pricing|Billing|Price|Rate|Hydrogen|Carbon|Neon|Argon)|Qwen3|CheckRPM|SyncGroup|DedupeGroup|PeakRateAffects|GetIntervalPricing|OutsideTier|OutsideInterval|TierMetadata|CompositeModelsListCandidates|PassthroughTracksModelPerTurn|PassthroughKeepsTurnMappingSnapshot|CtxPoolAppliesPerTurnMapping|SolPricing|SolStandard|LongContext.*Catalog' -count=1 -v
```

```text
ok github.com/DR-lin-eng/sub2api-no2api/internal/application/service 1.542s
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler 0.313s
ok github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 0.196s
```

| N SHA | 冻结净差异 SHA256 | 建议 | 依据 |
|---|---|---|---|
| df577c9254 | b552129e210a54679223fbfd989d08c4f84a8fa974fec21723e66b5c95116f15 | 可闭合 | PricingOverrideFile 浅合并、未配置、哈希热加载和 PricingDeriveLongContextFromCatalog 显式开关通过。保留冻结版默认开启。 |
| 14d5f4d303 | d88442a1323a5c43de1070d2d4115e2e712cb8476772d70d3838d61d9756a5e2 | 可闭合 | CorrectCatalogPricingPreservingOverridesKeepsOnlyPatchedFields 通过。 |
| 91c932575f | 0078d20cee024980c4201b202b958f92ef62d4ad2e915ab5388406120983a78d | 可闭合 | ParsePricingPrecorrectsOverriddenCatalogEntries 与 PricingOverridesUseCorrectedBaseForLadder 通过。 |
| 7529414d2b | e69c28b65696cf8206293621d1b0bc7e2f1d0e1d4984c549a91d621eaf18b592 | 待核对 | Sol 阶梯元数据 12.5/60/1 和排除 Gemini 2.5 通过。候选断言为 Carbon，原 3.8 Flash 未核验。 |
| 970f463c0f | 65648bcf454c6f4eb24e66f868f71208ed537fe17975d2f9bed3231e30adb3dd | 可闭合 | WS PassthroughTracksModelPerTurn、KeepsTurnMappingSnapshot、CtxPoolAppliesPerTurnMapping 均按 40e-6 通过。 |
| 5a5c1241d6 | 6e9a73eeafdb33a7cec8806e94b1692c88a6b361e99f7dae970e9127385ea607 | 待核对 | Gemini 标准价、非默认目录、Neon 等源测试未全部覆盖。 |
| 2d1c687ce0 | ffa663471c94d09d496391ac9529c84f9a8e7ab2cb9fc16ad61bbab0e069abb5 | 待核对 | 聚合修改包含 Vertex 系数和分组边界，未全验。 |
| 37a0f3870b | 57a89b13eaf10d728ed7822450e1eb73b7dc4cdf9f57031b586fec931172bcd0 | 待核对 | CheckRPM 异组查询、同组无覆盖快照通过。保留组 ID 为零的兼容分支，需单独判定。 |
| 98a44ba3f3 | ab3abe1080ac1eb29f84f5cbbc42932009c364959e69c22ecd1e2f4d3215cf99 | 可闭合 | 倍率及 RPM 各自事务提交、回滚、去重通过，参见 rate-sync-proof.md。 |
| fc8af440ed | a5fd97cf8c6f90a28e8b3f37cb1a89381bc75c883f145c2bfce4c71e6ade3451 | 可闭合 | 两条 PeakRateAffectsTokenModeImageOutputTokens 固定 PricingAt 为 2026-01-15 12:00 UTC 后通过。 |
| c45ef4116f | d682c88f2b339cf7b1ab68c6f938df6c5c4aba2bd5ac8e0a9d8aa4b39bee3fca | 可闭合 | PricingStartup 三项通过。已有本地价格时异步核验哈希，变更下载落盘，失败保留本地。 |
| 32e70f3d40 | 817e26742b5d95ea2638f4ca2692edf310866232a5810bece3b4664ebe81e812 | 可闭合 | Hydrogen 目录、缓存存储字段为零、三种模型路径回退和 Priority 通过。 |
| 43c1ca0148 | a7606578109970d0e8c2d787f87fea055b6733a9d18828b82bc8a0a93307dbfe | 可闭合 | Qwen3InputFallbackBilling 与 Qwen3InputExplicitPricingPrecedence 通过，按后续冻结范围验收。 |
| 796455c1c9 | 8989d16c13521e9f7c00281df3198de427ae1ae429c60734e4facdf2d6a5e925 | 可闭合 | Qwen3 仅输入计费，输出为零，显式价格优先。 |
| 495da654ac | bbbbce89cb3ed836fd43b7cd32b729eaa9ff4263390e73294af574c6b34af46d | 可闭合 | 冻结范围 Embedding 8/4/0.6B 和 Reranker 8/0.6B，撤销 Reranker 4B 估价。 |
| c9165ab232 | ce29763d40815658195a71b9ae7da26d608164ea730623b5324543a0fcedb377 | 可闭合 | GetIntervalPricing_UsesConfiguredDefaultOutsideTier 区间外采用固定配置价通过。 |
| 8bd035293a | b2d37eaed350dada420c818e3dabb31e22395036e814b783e05d5db299a70e7a | 待核对 | deploy/config.example.yaml 有配置，CODE_MAP、GPT6_MODELS 和 README 对应说明仍待核对。 |

## Hydrogen 补验

仅在上述临时归档中追加 32e70f3d40 的 pricing_service_test.go 新增函数，资源路径多退一级，原 ListModelNamesByProvider 改用 ListModelNamesForPlatform(domain.PlatformSpec{LiteLLMProvider: "gemini"})。未移植独立缓存存储表的两个用例。

`go test -tags=unit ./internal/application/service -run Hydrogen -count=1 -v`

```text
--- PASS: TestBillingService_Gemini4HydrogenFallbackIsBillable (0.00s)
--- PASS: TestDefaultPricingIncludesGemini4HydrogenRates (0.01s)
PASS
ok github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.070s
```

## 补充复核

- 37a0f3870b 已在 899a8c205c 修复。缓存缺组 ID 或属于其他组时，不能凭旧的零值覆盖跳过当前组限速。backend 下 go test -tags=unit ./internal/application/service -run CheckRPM -count=3 -v 通过，0.066s，见 wsretry-256.log。
- 8bd035293a 已在 a96cf67a7c 补齐 CODE_MAP、GPT6_MODELS 与渠道 README，核对 deploy/config.example.yaml 的 override_file 配置和本地能力，make check-docs 通过。
