export default {
  codexVideoReadBridge: 'Codex video_read bridge',
  codexVideoReadBridgeDesc:
    'Controls in-memory MP4 staging (/v1/files) and server-side video_read bridging on non-streaming /v1/responses requests for direct OpenAI OAuth accounts. Account policy takes precedence over channel and global settings.',
  codexVideoReadBridgeInherit: 'Follow channel / global',
  codexVideoReadBridgeInheritDesc: 'No account override and follows the channel or global bridge setting.',
  codexVideoReadBridgeEnabled: 'Enable video_read bridge',
  codexVideoReadBridgeEnabledDesc: 'Explicitly enable /v1/files staging and server-side video_read bridging (also enables its group when global default is off).',
  codexVideoReadBridgeDisabled: 'Disable video_read bridge',
  codexVideoReadBridgeDisabledDesc: 'Explicitly exclude this account from video_read bridging even when enabled by channel or global settings.',
  codexVideoReadBridgeBadgeInherit: 'Channel / global policy',
  codexVideoReadBridgeBadgeEnabled: 'Video bridge on',
  codexVideoReadBridgeBadgeDisabled: 'Video bridge off',
  codexVideoReadBridgeUnchanged: 'Keep current settings',
}
