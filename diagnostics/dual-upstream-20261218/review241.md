# 网关准入、部署与首屏验证

- 0a5065facf 的 make test-backend 退出 0，lint 输出 0 issues.，见 make-test-backend-78.log。下列改动晚于该快照。
- 1ed25bda11 注入首屏站点元数据。go test -tags=embed ./internal/transport/webassets -count=1 通过 0.159s，见 embed-79.log。使用本地已有 dist，未验证实际搜索引擎。
- e16fc25cba WS 图片压缩默认关闭，shadow 只测量，adaptive 按压缩后大小分流。a069398178 加修改文件的独立快照运行 go test -p 1 -tags=unit ./internal/application/service ./internal/platform/config -run 'WSImage|WSRoutingUsesHardLimit|WSApiKeyBudget|WSMessageLimit|WSHTTPBridge|WSSizeRecovery|WSUpstreamMessageLimit|OpenAIWebSocket' -count=1 通过 7.866s 和 0.011s。未对外部服务联调。
- 149f6ab669 四份 Compose 的 docker compose -f <文件> config --no-interpolate --quiet 均返回 0。默认传空值以保留 YAML。
- 26c9a54083 区分队列已满及并发超时，保留未设置 code 时的原协议。图片 SSE 首轮断言依赖 JSON 字段顺序，改为验证事件头及 JSON 对象。go test -tags=unit ./internal/transport/http/handler -run 'Admission|Concurrency|WithCode|Image.*Queue|ProxyErrorSSE|CountTokens|StreamingAware' -count=1 通过 3.564s，见 admit-80.log 和 admit-81.log。
- ca7d1e698c 在 http_upstream_body.go 对应 cancelOnCloseBody.Close，先取消再等待读锁并关闭响应体。本轮仅静态核对。
