# 第二上游六批网关复核

冻结 N 为 `bf5be384a8`，合并前基线为 `c0c7121fcda`。冻结净差异校验见 [首轮记录](late-check.md)。以下按行为区分已有实现、本次适配和未验证范围。各批包含其他模块，本表仅覆盖所列路径。

| 来源 | 合并前已有 | 本次同步与验证范围 |
| --- | --- | --- |
| 6354081a97 | Gemini 续接状态存取、复合池跨平台排除失败账号并粘到新账号，见 gemini_responses_state.go 和 TestGenericCompositePool_FailoverExcludesFailedAccountAndSticksToNewPlatform。 | fcb3c47e11 收紧双主体鉴权。复合池优先级、跨平台切换不计为新增。未据此推断全部委派组合或数据库 v3 索引已验收。 |
| 9a19247857 | admin_account.go 已有布尔类型、平台和账号类型校验。 | 本轮将已有校验接入创建、批量创建、Codex 会话导入、PAT 导入和 OAuth 凭据更新。OAuth 对该字段的 true 与 false 均拒绝并避免写入。普通更新和批量更新由服务校验，HTTP 测试通过桩验证错误传递。未改价格与结算。 |
| 448a64f3ba | EffectiveResponsesTools 已能发现工具，流片段和 Anthropic 配对逻辑也已存在。 | 新增 PrepareResponsesChatInput。Chat 回退路径一次拆分数组历史，一次解析工具，路由、请求构造和回程还原复用结果。仍以最终模型策略生成请求。保留直接调用先报消息错误、网关先报工具错误的顺序。未移植 N 整套 Anthropic 内部表示，未据此确认长历史性能、页面注入或调度释放。 |
| b99f3c4fba | 既有 Responses 缓冲处理可识别拒答片段。 | ee8b32dc7e 已实现 Chat 转 Responses 拒答流。本轮补齐 N 非流式拒答、流式 delta、done、incomplete 和过滤原因测试。Gemini 的 parseGeminiSubsecondRetryResetTime 已将绝对截止时间向上取整，API Key 测试在 gemini_error_policy_test.go。 |
| 353b840954 | openai_compact_fallback.go 已存在。 | a53bb480fd 扩展显式压缩回退，cad6effd5e 避免重复开发者指令。慢客户端尾部用量与所有超时组合不由本轮 Chat 回退测试证明。 |
| 570e181a1b | 渠道 IsResponseModelExposed、BindStickySessionUnlessRebound 及缓存 CompareAndBindSessionAccountID 在基线已有，后者有 gateway_cache_sticky_cas_test.go。 | c8f4725d96 减少工具遍历。保留本地粘性绑定接口，未因 N 方法名不同重复引入。管理代理检查时间和用量统计不在本轮网关验证范围。 |

## 定向验收

在 backend 运行。focus-363.log 中 apicompat 0.029s、service 1.327s 均通过，包含流式和非流式回退、校验次序、输入隔离与拒答终态。

```sh
go test -tags=unit -count=1 ./internal/shared/apicompat ./internal/application/service -run 'Test(PreparedResponsesChatInput|ResponsesChatInput|ChatCompletionsRefusal|ChatCompletionsResponseToResponsesPreservesRefusal|ChatToResponsesStreamsRefusal|.*Responses.*Chat.*Fallback)'
go test -tags=unit -count=1 ./internal/transport/http/handler/admin -run 'IgnoreDefaultServiceTierDowngrade'
```

focus-366.log 复验通过。服务、管理处理器、用户处理器分别耗时 0.405s、0.049s、0.061s。创建、OAuth 和 PAT 拒绝非法层级配置的用例均执行。
