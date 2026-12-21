# 文档站和地区静态资源交付复核

冻结 N bf5be384a8。五条来源均已逐一以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始字节复算 SHA-256，与 RESOLUTIONS.json 相符。下表列前 12 位。仅检查本地构建、文件组装和测试替身，未发布页面、上传文件、使用部署令牌或触发远程工作流。

| N 来源 | 摘要 | 结论与本地边界 |
| --- | --- | --- |
| c643c748c7 | fe5360f4e769 | f07dbcb94e 集成构建清单、地区模板、异步就绪检查、启动失败回退和本地资源预算。前端、后端以及发布工作流共用版本目录。保留本地默认关闭且不内置第三方来源的策略，只有部署方批准的 HTTPS 根地址可配置。四份 Compose 文件均传入来源、带宽和并发参数。修复来源列表为空时设置导航仍显示无对应卡片的入口，增加来源白名单、增量保存和无来源回归。未照搬 N 的专用分块校验脚本和默认第三方域名。 |
| 13d0b1fe7c | d8da8b5a95f6 | 登录页按所选资源版本向受限 connect-src 添加对应 assets/ 子目录，不开放整个来源。TestLoginAssetsWithRestrictedConnectSrc 同时断言本地回退、保留原策略和地区隔离。 |
| e24c16ee4a | f2a5f10c8720 | 8e30ad6a9d 集成 VitePress 站点。cb26b55270 的本地工作流将预览、主分支发布和发布版交付分开，推送触发受 PAGES_ENABLED 限制。冻结 N 与本地 docs-site 文件比较仅 README.md 不同。 |
| 067753e542 | 21ad0753892f | .vitepress/config.ts 的 DOCS_BASE 缺省为根路径。检查构建 index.html 含根路径 assets 引用，不使用旧仓库名路径。 |
| 4231acc673 | 402ed03d6acb | 主题 gateway.ts 与 GatewaySetting.vue 和冻结 N 一致。链接传入的网关仅在当前标签页保存，用户手动选择仍可在新标签页恢复。只替换示例文本节点，不收集 API Key。 |

## 复验记录

- 在 docs-site 目录使用已有依赖执行 `./node_modules/.bin/vitepress build`，asset-more-docs2.log 报告 build complete in 4.03s，输出 24 个 HTML 文件。初次从仓库根直接传入 docs-site 参数时 Rollup 无法解析 vue，改用项目自身的构建工作目录通过，无依赖变更。
- `node --test tools/assemble-pages.test.mjs tools/deploy-edgeone.test.mjs` 在仓库根执行，asset-more-node.log 为 6 passed、0 failed。覆盖版本保留、清单及文件一致性、文档根路径、模拟目标与失败处理。部署模块由测试注入模拟命令，未上传。
- Node 读取主题 gateway.ts，使用 docs-site 现有 esbuild 和 Vue，以内存存储模拟读者和链接偏好。首次将 Vue DOM 运行时与简化 document 打包导致缺少 createElement，改为正常加载 Vue、只向主题注入存储和页面替身。asset-more-base2.log 记录 10 项断言通过，包括 HTTPS 子路径和末尾 /v1 归一化、不支持协议及空格拒绝、链接优先且不改持久偏好、清除会话后恢复、首页构建路径。
- 以 e98073da44 叠加三个前端文件，在 frontend 下运行以下命令。asset-more-ui.log 返回 4 files、45 tests passed，5.84s。asset-more-lint.log、asset-more-type.log 均退出 0。Vitest 有 Node localStorage 实验性环境提示。

```sh
./node_modules/.bin/vitest run --maxWorkers=2 src/features/admin-settings/__tests__/SettingsNavigationAndLazyLoad.spec.ts src/core/services/__tests__/frontendAssets.spec.ts src/common/composables/__tests__/useRoutePrefetch.spec.ts src/common/pages/__tests__/HomePageCompact.spec.ts
./node_modules/.bin/eslint src/features/admin-settings/__tests__/SettingsNavigationAndLazyLoad.spec.ts src/features/admin-settings/presentation/navigation/generalAndProductNav.ts src/features/admin-settings/presentation/navigation/types.ts
./node_modules/.bin/vue-tsc --noEmit
```

- 复用 1ed25bda11 的 `go test -tags=embed ./internal/transport/webassets -count=1`，embed-79.log 返回 ok 0.159s，使用当时已有的 dist。与 e98073da44 的 webassets 和 security_headers.go 对比无源码变化，未模拟线上 CSP 或跨域网络。7390b662fd 的 `go test -tags=unit -p 2 -count=1 -v ./...` 中 TestFrontendAssetSettings、TestFrontendAssetOrigins、TestUpdateFrontendAssets 和 TestApplyStaticAssetCacheHeaders 均 PASS，见 unit-proof-163.log。
