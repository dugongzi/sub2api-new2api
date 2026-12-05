<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAuthStore } from '@/features/auth'
import { VueDraggable } from 'vue-draggable-plus'
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import { extractApiErrorMessage } from '@/core/utils/apiError'
import { canvasApi, type Kind, type Target, type Relation, type Member, type Entity } from '../../data/datasources/accountGroupCanvas'
import { isConfirmedUngrouped, sortMembersByMargin as sortByGrossMargin } from '../accountGroupDraft'

type Panel = 'details' | 'routing' | 'profit'
const props = defineProps<{
  node?: Target
  showNodeActions?: boolean
  edge?: { relation: Relation; account: Entity; group: Entity; pending?: boolean }
  memberOrder?: { groupId: number; members: Member[]; ids: number[]; price?: number | null; locked?: boolean }
}>()
const emit = defineEmits<{
  edit: [kind: Kind, id: number]
  more: [accountId: number, event: MouseEvent]
  locate: [kind: Kind, id: number]
  members: [groupId: number]
  locateEdge: [accountId: number, groupId: number]
  remove: [relation: Relation]
  reorder: [groupId: number, ids: number[]]
}>()
const spread = computed(() => {
  const cost = props.edge?.account.rate_multiplier
  const price = props.edge?.group.rate_multiplier
  return cost == null || price == null ? null : price - cost
})
const warnings = computed(() => {
  const edge = props.edge;
  if (!edge) return [];
  const result = [];
  const price = edge.group.rate_multiplier;
  const threshold = edge.group.profit_threshold ?? edge.group.profit_min_margin;
  if (spread.value != null && spread.value < 0) result.push(t('admin.accounts.canvasInfo.negativeSpread'));
  if ((edge.group.profit_enabled ?? edge.group.profit_control_enabled) && threshold != null && price != null && price > 0 && spread.value != null && spread.value / price < threshold) result.push(`${t('admin.accounts.canvasInfo.profitThreshold')}: ${format(spread.value / price, true)} < ${format(threshold, true)}`);
  if (edge.account.status && edge.account.status !== 'active') result.push(statusLabel(edge.account.status));
  if (edge.account.schedulable === false) result.push(t('admin.accounts.canvasInfo.unschedulable'));
  return result;
});
const memberById = computed(() => new Map<number, Member>(props.memberOrder?.members.map(m => [m.account_id, m]) ?? []))
const memberNames = computed(() => new Map<number, string>(props.memberOrder?.members.map(m => [m.account_id, m.name]) ?? []))
const profitEnabled = computed(() => profit.value?.profit_enabled !== undefined ? profit.value.profit_enabled : profit.value?.profit_control_enabled)
const profitSafetyBuffer = computed(() => profit.value?.profit_safety_buffer)
const profitThreshold = computed(() => profit.value?.profit_threshold !== undefined ? profit.value.profit_threshold : profit.value?.profit_min_margin)
const canSortByMargin = computed(() => {
  const order = props.memberOrder
  return !!order && !order.locked && order.price != null && order.ids.some(id => memberById.value.get(id)?.rate_multiplier != null)
})
const knownStatuses = new Set(['active', 'inactive', 'error', 'rate_limited', 'temp_unschedulable', 'overloaded'])
function statusLabel(status: string) {
  return knownStatuses.has(status) ? t(`admin.accounts.canvasInfo.status.${status}`) : status
}
const formatPercent = (value: number) => new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 2 }).format(value)
function memberSpread(id: number) {
  const cost = memberById.value.get(id)?.rate_multiplier
  const price = props.memberOrder?.price
  return cost == null || price == null ? null : price - cost
}
function memberMargin(id: number) {
  const spread = memberSpread(id)
  const price = props.memberOrder?.price
  return spread == null || price == null || price <= 0 ? null : spread / price
}
function sortMembersByMargin() {
  const order = props.memberOrder
  if (!order || order.locked || order.price == null) return
  const rows = order.ids.map(id => ({ id, rate_multiplier: memberById.value.get(id)?.rate_multiplier }))
  if (!rows.some(row => row.rate_multiplier != null)) return
  reorder(sortByGrossMargin(rows, order.price).map(row => row.id))
}
function reorder(ids: number[]) {
  if (props.memberOrder && !props.memberOrder.locked) emit('reorder', props.memberOrder.groupId, ids)
}
function move(index: number, step: number) {
  const ids = props.memberOrder?.ids.slice()
  if (!ids || index + step < 0 || index + step >= ids.length) return
  const [id] = ids.splice(index, 1)
  ids.splice(index + step, 0, id)
  reorder(ids)
}
const { t, locale } = useI18n()
const authStore = useAuthStore()
const nodeTabs = computed(() => {
  const tabs: Panel[] = ['details']
  if (props.node?.kind === 'group') {
    if (authStore.hasPermission('groups.read')) tabs.push('routing')
    if (authStore.isAdmin) tabs.push('profit')
  }
  return tabs
})
const details = ref<Awaited<ReturnType<typeof canvasApi.details>>>()
const routing = ref<Awaited<ReturnType<typeof canvasApi.routing>>>()
const profit = ref<Awaited<ReturnType<typeof canvasApi.profit>>>()
const panel = ref<Panel>()
const busy = ref(false)
const error = ref('')
let request = 0

