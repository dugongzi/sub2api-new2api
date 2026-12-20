# W 五个提交的模型与视频回归

本地基线 8df93a7875，冻结 W bbdd6de938。逐个运行 `git diff <sha>^ <sha> -- "backend/**/*_test.go"`，筛选新增的 `+func Test` 声明，按名称与基线 `git grep` 对照。五个提交共新增 7 个名称，基线已有 2 个。本轮补 5 个，另加强 1 个已有用例。文件相对 backend/internal，S 为 application/service，H 为 transport/http/handler，R 为 infrastructure/repository。

| W | 测试名 | 基线 | 本地文件 | 验证范围 |
|---|---|---|---|---|
| d1c127da | TestBuildCodexModelsManifestForGroupUsesAnthropicClaudeImageCapabilities | 缺失 | S/openai_codex_model_metadata_test.go:882 | 补 15 例，覆盖原生 Claude、映射别名、Bedrock、第三方、显式声明与同步元数据优先级、音频过滤、混池退回文本。原先 3938fcb491 所在能力判断不处理 Anthropic；复跑覆盖主代理的 openai_codex_models_catalog.go 修复。 |
| cb6bbc2d | TestGeminiNativeModelsMixedMappingsUseUnrestrictedSource | 缺失 | H/gemini_declared_models_test.go:83 | 补仅映射账号时零次上游调用，混池时只查未限制账号且不引入受限账号隐藏的 high 档。对应 641d800587。 |
| c4b72d45 | TestResponsesCacheableCodexDefaults | 缺失 | S/openai_oauth_passthrough_test.go:3043 | 以 449d86d2 后的冻结版为准，包含首条、字符串、用户前缀、显式 instructions、配置更新、中途 system、旧型号和 JSON object。按本地 df0b27156f 对缓存键做账号命名空间隔离后断言，不直接要求 stable 原文。原先 legacy_system 会重复保留提升过的 developer，复跑覆盖主代理的 openai_gateway_forward.go 修复。 |
| 449d86d2 | TestApplyCodexOAuthTransform_GPT62And63RewritesSystemToDeveloperInPlace | 已有 | S/openai_codex_transform_test.go:1944 | 已有 76355b67be，同名函数与冻结 W 内容相同。 |
| 449d86d2 | TestForwardAsChatCompletions_OAuthGPT62And63RewritesSystemToDeveloperInInput | 缺失 | S/openai_gateway_chat_completions_test.go:1129 | 补 5 例转发层请求体断言，检查 developer 位置、空 instructions、system 指令仅出现一次，含 Chat、Responses 形状和 JSON object。 |
| 9e72149c | TestSchedulerMetadataAccountKeepsOpenAIVideoReadBridgeProjection | 缺失 | R/scheduler_video_projection_unit_test.go:22 | 补序列化投影启用、禁用和资格。按本地 f2928be852，视频资格依赖 video_read_principal_present，不在 Credentials 复制 chatgpt_account_id，原始 access/refresh token 均不进入快照。W 要求直接保留账号 ID，本地不同。调度虚拟客户端命名空间仍可能带账号标识，非匿名快照。 |
| 9e72149c | TestCodexVideoReadBridgeExplicitNilAndAdminCacheInvalidation | 已有 | S/codex_video_read_limits_test.go:435 | 原有 f2928be852 的同名用例仅直调缓存失效，改走本地 adminServiceImpl.invalidateVideoAfterCommit 和 runtimeBlocker。验证显式 nil 不回退旧嵌套值、普通管理员无外层事务时立即失效。未连接数据库验证事务回滚。 |

## 复跑

独立 Docker Go 1.27.5 归档 8df93a7875 的 backend，覆盖本轮六个测试文件和由主代理修改的两个生产文件。测试使用模拟上游与调度投影，未连接真实上游、Redis 或 PostgreSQL。未提交。

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/infrastructure/repository -run 'CodexModel|CodexOAuthTransform|GatewayCodexModels|GeminiNativeDeclared|SelectAccountForAIStudio|ForwardAsChatCompletions_OAuth|AnthropicClaudeImageCapabilities|GeminiNativeModelsMixedMappingsUseUnrestrictedSource|ResponsesCacheableCodexDefaults|GPT62And63RewritesSystemToDeveloper|SchedulerMetadataAccountKeepsOpenAIVideoReadBridgeProjection|CodexVideoReadBridgeExplicitNilAndAdminCacheInvalidation|VideoReadSchedulerMetadataDoesNotCopyPrincipal' -v -count=1
```

首轮 w-model-1.log 暴露 Anthropic 未声明图片能力、命名空间和投影差异。w-model-2.log 确认视频与 Gemini 通过，Claude 和 legacy_system 失败。w-model-3.log 已通过 Claude，仍有 legacy_system 重复提示。文档检查输出 Documentation checks passed.，六个测试文件 git diff --check 通过。

最终 w-model-4.log 退出 0，185 个顶层测试 PASS，包括表中 7 个同名回归，service 0.872s、handler 0.167s、repository 0.091s。两处主代理修复均已覆盖。
