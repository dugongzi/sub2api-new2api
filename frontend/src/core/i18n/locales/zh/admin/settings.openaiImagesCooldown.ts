export default {
  title: 'OpenAI OAuth 图片工具不可用冷却',
  description: '配置上游返回图片工具不可用时，暂停该 OpenAI OAuth 账号图片生成调度的冷却时长',
  cooldownMinutes: '冷却时长（分钟）',
  cooldownMinutesHint: '受影响的 OAuth 账号暂停图片生成调度的持续时间（1-120 分钟，默认 30 分钟）',
  rangeError: '冷却时长必须是 1 到 120 之间的整数',
  loadFailed: '加载 OpenAI OAuth 图片冷却设置失败',
  saved: 'OpenAI OAuth 图片冷却设置保存成功',
  saveFailed: '保存 OpenAI OAuth 图片冷却设置失败'
}
