# 文档站与网关验证

- 8e30ad6a9d 导入冻结 N 的 docs-site，除本地说明外与 bf5be384a8 相同。pnpm --dir docs-site run build 通过 5.13s，见 docs-site-83.log。包含主题内网关地址校验、根目录资源路径和静态页面。
- cb26b55270 更新发布工作流。拉取请求仅构建，PAGES_ENABLED 控制自动部署，EdgeOne 仅在发布时同步。两个 YAML 文件解析成功，node --test tools/assemble-pages.test.mjs tools/deploy-edgeone.test.mjs 通过 6 项。未发布或运行线上 Actions。
- 0dd6419166 合并网关根字段扫描和 Grok 搜索隔离。ParseGatewayRequest|ServerSideSearch|GrokSearch|GatewayRequestScan|WSImage 在 service 与 apicompat 通过 1.289s、0.019s，见 gateway-86.log。
- b370d920b7 使用 testing/synctest 隔离时间，凭据限流 15 轮通过 1.398s，见 credential-88.log。未改变生产行为。
- 1384db6a05 通过 OpenAIRequestBodyIndex|FunctionCallOutput 专项，service 0.206s、handler 0.036s，见 index-91.log。保留本地入口解析，未将 46 文件的整批优化记为完成。
