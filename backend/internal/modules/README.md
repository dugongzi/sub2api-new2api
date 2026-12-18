# Modules

`modules` 放置边界清晰、可独立测试和演进的垂直领域能力。

| 模块 | 作用 |
| --- | --- |
| [adminnotify](adminnotify/README.md) | 管理员渠道小时报告、状态变化与上游欠费通知 |
| [activitycenter](activitycenter/README.md) | 活动配置、可见性、抽奖、签到、兑换膨胀和参与记录领域规则 |
| [codexremotecontrol](codexremotecontrol/README.md) | Codex controller 注册、step-up、设备密钥 challenge 与会话生命周期 |
| [chat](chat/README.md) | 在线客服会话、消息、未读状态、撤回事件、保留清理和实时广播 |
| [chatgptimages](chatgptimages/README.md) | ChatGPT App Images 请求、v1 多通道增量和最终图像结果纯解析 |
| [egress](egress/README.md) | 账号 IPv6 出口池、绑定、探测和 HE 隧道管理 |
| [qualityrender](qualityrender/README.md) | HTML/SVG 代码匹配（预览由前端浏览器渲染） |
| [lenovoattribution](lenovoattribution/README.md) | Lenovo 归因 JSON、204 响应契约和账号持久重试状态 |
| [modelcatalog](modelcatalog/README.md) | 有界模型描述、能力字段归一化、版本化快照与元数据优先级 |
| [payment](payment/README.md) | 支付金额、币种、渠道注册与提供商适配 |
| [securityaudit](securityaudit/README.md) | Prompt 审计、同步防护、队列和审计策略 |
| [typesafe](typesafe/README.md) | Jev 原生 System One 请求校验、响应与用量解析 |

活动类型与状态的纯白名单判断集中在 `activitycenter/campaign_state.go`。

模块通过公开接口与 application/transport 连接。禁止模块通过读取其他模块的内部状态形成隐式耦合。

用户流程和全部功能入口见 [功能索引](../../../docs/FEATURES.md)。新增模块时同步新增目录 README，并在本页与功能索引登记。

[sitemigration](sitemigration/README.md) 负责站间迁移任务、加密快照、关系映射和导入报告。

[mediaprotocol](mediaprotocol/README.md) 负责多模态上游请求、任务标识和响应转换。
