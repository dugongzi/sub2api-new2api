# N #259 未关联提交核对

基准为本地 `7f0788faba`、N 合并 `a00aef401f`、冻结 N `bf5be384a8`。按 inventory/n-introductions.json 的 PR 号筛出 17 条，扣除 RESOLUTIONS.json 已关联的 `2d1c687ce0`、`57ab4844a9`、`366e024adb` 后为 14 条。本轮仅静态核对，未执行行为回归或修改台账。表中 Go 文件默认位于 backend/internal/application/service。

| 源 SHA | 现状和本地证据 | 缺口或需验证的边界 |
| --- | --- | --- |
| bcd9dd4b00、cfdf330e7f | Grok 搜索计数和分组价已存在。backend/ent/schema/group.go:175、grok_search_count.go:24–80、openai_gateway_usage.go:870、openai_gateway_messages.go:2452、backend/internal/shared/apicompat/types.go:688 分别覆盖分组价、JSON/SSE 成功数、结算、流和解码字段。 | 需对解码再重建的响应复测 item 计数为 1 而上游成功数为 3，以及显式 0。字段存在不能单独证明透传。 |
| adf9da5b86 | `9e4ea2cd80` 与 billing_inflight_reservation.go 已有模型估算、固定金额、续期和释放。handler 中 openai_x_search.go:156、openai_alpha_search.go:120、grok_media.go:229 均已接入。 | 保留本地默认 model 模式。既有 inflightonly-3.log 是前批定向测试，未覆盖此提交所有端点。 |
| 8beecca992 | gateway_forward.go:1010 已识别 Fable/Mythos 5.2，upstream_response_model.go:105 解析 usage.speed，gateway_request_speed_test.go 有用例。 | 需确认实际 Fast 结算及 Kimi K3.1 捆绑价，未在本地 backend/resources 找到相应型号。 |
| 47109b5f3a、a969137245 | 前端 useModelWhitelist.ts:148、249 已有部分 GLM/Kimi 型号，后端 gateway_handler_models.go:521–527 仍列 K3、GLM 5.3 和 MiniMax M3 等旧子集。 | billing_service.go 缺少 N 新增的 GLM-5.3-FlashX、Kimi K3.1/K2.7、MiniMax M3.1-Flash 多张回退卡。补齐服务端列表，单独核实 DeepSeek 节假日时段。 |
| 54abec4948 | billing_service.go:795–800 的 kimi-k3 仍为 SupportsCacheBreakdown=false。2225、2235 的边际分段仍调用 CalculateCost。 | 补 K3 的 5m/1h 写入价及 K3.1 两档。核对分段时关闭目录阶梯，避免重复加价。 |
| a7178ff515、2384006fd5 | ModelWhitelistSelector.vue:217 已有 DeepSeek。upstream_models.go:522 调用 account.go:2038 的 GetOpenAIFormatBaseURL。 | 本地在 Anthropic 模式优先供应商默认地址，未看到 N 的自定义中转地址去掉 /anthropic 后保留原主机逻辑。需验证 relay、尾斜线和空地址。 |
| 411b043ccc、08d5d0e4a6、4392506d0c、ac8c07f45e | 冻结 N 的 application/billing/billing_cny_pricing.go 和 application/settings/setting_cny_pricing.go 存在。本地 git grep cn_model_cny_pricing_enabled HEAD -- backend frontend/src 无命中。 | 缺少人民币开关和价卡、DeepSeek 默认价和部分覆盖、并发保存、MiniMax 覆盖后优先级重算及设置契约。人民币数字直接计费会影响现网费用，需明确默认行为并验证。 |
| 103bf0905c | channel_plaza.go:61 有 Currency 字段，frontend/src/features/model-plaza/presentation/utils/plazaPricing.ts:441–475 已按货币分组比较。 | 尚未核实人民币价卡到广场和可用渠道的赋值与展示，依赖上述计费开关。 |

## 冻结键

下列 SHA 和净差异哈希来自 inventory/n-introductions.json，供按提交复核。

- `bcd9dd4b00dfaf1b2cf75b26bf21bdbf4d0a6f4b` → `a76c9b4b571047856b0795702f26c4b1f4e17d19420cb82f0cf004b990d571e5`
- `adf9da5b86c75ae434e1b75a21d50ff2a5898907` → `2d7550a2c8398c51eb0f2213bd34b7caa49b77de17a8d5f4f27876a3187484ce`
- `8beecca9926406217d58a8ed529f3584aa5f57a9` → `071e224d485829545bd9883720b083a5556b96d37fcb069adecb68264b14fd98`
- `47109b5f3ad062e2e76e4cb0b06688328f96834f` → `4a64ad2b6d2f5ecfb576ba0fd21500354a6449be57792cf5226fd93e019cb22b`
- `a9691372450def654a9749abc4b2201d09562a82` → `0a7b9f5ff77917c75a1205964d35e8b1c6a17aa8abee5511731b89c98f895431`
- `cfdf330e7f7cb13621753e3aeea7ed08149d4cf8` → `3ce5d00c6206f9158aa4d0ad81f8ca11959e14754c1d7557429be89e304d7eb3`
- `54abec4948c65762337199da2e6127310130b8e6` → `59f79d49f2f24a4eaeb1f2be8d33c863914d21db508c7fd6c5ee8e7ad0394b1a`
- `a7178ff515b398e206ee142eee808425223f7508` → `245f9f1f84d927871efc0271974e0277e214809b137d1b418be16b938607b2cd`
- `2384006fd512a44545580f9e51c8f910c5820b16` → `a6737a226ca5558bb527a9bc6972864bdc66e438f6737583846b0c084fc241f5`
- `411b043ccc5b4a05aec2e65ec9b0c2cf00a97cca` → `9a5ece916ffce0dc38df6ad71af151c012e3ad098ae86da968a399a4422d6c08`
- `08d5d0e4a6955cc5c5ad022512e775b425520bd8` → `e3ade4ec5d4a6aed24634ab9a8dd19125b1d28a998aeb4db95771f83b49d7d5c`
- `103bf0905cdd0cda691b6cc6328552872f8cd048` → `e22491d52cc32342182278cab4b672cd0a3aa4c95ec8c0b8bd1761c803dabef7`
- `4392506d0c3aba51ffc44f7b7069a131b71b2acd` → `86022114c433296ac6187718c2a22fec600b4a57b2a2c4570f5ac5441a91caea`
- `ac8c07f45e2e124b5b2b3601859e61ea97b5ee8d` → `dba2ba70bbe0fc83ea046d2d4f4a22f622617d881c18a0671cf47a3dee85256f`
