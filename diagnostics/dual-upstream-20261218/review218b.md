# N #218、#219、#259、#262 剩余 12 条复核

冻结 N bf5be384a8，本地基准 1134b3c682。“本批”对应 5f2d043cee。

| PR | N SHA | 净 diff SHA256 | 本地 SHA | 证据 |
|---|---|---|---|---|
| 218 | 43c1ca01483c4e21b2dd62bd1168cf374436b9ca | a7606578109970d0e8c2d787f87fea055b6733a9d18828b82bc8a0a93307dbfe | 本批 | Embedding 8B、4B、0.6B 输入回退价，按 495da654ac 收窄。 |
| 218 | 796455c1c9f57241c82115e78dcb67938609af4d | 8989d16c13521e9f7c00281df3198de427ae1ae429c60734e4facdf2d6a5e925 | 本批 | Reranker 8B、0.6B 输入回退价。冻结版本排除未核价 4B。 |
| 218 | 330198321f2f1862397363cae6d451dbf9a6ff76 | 2387161a34adeae7092604cbaab663240cb32a8087676d0858d81eb348d0a7b0 | cdc7d2b8d6 | 分组强制 Ultrafast，HTTP 与 WS 入口复用策略。 |
| 218 | e257b78117d7668078fb65a38a94389b95a181e1 | a98487de568c6f0a03e0688fca918fc5d2356ce49ceb91f5e8011fbe8d5684b8 | 3de6e59600 | Go 1.27.5 已超过此提交的 1.27.4，保留本地版本。 |
| 218 | ad9eeedebbd87fb2e0d311fed7c5e7369b15d02e | c6dccc1b7336e86f6ce2c7c664dfffaed9ec3f206e5a5585e8fb990d3bccb0e0 | cdc7d2b8d6 bba4e9b14b | 强制档位按模型能力门控，兼容 Fast，GPT-6.2 OAuth 检查套餐或上游元数据。 |
| 218 | 926d3cd86d8b104d59c1dfd474863d9a0223c953 | 75af84bc4ec9f898844a508c3ecba876d971059fc521a0644b64530d8e14e0f7 | cdc7d2b8d6 bba4e9b14b | 本地 openai_group_forced_service_tier_test.go 覆盖模型门控、请求体、WS 与实际发出档位。 |
| 218 | 495da654acfea27d4f58c4e11a033e29e8b07c24 | bbbbce89cb3ed836fd43b7cd32b729eaa9ff4263390e73294af574c6b34af46d | 本批 | 移植 Qwen3 精确匹配和覆盖测试，拒绝未知尺寸、后缀及 VL，显式目录、渠道与分组价格优先。 |
| 219 | 1bde1e0013beb14efe3dd94406d3f538a7181ae9 | 2a4bc9dcbe8f6c0cd520d45a1c9709b7b74c0b1eba6292008fa6ddf7d2d62059 | 547e31ea66 52cb443e2a cdc7d2b8d6 | GPT-6.2 Astra/Sol 目录、别名、推理档位、采样过滤及 272000/272001 长上下文边界。 |
| 259 | bcd9dd4b00dfaf1b2cf75b26bf21bdbf4d0a6f4b | a76c9b4b571047856b0795702f26c4b1f4e17d19420cb82f0cf004b990d571e5 | eb36462e24 6a182b052b cb6bbff6e5 | xAI 成功搜索计数、流式事件去重、解码后保留 usage、每千次分组价格与独立搜索费用。 |
| 259 | adf9da5b86c75ae434e1b75a21d50ff2a5898907 | 2d7550a2c8398c51eb0f2213bd34b7caa49b77de17a8d5f4f27876a3187484ce | 2ef6b601d3 9e4ea2cd80 | 保留本地 model 估算、固定预留、续期与释放。检查 gateway_messages_forward、通用与 OpenAI Chat/Responses、Gemini、Grok 媒体、OpenAI Messages、WS、图片、Embedding、Alpha/X 搜索均调用预留。 |
| 259 | 8beecca9926406217d58a8ed529f3584aa5f57a9 | 071e224d485829545bd9883720b083a5556b96d37fcb069adecb68264b14fd98 | 8185446137 8e02119075 fa46c42007 | Anthropic speed 门控，本批补 Fable/Mythos 5.2 的标准与 Fast 输入、输出、5m/1h 写入及读取断言。Kimi K3.1 使用冻结 N 后续演进的 Pro 和 Pro Highspeed 回退卡，未恢复已移除的资源 JSON 项。 |
| 262 | 27d048a99575182a1a8e35594ba0ff210b19a1f9 | 737fe7620f242d87b75c1a84ddd9a34ea60fd7067488457f956dab0bd573ff91 | ac6fb33887 9282fd4301 | 普通构建与 unit 构建共享 openai_ws_reservation_fixture_test.go，覆盖两种 WS 入站模式等待下一轮前释放首轮预留。 |

## 验收

Docker Go 1.27.5，基线归档覆盖 billing_service.go 及两个 billing_qwen3_input 文件，第二组另覆盖 service_tier_billing_test.go。未连真实上游或共享数据库，未逐端点运行端到端预留测试。前端分组已有 review240b.md 的同工作区专项结果，本批未改前端。

- `go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/platform/config ./internal/shared/apicompat -run "Qwen3|GPT62|GPT6_2|GPT6Sol|GPT6Luna|Ultrafast|UltraFast|ForcedServiceTier|GrokSearch|XSearch|ServerSideTool|Inflight|InFlight|RequestMaxOutputTokens|WrapUsageRecordTaskContext|FastSpeed|SpeedFast|Mythos|Fable|Kimi|Claude52" -count=1` → PASS，qwen218-1.log。四包通过。
- `go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/platform/config ./internal/shared/apicompat -run "Claude52|AnthropicSpeed|AnthropicFastMode|GrokNativeSearch|GrokSearch|SearchCount|SearchCost|SearchSurcharge|ReleasesFirstReservation|Qwen3|GPT62|GPT6ResponsesSampling" -count=1` → PASS，qwen218-2.log。config 包无匹配测试，其他三包通过。
- Docker `make check-docs` → Documentation checks passed.
- `git diff --check` 限本批已跟踪文件 → 退出 0，README 有 LF 转 CRLF 提示。
