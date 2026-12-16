任务: 8/8  名称: 上游 v0.2.29 本地集成
状态: done
已提交: 13bb974d5（本地，未推）
已通过验收: go test -mod=mod -tags=unit ./... → 80 个包通过；go build -mod=mod -o /tmp/sub2api ./cmd/server → 0；vue-tsc --noEmit、eslint .、vite build → 0；vitest run → 4213 passed；bash tools/check-docs.sh → Documentation checks passed.；PostgreSQL 17 最小表迁移 389、390 重复执行 → providers=2, remaining=7
当前失败: 无。未执行真实供应商端到端测试及完整集成测试。
下一步: 无自动推送或发布计划
不可回退点: 9ef4a3ff1
