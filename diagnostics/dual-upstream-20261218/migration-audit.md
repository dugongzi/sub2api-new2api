# 双上游迁移验收复核

固定检查点 `128c08f5a6`，上次含新 SQL 的检查点 `d7c9064824`，旧版基线 `c0c7121fc`。本次仅核对 Git 对象、脚本和工作区已有日志，未启动容器、连接数据库或执行迁移。依据固定版本的 README.md 第 26、46–49、169–180 和 275 行。日志是本地证据，固定提交的诊断目录未跟踪任何 .log 文件。

**结论**　两检查点之间没有迁移链变更。已有记录覆盖 401 的安装、基线升级、旧版重启和故障回滚。完整 374 条迁移在同一数据库重复初始化后的摘要仍缺少直接证据。README 第 275 行的迁移验收在该提交仍未勾选。

## 代码与迁移清单

- `git merge-base --is-ancestor d7c9064824 128c08f5a6` 退出 0，`git rev-list --count d7c9064824..128c08f5a6` 输出 118。
- `git rev-parse d7c9064824:backend/migrations 128c08f5a6:backend/migrations` 对应的目录树均为 `d2548849c867d3cc86c3b9951e7b1fd179960bb3`。两端 SQL、嵌入清单及该目录测试完全一致。
- `git diff --name-status d7c9064824 128c08f5a6 -- backend/migrations backend/ent backend/internal/shared/pgsql backend/internal/infrastructure/repository/ent.go 'backend/internal/infrastructure/repository/*migrat*' backend/internal/infrastructure/repository/setting_repo.go` 无输出。迁移执行器 migrations_runner.go 的 Git 对象为 `c4b29f791980847ed90ea511b9024812953ac3d8`。对 migrations、ent/schema 和仓储迁移辅助文件的区间 git log 也无提交。
- go.mod 和 go.sum 的差异只有 goccy/go-json 从间接 v0.10.2 更新为直接 v0.12.0。数据库驱动未变。integration_harness_test.go 仅新增 Redis MSET 按键加前缀和对应测试。第 110、162 行仍分别在内部、外部测试库执行 ApplyMigrations。生产 ent.go 第 139 行使用相同嵌入迁移目录。
- `git diff --name-status c0c7121fc 128c08f5a6 -- 'backend/migrations/*.sql'` 仅新增 391–401 共 11 个文件。未改写旧 SQL。按 migrations_runner.go 第 173 至 177 行的根目录匹配及排序规则，逐版统计如下。文件数与实际数据库回执数分别取证。

| 提交 | 根目录 SQL 数 | 最后编号及增量 |
| --- | ---: | --- |
| c0c7121fc | 363 | 390，旧版 |
| 0d0a13f148 | 368 | 391–395，站点迁移 |
| af9988569f | 372 | 396–399，倍率失效、分组峰谷、订阅回执和图片继承 |
| 2f3fcaf032 | 373 | 400，自动重置扫描索引 |
| d7c9064824、128c08f5a6 | 374 | 401，Ollama Cloud 三个 v2 索引 |

## 逐项验收证据

| 项目 | 已有证据 | 结论与缺口 |
| --- | --- | --- |
| 空库安装 | README 第 26、180 行说明仓储测试每轮使用新库，d7c9064824 在 dual_run_38 运行集成套件。integration-full-38.log 中 repository 53.330s、migrations 0.007s 均 ok。 | 401 链有安装记录。日志未打印初始化前空库查询或完整回执摘要。integration-full-110.log 另见 repository 46.296s、migrations 0.005s，未见可将该日志单独绑定到 128c08f5a6 的 SHA，未据此宣称本次重新安装。 |
| 基线升级 | upgrade-3.log 第 2–12 行从 363 到 368，旧 363 条摘要一直为 21f213a22ab2f68f9930393affdcd6cd。mixed-3、4、5.log 均有三次 TestDualRolling PASS，README 分别记录 372、373、374 条。 | 直接 SQL 摘要到 395。到 401 的升级由旧新进程读写和 README 记录支持。mixed-5.log 自身未打印 374 条计数。 |
| 幂等重跑 | upgrade-3.log 第 5、8、11 行的 368 条摘要同为 3a8756f531e9dc8350c9ffbbcf0327da。日志的 no tests to run 与只执行 TestMain 相符。adminq-pg.log 第 35–40 行显示重复 401 后 group_v2、due_v2、legacy_v2 的 indisvalid 都是 t。 | 已有 395 全链和 401 单文件幂等证据。未见同一空库或升级库完整执行 374 条两次后，文件名、校验值及执行时间摘要一致的记录。旧版重启仅遍历旧版嵌入文件。 |
| 混合版本 | mixed.sh 第 9–28 行固定 c0c7121fc、d7c9064824，先启动旧进程，等待旧版写入后启动新版，再等待旧进程退出并重启旧版。mixed-5.log 第 12、15、20 行三阶段分别 PASS 0.71s、0.11s、0.01s。 | 合成 Ollama 配额 JSON 经真实 SettingRepository 与 Redis 双向读写。覆盖仓储级兼容，未运行 128c08f5a6 进程，未验证真实部署及全部业务键。 |
| 故障回滚与降版 | mixed_test.go.txt 第 48–64 行注入 999_dual_fault.sql，建表后故意除零，断言 dual_fault_probe 和回执都不存在，再读旧值。mixed-5.log 确认回滚及旧进程重启读写成功。 | 验证事务 DDL 回滚和不执行 Down SQL 的旧版重启。400、401 为 _notx.sql，执行器第 249 行单独登记回执，不能把事务性故障演练外推为并发建索引中断恢复。 |

## 未覆盖范围

若需该固定 SHA 上的直接证据，应在独立新库记录 128c08f5a6 首次初始化及同库重跑的 374 条摘要，另在旧版库记录升级前后及重跑时旧 363 条和完整 374 条摘要。混合演练需要在临时副本中更新 mixed.sh 的两个新版引用，原脚本直接运行仍会测试 d7c9064824。可单独记录 400、401 索引有效性和非事务中断后的恢复结果。本次未执行这些操作。

## 补验 4283f086a4

更新 mixed.sh 和 mixed_test.go.txt，在专用数据库运行 DUAL_FRESH_ONLY=1 和标准混跑。mixed-128.log 的空库初始化与同库重跑均为 374 条，摘要 dc44b0fd8ef4994c24b69ac6a9908366。mixed-129.log 的基线升级与同库重跑均为 374 条，摘要 b6e4ac8b61674280d82fab666ed63c59。摘要包含应用时间，只比较同库前后。旧进程读取新数据并写回、新进程读取旧数据、失败 DDL 无残留、旧版重启后 PostgreSQL 和 Redis 双向读写均 PASS。两座临时数据库已删除。
