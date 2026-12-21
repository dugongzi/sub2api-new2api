# Gemini 标准价与 Vertex 分区计费复验

冻结 N 为 bf5be384a8。本地以 df509b46bc 的 backend 快照叠加本批 19 个 Go 文件运行，未混入并行的 WebSocket 或仓储改动。逐条以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始字节核对 SHA-256，三条均匹配 RESOLUTIONS.json。以下为 pricing-next-proof.md 中三条待核对项的后续结论。

| N 来源 | 第一父差异 SHA-256 | 验收范围 |
| --- | --- | --- |
| 7529414d2b | e69c28b65696cf8206293621d1b0bc7e2f1d0e1d4984c549a91d621eaf18b592 | TestAdminService_CompositeModelsListCandidatesIncludeConcreteAccountMappings 保留 Carbon 和 3.8 Flash，剔除 2.5 Flash。TestGetModelPricingWithChannel_PreservesUpstreamTierMetadata 验证 Sol 的优先档输入、输出和缓存读取每百万 12.5、60、1。 |
| 5a5c1241d6 | 6e9a73eeafdb33a7cec8806e94b1692c88a6b361e99f7dae970e9127385ea607 | 验证 Neon 各服务档位与内置价格、Flash 标准价、默认目录的促销纠正、第三方价卡不改动、无优先字段的基础价卡。对比 N 末态与本地 model_prices_and_context_window.json、modules/modelcatalog/fallbacks.json 中所有 gemini- 前缀条目，逐字段一致。白名单和预设映射均含 Neon。 |
| 2d1c687ce0 | ffa663471c94d09d496391ac9529c84f9a8e7ab2cb9fc16ad61bbab0e069abb5 | 默认目录阶梯，旧版 200K 边际计费显式启用。TestGatewayGeminiTokenCostRequestUsesCatalogLongContextPolicy 的 stream、non-stream 各验默认、旧规则和禁用长上下文的组。Vertex us/eu 支持矩阵与 global 回退，显式缓存按资源区域，默认倍率 1.1、可配 1.25、1 关闭加价。TestVertexAccountStatsOnlyScalesModelFile 和 TestUpstreamPriceMultiplierSkipsConfiguredPricing 验证模型文件统计、管理员定价和非 token 边界。 |

## 复现

Go 1.27.5，backend 目录执行。三次用例集合有交集，不将其相加。第一组 geminicli 无匹配用例，第二组六包都有匹配，第三组只有 service 有匹配。未调用真实云厂商。

```sh
packages="./internal/application/service ./internal/platform/config ./internal/transport/http/handler ./internal/shared/gemini ./internal/shared/geminicli ./internal/modules/modelcatalog"
go test -tags=unit -p 2 -count=1 -v $packages -run 'Gemini.*Neon|Gemini.*Standard|Gemini.*Pricing|Gemini.*Cache|LongContext|Vertex|MultiRegion|UpstreamPriceFactor|AccountStats.*Pricing|Sol|Catalog|PriceCorrection|CompositeGroup|ModelWhitelist'
go test -tags=unit -p 2 -count=1 -v $packages -run 'Gemini|Vertex|UpstreamPrice|FallbackModel|Models|DefaultPricing|ModelCandidates|CorrectsDefault|RecordUsageWithLongContext'
go test -tags=unit -p 2 -count=1 -v $packages -run 'PreservesUpstreamTierMetadata|CalculateCostWithLongContext|LegacyGemini|PricingService_Corrects|GetModelPricingWithChannel|AccountStatsCost|NewPricing|BillingCatalog|PricingConfig|UpstreamCompatBoundaries'
```

- vertex-more-1.log 退出 0，277 个顶层 PASS，service 1.130s。
- vertex-more-2.log 退出 0，787 个顶层 PASS，service 19.880s、config 0.030s、handler 0.137s、gemini 0.002s、geminicli 0.004s、modelcatalog 0.006s。
- vertex-more-3.log 退出 0，38 个顶层 PASS，service 0.300s。
- 19 个 Go 文件执行 gofmt -l 无输出。前端未变更，复用 full-front-255.log 中 useModelWhitelist.spec.ts 的 24 项通过记录。