watch([() => props.node?.kind, () => props.node?.id, () => props.node?.version], () => {
  request++
  panel.value = undefined
  busy.value = false
  error.value = ''
})

async function inspect(next: Panel) {
  if (!props.node) return
  const token = ++request
  panel.value = next
  busy.value = true
  error.value = ''
  const { kind, id } = props.node
  try {
    if (next === 'details') {
      const result = await canvasApi.details(kind, id)
      if (token === request) details.value = result
    } else if (next === 'routing') {
      const result = await canvasApi.routing(id)
      if (token === request) routing.value = result
    } else {
      const result = await canvasApi.profit(id)
      if (token === request) profit.value = result
    }
  } catch (e) {
    if (token === request) error.value = extractApiErrorMessage(e, t('common.error'))
  } finally {
    if (token === request) busy.value = false
  }
}

function format(value: number | null, percent = false) {
  if (value == null) return '—'
  const formatted = new Intl.NumberFormat(locale.value, {
    style: percent ? 'percent' : 'decimal', maximumFractionDigits: percent ? 2 : 4,
  }).format(value)
  return percent ? formatted : `${formatted}×`
}
</script>

<template>
  <div class="canvas-inspector">
    <section v-if="node && (node.status != null || node.schedulable != null || isConfirmedUngrouped(node.ungrouped))" class="panel runtime-summary">
      <h4>{{ t('admin.accounts.canvasInfo.runtime') }}</h4>
      <dl>
        <template v-if="node.status != null"><dt>{{ t('admin.accounts.canvasInfo.statusLabel') }}</dt><dd>{{ statusLabel(node.status) }}</dd></template>
        <template v-if="node.schedulable != null"><dt>{{ t('admin.accounts.canvasInfo.schedulable') }}</dt><dd>{{ t(node.schedulable ? 'common.enabled' : 'common.disabled') }}</dd></template>
        <template v-if="node.kind === 'account' && isConfirmedUngrouped(node.ungrouped)"><dt>{{ t('admin.accounts.canvas.isolated') }}</dt><dd>{{ t('common.yes') }}</dd></template>
      </dl>
    </section>
    <section v-if="edge" class="panel">
      <div class="crumb"><Icon name="link" size="xs" /> {{ t('admin.accounts.canvasView.edgeDetails') }} <strong>{{ edge.account.name }} → {{ edge.group.name }}</strong></div>
      <dl>
        <dt>{{ t('admin.accounts.canvas.cost') }}</dt><dd>{{ format(edge.account.rate_multiplier ?? null) }}</dd>
        <dt>{{ t('admin.accounts.canvas.price') }}</dt><dd>{{ format(edge.group.rate_multiplier ?? null) }}</dd>
        <dt>{{ t('admin.accounts.canvas.spread') }}</dt><dd :class="{ loss: spread != null && spread < 0 }">{{ format(spread) }}</dd>
        <dt>{{ t('admin.accounts.canvasView.margin') }}</dt><dd>{{ format(spread != null && edge.group.rate_multiplier ? spread / edge.group.rate_multiplier : null, true) }}</dd>
      </dl>
    </section>
    <section v-if="warnings.length" class="panel warning-card">
      <h4>{{ t('admin.accounts.canvasInfo.warnings') }} · {{ warnings.length }}</h4>
      <ul><li v-for="warning in warnings" :key="warning">{{ warning }}</li></ul>
    </section>
    <section v-if="edge" class="panel">
      <dl><dt>{{ t('admin.accounts.canvasView.priority') }}</dt><dd>{{ edge.pending || edge.relation.priority < 0 ? t('admin.accounts.canvas.unassigned') : edge.relation.priority }}</dd>
      </dl>
      <div class="actions mt-2">
        <button type="button" @click="emit('members', edge.group.id)">{{ t('admin.accounts.canvas.members') }}</button>
        <button type="button" class="loss" @click="emit('remove', edge.relation)">{{ t('admin.accounts.canvas.remove') }}</button>
      </div>
    </section>
    <section v-if="memberOrder" class="panel">
      <h4>{{ t('admin.accounts.canvas.members') }} #{{ memberOrder.groupId }}</h4>
      <VueDraggable tag="ol" :model-value="memberOrder.ids" handle=".grip" :disabled="memberOrder.locked" @update:model-value="reorder">
        <li v-for="(id, i) in memberOrder.ids" :key="id" class="member-row">
          <span class="grip" aria-hidden="true">⠿</span><small>{{ i + 1 }}</small>
          <button type="button" class="member-name locate" @click="emit('locateEdge', id, memberOrder.groupId)">{{ memberNames.get(id) || `#${id}` }}</button>
          <span class="member-cost">{{ t('admin.accounts.canvas.cost') }} {{ memberById.get(id)?.rate_multiplier == null ? '—' : `${memberById.get(id)?.rate_multiplier}×` }}</span>
          <span v-if="memberById.get(id)?.status != null || memberById.get(id)?.schedulable != null" class="runtime" :class="{ unavailable: memberById.get(id)?.schedulable === false || memberById.get(id)?.status === 'inactive' || memberById.get(id)?.status === 'error', warning: memberById.get(id)?.status != null && memberById.get(id)?.status !== 'active' && memberById.get(id)?.status !== 'inactive' && memberById.get(id)?.status !== 'error' }">
            <template v-if="memberById.get(id)?.status != null">{{ statusLabel(memberById.get(id)!.status!) }}</template>
            <template v-if="memberById.get(id)?.schedulable != null"> · {{ t(memberById.get(id)?.schedulable ? 'admin.accounts.canvasInfo.schedulable' : 'admin.accounts.canvasInfo.unschedulable') }}</template>
          </span>
          <span class="member-margin" :class="{ loss: memberSpread(id) != null && memberSpread(id)! < 0 }">{{ t('admin.accounts.canvas.spread') }} {{ memberSpread(id) == null ? '—' : `${memberSpread(id)}×` }} · {{ t('admin.accounts.canvasView.margin') }} {{ memberMargin(id) == null ? '—' : formatPercent(memberMargin(id)!) }}</span>
          <button type="button" :aria-label="t('admin.accounts.canvas.up')" :disabled="!i || memberOrder.locked" @click="move(i, -1)"><Icon name="arrowUp" size="xs" /></button>
          <button type="button" :aria-label="t('admin.accounts.canvas.down')" :disabled="i === memberOrder.ids.length - 1 || memberOrder.locked" @click="move(i, 1)"><Icon name="arrowDown" size="xs" /></button>
        </li>
      </VueDraggable>
      <div class="actions member-actions">
        <button type="button" :disabled="!canSortByMargin" @click="sortMembersByMargin">{{ t('admin.accounts.canvas.sortByMargin') }}</button>
      </div>
      <p v-if="!memberOrder.ids.length">{{ t('admin.accounts.canvasInfo.noRelations') }}</p>
    </section>
    <div v-if="node && showNodeActions" class="node-actions actions">
      <button type="button" class="btn btn-primary" @click="emit('edit', node.kind, node.id)"><Icon name="edit" size="sm" />{{ t('common.edit') }} · {{ t(`admin.accounts.canvas.${node.kind}`) }}</button>
      <button v-if="node.kind === 'account'" type="button" aria-haspopup="menu" @click="emit('more', node.id, $event)">{{ t('admin.accounts.moreActions') }}</button>
      <button v-else type="button" @click="emit('members', node.id)">{{ t('admin.accounts.canvas.members') }}</button>
    </div>
    <div v-if="node" class="actions">
      <button v-for="tab in nodeTabs"
        :key="tab" type="button" :aria-pressed="panel === tab" :disabled="busy && panel === tab" @click="inspect(tab)">
        {{ t(`admin.accounts.canvas.${tab}`) }}
      </button>
    </div>
    <section v-if="node && panel" class="panel" :aria-busy="busy">
      <p v-if="busy" role="status">{{ t('common.loading') }}</p>
      <p v-else-if="error" role="alert">{{ error }}</p>
      <template v-else-if="panel === 'details' && details">
        <h4>{{ t('admin.accounts.notes') }}</h4>
        <p class="note">{{ (node.kind === 'account' ? details.notes : details.description) || '—' }}</p>
        <h4>{{ t(`admin.accounts.canvasInfo.${node.kind === 'account' ? 'groups' : 'accounts'}`) }} <small>{{ details.relations?.length }}</small></h4>
        <ul v-if="details.relations?.length" class="relations">
          <li v-for="n in details.relations" :key="n.id">
            <button type="button" @click="emit('locate', n.kind, n.id)"><span>{{ n.name }} <small>#{{ n.id }}</small></span><Icon name="chevronRight" size="xs" /></button>
          </li>
        </ul>
        <p v-else>{{ t('admin.accounts.canvasInfo.noRelations') }}</p>
      </template>
      <template v-else-if="panel === 'routing' && routing">
        <h4>{{ t('admin.accounts.canvas.routing') }} <small>{{ t(routing.enabled ? 'common.enabled' : 'common.disabled') }}</small></h4>
        <p v-if="!routing.rules.length">{{ t('admin.accounts.canvasInfo.noRules') }}</p>
        <div v-for="rule in routing.rules" :key="rule.pattern" class="rule">
          <code>{{ rule.pattern }}</code>
          <ol v-if="rule.targets.length" class="targets">
            <li v-for="(target,i) in rule.targets" :key="i">
              <button type="button" :disabled="target.id == null" @click="target.id != null && emit('locate', 'account', target.id)">{{ target.id == null ? t('admin.accounts.canvasInfo.unavailableTarget') : (target.name || `#${target.id}`) }}</button>
            </li>
          </ol>
          <p v-else>{{ t('admin.accounts.canvasInfo.noTargets') }}</p>
        </div>
      </template>
      <template v-else-if="panel === 'profit' && profit">
        <h4>{{ t('admin.accounts.canvas.profit') }}</h4>
        <dl>
          <dt>{{ t('admin.accounts.canvasInfo.spreadRange') }}</dt>
        <dd>{{ format(profit.min_spread) }}<template v-if="profit.min_spread !== profit.max_spread"> – {{ format(profit.max_spread) }}</template></dd>
        <dt>{{ t('admin.accounts.canvasInfo.profitControl') }}</dt>
        <dd>{{ profitEnabled == null ? '—' : t(profitEnabled ? 'common.enabled' : 'common.disabled') }}</dd>
        <dt>{{ t('admin.accounts.canvasInfo.profitThreshold') }}</dt>
        <dd>{{ format(profitThreshold ?? null, true) }}</dd>
        <template v-if="profitSafetyBuffer != null"><dt>{{ t('admin.accounts.canvasInfo.profitSafetyBuffer') }}</dt><dd>{{ format(profitSafetyBuffer, true) }}</dd></template>
        <dt>{{ t('admin.accounts.canvas.margin') }}</dt>
        <dd :class="{ loss: profit.min_margin != null && profit.min_margin < 0 }">{{ format(profit.min_margin, true) }}</dd>
        </dl>
        <p>{{ t('admin.accounts.canvasInfo.profitBasis') }}</p>
      </template>
    </section>
  </div>
