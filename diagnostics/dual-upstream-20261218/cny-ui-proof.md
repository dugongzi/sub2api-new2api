# 人民币报价前端与 API 契约核对

冻结 N `bf5be384a8`，本地起点 `d21f18f5b8`。三项按各自 SHA 与第一父提交的 `git diff --no-ext-diff --no-renames --binary --abbrev=10` 原始字节比对 SHA-256，均与决策台账一致。此记录覆盖前端和 API 契约。

| N SHA | 实现和验证 |
| --- | --- |
| `103bf0905cdd0cda691b6cc6328552872f8cd048` | `d0630242e5` 在模型广场、可用渠道及阶梯价格分别读取实收与官方币种。CNY 显示 ¥，缺失币种回退美元，不在界面做汇率换算。补充 TestModelPlazaCurrencyContract，验证完整和紧凑广场响应、可用渠道响应的四种币种组合、缺省字段省略以及原始金额。另修复显式 USD 与省略币种的报价被分开排序，错误标为最低价的问题。按币种分开评选最低价，保留美元优先。 |
| `ac8c07f45e2e124b5b2b3601859e61ea97b5ee8d` | 可独立闭合。`d82a541318` 已将 deepseek_peak_pricing_enabled=false 纳入分组契约，`d0630242e5` 在 admin_settings_response.json 和 admin_settings_oauth_defaults_response.json 写入 cn_model_cny_pricing_enabled=true。TestAPIContracts 全部通过。 |
| `411b043ccc5b4a05aec2e65ec9b0c2cf00a97cca` | 前端及契约可闭合。`d0630242e5` 的管理设置 DTO、settingsForm、settingsSavePayload 和 SettingsCNYPricingCard 接通读取及保存。SettingsPage.spec.ts 覆盖缺省开启、显式真/假和反向保存。后台开关及目录报价由现有服务专项覆盖，未在本批改动后端计费实现或执行真实扣款。 |

## 验证

仓库根目录执行：

```powershell
docker run --rm -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'cp -a /repo/backend /tmp/backend && cd /tmp/backend && gofmt -l internal/transport/http/handler/model_plaza_handler_test.go && go test -p 2 -tags=unit ./internal/transport/http/server ./internal/transport/http/handler ./internal/application/service -run ''APIContracts|CNY|ModelPlazaCurrencyContract|UserAvailableChannel'' -count=1 -v'
```

退出 0，19 个顶层测试通过，其中包含相邻支付服务测试。

```text
--- PASS: TestAPIContracts/GET_/api/v1/admin/settings (0.00s)
--- PASS: TestAPIContracts/GET_/api/v1/admin/settings_falls_back_to_config_oauth_defaults (0.00s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server 0.054s
--- PASS: TestModelPlazaCurrencyContract (0.00s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler 0.048s
ok github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.131s
```

前端新增混合币种回归用例修复前为 `1 failed | 11 passed (12)`。修复后在 frontend 执行：

```powershell
.\node_modules\.bin\vitest.cmd run src/features/model-plaza src/features/channels-user src/features/admin-settings/__tests__/SettingsPage.spec.ts src/features/admin-settings/__tests__/SettingsNavigationAndLazyLoad.spec.ts --maxWorkers=4
```

```text
Test Files  18 passed (18)
     Tests  216 passed (216)
  Duration  10.57s
```

本批不包含定价规则的后端改写、生产数据库或支付渠道验证。
