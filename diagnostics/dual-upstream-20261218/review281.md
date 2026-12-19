# 旧账号与前端资源复核

- 4e21017c0c 在本地沿用专用账号更新入口。通用 UpdateAccountExtra 剔除托管的自动重置设置，显式 UpdateAccount 接受 Extra 为空的历史 OAuth 账号。2588698988 的 AdminUpdateAccountAutoResetLegacyNullExtra 专项通过 0.028s，见 legacy-76.log。
- 13d0b1fe7c 的 AllowFrontendAssets 已按选中 HTML 版本将模块预加载限制在构建前缀 assets/，本地有 TestLoginAssetsWithRestrictedConnectSrc。该测试要求 embed，本轮未重新运行。
- ee61187d14 与 68f64399bc 对应 frontend/package.json 的 vue-i18n ^11.4.25 和 dompurify ^3.5.1。保留本地较高版本。
- d8d2c8bf90 的 make test-backend 在 go test ./... 后报告 6 个 SSE 未使用符号，见 make-test-backend-75.log。后续接入 Antigravity 收集链，保留队列容量、按字节等待和读间隔检查。
- 0a5065facf 收集链专项通过 0.165s，见 collect-77.log。整套验证另记。
