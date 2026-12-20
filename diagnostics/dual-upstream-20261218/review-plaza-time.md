# 模型广场实时分时计价

来源为冻结 N `bf5be384a8` 中的 `0c7ccc317d`。本次只修改 frontend/src/features/model-plaza 和中英文 dashboard.ts，沿用本地 DTO、搜索、健康状态、阶梯价、缓存价、币种与独立媒体倍率。

- `plazaPeakPricing.ts` 优先使用模型顶层 time_pricing，缺省才回退到 pricing.time_pricing。同一时段只计一次。模型窗口按 IANA 时区、工作日和半开区间判定，支持秒及午夜结束。分组按站点 server_utc_offset 判定，缺省沿用浏览器本地时间。
- 实时 token 报价取渠道价 × 用户专属或分组基础倍率 × 当前分组高峰倍率 × 当前模型时段倍率。峰谷范围按窗口交集求值，分离时段不能直接相乘最高倍率。当前日期的时区偏移用于换算窗口，不预测未来夏令时。独立图片、视频倍率保留原口径，官方参考价不参与叠乘。
- `plazaPricing.ts`、目录和分组工作台统一当前时刻。按价排序、同模型不同分组报价顺序、最低价及倍率筛选按所选实时或基准口径重算。分组侧栏优先保留站点配置排序。原分时行单独列出时段对照价，实时主行展示叠加结果。
- `usePlazaClock.ts` 仅在有时段的页面刷新，按分钟和配置中的秒边界触发。页面隐藏暂停，恢复可见时立即刷新，卸载清理。

## 验证

在 frontend 下运行。

- `pnpm.cmd exec vitest run src/features/model-plaza --maxWorkers=4` → Test Files 6 passed (6)，Tests 71 passed (71)，Duration 2.88s。
- `pnpm.cmd exec eslint src/features/model-plaza src/core/i18n/locales/en/dashboard.ts src/core/i18n/locales/zh/dashboard.ts` → 退出 0，无诊断。
- `pnpm.cmd run typecheck` → vue-tsc --noEmit，退出 0。

仓库根目录执行 `git diff --check -- frontend/src/features/model-plaza frontend/src/core/i18n/locales/en/dashboard.ts frontend/src/core/i18n/locales/zh/dashboard.ts` 退出 0，仅 README 换行符提示。Docker golang:1.27.5 下运行 `make check-docs` 输出 Documentation checks passed.

`plazaPeakPricing.spec.ts` 验证周末、午夜、秒级边界、模型与分组倍率叠加、不同组价格顺序翻转、跨模型最低价排序、分离时段峰值以及页面自动刷新。此批未运行浏览器端到端测试，也未验证后端 DeepSeek 官方分时计费实际结算。页面以现有接口返回的分时配置为准。
