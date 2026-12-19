# N #240 剩余 8 条复核

冻结 N bf5be384a8，本地基线 1ed25bda11。本批新增改动提交于 3b68b2f10e，表内 SHA 仅指已有实现。

| N SHA | 净 diff SHA256 | 本地 SHA | 对照结果 |
|---|---|---|---|
| 6a7e6c0b233ac1e546b8bc03c88a4cb2a9fec9a3 | baa7f9c5f684610a6f5b98e3762ae2f88c94acb4a6bdee40dd3eece5ff327562 | 0d9f14c8b9 712dcaeda3 c9b010396b cdc7d2b8d6 | 分组强制档位、免费 Fast、按模型限制推理强度，WS 与回退链路见前批。 |
| 51a4c78b2c6c5f4789615fa49cb353084b77bb0c | c98534e08a106bdb3bd026c822603974bbd519f2ba8932c2d9671b16be23b731 | 78b2ecd67b b0ca8cc6aa 9d5f199324 | 普通渠道配置支持三档倍率及 1h、12h 缓存写入单价，表单与区间均有对应字段。 |
| 53c098a538172f724417d94efa55c6ff0de34e2d | 97daca79421891fb05004537a70c36d5d1347950c56c7bd3ba26274aba40f152 | d0630242e5 241b5a5098 9d5f199324 | 已有广场时间倍率展示，本批补 available_channel_handler.go 的 time_pricing 和 channelsUserDatasource.ts 用户定价类型，新增配置序列化与未配置省略测试。 |
| fa6f68c649a16245f9c89d1e57c537826e171f8c | d3a64e6097e5d37c7705eb9496c7746c7044578c23627da5e21f14909e362a4e | 0d9f14c8b9 712dcaeda3 9d5f199324 78b2ecd67b | 以本地渠道倍率、TTL 分桶、分组强制档位测试覆盖上游合并测试文件的场景。 |
| f6ace1cea38f3bc3b38083ab78bfab8734a89e61 | dfe9b775900afeea64440ce3c798af26bb9317173d0b32fc70083c05afe79306 | 9d5f199324 | usage_log_repo_request_type_test.go 和 api_contract_test.go 已覆盖 30m、12h 桶。上游历史台账保留在其仓库。 |
| 6e8ff2f7d7fed502b6800ccad8c21e5f06c98c1f | 1f8b89d53fe39d8048348c83eae95f4d93ea8aec8760f260576e47a1c34871bb | 9d5f199324 ffd5a9518a | GetIntervalPricing 有基础价格时沿用基础价格的档位倍率，无基础价格时从渠道补齐。本批补统一结算覆盖两种基础价格状态、边界 100/101、四档及额外 1.25 倍。 |
| 5eca9fac54847367de72c8c9d18539360739ac9a | 39a4d5471be036c140d95ea5295c3239a4298af0876115169712e7c1d34c9c82 | 9d5f199324 78b2ecd67b | ChannelsPage 仅普通规则启用倍率输入，统计规则隐藏。 |
| 3a2913c67f5bb4b01e98f1955f59fa91ec835810 | f3214e42a7bfeba799f548ab3ed117041aa8cb00018abe04c44a840c9e830949 | 6385e647e6 | 本批补创建和编辑平台切换回归，OpenAI 转 composite 保留 deny，切至 grok 后再回 OpenAI 维持 downgrade。 |

## 专项验收

Go 1.27.5 Docker 中取基线 backend 快照，覆盖本批三个 Go 文件。未跑真实数据库集成、线上扣费和浏览器端到端。

- `go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/infrastructure/repository ./internal/transport/http/server -run "AvailableChannel|ServiceTier|TierMultiplier|ChannelUltra|CacheCreationTTL|CacheWriteTTL|FreeOpenAIFast|GroupForced|ReasoningEffort|UsageLogRepositoryCreate|PrepareUsageLogInsert|APIContracts" -count=1` → PASS，tier240-1.log。
- `go test -tags=unit ./internal/application/service ./internal/infrastructure/repository -run "OpenAIFast|ComputeCacheCreationCost|UsageLogRepositoryCreate|ScanUsageLogRequestType|ConfiguredServiceTierMultiplier|ChannelUltrafast" -count=1` → PASS，tier240-2.log。
- `node node_modules/vitest/vitest.mjs run src/features/admin-channels src/features/admin-groups src/features/model-plaza src/features/channels-user --maxWorkers=3` → 70 文件 492 通过，tier240-fe.log。
- `node --max-old-space-size=7168 node_modules/vue-tsc/bin/vue-tsc.js --noEmit` → 退出 0，tier240-type.log。
- Docker `make check-docs` → Documentation checks passed.
- `git diff --check` 限本批五个源码及测试文件 → 退出 0。
