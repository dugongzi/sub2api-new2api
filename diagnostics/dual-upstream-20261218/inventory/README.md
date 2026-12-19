# 双来源盘点证据

本目录仅记录来源窗口、历史映射和原始差异摘要。未完成本地行为审查的条目保持 `pending`，`capability_complete=false`。生成脚本不会将来源存在或补丁相同视为本地实现完成。

## 窗口

- W 使用本项目既有 v0.2.29 适配台账的结束点 `b0d971761`，到冻结 `bbdd6de93857a7c3c1a678488f9a963ba4406896`。
- N 使用可验证的代码历史映射点 `5ebba7c028831eb5cbd3d3eedea2ad5464ac266e`，到冻结 `bf5be384a8fe050be86a554b4c9f37468a96f8cc`。
- 本地业务冻结点为 `c0c7121fcda033db5e46a84cc825c13395de5aa7`。

## N 历史映射

本地 `72c9d8065e` 的第二父提交为旧 N `5e97bf0d0e3359df264d9df04ec0b8274b0fd965`，旧 N 确为本地冻结点祖先，但不是当前 N 祖先。当前 N 中相同版本和日期的 `5ebba7c028` 与旧 N 比较，只有 3501 个删除路径，没有新增或修改路径。保留下来的文件内容完全相同。映射 JSON 记录原始 name-status SHA256，TSV 保存全部删除路径。

这能支持以当前 N 的映射点作为保守审查下界，不能证明后续 N 增量已移植。删除路径中若有运行文件，仍须审查其本地保留或移除决定。历史文档中的 N `56cc05d2ff16e5d234dc708b3a85d311c90f0ee2` 当前对象库不存在，未将它当作可直接验证的已覆盖边界。

## 重建

仓库根目录运行 `py -3 diagnostics/dual-upstream-20261218/inventory/build_inventory.py`。脚本使用冻结 SHA，枚举所有普通提交及 PR merge 第一父净 diff，执行 `git diff --no-ext-diff --no-renames --binary` 后对原始输出计算 SHA256。

普通提交为实施条目，PR merge 是审查聚合证据。第一父历史文本方便按能力查阅。脚本对 W/N 相同 SHA 或相同净 diff hash 建立 `duplicate_of`，该字段只说明来源重复。

应在更新语义审查前保留脚本原始输出，后续覆盖决定写入 RESOLUTIONS 并引用实际实现提交和测试。重建脚本会重置自动盘点文件，保留已有 RESOLUTIONS.json。手工审查写入该文件，冻结窗口变化时另建目录。

## 历史 PR 交叉核验

在根目录运行 `py -3 diagnostics/dual-upstream-20261218/inventory/check_previous_prs.py`，输出 [previous-pr-evidence.json](previous-pr-evidence.json)。脚本按合并 SHA、第一父提交及 PR 编号核对 12 月 3 日台账，分别使用历史的 9 位缩写和本轮禁用重命名的 10 位缩写重算 Git 补丁。两种表示会改变 index 行和摘要。

108 个重叠 PR 的两套摘要均匹配。107 个对应本地提交属于业务基线历史，包括 PORT_PROGRESS 单独记录的 #9085。#7672 的两个改动文件在撤回后与合并前完全相同。这里仅确认来源、撤回和提交归属，后续功能审查仍需对照当前代码和测试。

## N 普通提交归属

在根目录运行 `py -3 diagnostics/dual-upstream-20261218/inventory/map_introductions.py`，生成 [n-introductions.json](n-introductions.json)。按 N 第一父链从旧到新遍历，首次可达的节点即引入点。pr 只引用该引入点的合并记录。每条记录保留原始补丁摘要。

- direct 对应 N 普通提交及摘要，shared 指向 W 唯一记录，merge-evidence 只证明所在合并有本地适配记录。
- previous-pr 通过历史 PR 的第二父分支新增范围关联 previous-pr-evidence.json。历史净补丁可能撤回某个中间提交，不能逐个认定已实现。
- previous-W-unreviewed 属于此前 W 历史但还缺少匹配的决策。N-unreviewed 仍需逐项核实。
- 本表不改写 RESOLUTIONS 的能力状态。更新该台账或历史 PR 证据后重新生成。

## 12 月 15 日历史证据

previous-pr-20261215 记录 141 个普通提交，归属 36 个与 N 冻结清单重合的合并。以本地 9e6c823b0f 第二父提交内的 UPSTREAM_PRS.json 为准，核对完整第一父链、PR 编号、第一父 SHA 和 N 净补丁摘要。integration_commit 指向历史集成批次，previous_status 保留当时判定。未据此修改当前能力完成状态。

## N 与本地历史的相同补丁

在根目录运行 `py -3 diagnostics/dual-upstream-20261218/inventory/match_local_patches.py`，生成 [n-local-patches.json](n-local-patches.json)。扫描本地历史合并点至业务基线的普通提交，按 10 位缩写、禁用重命名的二进制补丁计算摘要，再逐字节比对两个提交的原始补丁。共 10 对匹配，其中 2 对是版本文件。后续变更仍须核对，例如 #209 之后本地保留已核实迟到付款的恢复逻辑。

## 上游审查记录

本轮复算 19 个只修改 docs/UPSTREAM 或 docs/reviews 下审查记录的净补丁，另有 d0c232401f 的净补丁为空。保留上游记录的来源 SHA 和摘要，沿用本地部署与验收证据。只关闭这些文件差异，关联的业务变更单独审查。
