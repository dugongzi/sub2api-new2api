# 源仓库差异盘点与审查覆盖度（2026-11-23）

本文件回答一个问题：**本地（L）与源仓库（W）现在还有多少不一致，哪些被验证过，哪些完全没碰过。**

它不含承诺，只含三类状态：已审、已登记未审、完全未知。任何一条「已审」都必须带可复跑的命令与原始输出；没有命令的一律归入「已登记未审」或「完全未知」。

配套文档：`UPSTREAM_SOURCE_SYNC_PLAN_20261123.md`（作业单，按批次移植）。

## 1. 冻结基准

```text
W = 328db26f450edbdf9f8d4344a3ea903ac6396842   Wei-Shaw/sub2api（源仓库，v0.2.24，2026-11-20）
N = 56cc05d2ff16e5d234dc708b3a85d311c90f0ee2   DR-lin-eng/sub2api-no2api（直接上游）
L = e736b5393（sync/from-source-20261123 起点 708b2a21f + 批次 1 与档位修复）
祖先 = 530c5e3a4f9c73ca2b0881191d0ef8e0d82c5484
```

复现：

```powershell
git rev-parse 328db26f4
git rev-parse HEAD
git rev-parse upstream/main
git merge-base 328db26f4 HEAD
```

## 2. 差异规模实测

```powershell
$mb = (git merge-base 328db26f4 HEAD).Trim()
git rev-list --count "328db26f4" --not "$mb"          # W 独有提交
git rev-list --count "HEAD" --not "$mb"               # L 独有提交
git rev-list --count "upstream/main" --not "328db26f4"   # N 独有（W 没有）
git rev-list --count "upstream/main" --not "708b2a21febff96174afb595f3c69c0dbb762c95"  # L 落后 N
git diff --stat "$mb" "328db26f4"                     # W 侧改动量
```

2026-11-23 实测输出：

```text
W 独有提交                     328
L 独有提交                    1202
N 独有（W 没有）              1242
L（708b2a21f）落后 N           387
W 侧改动            533 files changed, 37730 insertions(+), 2618 deletions(-)
                    其中 新增 142 / 修改 391 / 删除 0
```

W 独有改动的目录分布（文件触碰次数）：

```powershell
git log --format="" --name-only "328db26f4" --not "$mb" |
  Where-Object { $_ -ne "" } |
  ForEach-Object { ($_ -split '/')[0..2] -join '/' } |
  Group-Object | Sort-Object Count -Descending
```

```text
535 backend/internal/service
101 backend/internal/pkg
 61 backend/internal/handler
 56 backend/internal/repository
 30 frontend/src/components
 26 frontend/src/i18n
 23 backend/internal/server
 18 frontend/src/views
  7 backend/cmd/server
```

「不一致」有两个独立来源，必须分开看：

1. **W→N 改写**：N 合入了 W 的提交，但改写了部分语义（例：`b9924475d` 把「档位只降不升」改成「无条件采信上游」），L 从 N 继承改写。
2. **N→L 滞后**：L 当前落后 N 387 个提交。

因此「W 有、L 无」不等于「N 没有」；三者必须分别取证。

## 3. 已审项（有命令、有输出）

### 3.1 OpenAI 档位只降不升

状态：**已移植并验证**。提交 `4092ba060`。

| 项 | 内容 |
| --- | --- |
| 基准 | W `service_tier_billing.go` + `openai_gateway_usage.go:199/243` |
| 本地 | `openai_gateway_usage.go:147-211`（`resolveOpenAIBillingServiceTier`） |
| 矩阵对比 | 40 组（20 档位组合 × apikey/oauth），34 组完全一致 |
| 6 组差异 | 4 组为 `nil` vs `""`（本地后续归一为 `""`，入库等价）；2 组为大小写（真实路径已由 `normalizeOpenAIServiceTier` 归一，不可达） |
| 单测 | 16 个用例全 PASS |
| 真实上游 | usage_logs 156/157/158：`flex` 请求记 `flex` 收 0.5x，`priority` 请求先降后记 `default` |

复现矩阵的命令见 `docs` 外的临时脚本（`%TEMP%\svc-tier-cmp`），核心为 W 与 L 两个逐字副本对同一输入表求值。

### 3.2 已证伪与勘误

| 编号 | 曾作出的错误结论 | 实际 |
| --- | --- | --- |
| E1 | 「该文件在 `--all` 全部历史中从未存在」 | `--all` 含 `wei-shaw-tmp` 远程 ref，会命中 W 自身历史。正确表述：仅 W 远程 ref 存在，L/origin/upstream 三条线均无 |
| E2 | 「差异只在 OAuth 账号上产生金额差异」 | apikey 同样有 3 种差异组合，方向为本地多收费 |

## 4. 已登记但未审查（有符号计数，无逐 hunk 判定）

计划文档第 3 节的 8 个符号，2026-11-23 复测（`git grep -l <符号> <rev> -- backend frontend/src`）：

