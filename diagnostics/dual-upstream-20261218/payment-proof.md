# 支付恢复窗口专项

冻结 N `bf5be384a8:backend/internal/modules/payment/usecase/payment_recovery_window_test.go` 的 7 项行为均已在本地同名测试通过。基线 `3a35469ae2`，独立 Go 1.27.5 Docker 归档覆盖 backend/internal/application/service 的 payment_confirmation.go、payment_order_lifecycle.go、payment_recovery.go、payment_service.go、payment_recovery_window_test.go。

## 决策与边界

- 本地 `d9d44abe75` 与 docs/PAYMENT_CN.md 规定已验证迟到款默认可恢复。冻结 N 的 `payment_late_success_recovery_enabled` 默认 false。本地保留原默认值，未设或 true 时继续恢复，启动环境显式设置 `PAYMENT_LATE_SUCCESS_RECOVERY_ENABLED=false` 才限制。此开关由支付构造器读取，未引入 YAML、数据库字段或 Wire 变更。多进程部署须统一设置并重启。
- 限制启用时，仅未收款订单检查 `expires_at + 30 分钟`。更新流水或 updated_at 不延长窗口；原子条件更新确保并发修改到期时间后不能误入账。拒绝超期回调需先落审计，审计失败允许渠道重试。已收款履约重试不受影响。到期查询失败最多延迟一小时，与恢复窗口分开处理。
- 支付说明和 service/README.md 已与默认行为同步。未连接真实支付商户或生产数据库，未改生成文件。本地提交 a878e1913a。

## 验证

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'Payment|LateSuccess|LateRecovery|UnpaidFailed|Expiry|AlreadyProcessed|ExpireTimedOut' -v -count=1
```

payment-proof-1.log 退出 0。service 3.343s，handler 0.107s，121 个顶层测试通过，无顶层跳过。冻结 N 对应测试如下。

- PASS `TestLatePaymentUsesExpiresAtAfterTradeNoRefresh`
- PASS `TestUnpaidFailedOrderCannotBeRevivedAfterRecoveryWindow`
- PASS `TestAlreadyProcessedDoesNotFulfillUnpaidFailedOrder`
- PASS `TestUnpaidFailedOrderRequiresUpstreamConfirmation`
- PASS `TestExpirySweepClosesLatePaidPendingOrderWithoutFulfillment`
- PASS `TestLateSuccessRecoveryOptInRequiresConfirmationAndSettlesOnce`
- PASS `TestExpiryQueryFailureDelaysOnlyWithinBoundedWindow`

补充 TestPaymentRecoveryWindowStartupAndBoundary 验证配置与精确边界，TestPaymentRecoveryWindowConditionalUpdateRejectsStaleExpiry 验证回调读取后到期时间变化。默认恢复与跨状态重复通知测试保留。Docker make check-docs 输出 Documentation checks passed.，git diff --check 退出 0，仅支付文档提示 LF 转 CRLF。
