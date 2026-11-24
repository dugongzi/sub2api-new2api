# Command Code

Command Code Provider API 的只读查询协议与额度语义模块，不依赖 application、transport 或 infrastructure。

- `commandcode.go`：`/alpha/whoami`、`/alpha/billing/credits`、`/alpha/billing/subscriptions`、`/alpha/usage/summary` 四个只读接口的响应结构（`Number` 兼容数字与数字字符串）；`Usage.Tiers()` 还原 5h / weekly 限额窗口与「本周期已用 + 剩余」的月度窗口；`Usage.PlanName()` 映射套餐展示名；`Usage.Balance()` 汇总套餐剩余、充值、赠送积分。
- `commandcode_test.go`：窗口、月度还原、套餐名与时间戳换算回归。

编排留在 `application/service/command_code_usage.go`：HTTP 调用、Extra 快照持久化、充值积分触发窗口冷却解除，以及 `CNProviderQuotaService` / `CNProviderBalanceService` 的接线。

协议来源：Command Code 官方 CLI `/usage` 同源接口，社区插件实测复核。
