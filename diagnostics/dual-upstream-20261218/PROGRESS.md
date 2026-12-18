任务: 7/8  名称: 双来源补漏与全量验收
状态: doing
已提交: ee8b32dc7e（本地，未推，部分共享协议修复）
已通过验收: make check-docs → Documentation checks passed；前端第三轮全量测试、类型检查、lint、构建和 make test-frontend 均 exit=0；共享协议专项通过
当前失败: go test -tags=unit ./... → wire_gen_test.go provideCleanup 参数不足，另有设置契约、绑定计费和上传路由分类失败（第 1 次）
下一步: 复测上述修复，继续 OAuth Desktop 和重试适配；逐条关闭 W/N 来源台账
不可回退点: c0c7121fcda033db5e46a84cc825c13395de5aa7
