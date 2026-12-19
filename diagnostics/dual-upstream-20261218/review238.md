# N #238 七项复核

核对基线 5e3b8ac13d，冻结 N bf5be384a8。实现位于 backend/internal/application/service 和 frontend/src/features/admin-settings。管理端 GET、PUT 继续使用现有 Codex 模拟设置接口。

| 源提交 | 本地处理及证据 |
| --- | --- |
| 0db615c4a8 | 接入 codex_prewarm_role_rewrite_disabled、管理端开关及 WS 续接关闭后的全量重试。以冻结版为准，setting_codex_simulation.go 的新配置和紧急关闭保留原角色，旧记录省略字段沿用改写，显式 false 持久化。openai_ws_forwarder_support.go 使用请求快照，不共享跨请求可变开关。 |
| 09c56f0452 | 设置卡模板测试与 SettingsPage.spec.ts 一起覆盖开关。沿用本地未拆分的页面测试。 |
| 6a542b14ae | openai_ws_forwarder_v2.go 在预热续接异常关闭后跳过裁剪策略。重发保留 include，原始请求不受角色重写影响。 |
| c355010c1b | 本地设置仍在 SettingsGeneralTab.vue，不存在 SettingsCustomMenuCard.vue。保留 CustomLandingPage.security.spec.ts 原定位，4 项用例通过。 |
| e573a161bb | openai_codex_prewarm_payload_test.go 对输入和消息结构执行受检查的类型断言。 |
| 4d2652f7fa | 本地 shared/httpclient/pool.go 没有 N 的 roundTripPinned 或空 tls.Config 构造，shared/urlvalidator/validator.go:114 通过实际上下文调用地址解析。此提交两处 lint 修改无直接落点，未移植 N 新增传输实现，未断言网络行为等价。 |
| a1d159e4bd | 本地无 SettingsSectionMinimap.vue 或浮动目录包裹层，未引入 N 的布局修复。 |

前端在 frontend 下执行 pnpm.cmd exec vitest run src/features/admin-settings/__tests__/SettingsPage.spec.ts src/features/admin-settings/__tests__/settingsGatewayResilienceModularization.spec.ts src/features/channels-user/__tests__/CustomLandingPage.security.spec.ts --maxWorkers=3，3 文件 93 项通过。定向 ESLint 和 make check-docs 通过。没有真实上游会话验收。

后端在 backend 下执行 `go test -p 2 -tags=unit ./internal/shared/codexsimulation ./internal/application/service ./internal/transport/http/handler/admin -run 'CodexSimulation|CodexPrewarm|PrewarmContinuation|OpenAIWSRetryPayload' -count=1`，service 0.256s、admin 0.041s 通过，codexsimulation 本轮无匹配用例。

后续 25bdd7a71b 已加入设置页浮动导航、快捷搜索、深链接、延迟加载及失败重试，保留邀请、插件和 OpenCode 配置。33 文件 242 项测试、类型检查、定向 ESLint 通过。未做浏览器验证。
