# P6 G8 子任务报告：admin-groups 手工模型白名单

> 本工作树原先未找到 `p6_G8_report.md`；此文件为本次按要求补建的子任务记录。既有 `frontend/PORT_MAP_G8.md` 映射内容保留，仅更新本子任务涉及的状态与汇总。

## 范围

- 分支：`p6/g8`
- 冻结上游：`328db26f4`
- 限定范围：`admin-groups` 手工模型白名单 create/edit 前端闭环；未修改后端、`docs/PORT_PROGRESS.md` 或其他 feature。
- 实现提交：`64c122989f7d10392221cb53d68734ca13c73fe2` (`feat(admin-groups): 完成手工模型白名单编辑闭环`)
- 提交内容：15 个 feature 文件，922 insertions(+), 5 deletions(-)。

## 实现与覆盖

- 新增独立 `groupModelAllowlist` resolver/state；手工输入会 trim，空值返回 `empty`，saved/current 项大小写不敏感重复返回 `duplicate`，允许 `*` 位于任意位置，成功项追加并选中。
- create/edit 分别拥有 allowlist 状态和自定义输入错误状态；候选读取走 `/admin/groups/:id/model-allowlist-candidates`，统一经 `core/networks/client.ts` datasource。
- `models_list_config` 继续使用旧 models-list state 和候选接口；`model_allowlist` 独立 hydration、selection、reset 与 payload，未合并或互相覆盖。
- 共享 create/edit 表单接入 allowlist widget；加入中英文文案、空白选择提交校验及 helper、widget、controller payload 和候选 datasource spec。

## 验证

在 `frontend/` 执行：

```text
corepack pnpm@11.17.0 exec vitest run src/features/admin-groups/__tests__/groupModelAllowlist.spec.ts src/features/admin-groups/presentation/widgets/__tests__/GroupModelAllowlistFields.spec.ts src/features/admin-groups/__tests__/groupEditorControllers.spec.ts src/features/admin-groups/__tests__/adminGroups.modelAllowlistQueries.spec.ts

Test Files  4 passed (4)
Tests       24 passed (24)
Duration    2.69s

corepack pnpm@11.17.0 run typecheck
$ vue-tsc --noEmit
exit code: 0
```

## 已知边界与剩余范围

- 本子任务遵守“不改后端”。当前 L 后端 `normalizeGroupModelAllowlist` 只接受末尾 `*`；前端虽按冻结 W 行为允许任意位置 `*` 输入，但内部位置通配符提交 create/update 会被服务端以 400 拒绝。因此前端交互已实现，**任意位置通配符的持久化仍有后端契约缺口**，本报告不声称该特例已端到端完成。
- G8 映射总计仍为 304 项：完成 46、部分完成 42、跳过 21、未核对 195。其他 feature、跳过项及未核对项均不属于本次子任务，也未声称 G8 全范围完成。
- 没有开始或暗示 I2 工作。
