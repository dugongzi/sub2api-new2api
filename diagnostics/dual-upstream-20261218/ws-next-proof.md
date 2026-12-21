# N WebSocket 续接、断连与设置复核

冻结 N 为 bf5be384a8。后端使用 df509b46bc 的 backend 归档，覆盖本批八个 OpenAI Go 文件。服务层为 openai_ws_forwarder_support.go 和 openai_account_scheduler_unit.go。HTTP handler 为 openai_gateway_handler_test.go、openai_gateway_support.go、openai_gateway_websocket.go、openai_client_disconnect_test.go、openai_ws_current_turn_replay_failover_test.go、openai_ws_previous_response_sticky_weighted_test.go。前端追加 SettingsNavigationAndLazyLoad.spec.ts 断言。每条摘要由 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始字节计算，已和 RESOLUTIONS.json 逐条核对。

| 来源 | SHA-256 | 复核依据 |
| --- | --- | --- |
| 0db615c4a8 | 8a707ee234dcb67eefe7301621dec6138a38b32165723f20abc306acefa55aa9 | 新配置默认保留消息角色，兼容省略字段的旧记录，管理端保存开关并作用于预热请求。三条新增 Go 回归通过，含异常关闭后全量重发。 |
| 09c56f0452 | ca3c794c21a0e24a46f14babe7e980c5ecb03aeaf550822ceb0fc9fae3940cfa | 使用本地 SettingsPage.spec.ts 验证角色开关初值和保存后的反向布尔值。 |
| 6a542b14ae | 8afb6728400c3d889823f9f052d2ea85488e6505f179b1d75291834187ce6f2d | 全量重发保留 include 中的 reasoning.encrypted_content，保留历史与原始角色。 |
| c355010c1b | 753ce97c3cbcf7830b94d6da86cf9e5ccc5fe7a2beea47fb120a7ce23cbf411b | 自定义菜单仍在 SettingsGeneralTab，CustomLandingPage.security.spec.ts 按本地组件归属校验显式选项。 |
| e573a161bb | 4d48acb963104cb16660750421979b93926257d156bc7c0ff84dc4e339adac9e | 预热请求测试中输入数组和各项的类型断言均检查 ok。 |
| 4d2652f7fa | 82f7f342b32e0ae74d5d5e7866474944b16f493ed548ec215f85c76534e55572 | review238 后已加入 roundTripPinned。TLS 最低版本为 1.2，ResolvePublicIPs 收到非空上下文。 |
| a1d159e4bd | 9c3deb2fc2ba622c2e5641bd5e9f2ff8a395b83f9887d2d5471365eda381bd9a | 折叠时外层和浮层不拦截点击，展开后浮层接收点击。测试同时检查浮动导航跳转与跨标签搜索。 |
| 9e4a10b449 | 77dc0bc230a4faba27579543cdd2586922251b156cee95d122a3ca570fc77d88 | 8 个上游新增回归全部通过，含首帧失去绑定、命中绑定、加权粘性选中原账号、工具输出缺失与当前轮替换账号。 |
| beb72783b6 | 808b33d7ee49b0210639694ab9d20a1a167b344e4f6f02a97f9b2893b7fb7e20 | 9 个上游新增回归全部通过，含握手声明 96 MiB、按账号记录对端上限、普通及透传桥接阈值。 |
| 7702378e01 | ca91e28b8794cbdf1a955c14b938ca2b78351b09694cb29abd11f140e303ebe0 | TestResponsesWebSocketHasFirstAndSubsequentTurnPromptGates 在实际 acquireUserTurnSlot 调用前检查首轮审核，并检查后续请求与后续准入顺序。 |
| ff52ada916 | be20459ede396df423cf4595119bc0691c1ed912bbd22d30eaa68281f5b26b7b | TestMappedGPT55LiteCompatibility 与两个请求构造测试覆盖映射、压缩及重试原请求。断连测试覆盖不补写失败、不重复拨号和 499 空响应。 |
| 8da45e925d | 72cdd2cd029160aaf7e0c23d243e94c980186636d654a4449496dc6b4516457d | TestOpenAIWSUsageDrainBound 覆盖取消后延迟收尾与较短的父级截止时间。断连终态路径处理一次上游信号后跳出读循环。 |
| 05438ff679 | 7836db6a8f602fdf702bf47d19f1b6760be10273c807d251dc82fef201a0ccc4 | ClientCancellationDuringRead 覆盖在途读、失败终态及非流式用量。失败终态结算 7 个输入与 2 个输出 token，调度结果为失败。 |
| acde524c4e | eee0eaa57db4d15682a4472cda8d85884903d10e32114ae48b690f15b131f3c5 | partial image 子例保留图片数量、1K 尺寸和 gpt-image-2 计费模型。源码同时写回 ImageInputSize。 |
| f87b94c1f7 | 9f73f8a46dc00138e3db5adcb6a1898dca1409e266919b2e59cc5f27d6b1da94 | first output timeout 子例在 1 秒首输出限制下延迟 1.3 秒，取消后仍读取终态用量。 |

## 验收

ws-next-1.log 中 HTTP 桥接续接首轮被直接拒绝。修复后仅允许可移动且未启用续接归属约束的 HTTP 桥接重建。原生 WSv2 丢失归属、工具上下文不全和显式强制归属仍拒绝。切换账号后重放当前轮时不携带已失效的上一轮响应 ID，测试断言替换账号收到且只收到一次请求。

在 backend 下使用 Go 1.27.5，GOMAXPROCS=4。两个命令均退出 0。

```sh
go test -p 2 -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/transport/http/handler/admin ./internal/transport/http/server/routes -run 'WS|WebSocket|Websocket|Prewarm|FullResend|CanceledClient|EnsureForwardErrorResponse|PreviousResponse|CodexContinuation|TurnReplay|StickyWeighted|Disconnect|ReadLimit' -count=1 -v
go test -p 2 -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/transport/http/handler/admin ./internal/transport/http/server/routes -run 'MappedGPT55Lite|CodexSimulation|CodexPrewarm|PrewarmContinuation|OpenAIWSRetryPayload|OpenAIWSUsageDrainBound|ClientCancellation|CurrentTurnReplayAfterContinuation|FirstFrameSticky|StickyWeightedMode|SkipsCanceledClient|ClientReadLimit|ResponsesWebSocketHasFirstAndSubsequentTurnPromptGates' -count=3 -v
```

- ws-next-2.log 记录 698 个顶层 PASS，四包依次 59.092s、21.593s、0.046s、0.045s。
- ws-next-3.log 记录三轮共 255 个顶层 PASS，四包依次 5.598s、0.208s、0.111s、0.045s。
- 既有 integration-full-257.log 的 httpclient 和 urlvalidator 包分别通过，0.024s 和 0.012s。复核时两个文件与冻结 N 内容完全一致。
- 在 frontend 下执行以下命令。ws-next-ui2.log 记录 4 files、100 tests passed、11.58s。ws-next-eslint.log 无输出，退出 0。

```powershell
$tests = @('src/features/admin-settings/__tests__/SettingsNavigationAndLazyLoad.spec.ts','src/features/admin-settings/__tests__/SettingsPage.spec.ts','src/features/admin-settings/__tests__/settingsGatewayResilienceModularization.spec.ts','src/features/channels-user/__tests__/CustomLandingPage.security.spec.ts')
& ./node_modules/.bin/vitest.cmd run @tests --maxWorkers=3
& ./node_modules/.bin/eslint.cmd @tests
```

以上使用本地替身、回环 WebSocket 和前端组件环境。没有连接真实上游，也没有进行真实浏览器鼠标命中测试。
