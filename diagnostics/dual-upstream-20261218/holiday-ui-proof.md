# 模型广场例外日期验收

前端 `PlazaTimePricing` 和渠道展示共用的 `UserSupportedModelPricing.time_pricing` 接受可选 `off_peak_dates: string[]`。沿用顶层配置优先、嵌套配置回退，两处不会重复应用。

`plazaPeakPricing.ts` 使用同一 IANA 时区提取本地年月日、星期和时间，不使用浏览器时区或 UTC 日期截断。日期命中后全天返回模型分时倍率 1，优先于工作日和分时规则。用户专属倍率和独立分组高峰仍按原规则计算。摘要和明细提示列出例外日期及 ×1。跨午夜继续由现有分时刷新逻辑更新。

测试覆盖 Asia/Shanghai 2026-10-01 开始前一秒、当地零点、上午、当日最后一秒和次日零点，分别验证 weekdays_only=true/false，含涨价及降价窗口。额外检查了顶层与嵌套配置、用户倍率 0.5、分组倍率 3 和人民币显示。新增用例修复前 `3 failed | 74 passed (77)`，修复后在 frontend 执行：

```powershell
.\node_modules\.bin\vitest.cmd run src/features/model-plaza src/features/channels-user src/features/admin-settings/__tests__/SettingsPage.spec.ts src/features/admin-settings/__tests__/SettingsNavigationAndLazyLoad.spec.ts --maxWorkers=4
.\node_modules\.bin\eslint.cmd src/features/model-plaza src/features/channels-user/data/datasources/channelsUserDatasource.ts
.\node_modules\.bin\vue-tsc.cmd --noEmit
```

```text
Test Files  18 passed (18)
     Tests  219 passed (219)
  Duration  13.77s
```

三条命令退出 0，定向 git diff --check 退出 0，README 有换行转换提示。Docker golang:1.27.5 中 make check-docs 输出 Documentation checks passed. 本次仅验证前端日期处理，未执行实际结算。人民币 API 契约见 cny-ui-proof.md。
