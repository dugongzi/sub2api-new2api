任务: 7/8  名称: 双来源语义核验及后台任务验收
状态: doing
已提交: 2781de4126（本地，未推）
已通过验收: make test-backend → 0 issues；go test -tags=unit ./... → service 312.777s；go test -tags=integration ./... → repository 61.809s；make test-frontend → 343 passed；pnpm run build → built in 1m 16s；docker build → #45 DONE 9.5s
当前失败: 无未修复的已运行测试失败。混合版本与故障回退演练通过，来源核验尚未完成
下一步: 核对 PERF_REVIEW.md 的模型目录、连接池和账号用量缓存差异
不可回退点: c0c7121fcda033db5e46a84cc825c13395de5aa7
