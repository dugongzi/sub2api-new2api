# Sub2API 文档站

面向 API 调用方的公开文档站由 [VitePress](https://vitepress.dev/) 生成。文档不会编入 Sub2API 二进制或业务镜像。

## 目录

| 路径 | 内容 |
| --- | --- |
| `index.md` | 首页 |
| `guide/` | 概览、快速开始、认证、流式响应、错误处理 |
| `api/` | 网关端点参考 |
| `clients/` | Claude Code、Codex CLI、Gemini CLI 和官方 SDK 的接入方式 |
| `admin/` | Admin API 概要 |
| `.vitepress/config.ts` | 导航、侧边栏、搜索和站点路径 |
| `.vitepress/theme/` | 主题样式、端点标签组件和网关地址替换 |

## 本地预览与构建

```sh
pnpm --dir docs-site install
pnpm --dir docs-site run dev      # 本地预览
pnpm --dir docs-site run build    # 输出到 docs-site/.vitepress/dist
```

也可以从仓库根目录执行 `make build-docs-site`。

## 部署

构建产物位于 `.vitepress/dist`，按站点根路径提供静态文件。与应用静态资源共用域名时，使用[合并脚本](../tools/assemble-pages.mjs)组装独立输出目录。部署前核对站点域名、网关地址和资源路径。

设置仓库变量 `PAGES_ENABLED=true` 后，main 的站点和前端改动触发 Pages 构建。发布成功后复用 Release 的 frontend-dist。配置 EDGEONE_PROJECT 和 EDGEONE_API_TOKEN 后仅发布事件同步 EdgeOne。拉取请求只做构建验证。

## 编写约定

- 示例中的网关地址统一写 `https://api.example.com`。读者在侧边栏填入自己的地址后，页面上的这个占位符会被替换。链接后加 `?base_url=https://你的域名` 可以预先填好。来自链接的地址只在当前标签页有效，且只接受不含 shell 特殊字符的 http(s) 地址。
- 示例中的 Key 写 `sk-your-api-key` 或环境变量，不要写入真实凭据。
- 端点行为以 `backend/internal/transport/http/server/routes/gateway.go` 和对应 handler 为准。路由或响应格式变化时，在同一个改动里更新这里的页面。
- 本站只写调用方需要的内容。部署、架构和运维专题留在 `docs/`，需要时从页面链接过去。
- 新增页面后在 `.vitepress/config.ts` 的 `sidebar` 中登记。
