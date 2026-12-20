# N 复合路由、调度和流式用量复核

冻结 N 为 bf5be384a8。逐项以 git diff --no-ext-diff --no-renames --binary --abbrev=10 对比第一父提交，七项 SHA-256 均与 RESOLUTIONS.json 一致。原始定位见 [review256b](review256b.md)。

| 来源 | 第一父净差异 SHA-256 | 本地验收 |
| --- | --- | --- |
| 4d36991cb9 | b3dfd8c410439f5c16c6e55d25d9e61639cc9d789011f3a8ff0f34832d0514a2 | 旧调度命中粘性和 previous_response 归属，排除时回退。移植 TestAnthropicChatStreamAuthoritativeUsage，普通路径补回收到的用量，原生路径同步全缓存时归零的输入。修复前分别有 52 和 18 个失败，修复后双适配器、三种 include_usage、重复终止与 EOF 等 180 个子例全部通过。 |
| 89d5183efa | 37c2948ef2017bc7d21b90638aef0e905ec209c7aba00912da002a41122376ad | LegacySchedulerDecision 验证代理隔离、模型限制、排除和传输不兼容，结合现有槽位获取前校验和 WS 探测期间绑定保留、释放测试。 |
| f307b8c146 | 35ebad7e863553a835251f1fc05dee8e19fd94f366eff32d8d1fb6fc5865a6ac | NormalizeOpenAIWSContextWindowBoundary 覆盖同窗口续接、跨窗口去除旧 ID、缺省窗口和嵌套元数据。Antigravity 兼容流在关闭心跳时不再发送首段前 ping，31 秒空流仍可换号。首拍后无内容、读取错误与注释超时均产生流内错误。保留本站启用时取配置值与 15 秒的较小值，默认 10 秒。 |
| 2634fdda62 | de138f5bf65d634e912fe34327daa76c9817c0f6f30f06670ba6b42649b5f30d | 首拍与首段等待以响应体开始时间为准，长响应头延迟不触发过期心跳。HeaderWaitExceedingPreContentLimitDoesNotAbortStream 同时检查两种协议、已提交和未提交两种状态，首令牌延迟仍包含请求耗时。 |
| 554ed8e1b8 | 5543b49cb56693bf20db81899d873569476d3393ac11bf70a52c838c47beb276 | CompositeWSFrameModelMapsOnlyThePublicAlias 和 CompositeWSModelSwitchAllowed 验证公开别名、同平台直通、二次映射与跨平台重连。复合池与后续省略模型回归通过。 |
| 9f041726f6 | 2b09e4e9b38492264ca0d18c4884079f987458f5967a60aeebfb8b97e91298c7 | 新增 TestCompositeWSPassthroughRoutesRepeatedAliasBeforeReasoningPolicy。通过本机 WS 发送第二轮公开别名，观察替身上游实际收到 gpt-5.1 及匹配该模型的 medium 推理强度。 |
| 534e9300ac | 77c9538bb6ec8c2bb0da7825c61560b372335faf6ecfb1a9a18ad94c4a81ee0c | 对照 openai_forced_image_responses.go 后续帧逻辑，路由改写后执行已测试的 compositeWSModelSwitchAllowed，拒绝时写入重连错误并释放槽位。ForcedImage 和 CompositeWS 守卫分开验证，未连接真实生成服务。 |

## 复现

在 7850a30813 叠加本批 7 个 Go 文件的独立快照中使用 Go 1.27.5，GOMAXPROCS=4，工作目录 backend。仅使用测试替身和本机连接。

```sh
go test -p 2 -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'HandleCC|NativeAnthropic|AnthropicChatStreamAuthoritativeUsage|LegacyScheduler|PreviousResponse|CompositeWS|CompositePool|PreContent|WSContextWindow|ForcedImage|FollowupCreateCanOmitModel|AntigravityCompat|WS.*Alias' -count=1 -v
```

routing-probe-4.log 返回 0，共 257 个顶层 PASS。

```text
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service  7.440s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler  0.311s
```

根目录 make check-docs 输出 Documentation checks passed. 本批 Go 文件 gofmt -l 无输出。

## HTTP 桥接补验

c0255fd3a9 对应 8e2048dabd。backend 下 go test -tags=unit ./internal/application/service -run HTTPBridgeHistoryOverLimit -count=3 -v 通过，0.094s。连接及进程历史预算两种场景均由 AfterTurn 读到请求中的 high，见 wsretry-253.log。
