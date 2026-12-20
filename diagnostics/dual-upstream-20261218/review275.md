# CI 与部署核对

- b97b1fd433 将 unit 和 integration 拆为矩阵任务，保留 test 汇总检查，任一失败会使汇总失败。沿用 setup-go 缓存，未新增独立 cache action。1600 并发连接的测试超时改为 10 秒。隔离快照 GO_TEST_SHARDS=2 sh scripts/run-go-tests.sh unit 退出 0，service 9681 项、handler 1052 项，MCP 互操作通过，见 shards-98.log。未运行线上 Actions。
- a1b5083f34 已实现并行发布、合并下载和校验签名。在 Windows 原生环境运行受 Bash 路径和编码影响，首次 Linux 容器缺 yaml，补入本地依赖后 python3 -B -m unittest discover -s .github/release-tools -p test_release_matrix.py 通过 12 项，见 matrix-99 至 matrix-101 日志。未发布。
- .github/workflows/cla.yml 两处限定 Wei-Shaw/sub2api。http_upstream_pool.go 的 idleClientHeap 和 http_upstream_suite_test.go 已有检查类型断言，未证明其他读缓冲实现一致。
- 9161199199 的图片、视频和方舟任务示例按 gateway.go 的现有路由核对，未发真实付费请求。
- 0c5dcfd44a 四个 Compose 文件移除分组隔离变量强制 false，docker compose config --no-interpolate --quiet 均返回 0。未配置时应用默认 false。
