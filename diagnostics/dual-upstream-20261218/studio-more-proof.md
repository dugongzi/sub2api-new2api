# 媒体工坊与托管密钥复核

N 冻结于 bf5be384a8。逐条计算 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 的 SHA-256，以下八条与 RESOLUTIONS.json 相同。复核本地至 82f44759cc，叠加本次分组页与文档改动。

| N 来源 | 摘要前 12 位 | 适配与验证 |
| --- | --- | --- |
| 04e2c6e84a | 67d37c68262c | 画布、输入、消息、预览与控制器分离。mediaStudioChatAndCookie 6 项覆盖会话响应不暴露密钥、流式视觉对话、模式切换和 Markdown 清洗。Controller 21 项覆盖生图、视频和重试。KeysPage 30 项包含托管密钥聚合。后端另验 HttpOnly Cookie、专用请求标记、DTO 脱敏与托管标识。 |
| d991496e8e | cc6e64f7e438 | 本地 GetAvailableGroups 使用用户可用分组，跳过停用分组，按模型能力拆分 image、video、audio、chat。TestMediaStudioAutoExposesUserAvailableGroupsAndClassifiesModalities 验证普通、独占、订阅、禁用和组合分组，TestMediaStudioRespectsAllowlistModelsListAndCustomCapabilities 验证白名单和自定义能力。移除失效的手动配置、旧标签及额外读取，排序保持可用，简易模式仍隐藏排序。 |
| 850f26f0c1 | 483d14c79551 | 对话文件解析、Office 文字提取、请求组装、历史会话和文档卡片沿用冻结末态。mediaStudioChatDocuments 30 项覆盖格式、体积、错误、草稿、恢复、历史预算和附件混排。补齐文档限制、上传能力与历史重发说明。 |
| 2e86e58be4 | d587638059a0 | 消息渲染保留 DOMPurify 和翻译文案转义。dynamicHtmlSecurity 4 项、dynamicLocaleMapping 3 项通过。中英文账号翻译沿用本地已拆分的 setup 和现有 CRS 文案。Go 两个格式目标从 8d57c1dcf6 起无改动。 |
| 5fd817439a | 2b1f46450dab | API Key 未删除数量和每小时创建数默认均为 0，配置支持环境变量。用户级事务锁串行化限额检查与创建，Redis 固定窗口失败时保留数据库上限。 |
| 82561e304e | 4c58904b28b6 | dev、local、standalone、常规四份 Compose 文件逐一断言两个 API_KEY_CREATE 环境变量透传，共 8 项。未启动部署。 |
| f54bd06faa | 92981824a7f4 | 持久化时托管密钥免计数量和小时额度。仓储使用 NameEqualFold 排除保留的工坊名称。APIKeyRepoSuite.TestCreateWithinUserLimit 验证已建托管密钥不会占用用户额度。 |
| 1fe49a72f0 | 9fe578c6bc23 | TestPersistNewAPIKeyChecksActiveLimitBeforeHourlyQuota 验证达到数量上限时不消耗小时额度。事务路径和本地回退路径均先检查数量。 |

## 本地兼容边界

旧管理 API 的 GetGroupRoutes 和 SaveGroupRoutes 保留历史设置读写。源码交叉检查确认该设置没有用户侧路由消费者。新建工坊会话依旧在服务端校验授权。另一路 `getMediaStudioModels` 供渠道监控按分组读取模型，继续保留，ChannelMonitorPage.grok 7 项通过。未照搬 N 删除旧服务端端点的做法。

## 验收

Windows 宿主使用 frontend 下既有 node_modules。下列命令在 frontend 执行。Vitest 输出 localStorage 环境警告，退出 0。没有连接真实模型或通过浏览器实发附件。

```sh
./node_modules/.bin/vitest run --maxWorkers=2 src/features/admin-groups src/features/media-studio src/features/keys src/features/admin-channel-monitor/__tests__/ChannelMonitorPage.grok.spec.ts src/__tests__/dynamicHtmlSecurity.spec.ts src/__tests__/dynamicLocaleMapping.spec.ts
./node_modules/.bin/eslint src/features/admin-groups/presentation/pages/GroupsPage.vue src/features/admin-groups/__tests__/GroupsPage.*.spec.ts src/core/i18n/locales/en/admin/overview.ts src/core/i18n/locales/zh/admin/overview.ts
./node_modules/.bin/vue-tsc --noEmit
```

- studio-next-2.log 为 71 files、488 passed，76.80s。studio-lint.log、studio-type.log 均无错误输出，退出 0。
- 本次未改 Go。7390b662fd 的 unit-proof-163.log 来自 backend 目录 `go test -tags=unit -p 2 -count=1 -v ./...`，具体 PASS 包括 TestMediaStudioCookieIsHttpOnlyAndClearedAtSamePath、TestMediaStudioCookieAuthRequiresMarkerAndManagedKey、TestAPIKeyFromServiceRedactsManagedMediaStudioKey、TestAggregateManagedMediaStudioKeys、TestPersistNewAPIKeyActiveLimit、TestCheckAPIKeyCreateRate、TestAPIKeyCreateCountScriptKeepsFixedWindow、TestLoadAPIKeyCreateLimitsFromEnvironment 及表中服务端单测。自该版本起，media_studio、api_key_service、工坊 handler、Cookie 和 API Key 认证对应文件无变更。
- 899a8c205c 的 integration-full-257.log 来自隔离 PostgreSQL、Redis 的 `go test -tags=integration ./...`，repository 包 58.941s 通过，含 TestCreateWithinUserLimitConcurrent、APIKeyRepoSuite.TestCreateWithinUserLimit 及 ApiKeyCacheSuite 固定窗口用例。该日志只记录包级结果，逐例覆盖依据是对应测试源码。此后 api_key_repo 和 api_key_cache 及对应集成用例无变更。
