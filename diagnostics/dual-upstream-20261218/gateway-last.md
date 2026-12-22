# 第二上游网关复核

按每个来源提交相对第一父提交的净差异核对 SHA-256。下表列摘要前 12 位，完整摘要见 RESOLUTIONS.json。首次复核时所在分支为 main，基线为 c4f3d21caa。

| 来源 | 摘要 | 已有行为与本轮调整 |
| --- | --- | --- |
| ade20f4e47 | f17f303e969b | 原有转义探测、工具输出探测和 compaction 原始字节拼接。Bedrock 改用只读视图遍历缓存字段、读取流中 Base64，固定字段缺失时跳过删除。hot_path_zero_copy_test.go 对照旧遍历及完整解码，覆盖随机数组、转义、重复键与缺失字段分配。保留本地工具策略，未引入上游独有的 parallel_tool_calls 归一化函数。 |
| 64113ee7ba | a43f7250d77c | 原有请求索引、会话根字段扫描、流式事件泵。本轮接入时区只读视图、会话种子提前停止、按需重试安全检查、宽松 JSON 快速扫描、Anthropic Beta 策略缓存、Chat 文本增量解码和序列化、Chat 与 Anthropic 队列批量刷新。保留本地计费观察、拒答探测、工具名恢复、预输出缓冲和 SSE 错误处理。携带引用标注的 Chat 增量走标准序列化。未测量吞吐，未主张上游每一处扫描次数均相同。 |
| f42dad9b71 | a3dbbb80dff5 | 原有复合模型改写及 Claude 5.5 思考规则。补回中间件三种映射及完整转发断言，检查 Opus 自适应时去除预算、Sonnet 关闭思考转 between_tools、直接请求 Opus 无效模式返回 400 且不访问上游。 |
| d5c31b059c | 4dedf00a1260 | 协议证据见 cross-2.md。已有通用 agent 命名空间预检。本轮新增 TestCodexAgentContextGateCoversStandaloneOutputs，遍历页面、分片、浏览器、终端、目标、外部文本、IDE、计划和未知名称，检查转义形式及真实工具调用排除。 |

focus-358.log 中 Claude 四项与 Beta 六项通过。首次 compaction 对照发现完整解码后 map 键序与本地原文拼接不同。改写结果按 UseNumber 解码后比较对象、数组顺序和数字，未改写结果仍比较原字节。

focus-359.log 复跑 service、routes、apicompat、httputil 均通过，含 compaction 随机对照、Bedrock、流式刷新、时区、Chat 编码、Codex 全候选与宽松 JSON。该轮不含最后补入的会话种子提前停止与重试安全按需检查。

focus-360.log 在 b2a310526a 对应改动上通过 280 个顶层用例，包括 TestDeriveOpenAIContentSessionSeed_ResponsesAPI_StopsAfterSeedIsComplete 和 TestOpenAIStreamReplaySafeLazyCachesDecision。五包耗时分别 8.754s、0.153s、0.044s、0.063s、0.018s。
