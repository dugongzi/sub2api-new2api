# 模型档位与有效推理强度

本地 1ce197a149，冻结 W bbdd6de938。命令在 backend 下执行。

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler/... -run "GeminiThinkingTier|SuffixedGemini|RealGeminiSubstitutions|CompactFallbackModel|GlobalOpenAICompact|DeclaredCompactFallback|ConfigurationUpdate|RequestedReasoningEffort|SerializedReasoningEffort|ResponsesCacheableCodexDefaults|GPT62And63|CodexCLI[Vv]ersion|CodexUA|CodexClientVersion|CodexVersionFloor|StreamIdle|ScanCCStream" -count=1 -v
```

effort-191.log 退出 0，51 个顶层 PASS，无跳过。另在 frontend 执行 `vitest run src/features/admin-usage/__tests__/UsageTable.spec.ts --reporter=verbose`，gemini-ui-192.log 共 35 项通过，其中四项验证旧 Gemini 审计行。

| W | 对照与验证 |
| --- | --- |
| f875f6269 | antigravity_gemini_thinking_variant.go 和 UsageTable.vue 识别 minimal、low、medium、high、xhigh、max、tiered。基础模型回报视为档位变体，真正替换模型仍标记差异。 |
| baabe595d | accountServesGlobalOpenAICompactModel 限制全局备用模型。DeepSeek 无声明不重发，有显式映射仍可回退。 |
| 6b8dc4d02 | Chat 原生和 Responses 回退均检测读流空闲，收到数据重置，输出前可切换，已输出后失败不补造完成事件，终态后留存用量。七项 W 空闲测试通过。 |
| f280b6833 | 内置版本满足目录下限，陈旧同步值回落内置值，显式手工版本保持优先。覆盖缓存失效及桌面客户端身份。 |
| c4b72d454、47624d075、449d86d28 | ResponsesCacheableCodexDefaults 和 GPT62And63 系列检查前置 configuration_update 保序、默认 developer 指令前缀及 system 就地转换。另见[模型对照](w-model-proof.md)。 |
| e86e16800 | openai_gateway_responses_chat_fallback.go 从序列化 chatBody 读取实际强度，覆盖回退记录。 |
| a2a619c46 | 根据最末有效配置更新识别实际强度。补入从 Responses 入口到用户、管理端 DTO 的完整用量回归。 |

2ded1c9785 在 backend 执行 `go test -tags=unit ./internal/transport/http/handler -run "OpenAIWSNativeCompaction|OpenAIResponsesUsageReportsConfigurationUpdateEffort" -count=3 -v`，ws-compaction-194.log 返回 0，0.111s。Sol、Astra Max 及上限 high 三例检查发送体、请求值、实际值和两种用量视图。简单模式使用模拟上游，不发生真实扣款。

3db3dff9f 的 WS 逐轮压缩标记由 openai_gateway_websocket.go 按本轮请求体计算。NativeCompactionPerTurn 和 NativeCompactionPreservedAcrossFailover 三轮均通过。
