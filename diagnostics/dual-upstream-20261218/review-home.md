# 首页、登录和用户仪表盘复核

本地基准 d8d2c8bf90，冻结 N bf5be384a8。本轮只改前端。

| 来源 | 实现与保留范围 |
| --- | --- |
| bb1f3f4170 | DashboardPage.vue 首屏加载统计和平台额度，图表、密钥用量、近期请求进入视口后再请求。无 IntersectionObserver 时回退为立即加载，卸载时取消观察。保留本地统计组件。 |
| ac666575f7 | 首页、代码示例和模型展示、英中文案、静态 meta 和 robots.txt、路由 SEO、语言变化和站点设置刷新。转发推荐码和活动参数时使用白名单。保留本地自定义 HTML 清理、iframe 沙箱、紧凑布局及模型广场登录门槛。未改后端 webassets 的服务端首屏注入和独立 KeyUsagePage，不将该提交整项标记为完成。 |
| ff2d396fdc | 页尾入口对未登录访客指向登录页，已登录用户进入权限对应的控制台。注册登录链接保留活动参数，回调及重置密码路径不把 code 当作推荐码。主动清空和退出登录清理本地推荐记录。保留本地注册验证及页面标题的计费模式逻辑。 |

## 验证

从 frontend 运行以下命令。

- `node node_modules/vitest/vitest.mjs run src/common/pages/__tests__/HomePage src/features/dashboard-user src/core/routes src/core/utils/__tests__/referralQuery.spec.ts src/features/auth --maxWorkers=4` 输出 `48 passed (48)` 和 `356 passed (356)`，见 home-1.log。
- `node --max-old-space-size=7168 node_modules/vue-tsc/bin/vue-tsc.js --noEmit` 退出码 0，见 home-type.log。
- `git diff --check` 相关文件通过。

未验证真实 OAuth 服务、搜索引擎抓取或部署环境首屏 HTML。
