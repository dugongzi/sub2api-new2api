# N #258 后端复核

源合并点 `e0f11d9fda`，本地对照点 `7f0788faba`。用 `git log --oneline e0f11d9fda^1..e0f11d9fda^2` 枚举 25 笔源提交。下表按功能定位，合并节点及历史文档不重复计算能力。仅复核源码和已有测试证据，未重跑全套验收。

| 源 SHA | 内容与本地证据 |
| --- | --- |
| 8855c9d9ae 56b0096369 5a42788b5e 06f878f5e6 e30744bc80 73e596219a | 管理密钥资源策略、IP 范围、路由与生命周期。沿用本地 shared/adminaccess/policy.go、custom_admin_key_scope.go、admin_auth_scope_test.go 和 a379a3d40f 的同一规则校验。未逐路由重放所有权限组合。 |
| d072974059 | 审核引擎配置及证据。对照 content_moderation_engines.go、content_moderation_engines_test.go、1b79f86b1e。保留本地账号选定后的作用域判断。 |
| 9f32b5ca17 b320a6d1b7 0a12c6c559 e4ab787f22 | Ark 多模态计费、取消结算及预留全部余额后的任务访问。按最终行为对照 672a61f66b、2f3fcaf032。 |
| ad86982f8f 8356e95126 506fcd7daf | Gemini 账号前端开关、缓存存储费和续期。见 e8c35c19e9、898240d9d1、gemini_cache_storage_pricing_test.go。首笔仅前端。 |
| 8475aa79a2 | Command Code 和 Cline 余额、路由、模型目录，见 63c4f8acb4。 |
| 104abfa06e | 管理员创建用户的默认配额、七日统计、Ollama 索引和设置，见 d7c9064824 及 user_platform_quota_defaults.go。默认不向管理创建用户应用配额。 |
| 893c1498f3 | 见下节。前端商品方案、目录发现另见 09f5a43b57。 |
| 746ed533b3 | 4f6e6096ab 沿用本地默认开启的 Anthropic 长上下文别名与 Codex 专用提示词，允许显式关闭，源默认关闭。积分沿用本地独立缓存写入和权限检查，兼容缺少 unlimited 的旧值。源在额度窗口写入时一并更新。 |
| 4087057b9a | 2a4aeddd85 默认关闭 Ollama 快照冷却。命中时校验数据库版本，未命中保留本地短冷却和异步探测。 |
| 645c32ba98 b67923d8c8 2e9fd60612 f93e428cd8 | 前端重构、测试、目录说明和历史台账。未以历史结论代替当前功能验证。 |
| c3f0060d1f 9c8f4e14a9 | 两个中间合并节点，按上列主题追溯。 |

## 893c1498f3 的三个后端文件

- 源 account_usage_seven_day_window_stats_test.go 的同窗口命中、跨窗口失效、未来和已过期窗口跳过，在本地 account_usage_admin_batch_test.go 的 TestAccountUsageSevenDayWindowStats 有对应断言，另测账号删除及过期清理。源中缺少重置时间的分支未在这个本地用例单独断言。
- 源 content_moderation_image_safety.go 新增的 400 文案判断与本地同名文件的 isImageSafetyRefusalMessage 使用相同的中英文拒绝标识和参数错误排除表。两者均排除带 param 的纯文案推断，单独出现 moderation 不触发。对应本地 TestIsOpenAIImagesSafetyRefusal、TestRecordImageSafetyEvent_WritesLogOnlyEvidence。
- 源 content_moderation_image_safety_test.go 还断言既有结构化 403 拒绝及排除 SynthesizedFromModelText。源函数允许明确代码的 400、403、422，本地 IsOpenAIImagesSafetyRefusal 仅认 400，且可认 response_incomplete 等更多代码。该函数没有单独排除模型文本合成错误。源为纯文案拒绝赋 safety_message，本地 transport/http/handler/openai_images_safety.go 直接传 upErr.Code。以上差异需单独判定，不能声称所有源用例均等价。此次未改变风控记录范围。

## 已有独立快照结果

- 54f3f6cf4a 加 4087057b9a 的本地适配，Go 单测筛选 `Ollama|PlatformQuota`，service、config、handler/admin 均通过。
- 63c4f8acb4 加 746ed533b3 的本地适配，Go 单测筛选 `AnthropicLongContext|OpenAIQuota|OpenAICredits|OpenAIAutoReset|CodexBaseInstructions|ModelSpecificCodex|ModelDisplaySwitches`，service、config、handler、handler/admin、shared/openai 均通过。Vitest 筛选 OpenAICreditsBadge 与 OpenAIQuotaResetCell，35/35 通过。
