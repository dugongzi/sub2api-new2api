# W 共享协议转换三项复核

冻结 W `bbdd6de93857a7c3c1a678488f9a963ba4406896`，本地核对点 `62aaaddbb2`。三项均由本地 `ee8b32dc7e62e80bf9c8ba979423976b1792a199` 实现，可闭合。源码和测试无需再改。

| 来源 | 本地落点及证据 |
| --- | --- |
| `f4b550f2e56253f839b51b1699ce2ff6cbe1061c` | `backend/internal/shared/antigravity/schema_cleaner.go:496–508` 先保留原 required 顺序，再对 allOf 合并后去重的新增字段按名称排序。`schema_required_order_test.go` 每次测试重复 64 轮验证 path、mode、end、limit、start。 |
| `47f4f412d9eb674f69bbb6b82bfc182f0123c201` | `backend/internal/shared/apicompat/chatcompletions_responses_bridge.go:1689` 显式忽略 WriteString 返回值。`responses_stream_event_wire.go:32` 序列化 delta 和 done 的零索引字段。流式测试检查九个事件的顺序、连续序号、消息 ID、JSON 零索引、拒绝文本和 incomplete/content_filter。非流式测试检查相同拒绝内容与结束原因。 |
| `826ff2a70b99dec2f59954d6e49eeb45ab96e0bd` | `backend/internal/shared/apicompat/chatcompletions_anthropic_bridge.go:300–324` 依据类型剔除 web_search 及列明的 11 种服务端工具。测试验证只剩服务端工具时清除 any，混合工具时清除失效的指定选择，保留同名客户端函数、computer、bash、编辑器及自定义工具并补空参数结构。 |

对照冻结 W 的 `backend/internal/pkg` 和本地 `backend/internal/shared`，提取完整函数文本后比较。下列四个测试及工具转换函数均逐字符一致。

```text
TestCleanJSONSchema_AllOfRequiredOrder True
TestAnthropicToChatCompletionsRequest_ServerToolChoice True
TestAnthropicToChatCompletionsRequest_SchemalessClientTools True
TestChatToResponsesStreamsRefusal True
anthropicToolsToChatTools True
```

## 验证

在仓库根目录 PowerShell 运行，挂载只读源码并拷贝至临时容器。

```powershell
docker run --rm -e GOMAXPROCS=4 -v "${PWD}:/repo:ro" -v sub2api-gomod:/go/pkg/mod -v sub2api-gocache:/root/.cache/go-build -w /tmp golang:1.27.5 sh -ec 'cp -a /repo/backend /tmp/backend && cd /tmp/backend && go test -race -p 2 -tags=unit ./internal/shared/antigravity ./internal/shared/apicompat -count=1 -v'
```

退出 0，两个包共有 680 个顶层 Test 用例通过，无顶层跳过。关键输出如下。

```text
--- PASS: TestCleanJSONSchema_AllOfRequiredOrder (0.00s)
ok  github.com/DR-lin-eng/sub2api-no2api/internal/shared/antigravity 5.604s
--- PASS: TestAnthropicToChatCompletionsRequest_ServerToolChoice (0.00s)
--- PASS: TestAnthropicToChatCompletionsRequest_SchemalessClientTools (0.00s)
--- PASS: TestAnthropicToChatCompletionsRequest_ServerToolDropped (0.00s)
--- PASS: TestChatToResponsesPreservesRefusal (0.00s)
--- PASS: TestChatToResponsesStreamsRefusal (0.00s)
ok  github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat 4.421s
```

`git diff --check -- backend/internal/shared/apicompat backend/internal/shared/antigravity` 退出 0。验证限于两个共享协议包，未访问线上提供方。
