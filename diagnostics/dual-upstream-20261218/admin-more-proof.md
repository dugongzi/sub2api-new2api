# 管理权限、用量窗口与审核复验

2026-12-21。冻结 N 为 bf5be384a8。以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始字节核对 RESOLUTIONS.json，下列 22 项 SHA-256 完全匹配，表内展示前 12 位。前次权限复核见 [admin-policy-proof.md](admin-policy-proof.md)。

## 已验证的适配

| N 来源 | SHA-256 | 依据与差异 |
| --- | --- | --- |
| 3e190f7e05 | a28e97231dd9 | a5565e3eea 修正 TypeSafe 连接测试的模型和 test_start 事件。TestTypeSafeAccountTestAppliesAccountModelMapping、TestForwardSystemOneAppliesAccountModelMapping 分别验证测试、转发、嵌套 state 不变、运维字段与原请求模型计费。 |
| f67b6984ff | 6f0ca0dbd142 | 9bae879214 补齐批量有序主备分组与倍率上限。首项匹配 group_id，手动绑定时显式发送 routing_scheme_id=0，界面提示将替换旧方案。勾选并发上限可传 0，拒绝空值、负数和小数。未勾选项不提交，五请求分批、去重和部分失败重试均覆盖。4ec5728811 的其他功能不在本项内。 |
| 5620cd6bac | a939f8d417b0 | UseKeyDialog.spec.ts 与 UseKeyCatalogDialog.spec.ts 覆盖移除废弃的 Codex 顶层键，在提供工作区写入配置时使用布尔 network_access。 |
| a777683c54 | 82b0be57d0df | UseKeyCatalogDialog.spec.ts 验证 Claude Code 专用分组只展示该客户端入口。 |
| 9e16bf5657 | a07decd4754d | 简易模式默认关闭密钥金额窗口。TestSimpleModeKeyRateLimitConfig、Eligibility、OnlyCommandSkipsOtherBalances、OnlyNeverUsesLegacyFallback 和 SimpleModeKeyWindowOnly 验证仅 5h、1d、7d 窗口。四个 compose 文件、YAML 和 .env 示例均已接入。 |
| dedc71fb12 | 6b249727e6ca | TestRefreshOpenAIWSTurnBillingAPIKey 与 TestOpenAIWSTurnBillingAPIKeysKeepPreviousTurnUntilItIsRecorded 覆盖后续轮读取新限额及上轮结算快照。 |
| c3b8965d0f | fa41e07dfc4b | TestOpenAIWSFollowupUserSlotKeyWindow 验证用户并发槽位准入前后复查，第二次拒绝时释放已取得的槽位。 |
| 7d73f87004 | eebae6e6ccf3 | 本地迁移 288_user_restrict_public_groups.sql。覆盖公开与专属组、授权快照、旧快照拒绝、模型广场可见性、管理员 DTO、API 密钥认证和 UserAllowedGroupsDialog 两套测试。 |
| ff31dd874a | 61b39b773a07 | TestAdminService_AdminUpdateAPIKeyGroupID_RestrictedUserPublicGroupAutoGrants 及专属组、订阅组和普通用户对照通过。 |
| 22eb8ea724 | c85e5b7b80b0 | TestBuildSystemSettingsUpdatesGolden 对可信用户键单独检查存在、默认空值和分类。本地总数 265，与 N 当时 249 的配置集合不同。 |
| f82620f3d9 | fe8ceaea8bcc | docs/REQUEST_LIFECYCLES.md 补齐可信用户仅记录语义，4bf9b69456 的关键字、哈希、审核及网络安全策略测试见 unit-proof-163.log。 |
| a4b72bef09 | 5f23e7f45b31 | 按冻结 N 的 application/admin/admin_user.go 复核，管理员创建普通用户只在开启设置时写入默认平台额度。TestAdminService_CreateUser 覆盖默认关闭、开启、管理员跳过和写入失败不回滚创建。 |
| 89f95dafe7 | f4cf7e3af52c | 审核默认 OpenAI，TypeSafe 仅审核文本，记录跳过图片，纯图片不调用文本接口。模拟服务器测试、未配置与密钥健康隔离、错误处理、未知引擎拒绝均通过。 |
| d072974059 | 2b0e51296d9a | 保留旧 OpenAI 扁平设置，两个引擎独立配置、测试与切换，非法配置键拒绝。验证引擎元数据写入、查询、迁移和管理端表单。 |
| 1b4d4e2d5f | e6fdea5e4e0b | 本地由 idempotency.go 在执行后创建独立 5 秒持久化上下文。TestIdempotencyCoordinator_ReplaysPartialResultAfterExecutionDeadline 使执行真正到期后返回部分结果，再次请求直接重放。N 在管理 handler 外层预留 30 秒，本地保留统一协调器的 5 秒。 |
| 724b5a6e99 | 2519a27ad7fc | UsersPage.spec.ts 在属性定义到达时间为 20ms、80ms 时分别断言用量、属性、平台额度都加载，并验证新增可见列不重复其他查询。 |
| 9c6e636935 | 677893146fe1 | dynamicLocaleMapping.spec.ts 已把调度档位动态键归属到 UsersTable.vue，3 项测试通过。 |

## 未按整体闭合的管理密钥能力

本地 /api/v1/admin/settings/admin-api-keys 使用 policy、allowed_ips 与逐项权限，传统 /api/v1/admin/settings/admin-api-key-legacy 使用 scopes。以下差异来自行为及请求语义，不能只按两个路由的名称做判断。此次未改动授权范围。

