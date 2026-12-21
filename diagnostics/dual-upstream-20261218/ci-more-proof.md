# N 构建、部署和目录差异复核

冻结 bf5be384a8，本地对照 4aefbc6350。按每个 SHA 执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，原始字节的 SHA256 与 RESOLUTIONS.json 完整值 25/25 一致。下列摘要显示前 12 位。文档站三项另见 asset-more-proof.md。

## 构建与依赖 13 项，58386c47b5 和 68f64399bc 保留，其余 11 项可按适配关闭

| N | 净差异 | 本地依据 |
| --- | --- | --- |
| 36f6848fb5 | 15703d8922b1 | a1b5083f34 在 release.yml 使用 merge-multiple，release_matrix.py 按平台收集并校验产物。保留本地 Simple Release 配置生成器。 |
| 58386c47b5 | e70fe7b2e190 | a1b5083f34 从相同源提交派生目标矩阵，Go 缓存按平台、模块摘要与源提交恢复和保存，发布阶段不再编译。保留签名更新流程。0e1e659be9 启用 enableBuild: false，保留构建前 vue-tsc -b 与独立类型检查。 |
| 2e06dbdc10 | 1bde24473b36 | b97b1fd433 的 http_upstream_tls_reconnect_test.go 与此来源无差异，负载用例为 10 秒。backend-ci 通过 setup-go 内建缓存，release 的 cache/restore、save 固定在来源的 55cc8345863c。 |
| b4309a3355 | 373a26e711e5 | b97b1fd433 的 backend-ci 并行 unit、integration 并要求两者成功。run-go-tests.sh 按标签枚举 TestGoFiles 和 XTestGoFiles，重型单测包默认四片，集成测试不分割单包。 |
| 202e23b2b8 | 9b857c0fbb19 | 3de6e59600 使用 Go 1.27.5，backend/go.mod、backend-ci、release、security-scan 都高于来源 1.27.4。 |
| ddb7eac633 | a98487de568c | 同上并检查 DEV_GUIDE.md、根和 backend、deploy 三处 Dockerfile 均为 1.27.5。 |
| e257b78117 | a98487de568c | 与 ddb7eac633 全摘要一致，复用同一组八处校验。 |
| a293214977 | a98487de568c | 与 ddb7eac633 全摘要一致，复用同一组八处校验。 |
| 6529252d20 | 8319cadd9116 | 149f6ab669、0c5dcfd44a 在 deploy 的默认、dev、local、standalone 四份 Compose 均转交 SIMPLE_MODE_AUTO_CREATE_DEFAULT_GROUPS。 |
| 1d54a38020 | 6c7f1bc76e13 | 上述四处默认展开均为 `${SIMPLE_MODE_AUTO_CREATE_DEFAULT_GROUPS:-}`，未设置时保留 YAML 决策。 |
| 7b879c56a6 | 0d6235965998 | 2f4a41cb8e，本地 pnpm-workspace.yaml 覆盖低版本，pnpm-lock.yaml 实际解析 follow-redirects 1.16.2。 |
| ee61187d14 | db622afbaeb6 | frontend/pnpm-lock.yaml 的 vue-i18n 和 @intlify/message-compiler 均为 11.4.25。 |
| 68f64399bc | 8551c91c5d32 | frontend/package.json 与锁文件采用 DOMPurify 3.5.1，高于来源 3.5.0，0e1e659be9 将工作区和锁文件覆盖门槛同步为 3.5.0。前端三项依赖另有 front-287.log 的全套 4489 项回归。 |

## 可关闭文档差异，保留本地证据的 6 项

| N | 净差异 | 取舍 |
| --- | --- | --- |
| 83c1e1b34e | f8738708a8ff | review271.md 记录 61dc2d3297 创建并发限制和鉴权 /keys/client-ip，服务、handler 和 routes 各自验收。 |
| 0b52c3c5e3 | 95c31141d222 | review271.md 记录 40e5d6b962 的 SSE 读取泵、队列预算、缓冲所有权及测试边界。未把来源的全路径结论移入本地。 |
| 52bb47c981 | 65d0e5105079 | review265.md 和 1be6b41d37 的 shared/jsonx/README.md 说明标准库回退标签 jsonx_std，保留本地协议审查。 |
| d93ff7ad78 | 7294be132065 | review232.md 记录 0dd6419166 的根字段扫描及 gateway-86.log，未引用 N 的性能数字作为本地结果。 |
| 02daf33f46 | ea7492c4989f | 本地 docs/CODE_MAP.md 的 Command Code/Cline 与新增平台条目、internal/domain/platforms.go 和 service 的 model_routed_provider_catalog.go 对应实际分层。 |
| d41a8f1718 | b15f73ddb099 | de1d893da6 的 deploy/README.md 和 docs/REQUEST_LIFECYCLES.md 说明探测参数、前导心跳和已提交响应处理。TCP 探测本地默认开启，与来源默认关闭不同。 |

## 保留决定与未闭合范围

| N | 净差异 | 边界 |
| --- | --- | --- |
| 704e2aa7a8 | 14d83b20af46 | 依 b3125565e1 的 review-finish.md 保留入库台账与脚本，git check-ignore 确认运行日志排除。未启用自动归档工作流。仅作保留决定。 |
| 27f8f07cee | 44731498fe36 | 保留本地应用层、模块及 Wire 图，未搬迁 N 的整批领域包。跨包改动不能按目录重排直接标能力完成。 |
| 147516ecfe | 214951994461 | 保留本地预处理和 HTTP、WS 计费分层，未直接移植 74 文件的转发阶段拆分。 |
| 2e9fd60612 | d6c156ca672c | de1d893da6 的账号目录说明和应用层 README 已有局部说明，但未逐项覆盖方舟撤销、视频按量、余额刷新与编辑器开关。 |
| b67923d8c8 | 13962362f028 | e342d64bb2 保留本地风控引擎编辑，RiskControlPage 15 项通过。来源还含账号面板与独立 moderationEngineDrafts 断言，未据页面通过推定等价。 |
| d5c31b059c | 4dedf00a1260 | 含协议生产代码和回归用例，review227.md 对上下文及升级行为仍有保留，不能作为纯文档批次关闭。 |

## 验证

Windows 首次缺少 PyYAML，临时依赖安装在工作区内。Windows 上运行 unittest 出现 Bash 子进程、临时目录和 Linux 可执行位断言失败。改用 python:3.12-slim 只读挂载仓库，在 Linux 执行如下命令。

```sh
bash -n backend/scripts/run-go-tests.sh
python -B -m unittest discover -s .github/release-tools
```

两次 Linux 复跑均通过，ci-more-linux.log 记录 Ran 12 tests in 0.779s，OK，最后复验 Ran 12 tests in 0.891s，OK，退出 0。v9.8.7 与 9.8.6 的差异为手动旧标签测试夹具预期警告。未运行线上 Actions、发布镜像或部署 Compose。

afaa22d1da 在 Node 24、pnpm 11.17.0 下执行 pnpm --dir frontend install --frozen-lockfile、make test-frontend、pnpm --dir frontend run build、pnpm --dir frontend exec vitest run --maxWorkers=3。front-306.log 记录 644 文件、4496 项通过，命令链退出 0。
