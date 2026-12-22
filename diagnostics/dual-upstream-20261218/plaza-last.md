# 第二上游的密钥、管理页和模型广场核对

以 c0c7121fc 为合并前基线，生产代码对照 b2a310526a。四个 N 提交分别按 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 重算 SHA-256，均匹配 RESOLUTIONS.json。以下只归因到对应能力，多个来源重合的改动不重复统计。

| N 提交 / 摘要 | 合并前已有 | 本轮差异与验证边界 |
| --- | --- | --- |
| d62d35075b / 039d758e2a9d | 修改密钥时调整并发上限 | api_key_service.go 和 api_key_handler.go 补创建时传递并校验并发上限，0 不限，拒绝负数。routes/user.go 注册 GET /api/v1/keys/client-ip，handler 校验登录并禁止缓存。新增 handler 测试覆盖匿名拒绝和本人 IP。前端 Codex 鉴权卡及 CLI 渲染见 ui-final-check.md。 |
| 4ec5728811 / 0d43a29fd163 | admin/channel_handler.go 已返回 1h、12h 缓存写入价，content_moderation_handler.go 已转发 Engine、EngineConfigs | 补默认价接口 GPT-5.6 Sol 12h 为输入价 2.5 倍、Claude Sonnet 4 缺省 12h 和 TypeSafe 引擎转发回归。管理页实测范围见 admin-scope-check.md、ui-final-check.md，未对 165 个路径执行逐权限浏览器测试。 |
| 433abb4614 / e6a130d898a6 | channel_plaza.go 已有快照和 singleflight，model_plaza_handler.go 已将用户可见组传给 compact 目录构建器 | 本轮快照区分人民币开关，输出币种与非高峰日期。新增 12 个并发读取、自动公开模型开关隔离、显式及渠道缓存失效测试。既有 compact 测试比较 10 组重复模型序列化体积，不能据此宣称大目录压测通过。前端聚合与预选分组见 plaza-review-2.md。 |
| aa43512a83 / 2285a9d78492 | 健康趋势刷新、分区索引、页面首次并行请求健康和价目均已有 | ModelPlazaPage.vue 修复健康被关闭时的迟到响应及已加载状态清理。健康服务补趋势测试，索引迁移切换标识符引用实现并加强集成测试。单元测试不替代真实分区库集成验收。网关与 WS 另见 cross-2.md、sse-final.md。 |

已有 unit-proof-163.log 明确记录 TestValidateCreateAPIKeyRequestNumericLimits、TestValidateAPIKeyCreateRequest、TestFilterPlazaVisibleGroups 四项、TestFilterSnapshotByVisibleGroups_MatchesHandlerVisibility、TestBuildCompactModelPlazaResponse_DeduplicatesOfficialPricingAndCapabilities、TestModelPlazaHealthService_RefreshesTrendsWithEachSnapshot、TestModelPlazaPassiveHealthIndexMigration 通过。上述日志早于本轮补测。

本轮补测命令在 backend 下执行，结果由主线汇总。

```sh
go test -tags=unit -count=1 ./internal/application/service ./internal/transport/http/handler/admin ./internal/transport/http/handler -run 'Test(ListPlazaGroups|ModelPlazaHealthService|GetModelDefaultPricing|ContentModerationHandler_UpdateConfig|BuildCompactModelPlazaResponse|FilterPlazaVisibleGroups|FilterSnapshotByVisibleGroups|PlazaHelpers|APIKeyHandler_GetClientIP|ValidateAPIKeyCreateRequest|ValidateCreateAPIKeyRequestNumericLimits)'
```

focus-366.log 的快照并发、趋势、权限过滤、紧凑目录、风控配置通过。focus-367.log 中 TestAPIKeyHandler_GetClientIPRequiresAuthAndDisablesCaching 通过，同包的工具重试当时失败。保留本地响应式宽度，创建和高级编辑按状态使用 normal 或 wide。

integration-full-377.log 分区索引通过 0.06s，focus-388.log 客户端断开取消准入通过，unit-393.log 两个 HTML 缓存头用例通过。
