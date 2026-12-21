# 工作流和 JSON 转换复核

- 9e7d776df8、93d72004dc 的 CLA 作业限定 Wei-Shaw/sub2api，只接受 PR 的 recheck 或签署评论，排除 closed。冻结 N 后续 f742d6f152 删除工作流。本站保留限定条件和固定版本的 action，在本分叉不触发。
- 6460a72927 核对 docs-site.yml 所有 checkout、setup-node、pnpm/action-setup 引用的完整提交，分别与 d23441a48e51、249970729cb0、0ebf47130e48 对应。
- b69cf3edc7 的 backend-ci.yml 使用 unit、integration 矩阵，fail-fast 关闭。汇总任务 always() 检查整个矩阵。Git Bash 运行 test "$RESULT" = success，四种输入 success、failure、cancelled、skipped 中仅 success 通过。
- 8e07243493 的 release-docs.yml 和 docs-site.yml 仅按 release 轨道或已校验的发布 ID 选择 EdgeOne。两个 deploy-edgeone 文件与冻结 N 一致。node --test tools/assemble-pages.test.mjs tools/deploy-edgeone.test.mjs 得到 pass 6、fail 0。未发布或运行线上 Actions。
- 9cd1a1eb21、ce7940a900、fa5fcab5f0、87d122ded6 仅涉及赞助 README 和合作图片，保留本站品牌。git diff c0c7121fc 61ae745e1e -- README.md README_CN.md README_JA.md assets/partners 为空。e61fe1658f 只补媒体入口。
- edd313bff8 本地模块名为 github.com/DR-lin-eng/sub2api-no2api。git grep 未发现 backend 的 Go 文件导入旧 Wei-Shaw 模块，899a8c205c 全包单测和集成通过。
- 4f06150164、fa7c26eb69、407f0d2ffb、8b1cf0fa44 的 shared/jsonx 与冻结 N 仅 README 有差异。非零目标交给标准库，解码失败清零后重试，递归类型用 UnmarshalNested。apicompat 等价用例对浮点错误比较数值位和类型。ef7262cff1 在 backend 执行 go test -p 1 -tags=unit -count=1 ./internal/shared/jsonx ./internal/shared/apicompat 得到 0.004s、0.318s，换成 -tags=jsonx_std 得到 0.003s、0.405s。见 codec-270.log。e518af33e3 在两个 Dockerfile 中均先用 tr 将标签中的逗号转为空格。
