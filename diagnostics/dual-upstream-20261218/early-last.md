# 网关早期提交复核

本轮按 early-check.md 的五项缺口核对，摘要为第二上游冻结净差异 SHA-256 前 12 位。

| 提交 | 复核结果 |
| --- | --- |
| 57da2e429c · 06ceec76d553 | 原有 TestGroupCodexManifestCreate/Update 覆盖去重、空集合、上限、非成员与禁用账号。新增鉴权快照往返及 OAuth 与 API Key 混合清单测试。focus-367.log 中分组、鉴权、普通清单与双表示映射通过。integration-full-368.log 中批量清除视频开关保留同级字段通过。 |
| c266fd7565 · ac064bfb3a29 | 原有工具历史和临时失败分类。focus-367.log 新集成测试暴露 HTTP 完整结果被普通重试规则拦截、Responses 经 WS 缺少专门分支、原生透传旧协程继续消费下一帧。改用完整工具回合校验，保留通用传输错误的拒绝策略。WS 按尝试取消消费者，客户端连接的读取器继续复用。 |
| 6b18a05b38 · b3098c8e92bc | 编辑时合并已有额度条件后校验。锁定账号时读取最新兑换运行状态，防止旧表单覆盖。账号传输复用定向兑换的两个标识。focus-367.log 中部分修改、并发通知上限、候选私有性与定向请求通过。integration-full-369.log 中游标扫描、历史标志和并发状态保留通过。 |
| a63908d9c6 · 788ff06c72f4 | 修复上游返回日期别名时的 JSON 与 SSE 模型展示。仅替换合法 JSON 的字符串模型字段，保留工具参数、正文与无效帧。原生及透传在完整终态处结束，读取用量后关闭上游。focus-367.log 中 TestReplaceModelInSSELine、TestReplaceModelInSSEBody、TestReplaceModelInResponseBody、TestMappedResponseModelPreservesOtherData 和 TestOpenAIPassthroughFinishesAtTerminalEventWithoutEOF 通过。 |
| 1d1feaffa5 · f042c414b0a0 | 透传筛选原本适用于账号选择和普通清单，现同步至 Codex 清单。按原名称匹配、保留共享快照并重算投影 ETag。focus-367.log 中共享快照、Grok 扁平错误与其他平台隔离通过。 |

focus-367.log 的 service 包通过，handler 包初跑失败。后续复验还需覆盖 c266fd7565、TestPinnedOpenAIModelsSources 和账号传输定向兑换断言。

focus-375.log 中 TestPinnedOpenAIModelsSources 通过。focus-372.log 中 TestCodexQuotaAccountTransportCarriesTLSAndHTTPProfile 和 TestAutoResetCreditCandidatesStayPrivateAndTargeted 通过。

在 a51a333356 对应的 focus-375.log，service 19.490s、handler 14.282s 通过。HTTP 录制器解压 zstd，WS 按当前轮模型调度。普通与透传各五种响应、Responses 经 WS、原生三模式、过载与输出后停止均通过。
