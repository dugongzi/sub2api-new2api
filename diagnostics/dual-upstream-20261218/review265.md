# N #261、#265、#269 未关联提交核对

本地基准 c5c79dddc6，冻结 N bf5be384a8。20 条均未直接关联 RESOLUTIONS 条目。仅静态审查，未跑测试、未改生产代码或台账。

| 源提交 | 本地依据及缺口 |
| --- | --- |
| 8cfb4881e0、6f5a476db0 | 本地 306d95c4f8、b0ca8cc6aa、519898ec64 已有管理员用户页面和全量匹配用量排序。UsersPage.vue 仍含 1400 行以上逻辑，未找到 useUsersColumnSettings、useUsersFilterPreferences、useUsersUsageSort、useUsersModals 和 UsersTable 的对应拆分。功能部分存在，结构重构未移植。 |
| 724b5a6e99 | UsersPage.vue:1186–1192 的局部二级刷新增加共享 secondaryDataSeq，并以 undefined signal 再加载。需复现延迟的用量/平台额度与局部刷新并发，确认不因序列递增丢失另一类数据。 |
| 9c6e636935 | dynamicLocaleMapping.spec.ts:153 仍引用 UsersPage.vue，符合本地所有权，尚无需改到不存在的 UsersTable。完成拆分后才更新测试路径。 |
| 62b9e6c257、413da18d96 | 本地 7ed6744234、e76d51b35d 和 781f2d0317 有订阅页面、批量操作及配额显示。未找到 N 的 SubscriptionQuotaBars、SubscriptionProgressMini、UserSearchSelect、AdjustSubscriptionModal、useAdminSubscriptionsQuery。需逐项适配，不能以旧页面可用视为 Phases 1–3 完成。 |
| 63e39d6b7b、1450b7f131 | 本地 user_subscription_port.go 未找到 UserSubscriptionListFilter / ExpiringSoon，admin subscription handler 未找到 expiring_soon 及 quota_resets 联表返回。缺少服务器端到期筛选分页及配额重置随列表返回的链路。 |
| 1e3156b737、57c76c3f9f | 本地订阅页 1029 附近直接调用 usage.searchUsers，未发现独立 UserSearchSelect。需核实修改搜索词后立即清旧结果和 Escape 不关闭父弹窗，不能机械照搬组件路径。 |
| 49627beb73 | 未发现 N 的 AdjustSubscriptionModal。需在本地内嵌延长/缩短弹窗验证过期订阅的预览基准为 max(expires_at, now)，并覆盖非法时间。 |
| bd79feeb53 | 用户端 SubscriptionsPage.vue:65 的续费按钮仅按 status=active 显示，未见 payment 开关。需要补隐藏续费/购买入口并测试恢复。 |
| b125764e63 | 管理订阅页未见 route.query 的 watch，同步组合函数缺失。需验证浏览器前后退及外部路由修改能恢复筛选与分页。 |
| c5439489f7 | 本地页面:206–208 使用 server-side-sort 与 default-sort-key/order。未见 N 的拆分所有权，需核对 DataTable 的 sort 参数，不能单据命名判定冲突。 |
| 4f06150164、fa7c26eb69、407f0d2ffb、8b1cf0fa44 | 本地 backend/internal/shared/jsonx 整目录不存在，apicompat/responses_to_anthropic.go:4 仍 encoding/json。go.mod 有间接依赖 goccy/go-json，不代表转换链已使用。整个可选快速 codec 及错误后目标状态、递归失败复杂度、深度/大小边界均未落地。 |
| 52bb47c981 | 历史审查文档，无独立功能。不能替代上述 codec 验证。 |
| e518af33e3 | Dockerfile:101 和 deploy/Dockerfile:78 均固定 -tags embed，未见 GO_EXTRA_BUILD_TAGS。若接入可选 jsonx 实现，再补逗号转空格并测试容器构建。 |

## 冻结 SHA 与净差异哈希

