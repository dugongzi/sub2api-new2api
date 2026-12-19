任务: 7/8  名称: 双来源语义核验及后台任务验收
状态: doing
已提交: 6a1d381d5e（本地，未推）
已通过验收: make test-backend → 0 issues；make test-frontend → 退出 0；pnpm run build → built in 57.30s。此前全量证据见 README 第 7 节。b000cdfbb1 上 go test -p 1 -tags=unit ./... → service 313.226s，go test -tags=integration ./... → repository 61.055s，docker build → #45 DONE 9.9s
当前失败: 无未修复的已运行测试失败。混合版本与故障回退演练通过，来源核验尚未完成
下一步: 优先核对 N #256 和 #257 的 125 条未直接映射提交，对照本地历史暂缓台账
不可回退点: c0c7121fcda033db5e46a84cc825c13395de5aa7
