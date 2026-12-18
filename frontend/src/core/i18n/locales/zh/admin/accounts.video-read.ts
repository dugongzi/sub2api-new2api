export default {
  codexVideoReadBridge: 'Codex 视频读取桥接（video_read）',
  codexVideoReadBridgeDesc:
    '控制直连 OpenAI OAuth 账号的内存 MP4 暂存（/v1/files）与非流式 /v1/responses 服务端 video_read 桥接。账号级设置优先于渠道和全局配置。仅对直连 OAuth 账号生效。',
  codexVideoReadBridgeInherit: '跟随渠道 / 全局',
  codexVideoReadBridgeInheritDesc: '不写入账号覆盖。由所属渠道配置或全局配置决定。',
  codexVideoReadBridgeEnabled: '启用视频读取桥接',
  codexVideoReadBridgeEnabledDesc: '显式开启 /v1/files 内存暂存与服务端 video_read 抽帧桥接（全局关闭时也会放行所属分组）。',
  codexVideoReadBridgeDisabled: '禁用视频读取桥接',
  codexVideoReadBridgeDisabledDesc: '显式禁止本账号参与 video_read 桥接调度，即使渠道或全局已开启。',
  codexVideoReadBridgeBadgeInherit: '渠道 / 全局策略',
  codexVideoReadBridgeBadgeEnabled: '视频桥接已开启',
  codexVideoReadBridgeBadgeDisabled: '视频桥接已关闭',
  codexVideoReadBridgeUnchanged: '保持原设置',
}
