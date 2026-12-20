任务: 8/8  名称: 双上游合入后的逐项验收
状态: doing
已提交: a96cf67a7c（本地，未推）
已通过验收: pnpm --dir frontend exec vitest run --maxWorkers=4 → 642 files 4481 passed。py -3 inventory/verify_acceptance.py → verified resolutions 664 W entries 57 matched test references 189。go test -tags=unit ./internal/application/service -run PreviousResponseNotFoundRecovery -count=3 -v → PASS 0.098s。make check-docs → Documentation checks passed.
当前失败: make test-backend、go test -tags=integration ./... → 旧 WS 测试收到 StatusPolicyViolation（第 1 次），已更新并通过专项，等待全量复验
下一步: make test-backend，复核剩余 426 条 N 来源
不可回退点: c0c7121fcda033db5e46a84cc825c13395de5aa7
