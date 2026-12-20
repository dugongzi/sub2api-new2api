# 双上游前端剩余来源复核

冻结 N `bf5be384a8`，本地比较点 `14dff12661`。表内 SHA 是此次修改前已存在的本地依据。未提交工作区的补丁没有先行指定 SHA。两个改派条目的实施与验收由主代理记录。

| 来源 | 已有本地依据 | 本批变化与边界 |
| --- | --- | --- |
| `5a4f95abbf` | `8563fa7d5a` 侧栏、搜索与浮层，`359ac3077f` 商务概览，`c90f0373c1` 订阅入口，`362bf7f157` 账号向导，`b5161c1514` 紧凑账号投影 | 诊断页按 1000 条、最多 50 页遍历并去重，保留 compact 投影、搜索和结果分页。沿用现有单数 `subscription_enabled`、站点计费模式与用户路由守卫。没有新增复数设置、覆盖本地管理端路由或重写账号表单。 |
| `ee3fc704d2` | `51a021fd50` 运营详情返回，`d33dbea404` 代理出口信息，`1dd0e45c5c` 用量压缩字段 | 引入运营分区折叠与锚点导航、代理工具栏与列偏好、用量筛选和图表折叠、分组浮动操作菜单。保留时区转换、筛选后翻页重置、原生压缩筛选、账号成本、简易模式权限边界。没有覆盖本地运营日志详情。 |
| `cc81b98492` | `9e8d6dfd3a` 返佣线下提现，`25bdd7a71b` 设置导航 | 返佣看板与独立配置页改由主代理处理。原本的提现保护不代表看板已实现。 |
| `4ec5728811` | `fa345614e8` OAuth 图片冷却，`d0630242e5` 渠道币种，`3b68b2f10e` 时间定价，`47a098f819` 订阅操作，`2564d05dc4` 压缩过滤，`9e8d6dfd3a` 归档，`24c68ed9e9` 用户表格，`c97271b27a` 密钥限制 | 补齐自定义分页选项、移动页标题、可点击余额详情、语言切换无障碍标签、平台分组徽章、备份恢复与删除确认框、管理密钥本地时间回显。保留原有 step-up 和归档删除参数。此来源横跨 165 个前端文件，未逐项重写所有卡片与样式。本地管理密钥 DTO 没有 N 的 `full_access`、`resource_rules`，未引入对应的服务端协议、资源规则编辑或等价鉴权。未改账号、返佣、后端。 |
| `0358840d2d` | `362bf7f157` 账号编辑完整详情，`ef0a97ca38` 用量请求复用 | 账号侧栏和列表改由主代理处理，本批不以详情加载代表侧栏验收。 |
| `0d41f2a1f2` | `1b79f86b1e` 账号排除及策略证据，`aed68d70f2` 状态辅助函数 | 风控配置增加保存前校验、错误标签定位、严格/均衡/宽松阈值、放弃草稿确认与恢复。排除账号概览只读已存值。图片列表采用稳定 ID，清空后拒绝过期读取。状态轮询隐藏暂停、回前台刷新并防止轮询重叠。保留本地双引擎和排除账号协议，沙盒仍在基本设置，未逐一拆出上游的全部子页，放弃草稿使用浏览器确认框。 |
| `2e86e58be4` | `d1e21dc8aa` 媒体工作室，`d1f016545c` 对话本地化，`362bf7f157` 账号翻译拆分 | 补上 MediaStudioMessageList 渲染入口安全断言，同时验证原有 DOMPurify 检查及动态翻译。沿用 accounts.setup.ts 拆分，无需为行数限制再拆 CRS 文件。Go 格式不在前端范围。 |
| `e80de4ea2b` | `d1e21dc8aa` 托管密钥，`41b4643276` 本地订单，`c97271b27a` 密钥限制 | 订单、密钥和错误请求表格增加移动卡片。保留本地选择回调、跨页选择、分组绑定详情与托管密钥只读判断，不按用户自取的 Media Studio 名称误判。桌面表格保留。 |

## 验证

在 frontend 下执行以下命令。

- `pnpm.cmd exec vitest run src/features/admin-groups src/features/admin-ops src/features/admin-usage src/features/admin-proxies src/features/keys src/features/usage src/features/billing src/features/admin-risk-control src/__tests__/dynamicHtmlSecurity.spec.ts src/__tests__/dynamicLocaleMapping.spec.ts src/features/admin-backup src/features/admin-state-diagnostics src/features/admin-settings/__tests__/adminApiKeyVoucherPermission.spec.ts src/common/widgets/data src/common/widgets/layout --maxWorkers=4` → Test Files 179 passed (179), Tests 1119 passed (1119)
- `pnpm.cmd run typecheck` → vue-tsc --noEmit，退出 0
- `pnpm.cmd exec eslint` 定向检查上述功能目录变更的 TS/Vue 与共用控件、语言文件及安全断言，退出 0。共用 admin/overview.ts 中的两行翻译与返佣同文件，未纳入该次定向 ESLint。

仓库根目录 `git -c core.safecrlf=false diff --check -- frontend` 退出 0。Docker golang:1.27.5 运行 `make check-docs` 输出 Documentation checks passed. 未在实际移动浏览器、真实支付或备份恢复环境执行端到端验证。
