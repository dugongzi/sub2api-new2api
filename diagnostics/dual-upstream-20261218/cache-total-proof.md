# N 缓存计费与终止用量复核

冻结源为 bf5be384a8。下表哈希来自 inventory/n-introductions.json，与 RESOLUTIONS.json 的对应条目一致。主要本地实现已见 fe4a418bdef9655a15c5d8d36a163ee9feb3e3c0，分配测试原有版本见 cbe0418fc8。本轮仅加强测试，未修改生产逻辑。827e57c998 已提交。

| N 提交 | 净差异 SHA-256 | 源新增顶层测试数 | 复核范围 |
| --- | --- | ---: | --- |
| 7f6673ead54a1949a0db990eda789f72bbfd6dae | f5d79cf1745b67c2489849397c752435e0267c21662b2999cbe2b2d00bd4e8bd | 5 | 5m、1h 分桶部分更新和显式清零。补回 MergeAnthropicUsage 的存在性测试。 |
| efc58486d88a5f43078dcd16bd0b05b33c75ed3e | 9d8a78ee4f25f601f41607738f1b9345135a2a3b7f60885b318124a765940f81 | 15 | 重复快照、缺失、null 和显式零。补回 OtherEvent 中 usage、message.usage 和 usage:null 的幂等用例。 |
| e6bde6b3c642058a4f384bf7100d510ea385029b | 15e8bf86a5dce462dc866c496a13e5c2f820b286340d7c4f93cc746defde827d | 1 | 原生 Anthropic 路由写入缓存的计费边界。 |
| bcb0512132081c920da966e1e23c66389e948dcc | fa008a376abb0685d0f2fe041ef9cb1b0ae23ba708923b96ca48830c3fb51699 | 7 | 未分类写入按 5m 计价，覆盖部分分桶、TTL 覆盖与账号统计。 |
| 9e4c03d2fee29211d9026a5cbfbdfe0b4af92448 | a46750d10c6a65610d898be0239593b451e62e80aec9c6d83b4cf881a2280ca8 | 7 | 独立输入与仅缓存更新的 prompt 总量，缓存读取显式清零。 |
| 71532bf91cfe79f65f1943bdb32e896cd087238b | 06fa25b99fd442cc87714f13142631fa8b535881a3a8137c36e8c650526fe836 | 7 | 兼容层、Antigravity 和转换器按最新有效快照核算，零合计使用兼容回退。 |
| 4656364337fdadb4d4a8250f082fefe3445be041 | 1005afa51de6e3bcc730a9dbb04fda331db6e0c1b22cbb20c0b5f97509f224c8 | 0 | TestAnthropicCacheOnlyBufferedSSEUsage 验证不完整流保留 usage 并返回 502，分别检查 chat 的 type 和 responses 的 code。 |
| 23c3eb7f8b569233023b3332424a7788da1e1fbb | 2c3dc85674e06a9964cf30ef5e8d71d42e7b21568203c5e2f8d4ec5a8545ca16 | 2 | TestChatCacheWritePresenceAcrossAnthropicConverters 和 TestResponsesTerminalUsageMatchesAnthropicOutput 核对跨协议字段存在性和最终输出。 |
| 82395b0b5adf8dabd0c78d4009367f49ff161d0f | 3acff6ed5b48f296b3df060f60fa40e44277ccf610c76d81c2786ddf6489ff56 | 0 | TestResponsesTerminalUsageMatchesAnthropicOutput 覆盖 EOF 前无输出可 502 换号、已有输出不再换号，以及失败时不伪造用量。 |

## 差异处理

首次按 efc58486d8 的旧断言运行时，OtherEvent 有 9 个子用例失败。按后续 71532bf91c 修订测试后通过。分桶 2 + 1、显式合计为零时，无先前正合计则取 3，已有正合计 9 则保留 9。两项补回的测试名称在冻结源已移除，保留用例便于追溯。

4656364337 的工具参数分配测试子进程隔离在冻结源已移除，本地保留隔离并继续检查 2000 个工具和原分配阈值。

## 复验

Docker golang:1.27.5，GOMAXPROCS=3。导出 aa621e09a6 的 backend，仅覆盖 internal/application/service 下的 gateway_cache_creation_usage_test.go 和 openai_responses_tool_schema_test.go。在该 backend 目录执行以下命令。

```sh
go test -tags=unit ./internal/application/service ./internal/shared/apicompat -run 'AnthropicZeroCacheDelta|CacheCreation|CacheTTL|PromptTotal|AnthropicCache|AnthropicUsage|CacheReadPresence|CacheWritePresence|TerminalUsage|RawCache|CacheOnly|SanitizeOpenAIResponsesToolParameterTypes|AnthropicConverter|MergeAnthropicUsage|CacheReadZero|ComputeCacheCreationCost' -v -count=1
```

当前提交快照复跑为 cache-total-211.log，共 88 个顶层 PASS、无跳过，service 0.762s、apicompat 0.037s。覆盖列出的 44 项源新增测试及相邻的 Grok 搜索计价回归。此结果仅覆盖所列快照及筛选范围。

```text
--- PASS: TestSanitizeOpenAIResponsesToolParameterTypes_RewriteCountIndependentOfHits (0.04s)
ok  	github.com/DR-lin-eng/sub2api-no2api/internal/application/service	0.815s
ok  	github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat	0.032s
```

两项测试文件的 git diff --check 无输出。根目录 make check-docs 返回 Documentation checks passed.
