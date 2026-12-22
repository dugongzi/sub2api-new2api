# 管理密钥资源范围复核

N 冻结点为 bf5be384a8。对五条来源执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，完整差异的 SHA-256 均与 RESOLUTIONS.json 一致。表中列前 12 位。

## 适配边界

本地使用两条独立管理路径，见 [Admin API](../../docs/ADMIN_API.md)。传统 scopes 密钥沿用 `admin-api-key-legacy`。自定义密钥由 `admin-api-keys` 管理，在 scoped_admin_api_keys 表存储 policy 和 allowed_ips。此轮只增加回归，不修改授权逻辑、数据模型和 API。传统密钥与自定义密钥没有隐式转换，不能通过清空自定义规则扩大已有授权。

| N | SHA-256 | 复核结果 |
| --- | --- | --- |
| 099ea2f538 | fe8edba6fcda | 自定义密钥的创建或升为全权要显式确认，保留现有规则和 IP。middleware/admin_auth.go 仍校验创建者状态、拒绝机器密钥管理密钥。admin-more-go2.log 的 TestScopedAdminKeyFullAccessPreservesResourcePolicyAndIPRules 通过。传统 scopes 密钥不支持就地切换全权，未按 N 的全套敏感路由矩阵验收。 |
| 56b0096369 | 28fbb659fb16 | application/service/custom_admin_keys.go 规范化并校验 IP，infrastructure/repository/custom_admin_keys.go 读写独立策略与 IP 字段，更新同时检查版本和撤销状态。保留分表，未给传统 scopes 的更新接口增加资源字段。 |
| 5a42788b5e | da928ea58d37 | 自定义账号列表调用 ScopedAdminList，受限分组使用 ScopedAdminListGroupModels。账号类型、平台、分组在单条规则内匹配，应用层和 HTTP 层还检查单个动作和可见分组。受限批量写入仅收 1 至 100 个明确 ID，拒绝 filters 并逐项鉴权，不授予来源的受限批量删除。 |
| 06f878f5e6 | f8a7a49b4871 | 本地文档与设置面板区分两类密钥。front-317.log 中 adminAccessKeysPermissions 16 项、adminAccessKeysLocaleSwitch 4 项、SettingsAdminAccessKeysPanel 6 项、adminAccessKeysI18n 和 adminAccessKeysDatasource 各 1 项通过。补充下列数据库测试。来源允许空策略沿用已有 scopes，本地自定义密钥没有授权则拒绝。 |
| e30744bc80 | 5f0933903ca6 | unit-proof-163.log 中 TestScopedAdminKeyLifecycle、TestScopedAdminKeyMappedCIDRAuthentication、TestScopedAdminKeyConcurrentRotationRejectsStaleAuthentication、TestScopedAdminPolicyDefaultDeny、TestScopedAdminPolicyAccountRulesNeverCrossProduct 和 TestScopedAdminPolicyExplicitAllAndUngrouped 均通过。不提供在同一传统密钥上追加和移除资源策略的生命周期。 |

## 数据库回归

`backend/internal/infrastructure/repository/admin_resource_scope_integration_test.go` 以 testEntTx 建立回滚事务，以唯一名称前缀排除其他测试数据。TestAdminResourceScopeFiltersListsAndTotals 使用三个分组、六个账号模拟 OpenAI OAuth、API Key、Gemini OAuth、未分组和跨组共享。

- 账号每页一行，逐页断言总数、顺序和末页。共享账号只出现一次，以未获授权的另一个分组筛选时列表和总数均为空。读取账号不自动获得身份信息，规则之间不可拼接账号类型和平台。全部分组与未分组必须分别授权。
- 分组查询比较分页和全量两种结果。分组与平台取交集，未分组和仅账号读取规则均不授予分组列表。两个受限入口缺少 principal 时均应返回错误。传统管理路径使用自己的入口，未给受限入口增加无身份回退。
- 该测试验证仓库查询及本地规则判断，不代替中间件和 HTTP 鉴权测试。历史日志只用来说明既有测试，新增专项在 backend 的隔离环境运行后核对输出。

```sh
go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository -run 'TestAdminResourceScopeFiltersListsAndTotals|TestScopedAdminListGroupModels|TestScopedAdminCapacityGroupIDs|TestScopedAdminCodexCandidates'
```

0a26774f6c 的 integration-full-343.log 有 7 项通过，repository 5.247s。TestAdminResourceScopeFiltersListsAndTotals 0.10s，TestPrefixHookMSetOnlyPrefixesKeys 通过。保持本地独立密钥策略，未放宽受限写入。