</template>

<style scoped>
.canvas-inspector { font-size: .8125rem; }
.actions { display: flex; flex-wrap: wrap; gap: .375rem; }
.node-actions { flex-direction: column; margin-bottom: .625rem; }
.actions button, .targets button { padding: .3rem .5rem; border: 1px solid var(--line); border-radius: .4rem; }
.actions button[aria-pressed=true], button:hover:enabled { background: var(--subtle); color: var(--ink); }
.panel { margin-top: .5rem; padding: .75rem; border: 1px solid var(--line); border-radius: .625rem; overflow-wrap: anywhere; }
.crumb { display: flex; align-items: center; gap: .375rem; margin: .25rem 0 .625rem; color: var(--muted); font-size: .6875rem; }
.crumb strong { color: var(--ink); font-size: .8125rem; }
.warning-card { border-color: #fcd34d; background: #fffbeb; color: #92400e; }
.warning-card ul { margin-top: .4rem; list-style: disc inside; }
.runtime-summary dd { font-weight: 650; }
.member-row .runtime { flex-basis: 100%; }
.member-row { flex-wrap: wrap; }
.member-margin { flex-basis: 100%; margin-inline-start: 1.25rem; }
.panel h4 { font-weight: 600; color: var(--ink); }
.panel small, .panel p, dt { color: var(--muted); }
.note { white-space: pre-wrap; margin-bottom: .75rem; }
.relations { max-height: 18rem; overflow-y: auto; }
.relations button { display: flex; width: 100%; align-items: center; justify-content: space-between; gap: .25rem; padding: .35rem 0; text-align: start; }
.member-row { display: flex; align-items: center; gap: .375rem; padding: .375rem 0; border-bottom: 1px solid var(--line); }
.member-name { flex: 1; }
.member-row button { padding: .375rem; }
.member-row button:disabled { opacity: .4; }
.grip { cursor: grab; touch-action: none; }
.rule, dl { border-top: 1px solid var(--line); padding-top: .5rem; margin-top: .5rem; }
.targets { list-style: decimal; padding-inline-start: 1.6rem; }
.targets li { margin-top: .25rem; }
.targets button:disabled { color: var(--muted); }
dl { display: grid; grid-template-columns: 1fr auto; gap: .35rem; }
dd { text-align: end; font-variant-numeric: tabular-nums; }
.loss, [role=alert] { color: var(--danger, #dc2626); }
</style>
