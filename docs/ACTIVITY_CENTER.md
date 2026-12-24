# 活动中心

活动中心面向已登录用户提供活动列表、详情、参与记录和奖励结果；管理员在 `/admin/activity-center/campaigns` 创建和维护活动。用户入口由 `activity_center_enabled` 控制，但资格、时间窗、库存、频率和奖励发放始终由后端校验。

## 活动类型

| 类型 | 行为 |
| --- | --- |
| `lottery` | 用户选择或使用默认奖池后进行加权抽奖；奖品可以是余额、订阅、卡密或其他已实现奖励类型。 |
| `checkin` | 按活动时区判断自然日签到，按连续天数发放周期奖励，并提供脱敏排行榜。 |
| `inflate` | 余额充值/兑换等已接入金额按活动配置增加到账金额，并记录原始金额、到账金额和膨胀比例。 |
| `redeem` | 兼容旧数据的兑换膨胀类型，新配置应优先使用明确的 `inflate` 类型。 |
| `custom` | 由管理端配置展示内容和引用 ID；是否有可执行奖励取决于对应业务接入。 |

活动状态为 `draft`、`active` 或 `archived`。只有 `active` 且当前时间处于 `starts_at`（含）到 `ends_at`（不含）之间的活动对用户可见。管理员列表可以看到非活动状态，用户列表不能据此推断管理配置。

## 累计充值门槛

管理端活动列表的「后台配置」可设置全局累计充值门槛，并为指定活动设置例外。默认门槛为 0。单活动可继承全局或自定义金额，显式设置 0 表示免门槛。金额与账户累计充值 `total_recharged` 使用同一口径，支持八位小数。用户在活动列表与详情查看当前进度。抽奖、签到和参与记录在提交时重新校验。兑换膨胀使用入账前累计值，未达标仍正常兑换基础金额。

管理员通过 `GET/PUT /api/v1/admin/activity-center/recharge-rules` 读取或原子保存配置。写入携带读取时的 revision、全局金额及改动的活动。并发修改返回冲突，重新打开配置可加载最新版本。

## 抽奖与签到

抽奖奖池按历史累计充值下限独立解锁，支持八位小数，并叠加活动全局或单活动门槛。旧数据未设置 minimum 时保留原分组限制，编辑保存时必须显式填写金额，0 表示所有用户。奖励所属分组和签到分组不变。奖池还支持每日参与上限、奖品权重、总库存和奖品代码。服务端在参与事务中重新加载活动、判断资格和每日限制，再按密码学随机数进行加权选择；库存为零的奖品不进入候选。中奖后奖励和参与记录在同一事务内落库，提交后的通知或缓存操作不改变事务结果。

签到配置包含活动时区、`weekly`/`biweekly`/`monthly` 周期、必需分组、每日奖励和连续签到模式。`monthly` 当前按 30 天计算；断签后连续天数从 1 重新开始。重复签到返回明确错误，不会再次发放奖励。排行榜只返回脱敏姓名或邮箱，不返回可识别的完整邮箱。

膨胀活动在余额兑换和站内在线支付的共同履约事务中结算。前端显示预估范围，实际资格和到账以服务端结算结果为准。

## 入口与事实源

- 用户：`GET /api/v1/activity-center/campaigns`、`GET /api/v1/activity-center/campaigns/:id`、`POST /participate`、`GET/POST /checkin/*`、`GET /records`。
- 管理员：`/api/v1/admin/activity-center/campaigns` 的分页、详情、创建、更新、删除，以及 `/records` 查询。
- 前端 owner：[activity-center](../frontend/src/features/activity-center/README.md)。
- 领域规则：[activitycenter module](../backend/internal/modules/activitycenter/README.md)；HTTP 映射在 `backend/internal/transport/http/handler/activity_center_handler.go`。

接口的完整参数和响应以 routes、handler DTO 与 datasource 为准。不要把活动中心记录当作完整财务流水；奖励落库后仍由相应余额、订阅或卡密模块维护其事实。

## 验证

从仓库根目录执行：

```sh
cd backend && go test ./internal/modules/activitycenter
cd backend && go test ./internal/application/service -run 'TestActivityCenter'
cd frontend && pnpm exec vitest run src/features/activity-center
```

涉及迁移、库存并发或奖励事务时，还要运行 activity center repository integration tests。

## 随机充值膨胀与机会

新活动可启用 quota。配置每累计 step 美元获得 grant 次、每人自动获得上限 limit（0 不限）、单次赠送上限 bonus_cap（0 不限），以及 online、codes 两个参与渠道。活动必须设置起止时间。比例上下限支持两位小数，区间包含两端且均匀随机，相同上下限为固定比例。

本金采用账户美元额度口径。站内订单扣除已有阶梯赠金后计算膨胀和机会，阶梯赠金继续到账。活动奖励和膨胀赠金不增加本次新增的历史累计充值。历史 total_recharged 不自动追溯修正。

默认统计区间从上一场 active 或 archived 膨胀活动的结束时间开始，到本场结束前为止。包含活动间隔和活动期间充值，首次可指定 since（秒级时间戳），留空使用现存历史。freeze 可只计算本场开始前的本金。机会先以入账前进度计算，本笔本金在成功入账后累计。比如每 100 获 1 次，开场前 350 得 3 次，充 30 后余 2 次，再充 50 后仍余 2 次。结束时可用次数和零头失效，历史记录保留。多个符合条件的活动按原 priority 选择一个，不叠加。

用户可以在充值或兑换页取消使用机会。在线支付将选择保存在订单快照中，支付重试不改变它。随机比例、余额变动、活动消耗记录和在线订单实际到账快照在同一事务提交，重试不会重抽或重复消费。支付成功前的预估以最终结算时的活动和次数为准。

永久本金事件由数据库触发器从 redeem_code_usages 同事务捕获，删除兑换码不再删除这份活动流水。升级仅能回填现存记录，升级前已删除的兑换记录或被修改的旧面值无法准确重建。管理员可以调整本期进度和次数补齐运营数据，调整不改真实余额或历史累计充值。

管理员列表的膨胀明细提供按 UID、邮箱查询、每页 100 条、按用户查看充值及人工调整流水，支持选择多名用户增加或扣除次数、设置剩余次数、调整本期本金进度。未结束且未归档的活动可在开始前提前配置次数和进度。必须填写原因，后端记录操作者和时间。统计和 CSV 覆盖当前筛选结果的所有分页，包含已获得、已使用、可用、到期、赠送和渠道金额。

GET /api/v1/admin/activity-center/inflation 使用 id、search、offset 获取用户汇总，增加 uid 获取该用户的流水分页。POST 同地址接收 id 和 changes 数组（最多 200 人），每项包含 user_id、amount、chances、reason，可带 target 指定目标剩余次数。接口沿用管理员鉴权。用户响应只含本人统计，邮箱不对外填充。

旧活动无 quota 时继续保持原有不限次数行为。编辑旧奖池时显式填 minimum 才替换原分组资格，奖励所属分组与签到资格不受影响。编辑既有膨胀配置会按当前规则重新计算额度，进行中活动应优先用有原因的人工调整，避免修改已发放的累计规则。
