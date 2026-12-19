export default {
  cnyPricing: {
    title: '中国模型计价币种',
    description: 'DeepSeek、Kimi、智谱 GLM、MiniMax 模型的内置价格。',
    label: '使用官网人民币价格',
    hint: '开启：直接按官网人民币价的数字计费，不做汇率换算。关闭：使用官网美元价。渠道价格和 pricing.override_file 仍然优先；官网没有人民币价的模型仍按美元价计。',
  },
  usageRecords: {
    title: '使用记录',
    description: '与终端用户可见的用量及失败请求记录相关的设置。',
  },
}
