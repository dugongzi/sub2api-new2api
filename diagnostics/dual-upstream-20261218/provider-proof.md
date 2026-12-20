# 账号测试与模型发现复验

冻结 W `bbdd6de938`，本地基线 `62aaaddbb2`。下列三个来源可闭合，已有实现均定位到 `641d800587aa6b3633e359adecdec2f3c7b5bd58`，Cline 地址判断另需包含本轮未提交修复。文件均位于 backend/internal/application/service。

## d408be9436b43d524f39c877574e6f1d8ccc62ee

account_test_service.go:313–374、572、586。冻结 W 已把标准探测限定在官方 Anthropic API Key。请求使用最小消息、128 token 上限及流式响应，不注入 Claude Code 系统提示、元数据和缓存字段。OAuth 保留 Claude Code 身份，自定义中转保留兼容头，最后应用管理员覆盖。本地测试按 claude.DefaultHeaders 变量形式适配。

account_test_service_anthropic_standard_test.go

- PASS `TestClaudeAccountTestAPIKeyUsesStandardAPI`
- PASS `TestClaudeAccountTestOAuthPreservesClaudeCode`
- PASS `TestClaudeAccountTestAPIKeyPreservesHeaderOverrides`

## e1638c0b19a08f70095fa4deb4b620b61314224a

account_test_service.go:901–932。官方 OpenAI API Key 的 Responses 探测删除 instructions 且不注入 Codex 探测头；自定义兼容主机仍使用 Codex 请求头。两个原始测试函数与冻结 W 一致。

account_test_service_openai_test.go

- PASS `TestAccountTestService_OfficialOpenAIAPIKeyResponsesUsesStandardRequest`
- PASS `TestAccountTestService_CustomOpenAIAPIKeyResponsesUsesCodexProbeHeaders`

## 6becd15b920307789d0f14b5af3247577f1f902d

upstream_models.go:232、upstream_models_cline.go:16–79。模型分页完成后为官方 Cline 追加 clinePass 和 free，继承原请求上下文、认证与代理配置，去重并保留读预算。推荐端失败或条目不合法时保留主列表。本批补齐冻结 W 对官方 HTTPS 地址的判定，统一使用 internal/modules/cline.IsOfficialHost 和 cline.APIBase。新增 TestClineRecommendedModelsRequireOfficialHTTPS 覆盖 HTTP、带尾点及伪后缀地址，三者均不发送补充请求。

upstream_models_test.go

- PASS `TestFetchUpstreamSupportedModelsAddsClineRecommendedModels`
- PASS `TestFetchUpstreamSupportedModelsIgnoresClineRecommendedFailures`
- PASS `TestFetchUpstreamSupportedModelsSkipsClineRecommendedOutsideOfficialCline`


## 证据

独立 Docker Go 1.27.5 快照。provider-proof-1.log 在基线通过三个提交原始 8 个新增测试，service 0.281s。provider-proof-2.log 先补边界测试，HTTP 和尾点地址发生了不应有的调用。随后只覆盖 upstream_models_cline.go、upstream_models_test.go，执行下列命令。

```sh
go test -tags=unit ./internal/application/service -run "ClaudeAccountTest|OfficialAnthropicAPIBaseURL|AccountTestService_ClaudeConnectionTest|AccountTestService_OfficialOpenAI|AccountTestService_CustomOpenAI|FetchUpstreamSupportedModels|ClineRecommended|OpenAIAccountTest|AccountTestService_TestAccountConnection_OpenAI" -v -count=1
```

provider-proof-3.log 退出 0，service 0.316s，33 个顶层测试通过，包括原始 8 项及本轮边界测试。Docker make check-docs 输出 Documentation checks passed.，两文件 git diff --check 通过。仅使用模拟上游，未访问真实平台。
