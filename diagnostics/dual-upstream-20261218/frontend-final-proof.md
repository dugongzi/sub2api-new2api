# W 支付标题、用量清理和 CC Switch 导入验收

冻结 W `bbdd6de93857a7c3c1a678488f9a963ba4406896`。本地比较点 `1ce197a149`，已有实现来自 `8b75b31d4cfdd5a34914b3ef54a87beb90d7ad94`。以下三项在本轮补丁后可闭合，未改 UsageTable。

| W 来源 | 逐项依据 |
| --- | --- |
| `b4174c706ce874830813154ebfb16974d82a14e2` | `core/routes/index.ts` 的 /payment/result 使用 payment.result.title。中文「支付结果」、英文「Payment result」。payment-result-title.spec.ts 的 2 项断言检查路径与标题 key、两种语言与成功、订阅成功、处理中和失败状态文案分离。PaymentResultPage.spec.ts 另有 16 项状态回归。本项没有生产缺口。 |
| `5a98decdb423ffeb9b4109d90c5c9f6abbc423e3` | UsageCleanupDialog 的 cleanupScope 同时用于预览和确认，按实际提交的请求类型、旧 stream 标志和计费类型展示，0 与 false 均有效。本地旧实现遇到未知计费类型只显示 unknown。本轮恢复 W 的数字回退，新增 billing_type=7 断言，检查两处预览及最终提交一致。UsageCleanupPreview.spec.ts 10 项、UsageCleanupDialog.spec.ts 5 项。 |
| `7c8c0d7df849d7de3380364f8b52b977c6c04b1c` | KeysPage 和 core/utils/ccswitchImport.ts 已按复合分组选择 Claude、Codex HTTP 和 Gemini，保留路由方案优先。原页面用例仅检查选项。本轮扩展为 3 项实际点击断言，检查选择前未打开、选择后仅打开一次、选择器关闭、应用和端点正确。Claude 与 Gemini 无 Codex 配置，Codex 的 provider 配置明确关闭 WebSocket。KeysPage.spec.ts 30 项、两个 ccswitchImport 测试文件 28 项。 |

## 验证

增加测试后先跑专项，得到 `Tests 1 failed | 90 passed (91)`，仅 billing_type=7 的确认文案不一致。修复后在 frontend 执行以下命令。

```powershell
.\node_modules\.bin\vitest.cmd run src/core/routes/__tests__/payment-result-title.spec.ts src/features/billing/__tests__/PaymentResultPage.spec.ts src/features/admin-usage/presentation/widgets/__tests__/UsageCleanupDialog.spec.ts src/features/admin-usage/presentation/widgets/__tests__/UsageCleanupPreview.spec.ts src/core/utils/__tests__/ccswitchImport.spec.ts src/core/utils/__tests__/ccswitchImport.antigravityUrl.spec.ts src/features/keys/__tests__/KeysPage.spec.ts --maxWorkers=3
.\node_modules\.bin\eslint.cmd src/features/admin-usage/presentation/widgets/UsageCleanupDialog.vue src/features/admin-usage/presentation/widgets/__tests__/UsageCleanupPreview.spec.ts src/features/keys/__tests__/KeysPage.spec.ts
.\node_modules\.bin\vue-tsc.cmd --noEmit
```

```text
Test Files  7 passed (7)
     Tests  91 passed (91)
  Duration  4.53s
```

三个命令均退出 0。ESLint、vue-tsc 无诊断。KeysPage 的既有请求失败场景输出预期 stderr。仓库根目录 `git diff --check -- frontend/src/features/admin-usage/presentation/widgets/UsageCleanupDialog.vue frontend/src/features/admin-usage/presentation/widgets/__tests__/UsageCleanupPreview.spec.ts frontend/src/features/keys/__tests__/KeysPage.spec.ts` 退出 0。测试使用模拟接口和 window.open，不实际清理记录、支付或打开桌面客户端。