- #261 `8cfb4881e093368701e98ffa0f454a1953843c28` → `cab503323b4e330a6b18378dd5c139295b7a501a0fb1d09fa394f747899bf7bc`
- #261 `724b5a6e99cd92e0fa6bc63d4fb022bf9b4607ec` → `2519a27ad7fcba432375d0a8362ade9be6dedf2738ede125f8a74a02483fc2da`
- #261 `6f5a476db0ab18b1601a08ade8fa8ed3ef51613b` → `df984ef84f65a132301e55603407998ef874a587fdf0d9497e5b44ae182e06d7`
- #261 `9c6e636935c913b87000d14d8d4b82fb754845f0` → `677893146fe1a24a8eb872a0c017a8a6e5585e0ff4765c4d77e87372b6eb9ae9`
- #265 `62b9e6c2577584825e2acced85083402dab46ebc` → `d728d903d32291333a82c130b76abe5eef438037399092959df5bc5c5c741b90`
- #265 `413da18d960a87d3ebd974e30d754e4a5bf891c4` → `1213e6ea01e0e8adbca4e400d558078975640626628757c92725596f5a06e4e2`
- #265 `63e39d6b7b43f74bb6ddeca3ddc9a3e028781ec1` → `da1966570b570df3ee031b31bffedf8e759bc0deeea725e4e9a102956eab0f9a`
- #265 `1e3156b73733156d7439c8e2dfaa4d73557464a0` → `2c56300299f348fa22c0d671f85d359fdc2a7199afa4636f51367355b57c872a`
- #265 `57c76c3f9f4783e8b25a10042eee86722f50762d` → `577227189a6b938fdf9cff677601b96828be936728d5f557c83a6c7138d414e8`
- #265 `49627beb73737a6e7d39eb824680c20a1857b5b8` → `ac07e11b27dea72f4ae55a90ccc04cb6a250c40f2074326402278e7155c7388c`
- #265 `bd79feeb53b72141377eee620004f2ac0d22f9f0` → `f4675d7ef9ae8ce36b31515f8d062dc84ed3303d7476c654d87d3aa6409c1999`
- #265 `b125764e632f2d2e3ecdc2189ad467177cc757fb` → `fbe92069cec632c73c0913f0c51faa0d69e5c2fd881fe3d1334f906a6723725a`
- #265 `1450b7f131daca97c12e5eb2f71f1bea4b18fb3a` → `8931ec4968749a1c76145684117673cecfc148e35097dffa8dae92b8a5628709`
- #265 `c5439489f73610d668f077887e124483d39d1d73` → `2edcd88c58dcbe5d23c03d1625c07e9a94a7a6d21079b022a88e9bc1387710c2`
- #269 `4f061501642af7624708243e9aa176414a1aff44` → `b63fffd0265f67963be304658b68ecc633f92e1804a578fbd7635eba02cc04ad`
- #269 `fa7c26eb6966fce8f66812083a46c57ced54c6e1` → `50ce6200a9eb4cf9eb402f7ea2eff23b7713f545f9838663eeb80f8fe89b9ddc`
- #269 `407f0d2ffbcf56f1d0f0c671e3593603329b3703` → `91a7db451597ee244c3b81e8adb7357dbb98aec1324d215c6745388097c1e6a6`
- #269 `8b1cf0fa44595a8792b71983da51416387c947f0` → `24422f3b40811e2842232c85af91b9cbcf9f33473f1a6fff5aa8421b4013ad7f`
- #269 `52bb47c981e02ef55c88c04428ea0fcd87756069` → `65d0e51050790562d77b85ce251db1e3470dae8e66e4449121a5025acf664529`
- #269 `e518af33e3325bf692b4305dba562d907e33dedc` → `5e65c788a10af23f5ed76a2ab579a0fc9ecc6e1cb23224add4ac0c97905406e1`

## 后续实施记录

- 1be6b41d37 在匹配的协议转换路径启用 jsonx。go test -tags=unit 与 -tags=unit,jsonx_std 分别覆盖 ./internal/shared/jsonx ./internal/shared/apicompat ./internal/shared/antigravity，均通过。服务层 AntigravityCompat|GeminiCompat 通过 2.770s。纯标准库也复现非有限浮点错误结构深比较失败，现断言具体类型、描述及浮点位。上游拆分文件的剩余调用点仍需核对。
- 0a0735990a 增加七天内到期筛选、同值分页排序和额度重置时间。基于 5a995ab6f1 的独立快照中订阅仓储集成通过 4.306s，用户及管理员 handler 通过 0.041s、0.033s。前端另验。
- a6485886df make test-backend 通过，lint 输出 0 issues.，见 make-test-backend-67.log。
- 1c1c88ccf0 用户页独立刷新，18 文件 102 项通过。47a098f819 订阅页面 19 文件 115 项通过，vue-tsc --noEmit 退出 0。未做真实浏览器联调。
