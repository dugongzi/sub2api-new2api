# 国产模型计价与高峰例外

冻结 N bf5be384a8。八笔来源均逐条对照第一父提交，使用无重命名、二进制、10 位缩写的净差异 SHA-256 复核通过。

- 47109b5f3a、54abec4948 原始五项回归在 billing_cn_official_pricing_test.go，覆盖 GLM、Kimi、MiniMax 价格和上下文阈值，Kimi 1h 缓存写入及旧边际规则不再重复叠加目录阶梯。DeepSeek 新增 `pricing.deepseek_off_peak_dates`，按北京时间匹配。默认空数组保留原工作日计价。
- b7878328b6、08d5d0e4a6、4392506d0c 见[覆盖文件](price-override-proof.md)。9285baeab4 修复账号统计的高峰价，debf7fa802 在同一组覆盖文件用例增加全天低谷对照。显式非负覆盖价不参与翻倍。
- 411b043ccc、ac8c07f45e、103bf0905c 见[币种与接口](cny-ui-proof.md)及[日期展示](holiday-ui-proof.md)。设置缺省启用，保留显式关闭。未注入设置源的独立计费服务仍回退美元。渠道自定义价格保持原单位。前端仅同币种比较，缺省币种按美元处理。

后端在 9285baeab4 快照叠加 debf7fa802 的 Go 文件，执行以下命令。

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/platform/config -run 'Deep[Ss]eek|CNOfficial|KimiK3|LegacyMarginal|MiniMaxM3|PlazaTimePricing|CNY|PricingCatalog' -count=1 -v
```

holiday-234.log 共 87 个顶层 PASS，无跳过。service 0.350s、handler 0.045s、config 0.011s。前端 18 文件 219 项通过。仅按冻结价格及模拟账务验证，未执行真实扣款。
