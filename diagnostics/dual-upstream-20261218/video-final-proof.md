# 2ded1c9785 调度接通后复验

在 backend 下对 shared/openaivideo、application/service、infrastructure/repository、transport/http/handler/...、transport/http/server/routes 执行 `go test -tags=unit`，选取视频、上传、租约、端点、重放及配额测试，未排除调度子项。video-195.log 返回 0，127 个不同顶层测试名通过。此前失败的 Round3 scheduler_eligibility、Round5 legacy_selectAccountForModelWithExclusions 均 PASS。另运行 `go test -tags=unit ./internal/shared/openaivideo -run IdentityFailsClosedAndIsolatesOwners -count=1 -v`，identity-196.log 返回 0，0.006s。容器无 FFmpeg，沿用同一视频包源码的 Windows ffmpeg-160.log，TestFFmpegFixturesValidate PASS 0.64s。

| W | 实现与回归范围 |
| --- | --- |
| 73c3168ec | 默认关闭和开关继承、内存上传及删除、所有者隔离、JSON/SSE、完整调用及工具重放。 |
| acc1a5502 | 上传前资格判断、租约释放、审核、失败轮用量和渠道读取故障。 |
| 28d442507 | 跨密钥用户配额、抽帧上限、流空闲、priority 和 flex 逐轮计价。 |
| f031a2691 | 多轮预留、断连排空、不继续下一轮、无输出终态校验、上传超时释放。 |
| 8a64a77ef | 共享内存租约、重叠重放、部分 SSE 和之前完整轮次用量保留。 |
| d7117ec5c | 失败轮不覆盖前轮档位，预留计入长上下文阶梯，过滤不合格账号后再占槽。 |
| 6e253aa16 | Round5 内的 round_6 分时价、帧边界与协议错误回归，文件引用变更和重放校验。 |
| 9e72149cb | 全局、渠道、账号开关及缓存投影，保留本地资格布尔值投影。账号创建、编辑及批量写入走 videoReadPolicy，渠道走 channelFormCodec。 |

frontend 下 `vitest run src/features/admin-accounts/__tests__/videoReadPolicy.spec.ts src/features/admin-channels/__tests__/videoReadBridge.spec.ts --reporter=verbose` 通过 2 文件 4 项，见 video-ui-197.log。路由测试使用模拟上游，未实测生产负载均衡或真实供应商。详见[协议边界](protocol-audit.md)。
