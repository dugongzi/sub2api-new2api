# 覆盖文件与人民币计价复核

冻结 N 为 bf5be384a8。以下 SHA 与净差异哈希来自 inventory/n-introductions.json。

| 源提交 | SHA-256 | 验收 |
| --- | --- | --- |
| b7878328b699bd5f5b61e10df2db74a3723dfc7a | 30dc5205511e3b24975df5c119da5970959ddc3a7abc101840b1b33d039a2102 | DeepSeek 显式非负价格含零不乘高峰倍率。13 组用例覆盖目录、备用文件、独立模型、版本号、部分字段、null、负数、账户统计和估算，另验证热更新与删除。 |
| 08d5d0e4a6955cc5c5ad022512e775b425520bd8 | e3ade4ec5d4a6aed24634ab9a8dd19125b1d28a998aeb4db95771f83b49d7d5c | 人民币官方价与部分覆盖共同生效。设置读取尚未返回时发布管理员保存值，旧读取不能覆盖新值。 |
| 4392506d0c3aba51ffc44f7b7069a131b71b2acd | 86022114c433296ac6187718c2a22fec600b4a57b2a2c4570f5ac5441a91caea | MiniMax M3 显式输入价重算优先级，未覆盖的输出仍按人民币目录价乘 1.5。 |

## 实现与缺口

本地 92d79ce529 已记录显式覆盖的来源，d0630242e5 已实现人民币价卡、优先级重算和设置版本保护。复用这些实现。补充 deploy/config.example.yaml 中 override_file 的中英文说明。

修复前，账户统计走无 resolver 路径，7 个高峰断言失败。例如仅覆盖输入价时统计为 0.002306，应为 0.002612。account_stats_pricing.go 中的 tryModelFilePricing 仅对 DeepSeek 使用无渠道的目录解析器，沿用请求计费的逐字段高峰逻辑。其他模型的输入保持不变。

## 验收

在 Docker golang:1.27.5 中导出 d21f18f5b8 的 backend，叠加 internal/application/service 下的 account_stats_pricing.go 和 pricing_deepseek_override_file_test.go。GOMAXPROCS=3。

```sh
go test -tags=unit ./internal/application/service -run 'Deepseek|DeepSeek|StatsCost|ModelFilePricing|AccountStats|TestCNY|TestPricingOverride' -v -count=1
```

```text
--- PASS: TestCNYOverrideRecomputesPriorityPrices (0.00s)
--- PASS: TestDeepseekOverrideFileTokenPrices (0.01s)
--- PASS: TestDeepseekOverrideFileReloadRestoresOfficialPolicy (0.00s)
--- PASS: TestCNYOverrideFilePartialAtPeak (0.00s)
--- PASS: TestCNYPricingSaveDuringRepositoryRead (0.00s)
--- PASS: TestCNYPricingRefreshCannotOverwriteSavedValue (0.00s)
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service  0.332s
```

根目录 make check-docs 返回 Documentation checks passed. 此隔离快照未包含并行修改的节假日配置，也未执行 race 检测。
