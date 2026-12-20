# Model Plaza

## 分时价格

模型目录和分组工作台共用 `presentation/utils/plazaPeakPricing.ts` 和 `usePlazaClock.ts`。实时 token 单价按用户专属倍率（缺省取分组倍率）、服务器高峰倍率和模型时段倍率相乘。模型顶层 `time_pricing` 优先于嵌套配置，两处同时返回也只计算一次。模型时段取配置时区，`off_peak_dates` 中按该时区匹配的日期全天使用模型基础价，优先于工作日规则，仍保留独立分组倍率。分组窗口取站点 UTC 偏移。缺少站点偏移时沿用本地时区。峰谷范围按窗口交集计算，采用当前日期的时区偏移。

按价排序和最低价使用当前显示口径。分时明细保留各时段单独的对照价，实际生效的叠加价格见实时主行。官方参考价及独立图片、视频倍率不叠加 token 时段倍率。页面隐藏时暂停刷新，恢复可见时立即重算。

## Responsibilities

- `data/datasources/`: public model-plaza API contract and request adapter.
- `presentation/pages/`: standalone and authenticated-layout page composition.
- `presentation/widgets/`: filtering, group summaries, and pricing tables.
- `__tests__/`: feature-level rendering and pricing regressions.

The public route is `/model-plaza`. Availability and authentication behavior are
controlled by the public settings returned by the backend; the backend remains
the authority for feature access and exclusive-group visibility.

`model_plaza_auto_public_models` is an opt-in display policy. When enabled, the
backend supplements every active non-exclusive group with platform defaults and
schedulable-account model mappings. Configured channel prices take precedence;
the global pricing catalog is only a display fallback and does not change
gateway availability or billing.

The catalog view compares model offers across groups. The group view shows the selected group and supports quick API key creation. The client requests `?compact=1` and hydrates official prices from the shared catalog. The first request to `/api/v1/model-plaza/health` runs alongside the price request. A catalog response with `health_enabled: false` clears any early snapshot and suppresses late results. Only enabled catalogs poll every 60 seconds. Changing users cancels previous requests.

The health endpoint applies the same group visibility rules as the catalog. Its metrics include models observed in each visible group even when a price is no longer listed. Both catalog views require a healthy group and a healthy model when the healthy-only filter is active. The snapshot uses the last 15 minutes when at least five samples are available. It falls back to 60 minutes and marks fewer than three samples as unobserved. Six-hour trends use 12 half-hour buckets. Worker nodes share a Redis lease for aggregation. API-only nodes read the shared snapshot.

Both catalog views offer cost estimates. Image quotes use quantity and size. Per-second video quotes use quantity, resolution and seconds per video. Per-request models use request count and their configured tier. The browser can approximate input tokens from sample text or accept counts directly. Only numerical usage, selected tier and group/model/platform are sent to `POST /api/v1/model-plaza/estimate`. Estimates use standard service-tier billing and the current user's applicable rate. A 1h cache-write line requires a model or pricing configuration that defines this duration.
