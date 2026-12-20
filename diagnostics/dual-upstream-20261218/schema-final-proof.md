# N 工具 schema 转换与性能复核

冻结源 bf5be384a8 的最终实现位于 backend/internal/application/gateway。本地对应 owner 为 backend/internal/application/service。净差异 SHA-256 已逐条核对 inventory/n-introductions.json 与 RESOLUTIONS.json。下列结论依据冻结源最终行为，未逐字移植中间实现。

| N 提交 | SHA-256 | 复核结论 |
| --- | --- | --- |
| 83e41d8ec44f40f22ee55fed5f589aa87255d949 | 1043dfb6b3d3d3959505c3e106d7bec25520a0eb5bde7d34f28efd45c826db33 | 转义非 ASCII 提示文本不会触发大字符串解码。TestOpenAIToolRegexEscapedUnicodePromptDoesNotAllocate 验证原缓冲区及零分配。 |
| 3964cc19e281c0dfd5758d4e2d01ad1e49ff31c9 | 95ef2d6efaa394ca169957c1b5055f061fc2d573f4a803015e769dbfa1eef45a | 没有反斜杠、特殊组或 Unicode 转义标记时跳过正则遍历。TestOpenAIToolSchemaRegexPrefilter 覆盖预检。 |
| e7c587e14de55c286edc816fda2f18e550d58492 | 16b586d7202eae9963b8594809377db0874286f9df2074c0a54e5d503b771e97 | 恢复不含 null 字节序列时的早返，使用 jsonview.ParseRaw 同步借用原文。新增转义字符串、转义字段名、前导空白、历史工具及默认值回归。冻结源已经移除早期自定义扫描器。 |
| dd6329b983eb3b3adf61159944d3c3644d14048f | 311ee2d2767f7ac047f7a680d88610b141434b457d8cc71ba240d90b8c2d3f2e | TestOpenAIToolRegexCompatibility 覆盖不兼容命名组、Unicode 属性和合法 Python 模式。冻结源与本地均用 .* 放宽不支持的 pattern。 |
| e0cf4984f0d7c0d54ccb2d36292272a4231c07be | e88676070c2f9869fef9ceaf9f5339086c65ee0858565b13b67478055c897f22 | 删除不支持的 patternProperties 键后放开 additionalProperties，保留正常键和用户数据。TestOpenAIToolPatternPropertiesRemainRepresentable 覆盖布尔值和对象。 |
| af187f9a50fcae3884875e94338088990dec00f8 | 3f7908a68e0bc42a8099e13f74ae5b2484ebb550c2b402f77dd8c40f8192ad3f | lostPattern 仅在实际删除键时置位。未删除时递归检查 additionalProperties 内部约束，保留其 schema。 |
| 6613ced57314baf6f70fe589d295b3982d6d36a0 | 4b7bd6a5c200c9272b641f6a855df696495441efe3d76a3a0476355603dd5be0 | 先分析 patternProperties，确定放开外层后跳过其内部编辑，避免重叠。上述用例覆盖对象中存在不兼容嵌套模式的情形。 |

本地 openai_tool_schema_patterns.go 与冻结源只差包名、平台常量和只读视图引用路径。openai_responses_tool_schema.go 复核后与冻结源只差包名。本地保留分配测试的子进程隔离。早期删除 pattern 字段、独立重叠补丁 API 和单独的 JSON Schema 校验依赖不属于最终实现。

## 验收

Docker golang:1.27.5、GOMAXPROCS=3，导出 da4d682290 的 backend，叠加 openai_responses_tool_schema.go 及 openai_responses_tool_schema_test.go。在 backend 执行以下命令。

```sh
go test -tags=unit ./internal/application/service -run 'ToolRegex|ToolSchema|ToolParameterTypes' -bench 'ToolRegex|ToolSchema' -benchmem -benchtime=100ms -count=1 -v
```

```text
--- PASS: TestSanitizeOpenAIResponsesToolParameterTypesNullGate (0.00s)
BenchmarkOpenAIResponsesToolSchemaNullGate/clean-3  3380  29639 ns/op  0 B/op  0 allocs/op
BenchmarkOpenAIResponsesToolSchemaNullGate/null-3    100  1328864 ns/op  64 B/op  1 allocs/op
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service  0.907s
```

以上为摘录。两组输入均有 1 MiB 提示文本，第二组仅在提示文本中出现 null，未改写工具。单次短基准不代表端到端吞吐。gofmt -l 和 git diff --check 均无输出。根目录 make check-docs 返回 Documentation checks passed.

补充执行相同命令并将 -run 扩为 'ToolRegex|ToolSchema|ToolParameterTypes|ToolPatternProperties'，覆盖名称中缺少 ToolSchema 的用例。

```text
--- PASS: TestOpenAIToolPatternPropertiesRemainRepresentable (0.00s)
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service  0.810s
```
