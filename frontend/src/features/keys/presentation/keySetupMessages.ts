export const keySetupMessages = {
  en: {
    keys: {
      useKeyModal: {
        codexModelCatalog: {
          mode: 'Catalog source',
          off: 'Off (use the client defaults)',
          remote: 'Remote catalog (Codex 0.156.0+)',
          local: 'Local file (older clients)',
          oversized: 'The complete catalog exceeds the 1 MiB remote limit. Local file mode is selected; download it to the configured path.',
          title: 'Codex model catalog',
          description: 'Codex loads and refreshes the remote catalog using your configured authentication. For local file mode, fetch the catalog below and save it at the configured path.',
          fetch: 'Fetch catalog',
          retry: 'Retry',
          download: 'Download catalog',
          modelsCount: '{count} models ready to download',
          errorDescription: 'The catalog could not be fetched with this API key.',
        },
        routedGroup: 'Configure your client to use the {group} group.',
        compositeGroup: 'Configure your client to use this composite routing group.',
        routedCodex: {
          description: 'Configure Codex to send Responses requests through this group.',
          note: 'Set SUB2API_API_KEY in the shell that runs Codex.',
          configTomlHint: 'Save config.toml and export SUB2API_API_KEY before starting Codex.'
        }
      }
    }
  },
  zh: {
    keys: {
      useKeyModal: {
        codexModelCatalog: {
          mode: '目录来源',
          off: '关闭（使用客户端默认目录）',
          remote: '远程目录（Codex 0.156.0+）',
          local: '本地文件（旧版客户端）',
          oversized: '完整目录超过远程加载的 1 MiB 限制，已改为本地文件。请下载目录并保存到配置中的路径。',
          title: 'Codex 模型目录',
          description: 'Codex 会使用配置中的认证信息加载并刷新远程目录。使用本地文件模式时，请在下方获取目录并保存到配置中的路径。',
          fetch: '获取目录',
          retry: '重试',
          download: '下载目录',
          modelsCount: '已获取 {count} 个模型',
          errorDescription: '无法使用当前 API Key 获取模型目录。'
        },
        routedGroup: '配置客户端以使用 {group} 分组。',
        compositeGroup: '配置客户端以使用当前混合路由分组。',
        routedCodex: {
          description: '配置 Codex 以通过当前分组发送 Responses 请求。',
          note: '请在运行 Codex 的终端里设置 SUB2API_API_KEY。',
          configTomlHint: '保存 config.toml，并在启动 Codex 前设置 SUB2API_API_KEY。'
        }
      }
    }
  },
}
