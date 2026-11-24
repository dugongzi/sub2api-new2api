# Cline

Cline API 的账号查询协议、双钱包额度语义与上游错误分类模块，不依赖 application、transport 或 infrastructure。

- `cline.go`：账号接口路径与常量（`users/me`、`users/{id}/balance`、`users/me/plan/usage-limits`）；`WalletRateLimitKey` 按模型名前缀判定积分 / ClinePass 两个钱包；`BalanceUSD` 把百万分之一积分换算为美元（保留 4 位小数）；`LimitsResponse.Tiers` 解析 five_hour / weekly / monthly 窗口；`ParseError` / `ClassifyLimitMessage` / `PassWindow` 对齐官方错误说明与客户端错误分类；`IsOfficialHost` 判定官方主机。
- `cline_test.go`：钱包归属、余额换算、窗口解析、错误分类与文案窗口判定回归。

编排留在 `application/service/cline_usage.go` 与 `application/service/ratelimit_cline.go`：HTTP 调用、Extra 快照持久化、两个钱包的模型级冷却设置与解除。

协议来源：Cline 控制台与客户端同源账号接口、[官方错误说明](https://docs.cline.bot/api/errors)。
