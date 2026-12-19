# N #220 未关联提交审查

基准为本地 5e3b8ac13d、冻结 N bf5be384a8。初筛 21 条，其中 13 条已有直接关联，以下 8 条未关联。仅新增本审查记录。未修改功能或台账。

| 源提交 | 本地提交和证据 | 判断 |
| --- | --- | --- |
| 7b879c56a6 | 2f4a41cb8e 的 frontend/pnpm-workspace.yaml:9 和 pnpm-lock.yaml:8、1372 | 已有。覆盖规则把低于 1.16.2 的 follow-redirects 固定为 1.16.2。 |
| 8a1315e8cc | 9e4ea2cd80 涉及本地在途预留实现，未找到上游 billing_inflight_reservation_test.go、SUB2API_BILLING_HEAP_TEST_CHILD 或 TestInflightEstimate_AccountMappingNoDBAndBoundedMemory | 测试缺口。未确认单独子进程内存上限与复用倍率解析器的回归，不据此推断业务失败。 |
| d867299264 | 9a69d7e491 的 openai_json_object_field_edit.go:25，openai_deepseek_compat.go:131、openai_gateway_ollama_cloud_cc_reasoning.go:90 均调用 setStringFieldInJSONObjects | 已有批量改写路径。未重跑内存分配基准。 |
| 6107cf1748 | 29a8776c4f 的 GPT-6.2 Sol/Astra 元数据、openai_model_alias_test.go 和 547e31ea66 的 gpt62_price_cards_test.go | 已有模型识别与价卡。未单独复跑全协议端点。 |
| 2d20707f16 | 3938fcb491 的 openai_codex_model_metadata.go:63–79，cdc7d2b8d6 的 openai_group_forced_service_tier_test.go:33，以及 bba4e9b14b 的路由测试 | 已有计划权益和降级逻辑。既有 ultrafastonly-1.log 为定向回归，未连接真实账户。 |
| b36cb244f3 | 78b2ecd67b 的后端渠道倍率、迁移 296 和 channel_ultrafast_pricing_test.go。241b5a5098 的前端编辑与回归见下文。 | 渠道前端专项通过，未发现新缺口。未重跑数据库集成。 |
| 202e23b2b8 | 3de6e59600 升级后 backend/go.mod:3 指定 Go 1.27.5 | 本地已高于其 1.27.4。未回退工具链。 |
| 0c4f0acee6 | fe4a418bde 的 Anthropic TTL 跨桥接结算及 cachettl-5.log，a2d794dfbb 的 openai_stream_idle_timeout_test.go，ec4c4d15c4 的输出前限制 | 已有同类实现。需单独验证无首包时切换预算与已输出后失败的精确边界，不能据此关闭整个 45 文件提交。 |

## Ultra Fast 渠道定价

- PricingEntryCard.vue:168–171 在启用倍率的 OpenAI 渠道显示输入框。adminChannelSignals.ts:403–407 要求填写时为有限正数，ChannelsPage.vue:1292–1294 在提交前校验。
- channelFormCodec.ts:99–102、134 处理数字、清空为 null 和编辑回显。frontend/src/types/group.ts:74 定义可空字段，中英文 admin/channels.ts:159 均有标签。
- 在 frontend 运行 `node node_modules/vitest/vitest.mjs run src/features/admin-channels --maxWorkers=3`，输出 `Test Files 13 passed (13)`、`Tests 138 passed (138)`。其中 ChannelsPage.ultrafastPricing.spec.ts 4 项覆盖新增、修改、清空、重新打开、非正数拒绝和按平台控制，channelFormCodec.spec.ts 12 项通过。日志为同目录 ultrafast220.log。测试使用模拟接口。

## 冻结键

- `7b879c56a6002ae985fa535a33939d6f4602c97a` → `0d6235965998da0a8a27b6f0e6caec824475f4074a7978088570632d71a7e36e`
- `8a1315e8ccb60bf4389f6a436deb5447445ac560` → `a791058f9bfac4b0e70b02492f2967d79e461ab88e1d2b19eb7505e7aa8f2fbb`
- `d867299264691b7158451ed547d94657d5da0237` → `34dd9d0d4596e13f119ded91aabbf8301fd9a7df0a087c020b7f018b87c9b293`
- `6107cf17487fe5cb0bd179457ede6b1fe8f7271e` → `7eedc69a47f1dea1fdabcdfb952799fd271dbfba49fd736c93b499f4ecb2b12a`
- `2d20707f16dcd5d2d692a9535370dbbdb9b8b6f0` → `ab71a905e0bd7c6dab6e371abfbbb02d3c7a47596a8ae5a50f1e1c0b44cd3317`
- `b36cb244f32ddeb03f3fd11c52f70aea7f9776f5` → `46bf55944e619e2c699fd2b01a4d5561087c68daa8319074eb9fb9061e46cb35`
- `202e23b2b8ae5984591bda227e4ccb3bf3c2951a` → `9b857c0fbb195b4ba5ce9f1053a24285ea2d56acbdaac6e94139afc79cec7e22`
- `0c4f0acee682292449a5dd3ad7fb1b61f49c4fa5` → `2bbdd62bd84bc5540d21ef4d69489030c76e4770cab18ff92f966d10aa93add5`
