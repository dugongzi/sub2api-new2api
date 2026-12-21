# Embedded Web Assets

本包负责把 `frontend` 构建产物嵌入发布版后端，并提供 HTML/静态文件缓存。

| 文件/目录 | 作用 |
| --- | --- |
| `embed_on.go` | release 构建嵌入 `dist/` |
| `embed_off.go` | 非嵌入构建的兼容实现 |
| `html_cache.go` | 注入公开设置后的 HTML 缓存 |
| `static_cache.go` | 静态资源缓存策略 |
| `frontend_assets.go` | 校验构建清单，按地区选择本地或部署方批准的静态资源 |
| `asset_readiness.go` | 异步检查对应版本的 ready.txt，首次检查完成前使用本地资源 |
| `asset_recovery.js` | 首次加载资源失败时尝试回到本站 |
| `asset_limit.go` | 限制本地静态资源传输带宽和并发数 |
| `dist/` | 前端构建输出，不手工编辑 |

前端输出目录由 `frontend/vite.config.ts` 指向本目录。

外部资源默认关闭。部署方通过 `server.frontend_asset_origins` 提供可选 HTTPS 根地址，管理员再按区域选择。版本目录为 `/s2a/<build-id>/`，清单来自与二进制配套的前端产物。可用性探测核对标记内容和跨域响应头，失败时使用本地文件。部署步骤见[文档站说明](../../../../docs-site/README.md)。

`embed_on.go` 的 bypass 清单必须覆盖所有机器协议入口。OAuth2 discovery、token、userinfo 和 revoke 会继续进入 Gin 路由；`/oauth/authorize` 则保留为 SPA 授权页。