| N 来源 | SHA-256 | 已有行为与未满足范围 |
| --- | --- | --- |
| 099ea2f538 | fe8edba6fcda | 新增 TestScopedAdminKeyFullAccessPreservesResourcePolicyAndIPRules，确认自定义密钥启用全权需确认、重命名不重复确认、来源限制不变、取消全权后恢复规则。同一传统 scopes 密钥并无 N 的原位升级能力，N 要求的全套敏感路由拒绝矩阵也未逐项验收。 |
| 56b0096369 | 28fbb659fb16 | 自定义密钥有独立存储、规范化和 IP 约束。传统 scopes 记录没有原位追加 resource_policy 和 allowed_ips 的更新行为。 |
| 5a42788b5e | da928ea58d37 | 本地明确权限目录、同一规则匹配、组调整、作用域查询、批量请求预检均有专项。N 受限账号的 bulk-update 允许 filters 定位并调整 priority，本地 custom_admin_key_accounts.go 要求给出 1 至 100 个 account_ids，拒绝 filters。权限目录也没有 N 受限 batch-delete 能力。 |
| 06f878f5e6 | f8a7a49b4871 | 本地设置面板有规则、IP、确认和本地化测试；docs/ADMIN_API.md 区分两类管理密钥。未执行上游 TestAdminResourceScopeFiltersListsAndTotals 对跨组共享账号、未分组及多平台列表总数的全部数据库断言。 |
| e30744bc80 | 5f0933903ca6 | 本地已验证 CIDR 规范化、调用者输入不变、全权启停、更新拒绝和密钥生命周期。N 的 scopes 无资源策略时保持原有范围，可在同一密钥追加、清除策略并恢复原范围。本地自定义密钥空授权默认拒绝，不能将清空规则等同 N 的解除资源限制。 |

## 验收记录

Go 1.27.5，单容器依次运行，5 GiB 上限、GOMAXPROCS=2、GOMEMLIMIT=3500MiB。第一组使用 866c04da25 的 backend 归档叠加 a5565e3eea 的三个文件。第二组使用 f322db3ac1 叠加 content_moderation_engines_test.go、custom_admin_keys_test.go、idempotency_test.go、user_scheduling_tier_test.go。两组在 backend 中执行，退出码均为 0，gofmt -l 对所改文件无输出。

~~~sh
go test -p 1 -tags=unit ./internal/application/service ./internal/platform/config ./internal/transport/http/handler ./internal/transport/http/handler/admin ./internal/transport/http/server/middleware ./internal/transport/http/server/routes ./internal/infrastructure/repository ./internal/shared/adminaccess ./migrations -run 'TypeSafe|SystemOne|AdminUpdateAPIKeyGroupID|SimpleModeKey|SimpleMode.*Window|PublicGroup|Restrict.*Group|WSTurnBilling|WSFollowupUserSlot|BuildSystemSettingsUpdatesGolden|CyberPolicyUserAllowlist|ScopedAdmin|FullAccess|ContentModerationEngine|AdminService_CreateUser|IdempotencyCoordinator|SubscriptionBulkAction' -count=1 -v
go test -p 1 -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/transport/http/handler/dto ./internal/shared/typesafe -run 'ContentModerationEngine|IdempotencyCoordinator_ReplaysPartialResult|ScopedAdminKeyFullAccess|TestUserCanBindGroup|PlazaVisibility|FilterSnapshotByVisibleGroups|RestrictPublicGroups|EvaluateContract' -count=1 -v
~~~

admin-more-go.log 共 175 个顶层 PASS。service 3.001s、config 0.023s、handler 0.122s、admin 0.130s、middleware 0.057s、routes 0.148s、repository 0.138s、adminaccess 0.018s、migrations 0.019s。admin-more-go2.log 共 10 个顶层 PASS，service 0.558s、handler 0.138s、dto 0.048s、shared/typesafe 0.034s。

在 frontend 运行以下命令。

~~~powershell
.\node_modules\.bin\vitest.cmd run src/features/keys src/features/admin-users src/features/admin-risk-control src/features/admin-settings/__tests__/SettingsAdminAccessKeysPanel.spec.ts src/features/admin-settings/__tests__/adminAccessKeysPermissions.spec.ts src/features/admin-settings/__tests__/adminAccessKeysLocaleSwitch.spec.ts src/features/admin-settings/__tests__/adminAccessKeysDatasource.spec.ts src/features/admin-groups/__tests__/groupsReasoningEffort.spec.ts src/features/admin-settings/__tests__/settingsSaveModules.spec.ts --maxWorkers=2
.\node_modules\.bin\vitest.cmd run src/features/keys --maxWorkers=2
.\node_modules\.bin\eslint.cmd src/features/keys/__tests__/BulkEditKeysDialog.spec.ts src/features/keys/__tests__/keysDatasource.spec.ts src/features/keys/domain/entities/apiKeyBulkChanges.ts src/features/keys/presentation/widgets/BulkEditKeysDialog.vue src/core/i18n/locales/en/dashboard.ts src/core/i18n/locales/zh/dashboard.ts
node --max-old-space-size=7168 node_modules/vue-tsc/bin/vue-tsc.js --noEmit
.\node_modules\.bin\vitest.cmd run src/__tests__/dynamicLocaleMapping.spec.ts --maxWorkers=1
~~~

- admin-more-ui.log 为批量编辑补丁前 51 文件 346 项通过。新组件引入的依赖使初次 admin-more-keys.log 缺少 createI18n 导出。修正组件测试替身后 admin-more-rerun-keys.log 为 18 文件 150 项通过，20.22s。ESLint、类型检查均无诊断。admin-more-locale.log 为 3 项通过。各组有重叠，不相加计数。
- 本次使用测试替身，未操作真实账号、密钥、上游服务或生产数据库。未重跑全仓或 PostgreSQL 管理密钥综合验证。涉及 4ec5728811 的批量并发上限仅为该提交的子项。
