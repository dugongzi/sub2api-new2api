# 管理密钥资源策略专项复核

冻结 N `bf5be384a8fe050be86a554b4c9f37468a96f8cc`，本地起点 `7d36901a61`。以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 的原始字节复算 SHA-256，以下六条均与 RESOLUTIONS.json 一致。已有本地实现见 `062b6078e7`、`a379a3d40f`。

## 可独立闭合范围

- `8855c9d9ae36ae598209199829e1a689a2606d98` 的纯资源策略能力可按本地适配闭合。六个测试对应关系见下表。保留逐项 permission 以及显式账号类型限制，不自动将空账号类型视为所有账号。无受限主体时由 RestrictedFromContext 返回 nil，空 Policy 对资源默认拒绝。FullAccess 需另行确认，仍受密钥管理路由、启用状态和来源限制。
- `73e596219a26f3494fb886c8519463073b5090c2` 可按本地等价实现关闭差异审查。此提交仅删除未使用的 adminScopeDenied 枚举名，本地没有该枚举。受限密钥的 RouteAllowed 在没有匹配路由时返回 false，显式全权密钥另有原有边界。
- `5a42788b5e343d8109148c265267d91bae366b0f` 仅覆盖自定义管理密钥的创建与分组变更检查、认证拒绝和部分路由。本地以权限目录、专用处理器和仓储过滤工作，未复验 N 的全部批量和列表路由。不可整项闭合。
- `56b0096369e16484393a39b2d83e80877995318b`、`06f878f5e64b5b1a74b5ef4f6d3531ca9f1df3e4`、`e30744bc80af0997503380e83475c5faf454a30a` 不能据本次专项认定全量完成。自定义密钥使用 policy 与 allowed_ips，传统 scopes 密钥没有迁移为 N 的 resource_policy 契约，也未执行 N 的全量仓储集成。修正了 docs/ADMIN_API.md 对两个端点的混用。

## 六项冻结测试与实际边界

| N 测试 | 本地验证依据 |
| --- | --- |
| TestPolicyRulesAreNotCombinedAcrossRules | TestScopedAdminPolicyAccountRulesNeverCrossProduct，身份、动作、账号类型、平台和分组不能跨规则组合。 |
| TestPolicyUngroupedAndAllGroups | TestScopedAdminPolicyExplicitAllAndUngrouped，额外拒绝只带 0 或负数分组的账号，全部分组不包含未分组。 |
| TestPolicyPlacementRequiresEveryTargetGroupInOneRule | TestScopedAdminPolicySingleRulePlacementAndContext、TestScopedAdminKeyRegroupRequiresSingleRuleAndPreservesHiddenLinks。调整分组同样要求一条匹配源账号的规则覆盖全部请求目标，保留不可操作的已有分组，移除最后一个分组须允许未分组。 |
| TestEmptyPolicyMatchesNothingAndNilMatchesEverything | TestScopedAdminPolicyDefaultDeny、TestScopedAdminPrincipalContext、TestAdminFullAccessRouteBoundary。未配置主体与空权限密钥严格区分。 |
| TestPolicyNormalizeRejectsInvalidRules | TestScopedAdminPolicyNormalizeAndClone，验证原始数量上限、正数 ID、通配符、空选择、去重、排序、深拷贝及调用者输入隔离。纯策略拒绝空规则。旧编辑器的完全空白占位行在服务输入和前端保存时被移除，不添加权限或默认范围。部分填写但未选范围的规则被拒绝，需补全或删除后重新保存。 |
| TestAllowedIPs | TestScopedAdminPolicyIPBoundary、TestScopedAdminKeyMappedCIDRAuthentication、TestScopedAdminKeyLegacyBlankRuleAndRejectedUpdates。存量 IPv4 映射前缀可直接认证，保存时规范化，越界来源与错误更新拒绝。只含空白的非空列表、IPv4 映射前缀短于 96 位的新输入拒绝。空数组表示不限来源。 |

本地管理入口为 `/api/v1/admin/settings/admin-api-keys`，传统 scopes 入口为 `/api/v1/admin/settings/admin-api-key-legacy`。不迁移既有数据库记录。存量兼容性在测试仓储中验证，没有读写生产密钥。

## 文件

- backend/internal/shared/adminaccess/policy.go、policy_test.go
- backend/internal/application/service/custom_admin_keys.go、custom_admin_keys_test.go、custom_admin_key_accounts.go
- frontend/src/features/admin-settings/presentation/widgets/settings-tabs/SettingsAdminAccessKeysPanel.vue
- frontend/src/features/admin-settings/__tests__/SettingsAdminAccessKeysPanel.spec.ts、adminAccessKeysPermissions.spec.ts
- docs/ADMIN_API.md 和本记录

## 验证

仓库根目录执行：

```powershell
docker run --rm -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'cp -a /repo/backend /tmp/backend && cd /tmp/backend && gofmt -l internal/shared/adminaccess/policy*.go internal/application/service/custom_admin_keys*.go internal/application/service/custom_admin_key_accounts.go && go test -p 2 -tags=unit ./internal/shared/adminaccess ./internal/application/service ./internal/transport/http/handler/admin ./internal/transport/http/server/middleware ./internal/transport/http/server/routes -run ''ScopedAdmin|AdminFullAccess|ScopedPermission|StatisticsAndOpenAI|ScopedCodex|AdminAPIKey|AdminKeyResource'' -count=1 -v'
```

gofmt -l 无输出。Go 91 个顶层 Test 通过，无跳过，退出 0。

```text
ok github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess 0.009s
--- PASS: TestScopedAdminKeyLegacyBlankRuleAndRejectedUpdates (0.00s)
--- PASS: TestScopedAdminKeyRegroupRequiresSingleRuleAndPreservesHiddenLinks (0.00s)
ok github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.202s
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin 0.049s
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware 0.030s
ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/routes 0.075s
```

在 frontend 执行：

```powershell
.\node_modules\.bin\vitest.cmd run src/features/admin-settings/__tests__/SettingsAdminAccessKeysPanel.spec.ts src/features/admin-settings/__tests__/adminAccessKeysPermissions.spec.ts src/features/admin-settings/__tests__/adminAccessKeysLocaleSwitch.spec.ts src/features/admin-settings/__tests__/adminAccessKeysDatasource.spec.ts --maxWorkers=3
.\node_modules\.bin\eslint.cmd src/features/admin-settings/presentation/widgets/settings-tabs/SettingsAdminAccessKeysPanel.vue src/features/admin-settings/__tests__/SettingsAdminAccessKeysPanel.spec.ts src/features/admin-settings/__tests__/adminAccessKeysPermissions.spec.ts
.\node_modules\.bin\vue-tsc.cmd --noEmit
```

```text
Test Files  4 passed (4)
     Tests  27 passed (27)
  Duration  2.10s
```

三条前端命令全部退出 0。定向 git diff --check 退出 0，ADMIN_API.md 有换行转换提示。Docker golang:1.27.5 中 make check-docs 输出 Documentation checks passed.
