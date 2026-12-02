export default {
  emailPasswordAuth: '账号密码授权',
  emailPasswordDesc: '使用 Grok 账号密码换取 Build OAuth 凭据，格式为 email----password。该方式需运营方在后端开启后可用。',
  emailPasswordLabel: 'email----password',
  emailPasswordPlaceholder: "user{'@'}example.com----your-password",
  emailPasswordHint: '每行一条 email----password，支持批量。密码会原样提交（保留首尾空格），不会保存到账号凭据。',
  authorizeWithPassword: '密码授权并创建账号',
  authorizingPassword: '密码授权中...',
  pleaseEnterPassword: '请输入 email----password',
  failedToAuthorizePassword: 'Grok 密码授权失败',
  batchSuccess: '已通过密码授权创建 {count} 个 Grok 账号',
  batchPartialSuccess: '已创建 {success} 个 Grok 账号，{failed} 个失败',
  batchFailed: 'Grok 密码授权全部失败',
}
