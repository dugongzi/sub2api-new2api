# 支付测试和兼容字段

- 43511b40e9 对应 b89793f8bd。backend 下 go test -p 1 -tags=unit -count=1 -v ./internal/modules/payment/provider -run 'Alipay.*Refund' 得到 7 PASS、0.011s。用替身模拟首次超时，响应为 pending 且保留退款号。12.50、12.5 共用以 1250 结尾的请求号，12.51 使用 1251。未调用真实渠道。
- 7ee9c36608 和 bbb082254d 保留旧字段的读取，写入和支付可用性不再使用这两个字段。支付配置与设置更新分别验证不再写入，旧快照仅在摘要比较时补齐基线值。docs/PAYMENT.md 与 docs/PAYMENT_CN.md 均已同步。7390b662fd 的 go test -tags=unit -p 2 -count=1 -v ./... 日志 unit-proof-163 记录 TestUpdatePaymentConfig_PersistsSourcesAndIgnoresRetiredMethodFlags、TestBuildSystemSettingsUpdatesGolden、TestUsesOfficialWxpayVisibleMethodDerivesFromEnabledProviderInstance 和缺少渠道来源时的兼容测试均通过。这些实现及快照测试到 b89793f8bd 无差异。
- 8451bbd49e、1ee39d9ad9 仅调整支付履约测试中 WithdrawQuota 替身的格式。本站保留多行 gofmt 形式，意外调用时仍 panic。TestPaymentFulfillmentRequiresAcceptedPayment 在 unit-proof-163 通过。
- cf3b35769d 的 payment_recovery_integration_test.go 为各实例登记 t.Cleanup，独立清理订单、返佣与兑换记录。typesafe_recharge_migration_integration_test.go 与冻结 N 相同。899a8c205c 的 go test -tags=integration ./... 在独立库上通过，仓储耗时 58.941s，相关文件到 b89793f8bd 无变化。

## 支付运营

- df3068f723 的线下提现由 AffiliateOfflineWithdrawDialog 承担。unit-proof-163 中 TestAffiliateWithdrawClaimsOperationBeforeDeducting、SameKeyMapsToSameOperation、ReplayReturnsFirstResult 及非法请求测试均通过。front-269 中对话框 8 项、操作标识 3 项、记录表格 3 项通过。
- cc81b98492 的管理看板和独立配置页已在商务导航下拆分。TestAffiliateService_AdminGetDashboardFillsDailySeriesAndRates、AdminSettingsReadAndUpdate、TestAffiliateDashboardSQLTracksMaturedFrozenAndDebt 通过，前端看板 1 项和独立配置页 2 项通过。
- a59919cae4 退款占款和失败返还见 TestFinalizeRefundFailedReturnsHeldDeductionAtomically、TestRefundPendingAuditPreventsLegacyDoubleDeduction。凭证权限见 TestLegacyAdminKeyCanGrantVoucherPermissionWithoutChangingSecret、TestAdminVoucherSecretsIndependentPermission、TestRevokedVoucherScopeCannotReplayPrivilegedGeneratedCodes，前端 adminApiKeyVoucherPermission 两项通过。迟到款恢复的本地默认值和上游不同，按 [支付恢复窗口](payment-proof.md) 保留，未标为完全实现上游默认行为。
- 上述后端取自 7390b662fd 的 go test -tags=unit -p 2 -count=1 -v ./...，返佣与凭证相关路径到 b89793f8bd 仅返佣 README 变化。前端在 61ae745e1e 执行 pnpm --dir frontend exec vitest run --maxWorkers=3，644 文件 4487 通过。
