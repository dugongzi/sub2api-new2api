任务: 8/8  名称: 双上游合入后的逐项验收
状态: doing
已提交: 0e1e659be9（本地，未推）
已通过验收: vitest run src/features/keys/__tests__/KeysPage.spec.ts → 30 passed。go test -p 1 -tags=unit -count=1 -v ./internal/application/service -run GuardianParentAffinity → ok 0.080s。make check-docs → Documentation checks passed.
当前失败: make test-backend → GuardianParentAffinityHonorsRequiredPrivacy/legacy 空指针（第 1 次，专项修复通过）。前端全量 → document is not defined（第 1 次，专项修复通过）。N 待复核 150 条。
下一步: py -3 diagnostics/dual-upstream-20261218/inventory/verify_acceptance.py
不可回退点: c0c7121fcda033db5e46a84cc825c13395de5aa7
