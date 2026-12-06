import { computed, ref } from 'vue'
import { canvasApi, type CanvasOperation, type Member, type Membership, type MembershipModels, type Order } from '../../data/datasources/accountGroupCanvas'
import { reconcileOrder, stageMembership } from '../accountGroupDraft'

export function useCanvasChanges(message: (key: string) => string) {
  const memberships = ref<Membership[]>([])
  const orders = ref<Record<number, number[]>>({})
  const versions = ref<Record<number, string>>({})
  const conflicts = ref<number[]>([])
  // Per-membership model allowlists keyed by "group:account".
  const models = ref<Record<string, MembershipModels>>({})
  const saving = ref(false)
  const operations = computed((): CanvasOperation[] => [...memberships.value, ...Object.entries(orders.value).map(([group, account_ids]): Order => ({ type: 'reorder', group_id: Number(group), account_ids })), ...Object.values(models.value)])
  const groups = computed(() => [...new Set(operations.value.map(op => op.group_id))])
  function remember(id: number, version?: string) {
    if (!version) throw new Error(message('unavailable'))
    if (versions.value[id] && versions.value[id] !== version && groups.value.includes(id)) {
      conflicts.value = [...new Set([...conflicts.value, id])]
      throw new Error(message('conflict'))
    }
    versions.value[id] = version
  }
  function stage(type: Membership['type'], account: number, group: number, version?: string) {
    if (saving.value) return
    remember(group, version)
    memberships.value = stageMembership(memberships.value, type, account, group)
    if (type === 'remove') delete models.value[`${group}:${account}`]
    const order = orders.value[group]
    if (order) orders.value[group] = type === 'remove' ? order.filter(id => id !== account) : [...new Set([...order, account])]
  }
  function proposed(group: number, current: number[]) {
    const members = new Set(current)
    for (const op of memberships.value.filter(op => op.group_id === group)) {
      if (op.type === 'add') members.add(op.account_id)
      else members.delete(op.account_id)
    }
    return reconcileOrder(orders.value[group] ?? [...members], [...members])
  }
  function accept(group: number, current: number[], version: string) {
    if (saving.value) return
    if (orders.value[group]) orders.value[group] = proposed(group, current)
    memberships.value = memberships.value.filter(op => op.group_id !== group || (op.type === 'remove') === current.includes(op.account_id))
    versions.value[group] = version
    conflicts.value = conflicts.value.filter(id => id !== group)
  }
  function discard() {
    memberships.value = []; orders.value = {}; models.value = {}; versions.value = {}; conflicts.value = []
  }
  // Stage a membership's model allowlist; matching the saved list again is not a change.
  function setModels(group: number, account: number, next: string[], saved: string[], version?: string) {
    if (saving.value) return
    const keyOf = `${group}:${account}`
    const same = next.length === saved.length && next.every((model, index) => model === saved[index])
    if (same) {
      delete models.value[keyOf]
      if (!groups.value.includes(group)) delete versions.value[group]
      return
    }
    remember(group, version)
    models.value[keyOf] = { type: 'models', group_id: group, account_id: account, models: next }
  }
  const stagedModels = (group: number, account: number) => models.value[`${group}:${account}`]?.models
  // A custom order equal to the server order (after staged adds/removes) is not a change.
  function setOrder(group: number, current: number[], ids: number[]) {
    const custom = orders.value[group]
    delete orders.value[group]
    const base = proposed(group, current)
    if (base.length === ids.length && base.every((id, index) => id === ids[index])) {
      if (!groups.value.includes(group)) delete versions.value[group]
      return
    }
    orders.value[group] = custom && custom.length === ids.length && custom.every((id, index) => id === ids[index]) ? custom : [...ids]
  }
  // Undo one listed change; a group left without changes no longer needs its version or conflict.
  function revert(op: CanvasOperation) {
    if (saving.value) return
    if (op.type === 'reorder') delete orders.value[op.group_id]
    else if (op.type === 'models') delete models.value[`${op.group_id}:${op.account_id}`]
    else memberships.value = memberships.value.filter(item => item.account_id !== op.account_id || item.group_id !== op.group_id)
    if (!groups.value.includes(op.group_id)) {
      delete versions.value[op.group_id]
      conflicts.value = conflicts.value.filter(id => id !== op.group_id)
    }
  }
  async function save() {
    if (saving.value || !operations.value.length || conflicts.value.length) return false
    saving.value = true
    try {
      await canvasApi.save(Object.fromEntries(groups.value.map(id => [id, versions.value[id]])), operations.value)
      discard()
      return true
    } catch (error) {
      const status = (error as { status?: number }).status
      if (!status || status === 409 || status >= 500) conflicts.value = [...groups.value]
      throw error
    } finally { saving.value = false }
  }
  async function readMembers(id: number) {
    let cursor: string | undefined
    let version: string | undefined
    const members: Member[] = []
    const cursors = new Set<string>()
    do {
      const page = await canvasApi.members(id, cursor)
      if (!page.version || (version && version !== page.version)) throw new Error(message('incomplete'))
      version = page.version
      members.push(...page.items)
      cursor = page.next_cursor
      if (!cursor && members.length !== page.total || cursor && cursors.has(cursor)) throw new Error(message('incomplete'))
      if (cursor) cursors.add(cursor)
    } while (cursor)
    if (new Set(members.map(m => m.account_id)).size !== members.length) throw new Error(message('incomplete'))
    return { members, version }
  }
  return { memberships, orders, models, operations, conflicts, saving, stage, remember, proposed, accept, discard, setOrder, setModels, stagedModels, revert, save, readMembers }
}
