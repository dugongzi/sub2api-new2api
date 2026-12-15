export default {
  codexRequestCompression: 'Codex 请求压缩（zstd）',
  codexRequestCompressionDesc: '压缩 OAuth Codex 上游请求。沿用现有账号默认开启的行为，上游中转不支持 zstd 请求体时可关闭。',

        ignoreDefaultServiceTierDowngrade: '忽略上游 default 档位降级',
        ignoreDefaultServiceTierDowngradeDesc:
          '默认关闭。仅对自定义地址生效。若 Codex 中转始终回显 service_tier=default，开启后按出站 Fast / Ultrafast 档位计费。仍接受显式 flex 降级，不会升档。直连 OpenAI 官方 API 时始终按实际档位结算。',
        ignoreDefaultServiceTierDowngradeCustomBaseUrlHint:
          '检测到自定义 Base URL：如果该上游后端为第三方或自建 Codex 账号池，建议开启此开关，避免 Fast / Ultrafast 请求被降级按 Standard 计费。',

  flattenNamespaces: '摊平 Codex namespace 工具',
  flattenNamespacesDesc:
    '仅用于不接受 namespace 工具的 OAuth 中继兼容。默认关闭以保留原生 Codex namespace 声明；compact 请求始终使用摊平工具。',
  codexFingerprintMode: 'Codex 指纹收敛',
  codexFingerprintModeDesc:
    '仅对 OpenAI OAuth 账号按需启用。旧账号升级和新建账号均保持关闭，只有管理员显式选择后才会收敛标识。',
  codexFingerprintModeOff: '关闭（保留客户端标识）',
  codexFingerprintModeDevice: '仅设备',
  codexFingerprintModeSession: '设备与会话',
  codexFingerprintModeFull: '设备、会话与线程',
  codexPrewarmContinuation: 'Codex 账号预热',
  codexThinkingTagNormalization: '规范化 Codex 思考标签',
  codexThinkingTagNormalizationDesc:
    '仅用于 OpenAI API Key 的 Responses 降级：将返回正文开头的 <thinking>...</thinking> 转为 Codex 思考项。默认关闭。',
}
