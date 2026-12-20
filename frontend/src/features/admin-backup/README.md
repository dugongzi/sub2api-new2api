# Admin Backup

删除与恢复使用确认对话框。恢复密码只保留到确认或取消，归档删除仍需明确确认。

本 feature 的 `BackupPage` 嵌入系统设置的备份页签，当前没有独立 `/admin/backup` 路由。

## 两套接口

| 入口 | 作用 |
| --- | --- |
| [adminBackupDatasource.ts](data/datasources/adminBackupDatasource.ts) | `/admin/backups`：S3 配置、定时计划、备份记录、下载、恢复和异步图片存储 |
| [dataManagementDatasource.ts](data/datasources/dataManagementDatasource.ts) | `/admin/data-management`：备份 Agent 健康、PostgreSQL/Redis 来源配置、S3 profile 和任务协议 |
| [BackupPage.vue](presentation/pages/BackupPage.vue) | 当前页面主要消费第一套接口；持有操作、进度轮询和恢复轮询 |
| [backupStatus.ts](backupStatus.ts) | 两类任务及恢复状态的展示映射 |

`completed` 与 `succeeded` 分属不同协议，`partial_succeeded` 也不能展示成全部完成。分卷下载返回 `parts` 时应保留序号和大小，不假定总有单一 `url`。

## 操作边界

先保存并测试 S3，再配置定时计划或创建备份；创建响应仅代表任务已受理，按记录状态确认最终完成。恢复由页面确认、密码输入、step-up 与后端共同控制；恢复状态独立于原备份状态。离开页面需停止轮询。

图片存储可选择复用备份 S3 的连接信息，但保留自己的 bucket/prefix；这不等同于把图片内容纳入数据库备份。后端入口见 [backup handler](../../../../backend/internal/transport/http/handler/admin/backup_handler.go) 和 [备份服务](../../../../backend/internal/application/service/backup_service.go)。

### 月度归档

在「系统设置 → 备份」的定时计划中选择每月日期或月末。普通保留策略和月度归档分别设置，归档可以永久保留或只保留最近指定份数。关闭归档并保存时沿用上次保存的日期和份数。旧计划打开时默认关闭月度归档。所选日期超过当月天数时按月末计算。归档不占普通保留份数，也不受普通过期天数限制。未显式确认删除归档时，后端会拒绝请求。

后端按计划时区和备份开始日期判断归档。启用或重新启用月度归档时，从当天开始计算，已有归档覆盖的日期不会重复分配。连续启用期间，下一次成功的定时备份会标注上次检查后漏掉的归档日期，最多追溯含当月在内的 12 个月。例如 2 月末漏跑，3 月初的备份可同时标注 2 月末和 3 月 1 日。多个日期共用同一份实际备份，无法据此还原漏跑当天的历史数据。

保存计划通过 `PUT /admin/backups/schedule` 提交 `monthly_archive`，包括 `enabled`、`days`、`include_month_end` 和 `retain_count`。归档份数 `0` 表示永久。列表从每条记录的 `monthly_archive` 显示归档日期和保留策略。确认删除归档后，请求 `DELETE /admin/backups/:id?delete_archived=true`。普通记录使用 `DELETE /admin/backups/:id`。

## 验证

从 `frontend/` 执行 `pnpm exec vitest run src/features/admin-backup`。测试挂载系统设置的备份页签，验证旧计划零值、日期选择、保留份数、归档与普通删除的 HTTP 参数，以及分卷下载和恢复交互。

站间迁移通过 `/admin/site-migration` 单独进入，仅面向完整管理员。页面使用 siteMigrationDatasource.ts 和统一 HTTP client。
