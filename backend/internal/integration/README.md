# Integration Tests

跨 application、infrastructure 和外部依赖边界的集成测试。测试通过 build tag 控制，不包含生产实现。

运行：`go test -tags=integration ./internal/integration/...`。需要 PostgreSQL/Redis 的用例应使用 Testcontainers 并确保清理资源。

状态板压力测试只使用独立、空白、可销毁的 PostgreSQL 和 Redis。依次加载迁移 404、405 与 `testdata/board_snapshot_load.sql`，设置 `BOARD_LOAD_FIXTURE_DSN` 和 `BOARD_TEST_REDIS`，从 backend 执行 `go test -tags=integration -count=1 -v ./internal/integration -run TestBoardSnapshotLoad -timeout 210s`。该用例会独占锁定测试库 usage_logs，模拟 100 个并发读取。模拟目录模型，真实执行数据库、缓存和 Gin handler，不含公网耗时。
