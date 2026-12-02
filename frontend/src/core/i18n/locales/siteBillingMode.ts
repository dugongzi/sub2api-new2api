export const siteBillingModeMessages = {
  en: {
    title: 'Site billing mode',
    description: 'Choose what users can buy on the purchase page. The default is Recharge & subscription.',
    label: 'Purchase options',
    options: {
      rechargeAndSubscription: 'Recharge & subscription',
      rechargeOnly: 'Recharge only',
      subscriptionOnly: 'Subscription only',
    },
    hints: {
      rechargeAndSubscription: 'The purchase page offers both balance top-ups and subscription plans.',
      rechargeOnly: 'Users can top up their balance. This hides My Subscriptions, subscription plans, the header subscription badge and the billing type filter in Usage. My Subscriptions redirects to the landing page. Subscription Management is hidden from the admin sidebar but remains accessible by URL to authorized admins. Existing subscriptions and subscription redeem codes continue to work.',
      subscriptionOnly: 'The sidebar shows Subscription and the purchase page offers subscription plans only. Balance top-up orders are disabled. Redeem codes, affiliate payouts and other balance credits still work.',
    },
    bothDisabled: 'Both purchase options are currently disabled. Select a mode to change this setting.',
  },
  zh: {
    title: '站点计费模式',
    description: '选择用户在购买页可以购买的项目。默认提供「充值和订阅」。',
    label: '购买方式',
    options: {
      rechargeAndSubscription: '充值和订阅',
      rechargeOnly: '仅充值',
      subscriptionOnly: '仅订阅',
    },
    hints: {
      rechargeAndSubscription: '购买页提供余额充值和订阅套餐。',
      rechargeOnly: '用户可以充值余额。「我的订阅」、购买页订阅套餐、顶栏订阅徽章和用量页计费类型筛选会隐藏。直接访问「我的订阅」将跳回首页。管理端也会隐藏「订阅管理」入口，有权限的管理员仍可通过地址访问。已有订阅照常计费，订阅兑换码仍可使用。',
      subscriptionOnly: '侧边栏入口显示为「订阅」，购买页只提供订阅套餐。余额充值下单已关闭，兑换码、返利等余额入账仍可使用。',
    },
    bothDisabled: '当前配置已同时关闭充值和订阅购买。选择任一模式即可更改此设置。',
  },
}
