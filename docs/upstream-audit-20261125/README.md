# 附录 D 的 82 个文件原始甄别证据（2026-11-25）

本目录保存 [上游能力缺口逐文件甄别](../UPSTREAM_GAP_AUDIT_20261125.md) 的**原始证据链**，用于后续每一批移植时追溯「某文件为什么判为 REAL_GAP / PARTIAL / EQUIV」以及「它依赖哪些本地缺失符号」。

结论汇总见上层文档；本目录只放逐文件原始判定，不做二次解读。

## 文件说明

| 文件 | 用途 |
| --- | --- |
| `verdicts.csv` | **机器可读主表**（82 行）。字段：`Batch,Path,Verdict`。用于脚本复算与汇总 |
| `flat.txt` | 每文件一行流：`verdict \| W路径 \| 缺失率 \| 依赖阻塞 \| 建议动作`。快速检索用 |
| `w-method-gap.txt` | 缺失率原始清单：`缺失率 \t 缺失数/符号总数 \t W路径` |
| `MANIFEST.md` | 批次分配、判定词表、输出格式、断点恢复协议 |
| `batches/batch-01.md` ~ `batch-10.md` | 逐批次完整判定。每文件含：W 能力点清单、L 对应路径与符号名、缺失率分子分母来源、依赖阻塞、建议动作、置信度 |

## 判定口径

| 判定 | 含义 |
| --- | --- |
| `REAL_GAP` | 本地完全没有该能力，必须从 W 移植 |
| `PARTIAL` | 本地有部分，缺具体能力点（batch 文件中逐条列出缺失点及 W 侧函数名） |
| `EQUIV` | 本地已有**另一种实现**，行为覆盖（必须给出 L 文件路径 + 符号名） |
| `N/A` | 不适用（build-tag 替代 / F2 渠道监控冻结范围） |

## 复算方法

候选集口径：W（`Wei-Shaw/sub2api`，SHA `328db26f450edbdf9f8d4344a3ea903ac6396842`）全部非测试 `.go` 文件 1164 个中，映射到本地路径不存在、且该文件内**包级导出符号数 = 0** 的文件，共 82 个（已排除 `internal/web/`）。

路径映射：

```
internal/service     -> internal/application/service
internal/repository  -> internal/infrastructure/repository
internal/handler     -> internal/transport/http/handler
internal/pkg         -> internal/shared
internal/server      -> internal/transport/http/server
internal/config      -> internal/platform/config
```

单文件复核命令（W 侧取原文 + L 侧查符号）：

```sh
git -C <W仓库> show 328db26f450edbdf9f8d4344a3ea903ac6396842:<W路径>
```

> 说明：W 全量符号快照（约 1.2 MB，本地 34761 个符号）属可再生成的派生数据，与本目录证据分开管理，未入库。需要时按上面的映射规则对本地 `backend/` 重新提取即可。

## 使用约定

1. 移植某文件前，先读对应 batch 小节，确认「依赖阻塞」是否已解决；有阻塞不得单文件落地。写入本地前必须先按 [计划文档 §4.1](../UPSTREAM_FULL_PORT_PLAN_20261123.md) 用 `git show <W SHA>:<W路径>` 物化 W 原文，并附「原文行数 / 落盘行数 / 未登记差异行」差异报告。
2. 移植完成后，用 `verdicts.csv` 的反向核对法复验：W 该文件完整符号集（**含方法与私有函数**）在 L 中逐个 grep，未命中数必须等于登记数。
3. 判定需变更（例如确认某 `REAL_GAP` 实为 `EQUIV`）时，同时改 `verdicts.csv` 与对应 batch 小节，并说明证据。
