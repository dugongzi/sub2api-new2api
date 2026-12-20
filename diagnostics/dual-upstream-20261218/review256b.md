# N #256 剩余 11 条复核

按 inventory/n-introductions.json 的 N-unreviewed 项核对，冻结版本 bf5be384a8，本地基线 34eb0a09be。下列 SHA 指既有实现或本次修改前的基线。本轮改动尚未提交。

| 源 SHA | 本地 SHA | 实现与边界 |
| --- | --- | --- |
| 4d36991cb9 | 727115333a、fe4a418bde | 本次新增旧调度按 previous_response_id 优先选择归属账号，记录最终账号及会话命中。保留已有 Anthropic 用量合并，本轮未另测 #7380。 |
| 89d5183efa | 727115333a、a919bc16ea | 本次在占槽前验证传输、分组、模型、代理熔断及隐私要求，保留优先级单次探测和 CPA 容量限制。普通请求不删除其他兼容平台的复合池绑定。回归覆盖排除、回退、粘性、隔离及释放。 |
| f307b8c146 | a1d7a9f5bc、5a995ab6f1 | 已有 normalizeOpenAIWSContextWindowBoundary 和首段前心跳处理，保留重放与无内容错误逻辑。本轮未对接外部 WS。 |
| 2634fdda62 | 5a995ab6f1、40e5d6b962 | antigravity_gateway_compat_stream.go 从读取响应体开始独立计时。已有 TestAntigravityCompatHeaderWaitExceedingPreContentLimitDoesNotAbortStream。 |
| 554ed8e1b8 | 13bb974d51、5bb489c1cf | 保留本地首帧复合组解析器和候选池。本次复用连接首轮的公开别名，白名单按公开名检查，后续仅允许同平台且无二次映射的切换。 |
| 9f041726f6 | 13bb974d51、34eb0a09be | 本次在透传 response.create 应用推理策略前重写已解析别名。测试覆盖别名及普通后续轮次，未做真实透传上游联调。 |
| 534e9300ac | ac6fb33887、34eb0a09be | 强制图片后续帧复用同一别名和平台切换守卫。换平台或需改写时返回重连错误并释放本轮槽位。未接真实图像服务。 |
| a6cea23e7b | 633d5176b9、bde85480a7 | 已有渠道和分组推理倍率字段及序列化。本次未改计费与前端。 |
| be22b7d4f4 | c9b010396b、633d5176b9 | 保留本地 none 倍率，channel_reasoning_pricing_test.go 明确接受此值，与冻结 N 不同。 |
| 6036635f4a | bde85480a7、af9988569f | channelFormCodec.ts 已有无效倍率校验，本次未执行前端交互测试。 |
| 20376b5ec2 | bde85480a7、6385e647e6 | groupsModelPricing.ts 有推理倍率读写和正数校验，本次未跑分组保存联调。 |

## 独立回归

在基线加本次 12 个 Go 文件的独立快照中运行。

```sh
go test -p 1 -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'CompositeWS|LegacyScheduler|PreviousResponse|CompositePool|FollowupCreateCanOmitModel|ForcedImage|WSContextWindow|PreContent' -count=1
```

结果为 service 通过 4.249s，handler 通过 0.203s。此前普通请求误清除复合池绑定的失败用例已随本轮通过。git diff --check 通过。
