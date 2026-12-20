# N #217 剩余九条复核

冻结 N bf5be384a8，本地快照 34eb0a09be。本批对应 eff03a6eaf 和 362bf7f157。工具 schema 主文件与冻结版逐行对照，差异仅为包名、导入及对应符号归属。

| N SHA | 净 diff SHA256 | 本地 SHA | 证据和边界 |
|---|---|---|---|
| d70a23f84b7329ca76dacae590df132993d415fc | 25a4abe74e54fd6087dce9f9016ac82e234d791f90fd74a1ab2123025e5fe796 | 93f63f3612 0ebf743863 fa1d5a1c54 + 本批 | Gemini 4 Carbon 已有回退价、优先价、目录、白名单。本批补映射后 Carbon 的 thinkingLevel、预算转换、显式 effort 优先、带档位 ID 保留上游选择、禁用及默认行为。未连上游发现实时模型。 |
| e677462549985a360fe032d2b66334bbbdfcad12 | ec401b8ae52b9c1482dc1be81862d74d6cb5300746d0256079f9123d7f2d87d7 | 65f357c6c2 b82c419ae3 4f6e6096ab + 本批 | 原来读取会把本地当前时间当作观测时间。本批改为从 Extra 解析，缺失或无效留空。实际探测失败返回 passive 和 quota_refresh_failed，保留旧窗口。前端由独立 OpenAIQuotaResetCell 展示观测时间、未知态及刷新异常，切账号不写入迟到结果。 |
| dd6329b983eb3b3adf61159944d3c3644d14048f | 311ee2d2767f7ac047f7a680d88610b141434b457d8cc71ba240d90b8c2d3f2e | 2f59fb25df | 仅清理 OpenAI 工具 schema 不兼容表达式，保留历史、普通字符串及其他平台。 |
| e0cf4984f0d7c0d54ccb2d36292272a4231c07be | e88676070c2f9869fef9ceaf9f5339086c65ee0858565b13b67478055c897f22 | 2f59fb25df | 删去不支持的 patternProperties 键后，原封闭对象放宽为 additionalProperties=true。 |
| af187f9a50fcae3884875e94338088990dec00f8 | 3f7908a68e0bc42a8099e13f74ae5b2484ebb550c2b402f77dd8c40f8192ad3f | 2f59fb25df | 原 additionalProperties 为 schema 时也按冻结版本放宽，保留合法键及 const/default 数据。 |
| c4ff9b90a917ff8b321a92819d143c969dbb0d82 | 68508cbd264e8f35e80ba8b20861349a21993aa0cb0c408b43972ed2f534a6af | 65f357c6c2 + 本批 | Spark 观测时间先断言存储类型为 string，再按 RFC3339 解析比对 UpdatedAt。覆盖 401、空配额、空窗口均不刷新。 |
| bf3951a59e23974f6efecfe62e835c701e73fa25 | 8efe876b5a52f22d2ae7bc2fcca6f04291faafa5350014200daa229bdb377b5b | 13bb974d51 + 本批 | 监控已有刷新失败豁免。本批接通错误码并验证连续三轮保留 95% 的 7d 观测并维持 degraded。 |
| 6613ced57314baf6f70fe589d295b3982d6d36a0 | 4b7bd6a5c200c9272b641f6a855df696495441efe3d76a3a0476355603dd5be0 | 2f59fb25df | 外层编辑覆盖同起点的嵌套编辑，测试封闭对象、嵌套非法 pattern、不同键顺序与 JSON 有效性。 |
| 9cd1a1eb21e84707685e1998dcb5a3d1ceafae49 | 187505cb0abdb945ff1a80236bf385caa3dd14ccbaff01e68a49e4d9049e2048 | 3de6e59600 | 仅为本地 README 基线。冻结 N 及本地 README.md 均无 DataEyesAI，历史赞助推广不恢复，未改三语 README 或图片。 |

## 验收

- 基线 backend 归档覆盖本批 10 个 Go 文件，Docker Go 1.27.5 执行 `go test -tags=unit ./internal/application/service ./internal/shared/antigravity ./internal/shared/gemini ./internal/shared/geminicli -run "Carbon|Models|GenerationConfig|GeminiThinking|GeminiCompatThinking|OpenAITool|QuotaFetcher|OpenAIUsage|OpenAIPassiveUsage|QuotaRefresh|CodexUsageProgress|CodexProbe|DeriveQuotaCheckResult" -count=1`，service 7.120s、antigravity 0.032s、gemini 0.002s、geminicli 0.006s 均 ok，见 observ217-2.log。
- frontend 执行 `node node_modules/vitest/vitest.mjs run src/features/admin-accounts/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts src/features/admin-accounts/__tests__/AccountUsageCell.spec.ts src/features/admin-accounts/presentation/composables/__tests__/useModelWhitelist.spec.ts --maxWorkers=2`，3 文件 130 通过，见 observ217-fe.log。
- Docker `make check-docs` 输出 Documentation checks passed.，本批 `git diff --check` 退出 0。
- 仅验证本地测试与模拟请求，未跑真实账号额度刷新、在线模型探测或浏览器端到端。未修改 RESOLUTIONS。
- frontend 执行 `node --max-old-space-size=7168 node_modules/vue-tsc/bin/vue-tsc.js --noEmit`，退出 0，见 observ217-type.log。
