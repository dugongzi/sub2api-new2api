# Codex 模型回退、上下文与工具声明复核

冻结 N bf5be384a8。上一批预热与全量重发见 [ws-next-proof](ws-next-proof.md)，本批不重复计数。按第一父提交执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，原始字节的 SHA-256 逐项匹配 RESOLUTIONS.json。实现以冻结窗口终点为准。

| 来源 | SHA-256 | 复核依据 |
| --- | --- | --- |
| 3db78a93d8 | f817d91b52cfd351014b385e7bf25cba99285fefd6e71f3972cebcd4792f7814 | Ultrafast 仅对支持的模型声明，实际路由提示保留该档位。同时验证 Anthropic output_config.effort 的上限、拒绝及不覆盖 budget_tokens。 |
| 7109b79c10 | 0f6204cd4f3506ff7f3e27da5a3424fbef2d8bfb872c325e5f16c311cb120298 | 复合分组 Codex 控制路由、Live 模型解析和保存开关，见五项 Go 用例以及 full-front-255.log 中 groupEditorControllers.spec.ts 的 16 项。 |
| 174455cd64 | 3fecd6652caf57af76822faba91482570ebae7b41db592484801755eda5eed12 | 分组列表通配匹配使用与准入相同的候选集合，覆盖推理后缀别名、多处星号与受限交集。TestCodexSearchToolBridgeAliasesAndCache 验证 Chat 桥接才按需补支持位。 |
| 2ad276a9bc | d5f567cc2b7f7714dc76f5450b2a3c8a035f00943c448a13aa3f8351f8c527b7 | TestCodexSearchToolBridgeAliasesAndCache 区分桥接与原生缓存，TestAdjustAPIKeyCodexManifestSkipsSearchToolForImageModels 验证强制图片开关。 |
| 191188361b | 43d2b658084e08302078a4891e633a37f88b5d66b39083cd2d607c6bcdc594de | 依据 slug 排除图片模型，别名引用图片时不生成搜索能力。上游显式 false 仍保留。 |
| 74ba91aa6b | e51851e26cd86fa5dfa777c6b7992606a089443fdd35957f87f164f6ea972655 | TestCodexForkKeepsParentPromptCacheKeyUpstream 检查 fork 保留父请求缓存键。 |
| fd64877581 | 81303b338ade0fe23977ea569284dbb9af3d0ff4c6381dd7e44c4c039a827de0 | 过滤普通历史时仍保留 additional_tools 声明 ID。HTTP 普通与透传、Lite 与常规、流式与非流式八个组合均通过。 |
| 8dcdfff22a | 48b17777021d037a78d4cee698c46079f80638219fff36adf18aa6ff50685724 | 按声明映射 UUID 及匹配引用。覆盖引用在先、非法 ID、不变性、幂等、原生 WS 预热和 HTTP 桥接。 |
| a0a03be96d | 8a351e213d6f7198edc34ff6627f4f4b4c4507b25519c26958f6a6b91a65eac4 | 额外不可信上下文处理覆盖混合输入、空调用 ID、真实与畸形输出和重复字段。 |
| b46b3cbabc | f4a52b0809a642cb35c8fa990e5a2b9bd6d112fa7ba0e1939091071b9bf22a52 | 以当前函数名编译并运行 normalizeCodexUntrustedContext 相关调用路径。 |
| e3872e1615 | 1caac40b1e8c06d1554d17b10fabe34b35782d3f5f7556e62c11e3655e8a9e6f | 验证 VS Code 空输出与 proposed plan 分段上下文。 |
| 75de2de480 | 3599529ff5aeccfd7786c03e869a7cf1ed60f53b93ef84a318039cc7b02e0f17 | 原生音频输入在目录及 API Key 实时清单中保留。 |
| aede013903 | e4f22239e9a7de955b2864ef03699399f09422694336362a7b03f4a912d77e41 | 回退优先级、上游成功优先、候选耗尽、空清单透出原错误、下架过滤及 ETag。早期分组优先测试按后续冻结行为改为与账号候选取交集。 |
| cff176dfd7 | 175d13fbb293afd65e527544044d8d7416961305d60da1d80a2df4b607ddf185 | 仅通配白名单始终限制候选集，无匹配时保留上游错误。 |
| b55a546fa5 | 7649fd221ec72d73b86cfe9ec38d922ac2a88800f8fe4565d8068a6752b43621 | 通配白名单按可服务的默认目录展开，不创建虚构的模型。 |
| 75b8f82cb8 | 15e2cf90cdba79c09bc5bb2807d44c6b62e24eea5b89fb24f0cd989d022ab51b | TestBuildLocalCodexModelsFallbackManifestIntersectsGroupModelsWithAccountCandidates 验证仅展示账号可服务模型。与 N 的 AllowlistStaysWithinServableModels 场景一致。 |
| 691be6f6f3 | c743bf71af83b2dc9c9a6a5ccdf4e91a7ce6328abd9daf1aa955872a3420e0bc | gpt-5.5* 仅展开白名单中的 gpt-5.5 和 gpt-5.5-pro，排除 gpt-4.1。未启用白名单时不展示通配符。 |
| 3a1dcc7cb8 | 3c56d237ff79a6e10508ce7e71749f62fa7241326519599f9e550b9db38b857c | 长历史心跳、原始 instructions、混合委托与歧义输入。确认 ExternalMessage 原生路径保留 namespace，兼容重试按需移除。 |
| 3471684fc5 | 41d645b521cf5033dd7712b5972e75989e5a5cf50348b726e661805a173c233d | 开发者前缀原样保留，未合成重复基础提示词。 |
| 5e322694e7 | 74596ae6d9c7c2b65891d9b0ec41641a8b1ef06eb08a0ef272d393d71e64fd97 | 10 个新增测试均通过。仅支持的 Codex OAuth 模型使用原生工具搜索，恢复流式与非流式调用，Grok 和其他账号保留函数工具。 |
| 3f1a7c6d9d | 8bae5e0a3ffbbb6034216d85120b59e21899f721289b1f925e52a8345d749009 | 6 个新增测试均通过。指定隐藏工具保持原有请求，保留搜索结果文本、工具选择与回放名称。 |

## 验收

Docker Desktop 连接中断导致 ws-more-1、ws-more-2 未完成，未计入通过结果。恢复后 ws-more-3.log 出现 4 个顶层失败，分组列表未归一化推理后缀，过滤历史时丢失声明 ID 或未按 HTTP 契约压缩 UUID。修复后以 ef7262cff1 的 backend 归档叠加本批 10 个 Go 源码及测试文件，在 backend 运行以下命令。使用 Go 1.27.5，GOMAXPROCS=2。

```sh
go test -p 1 -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/transport/http/handler/admin ./internal/transport/http/server/routes ./internal/shared/apicompat ./internal/transport/http/server/middleware -run 'Codex|AdditionalTools|ExternalMessage|Ultrafast|ToolSearch|GroupModelAllowlist|ReasoningEffortPolicyCapsAnthropic|Composite.*Live|Composite.*ControlPaths|CompositeJSONRequestModel|SearchTool' -count=1 -v
```

ws-more-4.log 退出 0，817 项顶层 PASS。六包依次为 10.833s、0.210s、0.092s、0.049s、0.050s、0.051s。使用本地替身，未验证真实供应商或浏览器。
