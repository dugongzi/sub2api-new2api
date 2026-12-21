任务: 8/8  名称: 双上游合入后的逐项验收
状态: doing
已提交: e61fe1658f（本地，未推）
已通过验收: 8d57c1dcf6 make test-backend → 0 issues.。899a8c205c go test -tags=integration ./... → repository 58.941s。go test -tags=unit ./... → routes 8.424s。ef7262cff1 go test -tags=jsonx_std ./internal/shared/jsonx ./internal/shared/apicompat → 0.003s、0.405s。
当前失败: Docker 重启时全量复测中断 → exit 125（第 1 次），已恢复服务，分批重跑
下一步: make test-backend，复核剩余 357 条 N 记录
不可回退点: c0c7121fcda033db5e46a84cc825c13395de5aa7
