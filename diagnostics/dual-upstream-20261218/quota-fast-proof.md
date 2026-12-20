# 额度窗口、模型发现与免费 Fast 复验

冻结 N bf5be384a8。对照各自父提交的净差异，五笔 SHA-256 均与处置记录一致。后端命令均在 backend 执行。

## c54ebd4f12 和 694d09379b

9039a56fca 解析新旧 Kimi 套餐。monthly 采用总额度和代码额度中较高的使用率及较晚的重置时间。有效快照会清空消失的周窗口和过时的重置时间。完全不可识别的响应不写入，保留最后一次有效快照。智谱缺失百分比不再被识别为 0%。

`go test -tags=unit ./internal/application/service -run "Kimi|CNQuota|CNProvider|Zhipu|CodingPlan|SchedulingThreshold" -count=1 -v` 通过 106 项，service 0.190s，见 kimi-231.log。早先 229 和 230 的测试文件名以 _windows_test.go 结尾，Linux 未执行新增用例。改名后核对了七个上游新增测试、零限额和模拟探测写入用例的逐条 PASS。

## a2288dbd45

e60c37d535 的 `go test -tags=unit ./internal/application/service -run "FreeFastResponseModel|FreeOpenAIFast|ResponseModelBilling" -count=1 -v` 通过 6 项，service 0.126s，见 fast-227.log。固定 UTC 09:00 与 10:00 的渠道边界，核对响应模型的标准价 0.05 和 0.10。模型冲突时保留基准价 0.40。上游总额为标准价三倍，用户日志实扣和模拟扣款均为标准价一半。

## a7178ff515 和 2384006fd5

cn-228.log 的 TestBuildDeepSeekUpstreamModelsRequestUsesAccountBaseURL 通过，覆盖双协议、中转前缀及路径中段的 anthropic。frontend 下 `node node_modules/vitest/vitest.mjs run src/features/admin-accounts/__tests__/ModelWhitelistSelector.spec.ts` 通过 17 项，见 deepseek-ui-232.log。未调用真实供应商或扣减真实用户余额。
