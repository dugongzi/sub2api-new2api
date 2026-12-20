# 国产平台额度与 429 复核

冻结 W `bbdd6de938`，本地固定 `145d39cac1`。三个提交均可按现有实现 `641d800587aa6b3633e359adecdec2f3c7b5bd58` 闭合。逐一对照父提交新增测试、冻结 W 实现与本地实际调用分支，未发现需要补写的生产逻辑或同名回归。以下路径相对 backend/internal/application/service。

## cfc9136e25acdf0cc4246b71a42a5c27c82ced5a

cn_provider_quota_service.go:169–201、380–400。修剪空白、规范 org- 与 proj_ 前缀，已有前缀不重复。按组织信息区分团队和个人，团队查询附 type=2，缺项目时不发项目头。模拟请求校验认证头和返回额度，测试文件与冻结版仅依赖路径不同。

测试文件为 `cn_provider_zhipu_team_test.go`。

- PASS `TestNormalizeZhipuTeamIDs`
- PASS `TestCNProviderQuotaService_ZhipuTeamAndPersonalRequests`

## 8545aa116438e294bae347470eda460e3927bcdd

ratelimit_cn_providers.go:278、ratelimit_cn_zhipu_quota_reset.go:28–65。余额不足优先；智谱 Coding Plan 识别 JSON 或纯文本 1308/1310 语境中的北京时间，采用固定 UTC+8，接受未来不超过 35 天的时刻。过期、过远、非法或缺失时间回退快照，非智谱忽略。写库成功才通知调度。本地通过 GetCodingPlanProvider 识别实际供应商，额外覆盖 nil 和写库失败。

测试文件为 `ratelimit_cn_quota_reset_429_test.go`。

- PASS `TestHandleUpstreamError_ZhipuQuota429CoolsUntilStatedReset`
- PASS `TestHandleUpstreamError_ZhipuQuota429PlainTextAnd1308`
- PASS `TestHandleUpstreamError_ZhipuQuota429InvalidStatedResetFallsBackToSnapshot`
- PASS `TestHandleUpstreamError_NonZhipuIgnoresStatedReset`
- PASS `TestParseZhipuQuotaResetTime_UsesBeijingTime`

## f1394d5201957d7a0444e4fdcfbe9f8f785f0404

ratelimit_cn_providers.go:119–132、150–191、285–295。Kimi engine_overloaded_error 识别为频率限制，额度充足走短冷却，快照显示接近耗尽时保留窗口冷却。阈值为 90%，缺失快照保守处理。

测试文件为 `ratelimit_cn_frequency_429_test.go`。

- PASS `TestHandleUpstreamError_KimiEngineOverloadedUsesShortCooldown`
- PASS `TestHandleUpstreamError_KimiEngineOverloadedWithExhaustedSnapshotKeepsWindowCooldown`


## 验证

Docker Go 1.27.5 中解包 `git archive 145d39cac1 backend`，在独立 backend 快照执行以下命令。

```sh
go test -tags=unit ./internal/application/service -run 'Zhipu|KimiEngine|CNProvider|CodingPlan|Quota429|Frequency429' -count=1 -v
```

`cn-quota-proof-1.log` 记录退出 0，service 0.150s，53 个顶层测试 PASS，无顶层跳过，三条 W 新增用例 9/9 均有逐条 PASS。未调用真实供应商或生产数据库。
