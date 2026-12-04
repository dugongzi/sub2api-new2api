export const userSectionOrder = {
  sectionWorkspace: ['/dashboard', '/keys', '/usage', '/available-channels', '/monitor', '/model-plaza'],
  sectionTools: ['/media-studio', '/batch-image', '/settings/mcp'],
  sectionBilling: ['/purchase', '/subscriptions', '/orders', '/redeem', '/activity-center', '/activity-center/records', '/affiliate'],
  sectionAccount: ['/support', '/profile'],
}

export const adminSectionOrder = {
  sectionOverview: ['/admin/dashboard', '/admin/usage', '/admin/ops'],
  sectionResources: ['/admin/accounts', '/admin/account-inspection', '/admin/account-quality', '/admin/state-diagnostics', '/admin/proxies', '/admin/egress', '/admin/groups', '/admin/group-routing-schemes', '/admin/channels', '/admin/custom-model-config'],
  sectionCommerce: ['/admin/users', '/admin/subscriptions', '/admin/orders', '/admin/redeem', '/admin/promo-codes', '/admin/activity-center/campaigns', '/admin/affiliates'],
  sectionOperations: ['/admin/support', '/admin/announcements'],
  sectionSystem: ['/admin/security-audit', '/admin/audit-logs', '/admin/multi-instance', '/admin/plugins', '/keys', '/settings/mcp', '/admin/settings'],
}

/** Group already-visible links. Site-defined menu entries follow the last section. */
export function groupSidebarItems<T extends { path: string }>(items: T[], order: Record<string, string[]>) {
  const remaining = new Map(items.map(item => [item.path, item]))
  const sections = Object.entries(order).map(([title, paths]) => {
    const links: T[] = []
    for (const path of paths) {
      const item = remaining.get(path)
      if (item) {
        links.push(item)
        remaining.delete(path)
      }
    }
    return { title, items: links }
  })
  sections[sections.length - 1].items.push(...remaining.values())
  return sections.filter(section => section.items.length > 0)
}
