# 调度快照和会话并发

本地 5220a37de0。基于 714ce5e856 叠加该提交的 14 个文件。组归属在写入缓存前计算，普通调度每次读取重新检查临时冷却和过期时间，独立图片池保持原路径。

- 636981b28b、39bac35a37 的 TestSchedulerSnapshotRecoversTransientCooldownWithoutIntervalRebuild 对三种临时限制均产生 eligible=[1 2] cached_members=4 source_calls=1，确认仅一次数据库读取。TestSchedulerSnapshotConfiguredMembership 检查按分组、平台、混合与强制路由的成员，手工停用不入池。
- 18c42a29d2 的 SetAccount、SetSnapshot 仅写入分组关系字段，保留优先级、模型和 ID，不修改传入对象。TestSchedulerCacheAccountOmitsExpandedGroups、TestSchedulerCacheReadsLegacyExpandedGroups 通过。
- 631edd36cf 的解码缓存用例覆盖隔离副本、容量边界、负载更改、最近使用时间、删除与并发读取。121a4cca17 透传模型过滤仍在投影中。cca745e8be 在 25c67bba4b 补齐 Seedance 和未列出字段的测试，focus-295.log 仓储通过，0.234s。
- dce1e1016e 的 OpenAISchedulingRatePolicy 默认及启用回退两项通过。5b8d18b1d1 检查关闭默认、创建者释放、取消、失败排除、并发选择、并发注册和租约过期。没有改变按请求使用的普通注册默认值。

backend 下命令与结果如下。

```sh
go test -p 1 -tags=unit -count=1 -v ./internal/infrastructure/repository ./internal/application/service -run 'SchedulerCache|SchedulerMetadata|SchedulerDecodeMemo|SessionSlotLease|SessionLimitLease|SchedulingRatePolicy|SchedulerSnapshot|SchedulerV2|InflightEstimate|MultiPlatform|ImageIndependent'
go test -tags=integration -p 1 ./internal/infrastructure/repository -run 'Scheduler|SessionLimitLease' -count=1 -v
go test -p 1 -tags=unit -count=1 -v ./internal/infrastructure/repository -run 'SchedulerMetadata|SchedulerCacheAccountOmits|SchedulerCacheReadsLegacy'
```

focus-290.log 142 项，仓储 0.359s，服务 0.636s。integration-full-292.log 41 项，独立 PostgreSQL 和 Redis 仓储 6.403s，已移除专用容器和网络。focus-295.log 中 TestSchedulerMetadataKeepsOpenAICapabilities 和 TestSchedulerMetadataDropsUnlistedCredentials 通过。

## 网关补充

937c5e97f9 的 focus-294.log 对 HTTP handler 运行 go test -p 1 -tags=unit -count=1 -v ./internal/transport/http/handler -run 'OpenAIWorkspaceIPDeniedResponse|OpenAIOAuthDispatchTimeoutIsLocal|OpenAIDispatch|FailoverExhausted|OpenAIResponsesCapacity|OpenAIWSCurrentTurn|OpenAIClientDisconnect'，19 项通过，10.649s。普通响应与 SSE 分别检查工作区限制对外 403、保留原 401 供运维使用、请求发出前超时不计上游失败。仅验证此部分，不代表整个 OAuth 改动完成。

## 9c32800986 并发回源

1a0f6e5120 在普通调度按分组、平台、模式合并数据库回源，图像和 V2 路径保持独立。等待者取消不终止共享查询，共享查询设独立超时。Redis 先读取活动版本，再按版本合并 ID 和元数据查询，逐请求解码，避免共享可变缓存对象。数据库回源按上游约定只复制顶层账号切片，嵌套数据只读。保留动态可调度检查。
focus-308.log 使用 go test -p 1 -tags=unit -count=1 -v ./internal/application/service ./internal/infrastructure/repository -run 'Scheduler|SchedulingThreshold|UpstreamRequestDrainsAfterDispatch|WorkspaceIP|OAuthWS'，365 项通过，分别 0.317s 和 0.297s。覆盖单次回源、取消、原地过滤、值切片及并发解码。未测线上吞吐。
