# W 用量前端三项验收

冻结 W `bbdd6de93857a7c3c1a678488f9a963ba4406896`。本地核对起点 `145d39cac1`，三个来源的前端功能均可闭合。

| W SHA | 本地依据及补丁 | 验收 |
| --- | --- | --- |
| `62f5921c0b450d3973310c5875c1dd340deba64e` | `8b75b31d4c` 的 `admin-usage/presentation/widgets/UsageCleanupDialog.vue` 通过 cleanup 模式、resetFilters 与 cleanupPayload 只带起止时间、时区、用户、密钥、账号、分组、模型、请求类型、兼容 stream 及计费类型。本批修正 UsageFilters，旧 stream 条件能够在选择器中显示，主动切换类型时清除旧值。 | UsageFilters.spec、UsageCleanupDialog.spec 和 UsageCleanupPreview.spec 验证原生压缩、上游模型不匹配和计费模式不会进入清理范围，保留 billing_type=0 和 stream=false。新用例验证 stream=true 后选全部类型不会暗中继续限定 stream。 |
| `5ffae099e34a68c6968e0f80b9ce912c31da9c93` | `8b75b31d4c` 的 UsagePage 传入候选模型，UsageCleanupDialog 保留列表外当前模型。弹窗与确认框共用 cleanupScope，预览与提交共用 cleanupPayload。 | UsageCleanupPreview.spec 真实挂载表单，覆盖打开、编辑、确认、重开、时区及 ID 变化。UsageCleanupDialog.spec 另断言 ws_v2 映射、计费类型和提交内容完全一致。 |
| `b825f226be9efb12760626e8d807d38ab4060582` | `28be79f39c` 的 `keys/presentation/pages/KeyUsagePage.vue` 已在每个帧、延迟和计数循环检查卸载状态与动画版本。本批补齐查询返回及首层 nextTick 的卸载检查，避免已离开的页面重启动画或弹出成功、失败提示。 | KeyUsagePage.spec 原有四阶段用例覆盖首帧前、延迟中、动画中和完成后。新增未完成请求在卸载后成功与失败两项，均不再调度新帧或通知。 |

## 复现与验证

新增测试先行执行，补丁前 `Tests 3 failed | 111 passed (114)`。旧 stream 在选择器中找不到，卸载后成功和失败回调仍各触发一次提示。修复后在 frontend 运行以下命令。

```powershell
.\node_modules\.bin\vitest.cmd run src/features/admin-usage src/features/keys/__tests__/KeyUsagePage.spec.ts --maxWorkers=3
.\node_modules\.bin\eslint.cmd src/features/admin-usage/presentation/widgets/UsageFilters.vue src/features/admin-usage/presentation/widgets/__tests__/UsageCleanupPreview.spec.ts src/features/keys/presentation/pages/KeyUsagePage.vue src/features/keys/__tests__/KeyUsagePage.spec.ts
.\node_modules\.bin\vue-tsc.cmd --noEmit
```

```text
Test Files  13 passed (13)
     Tests  114 passed (114)
  Duration  5.65s
```

三个命令均退出 0。ESLint 和 vue-tsc 无诊断。仓库根目录 `git diff --check -- frontend/src/features/admin-usage frontend/src/features/keys` 退出 0。仅使用测试替身验证请求载荷，没有实际清理任何用量记录或调用真实密钥。
