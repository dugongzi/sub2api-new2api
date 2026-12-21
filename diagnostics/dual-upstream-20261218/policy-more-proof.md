# 风控、模型窗口与连接复核

- 2c1fe60be8 和 44369a808c 的 cyber_policy_user_allowlist 在设置表单、保存参数及 DTO 都用同一字段。settingsSaveModules.spec.ts 验证 12,34 往返。TestCyberPolicyLogOnlyAllowlistUsesPlatformUserID 和 TestRecordCyberPolicyEventLogOnlyKeepsEvidenceWithoutPenalties 验证按平台用户识别、保留审计且不处罚。TestContentModerationRepositoryCountFlaggedByUserSince_ExcludesLogOnlyModes 验证同时排除 cyber_log_only 和 risk_control_log_only。135_content_moderation.sql 将 mode 约束为非空。4bf9b69456 专项见 risk-n-1.log，四包 0.352s、1.727s、0.151s、0.095s。
- ac22a1aa89 与 03372576e1 默认关闭提前恢复。TestFableRecovery 系列九项覆盖新鲜读数、阈值、并发未命中、错误保护与其他模型保留。AccountRepoSuite 的 TestClearModelRateLimitIfUnchanged_ComparesObservedEntry 用独立数据库比较观测快照，见 fable-int-1.log，仓储 4.234s。
- 27afc6ef0d 保留本站默认启用，冻结 N 默认关闭。双方的空闲、间隔与次数为 15 秒、5 秒、3 次。TestUpstreamDeadPeerTransportAndEgress、TestUpstreamTCPDeadPeerDefaultsAndValidation、TestUpstreamTCPDeadPeerExplicitOff 均通过。
- 以上具名单测见 7390b662fd 的 go test -tags=unit -p 2 -count=1 -v ./...，unit-proof-163.log。前端 61ae745e1e 执行 pnpm --dir frontend exec vitest run --maxWorkers=3，644 文件 4487 项通过。a92386c3d2 的 make test-backend 退出 0，0 issues.
