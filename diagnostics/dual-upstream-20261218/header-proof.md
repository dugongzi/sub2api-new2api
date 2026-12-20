# 账号请求头变量验收

冻结源 `bf5be384a8:backend/internal/application/accounts/account_header_override_vars_test.go`。核对起点 `25f0694cc4`。本地 `backend/internal/application/service/account_header_override_vars_test.go` 已有大部分断言。本批新增真实请求路由状态切组和五平台变量资格测试，生产逻辑无需修改。

## 可闭合的 N 来源

| 来源 SHA | 本地依据 |
| --- | --- |
| `06d3b014fa83c6ca2a9b92f69ca2184b6eae4127` | `cc1c632bfa` 及 `a9f33f6413`。四项身份变量、模板校验、账号类型、无身份删除、握手隔离、前端配置。主认证和 Google 认证由 api_key_auth.go、api_key_auth_google.go 传入身份。OpenAI WS 构造握手时使用连接作用域。 |
| `a47e63b3c8a37874d14f15c85233e1987118b596` | `a9f33f6413` 在读锁下优先读取已选分组，缺失时回到认证分组。新增真实切组断言。 |
| `3d694092fe7eea0309022b0b0e119fe49528d0c2` | `a9f33f6413` 的 HeaderOverrideValueWithContext 与出站覆写解析一致。静态核对 gateway_anthropic_passthrough.go、gateway_count_tokens.go 两处、gateway_upstream_request.go 和 openai_gateway_messages_anthropic_native.go 五个净化调用点。 |

`23ef41e467` 仅确认请求头范围的 Command Code、Cline 支持，不能据此闭合跨域提交。未将 N 的 `27f8f07cee` 目录拆分视为本批功能。

## 八个冻结用例映射

| N 用例 | 本地证据（测试名均省略 Test） |
| --- | --- |
| ApplyHeaderOverridesWithContextExpandsVariables | ApplyHeaderOverridesExpandsVariables、HeaderOverrideRequestIDIsClientControlledAndSanitized、新增 HeaderOverrideGroupIDFollowsGroupFallback，含 req;u=99 清洗与四变量联用 |
| ApplyHeaderOverridesVariableHeadersDroppedWithoutIdentity | ApplyHeaderOverridesOmitsUnresolvedVariables、HeaderOverrideSharedFetchCarriesNoIdentity |
| ApplyHeaderOverridesVariablesOnlyForAPIKeyAccounts | ApplyHeaderOverridesNeverExpandsForOAuth、AdminUpdateAccountRejectsVariablesOnNonAPIKeyAccounts、新增 HeaderOverrideProviderVariableEligibility 覆盖 Command Code、Cline、Ollama Cloud、TypeSafe、Multimodal |
| ApplyHeaderOverridesUnresolvedVariableDropsHeader | ApplyHeaderOverridesOmitsUnresolvedVariables 的无分组、握手及旧错误模板子例 |
| HeaderOverrideTemplateValidation | NormalizeHeaderOverrideCredentialsValidatesVariables、ValidateHeaderOverrideVariableUsage |
| HeaderOverrideValueIgnoresVariableTemplates | HeaderOverrideValueIgnoresVariableEntries、HeaderOverrideBetaMatchesRoutedWireValue |
| HeaderOverrideReportedIdentitySeparatesUsers | OpenAIWSHandshakeCompatibilitySeparatesReportedIdentity，另有 HeaderOverrideReportedHeadersRedactLiterals |
| HeaderOverrideGroupIDFollowsGroupFallback | 新增 HeaderOverrideGroupIDFollowsGroupFallback，调用 WithAPIKeyGroupRouting 与 markAPIKeyGroupRoutingSelected，在同一组请求头上从 3 切到 9，再验证连接级省略 request_id 所在的整行 |

## 验证

仓库根目录 PowerShell 执行：

```powershell
docker run --rm -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'cp -a /repo/backend /tmp/backend && cd /tmp/backend && gofmt -l internal/application/service/account_header_override_vars_test.go && go test -p 1 -tags=unit ./internal/application/service -run ''HeaderOverride|ReportedIdentity|ReportedHeaders|AnthropicUpstreamBuildersReportIdentity|AdminUpdateAccountRejectsVariables'' -count=1 -v'
```

gofmt -l 无输出。25 个顶层测试通过，未见跳过，退出 0。关键输出如下。

```text
--- PASS: TestHeaderOverrideBetaMatchesRoutedWireValue (0.00s)
--- PASS: TestHeaderOverrideGroupIDFollowsGroupFallback (0.00s)
--- PASS: TestHeaderOverrideProviderVariableEligibility (0.00s)
PASS
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.239s
```

前端 pnpm exec 触发依赖安装检查并报 ERR_PNPM_ABORTED_REMOVE_MODULES_DIR_NO_TTY，改在 frontend 下直接执行已安装的 Vitest，未重装依赖。

```powershell
.\node_modules\.bin\vitest.cmd run src/features/admin-accounts/__tests__/HeaderOverrideEditor.spec.ts src/features/admin-accounts/__tests__/credentialsBuilder.spec.ts src/features/admin-accounts/__tests__/EditAccountModal.grokUpstream.spec.ts --maxWorkers=3
```

输出 `Test Files 3 passed (3)`、`Tests 97 passed (97)`，退出 0。套件包括编辑器、凭据构建及 Grok 编辑的相邻用例。`git diff --check -- backend/internal/application/service/account_header_override_vars_test.go` 退出 0。本批未连接真实上游，没有验证生产环境网关转发。