| 符号 | W | N | L | 状态 |
| --- | ---: | ---: | ---: | --- |
| `force_openai_fast` | 22 | 0 | 23 | 批次 1 已移植 |
| `free_openai_fast` | 21 | 0 | 23 | 批次 1 已移植 |
| `force_openai_ultrafast` | 23 | 0 | 0 | 未开始（批次 2） |
| `ultrafast_multiplier` | 16 | 0 | 0 | 未开始（批次 3） |
| `ReasoningEffortMultiplier` | 36 | 0 | 0 | 未开始（批次 5，语义待核） |
| `VertexUpstreamPriceMultiplier` | 6 | 0 | 0 | 未开始（批次 4） |
| `gemini_cached_contents` | 8 | 0 | 0 | 不属本分支（批次 6） |
| `channel_monitor_v2` | 13 | 0 | 0 | 不属本分支（批次 6） |

勘误：计划文档原记 `VertexUpstreamPriceMultiplier` W=9，本次同口径复测为 6。差异原因未定位，以本次复测为准。

**这 8 个符号只是被挑出来登记的项，不是 W 独有改动的全集。** 328 个提交中的其余部分从未按符号做过扫描。

### 4.1 明确未移植的一条链路

Anthropic `usage.speed`（`fast`/`standard`）降档计费：

```powershell
git grep -n -e 'speed' -e 'Speed' HEAD -- backend/internal/application/service/upstream_response_model.go backend/internal/application/service/gateway_service.go
# 退出码 1，无输出
```

W 侧对应实现：`normalizeObservedAnthropicSpeed`（`upstream_response_model.go:151`）、`ApplyForwardServiceTierBillingResolution`（`service_tier_billing.go:104`）、调用点 `gateway_usage_billing.go:783`。本地均无。

影响：Claude 上游把 `speed=fast` 降成 `standard` 返回时，本地读不到该字段，既不加价也不降价；W 会按 standard 计费。

## 5. 完全未知区域

以下区域**从未做过任何形式的反向覆盖**，因此无法给出「一致」或「不一致」的结论：

| 区域 | W 独有文件触碰 | 说明 |
| --- | ---: | --- |
| `backend/internal/service`（非档位部分） | 535 | 仅审了档位相关的数个函数 |
| `backend/internal/pkg` | 101 | 完全未看 |
| `backend/internal/handler` | 61 | 批次 1 只碰了分组相关 DTO |
| `backend/internal/repository` | 56 | 仅碰了分组投影 |
| `frontend/src/components` | 30 | 未看 |
| `frontend/src/i18n` | 26 | 仅加了批次 1 的文案 |
| `backend/internal/server` | 23 | 未看 |
| `frontend/src/views` | 18 | 未看 |
| 其余（cmd、securityaudit、web、workflows 等） | <30 | 未看 |

此外，N→L 的 387 个提交滞后同样未逐项比对。

## 6. 为什么今天不能给出「还有多少不一致」的确定数字

三个原因，均为事实：

1. **从未做过全量反向覆盖。** 反向覆盖要求 W 的每个改动对象都映射到本地 owner 并归类（已存在 / 已拆分 / 生成代码 / 范围外 / 真缺失 / 无法验证）。目前只做了 8 个符号的计数，没有逐对象映射。
2. **路径重构使自动化 diff 不可直接使用。** W 的 `internal/service`、`internal/handler`、`internal/repository` 与本地路径不同，`git diff` 会产生 403 处冲突（计划文档第 2 节），必须按语义而非按路径比对。
3. **N 的改写层无法用三方合并识别。** 「W 有、N 改写过、L 继承改写」这类情况不会出现在任何两方 diff 里（档位只降不升即属此类，2026-08-23 引入、2026-10-27 被 N 改掉）。

因此本文件只能回答：**已审 1 个功能域，结论为一致；另有 1 条已知链路未移植；其余 530 个文件的差异状态未知。**

## 7. 建议的全量审计方法

按风险排序，逐域建立一张「W 对象 → 本地 owner → 六分类」的映射表。最小可行顺序：

1. **计费域**（最高风险）：`billing_service.go`、`billing_*`、各 provider 的 usage 记录路径。已审 OpenAI 档位，待审 Anthropic speed、Ultrafast、长上下文、渠道倍率。
2. **调度与并发域**：账号筛选、槽位、失败排除、粘性会话、释放路径。
3. **鉴权与投影域**：`GetByKeyForAuth` 一类快照投影（批次 1 已暴露过一次漏字段）。
4. **迁移与 schema 域**：W 侧 142 个新增文件中的迁移部分，核对是否有本地缺失的表/列。
5. **前端域**：按 feature 目录对照，W 的 `views`/`components` 与本地 `features/*/presentation` 映射。

每一域产出独立小节，格式固定：对象清单、本地 owner、分类、命令、输出、判定。未完成的域明确标注「未审」，不得以「大概率一致」填充。

## 8. 终止条件

本文件只描述范围与已验证结论，不构成移植清单。以下项已登记、不再重开：

- 批次 1 已交付，不再回头审其内部实现（除非发现新缺陷）。
- Anthropic speed 链路明确标为「未移植」，是否移植属决策项，不属本文件的审查结论。
- 第 5 节的未知区域，在对应的域审计启动前，不得被引用为「一致」。
