任务: 8/8  名称: 双上游合入后的逐项验收
状态: doing
已提交: 0df4d83c14（本地，未推）
已通过验收: go test -tags=unit -p 1 -count=1 -v ./internal/application/service ./internal/transport/http/handler → focus-375 19.490s、14.282s。go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository → 377、380 定向 14.720s、4.724s。
当前失败: focus-379 → svc.GetPricingFilePath undefined（第 1 次，已修正，复验中）
下一步: Get-Content diagnostics/dual-upstream-20261218/focus-381.log -Tail 8
不可回退点: c0c7121fcda033db5e46a84cc825c13395de5aa7
