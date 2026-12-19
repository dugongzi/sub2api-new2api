# N #257 本地适配核对

- e9e4a1c38f 在 gemini_cached_content_mutations.go 的创建和资源 URL 分支调用 vertexAPIHost，创建时验证 vertexLocationPattern，资源名使用相同字符范围。两个 admin_settings 响应快照均含 cyber_policy_user_allowlist。
- 980790fd1e 本地 gemini_v1beta_handler.go 通过排除集调用 SelectAccountWithLoadAwareness，再校验缓存所属账号 ID，不一致则释放槽位。gateway_scheduling.go 执行渠道定价及上游模型限制。尚需独立验证固定账号命中限制时的返回。
- 22eb8ea724 本地 setting_update_equivalence_test.go 明确断言白名单存在、默认为空，并列入允许字段。
- 8451bbd49e、1ee39d9ad9 对应 payment_fulfillment_test.go 的 WithdrawQuota 桩，保留多行 gofmt 格式。

## 验收

前端 5e3b8ac13d 首轮 ESLint 拒绝过时订阅豁免，297339cfcb 移除后 make test-frontend 350 passed，生产构建 53.19s，见 verify-front-72.log、verify-front-73.log。后端 make-test-backend-72.log 中 TestOpenAIStreamBareErrorAfterOutputIsRecorded 期望旧事件。73583f40ef 验证单次 response.failed、server_error、原始 Ops 记录与禁止重放，隔离专项通过 0.028s，见 bare-74.log。整套后端待重跑。
