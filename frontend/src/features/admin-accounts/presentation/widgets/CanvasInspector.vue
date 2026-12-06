<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { VueDraggable } from 'vue-draggable-plus'
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'
import type { Kind, Relation, Member, Entity, CanvasDetails } from '../../data/datasources/accountGroupCanvas'
import { isConfirmedUngrouped, sortMembersByMargin as sortByGrossMargin } from '../accountGroupDraft'

const props = defineProps<{
  node?: CanvasDetails
  showNodeActions?: boolean
  editable?: boolean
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
  priority: [groupId: number, accountId: number, priority: number]
  note: [kind: Kind, id: number, text: string]
}>()
const { t, locale } = useI18n()

const spread = computed(() => {
  const cost = props.edge?.account.rate_multiplier
  const price = props.edge?.group.rate_multiplier
  return cost == null || price == null ? null : price - cost
})
const margin = computed(() => {
  const price = props.edge?.group.rate_multiplier
  return spread.value == null || price == null || price <= 0 ? null : spread.value / price
})
const group = computed(() => props.node?.kind === 'group' ? props.node : undefined)
const account = computed(() => props.node?.kind === 'account' ? props.node : undefined)
const profit = computed(() => group.value?.profit)
const routing = computed(() => group.value?.routing)
const canEditPriority = computed(() => !!props.editable && !props.edge?.pending && (props.edge?.relation.priority ?? 0) > 0)

const knownStatuses = new Set(['active', 'inactive', 'error', 'rate_limited', 'temp_unschedulable', 'overloaded'])
function statusLabel(status: string) {
  return knownStatuses.has(status) ? t(`admin.accounts.canvasInfo.status.${status}`) : status
}
function format(value: number | null | undefined, percent = false) {
  if (value == null) return '—'
  const formatted = new Intl.NumberFormat(locale.value, {
    style: percent ? 'percent' : 'decimal', maximumFractionDigits: percent ? 2 : 4,
  }).format(value)
  return percent ? formatted : `${formatted}×`
}

const memberRows = computed(() => {
  const order = props.memberOrder
  if (order) {
    return order.ids.map((id, index) => {
      const member = order.members.find(item => item.account_id === id)
      return {
        account_id: id,
        name: member?.name || `#${id}`,
        priority: index + 1,
        status: member?.status ?? null,
        schedulable: member?.schedulable ?? null,
        rate_multiplier: member?.rate_multiplier ?? null,
      } satisfies Member
    })
  }
  return (props.node?.relations ?? [])
    .filter(relation => relation.kind === 'account')
    .map((relation, index) => ({
      account_id: relation.id,
      name: relation.name,
      priority: relation.priority ?? index + 1,
      status: relation.status ?? null,
      schedulable: relation.schedulable ?? null,
      rate_multiplier: relation.rate_multiplier ?? null,
    } satisfies Member))
})
const price = computed(() => props.memberOrder?.price ?? group.value?.rate_multiplier ?? null)
const locked = computed(() => !!props.memberOrder?.locked)
const canReorder = computed(() => !!props.memberOrder && !locked.value && !!props.editable)
const canSortByMargin = computed(() =>
  canReorder.value && price.value != null && price.value > 0 && memberRows.value.some(member => member.rate_multiplier != null),
)
function memberSpread(member: Member) {
  return member.rate_multiplier == null || price.value == null ? null : price.value - member.rate_multiplier
}
function memberDisabled(member: Member) {
  return member.schedulable === false || member.status === 'inactive'
}
function reorder(ids: number[]) {
  if (!props.memberOrder || locked.value || !props.editable) return
  emit('reorder', props.memberOrder.groupId, ids)
}
function move(index: number, step: number) {
  const ids = props.memberOrder?.ids.slice()
  if (!ids || index + step < 0 || index + step >= ids.length) return
  const [id] = ids.splice(index, 1)
  ids.splice(index + step, 0, id)
  reorder(ids)
}
function sortMembersByMargin() {
  if (!canSortByMargin.value) return
  const rows = memberRows.value.map(member => ({ id: member.account_id, rate_multiplier: member.rate_multiplier }))
  reorder(sortByGrossMargin(rows, price.value ?? undefined).map(row => row.id))
}
const belowThreshold = computed(() => {
  const threshold = profit.value?.profit_min_margin
  if (!profit.value?.profit_control_enabled || threshold == null || price.value == null || price.value <= 0) return 0
  return memberRows.value.filter(member => {
    const value = memberSpread(member)
    return value != null && value / price.value! < threshold
  }).length
})
const edgeWarnings = computed(() => {
  const edge = props.edge
  if (!edge) return []
  const result: string[] = []
  const price = edge.group.rate_multiplier
  const threshold = edge.group.profit_threshold ?? edge.group.profit_min_margin
  if (spread.value != null && spread.value < 0) result.push(t('admin.accounts.canvasInfo.negativeSpread'))
  if ((edge.group.profit_enabled ?? edge.group.profit_control_enabled) && threshold != null && price != null && price > 0 && margin.value != null && margin.value < threshold)
    result.push(`${t('admin.accounts.canvasInfo.profitThreshold')}: ${format(margin.value, true)} < ${format(threshold, true)}`)
  if (edge.account.status && edge.account.status !== 'active') result.push(statusLabel(edge.account.status))
  if (edge.account.schedulable === false) result.push(t('admin.accounts.canvasInfo.unschedulable'))
  return result
})
function editPriority(event: Event) {
  const edge = props.edge
  if (!edge || !canEditPriority.value) return
  const value = Number((event.target as HTMLInputElement).value)
  if (!Number.isInteger(value) || value < 1) return
  emit('priority', edge.group.id, edge.account.id, value)
}
const editingNote = ref(false)
const noteDraft = ref('')
const noteText = computed(() => (account.value ? account.value.notes : group.value?.description) ?? '')
function startNoteEdit() {
  noteDraft.value = noteText.value
  editingNote.value = true
}
function cancelNoteEdit() {
  editingNote.value = false
  noteDraft.value = ''
}
function saveNoteEdit() {
  if (!props.node) return
  emit('note', props.node.kind, props.node.id, noteDraft.value.trim())
  editingNote.value = false
  noteDraft.value = ''
}
watch(() => props.node?.kind, () => cancelNoteEdit())
watch(() => props.node?.id, () => cancelNoteEdit())
</script>

<template>
  <div class="canvas-inspector">
    <template v-if="edge">
      <div class="crumb">
        <Icon name="link" size="xs" />
        {{ t('admin.accounts.canvasView.edgeDetails') }}
        <strong>{{ edge.account.name }} → {{ edge.group.name }}</strong>
      </div>
      <section class="card">
        <h4>{{ t('admin.accounts.canvasInfo.costTitle') }}</h4>
        <dl>
          <dt>{{ t('admin.accounts.canvas.cost') }}</dt><dd>{{ format(edge.account.rate_multiplier) }}</dd>
          <dt>{{ t('admin.accounts.canvas.price') }}</dt><dd>{{ format(edge.group.rate_multiplier) }}</dd>
          <dt>{{ t('admin.accounts.canvas.spread') }}</dt><dd :class="{ loss: spread != null && spread < 0 }">{{ spread != null && spread >= 0 ? '+' : '' }}{{ format(spread) }}</dd>
          <dt>{{ t('admin.accounts.canvasView.margin') }}</dt><dd :class="{ loss: margin != null && margin < 0 }">{{ format(margin, true) }}</dd>
        </dl>
        <p class="hint">{{ t('admin.accounts.canvasInfo.costBasis') }}</p>
      </section>
      <section v-if="edgeWarnings.length" class="card warn-card">
        <h4>{{ t('admin.accounts.canvasInfo.warnings') }} · {{ edgeWarnings.length }}</h4>
        <ul><li v-for="warning in edgeWarnings" :key="warning">{{ warning }}</li></ul>
      </section>
      <section class="card">
        <h4>{{ t('admin.accounts.canvasInfo.groupAttributes') }}</h4>
        <div class="field">
          <label for="canvas-edge-priority">{{ t('admin.accounts.canvasView.priority') }}</label>
          <input
            id="canvas-edge-priority"
            type="number"
            min="1"
            step="1"
            :value="edge.pending ? '' : edge.relation.priority"
            :disabled="!canEditPriority"
            :placeholder="edge.pending ? t('admin.accounts.canvas.unassigned') : undefined"
            @change="editPriority"
          />
        </div>
        <div class="field">
          <label>{{ t('admin.accounts.canvas.cost') }}</label>
          <input type="text" :value="format(edge.account.rate_multiplier)" readonly />
        </div>
        <p class="hint">{{ t('admin.accounts.canvasInfo.priorityHint') }}</p>
      </section>
      <div class="actions">
        <button type="button" :disabled="!canSortByMargin" @click="sortMembersByMargin">{{ t('admin.accounts.canvas.sortByMargin') }}</button>
        <button type="button" class="loss" @click="emit('remove', edge.relation)">{{ t('admin.accounts.canvas.remove') }}</button>
      </div>
    </template>

    <template v-else-if="node">
      <div class="crumb">
        <PlatformIcon :platform="node.platform as GroupPlatform" />
        {{ t(`admin.accounts.canvas.${node.kind}`) }}
        <strong>{{ node.name }}</strong>
      </div>
      <section class="card">
        <h4>{{ node.name }}</h4>
        <dl>
          <dt>{{ t('admin.accounts.platform') }}</dt><dd>{{ node.platform }}</dd>
          <template v-if="account"><dt>{{ t('admin.accounts.canvasInfo.type') }}</dt><dd>{{ node.type || '—' }}</dd></template>
          <dt>{{ t(`admin.accounts.canvas.${node.kind === 'group' ? 'price' : 'cost'}`) }}</dt><dd>{{ format(node.rate_multiplier) }}</dd>
          <template v-if="account"><dt>{{ t('admin.accounts.canvasInfo.statusLabel') }}</dt><dd>{{ node.status ? statusLabel(node.status) : '—' }}</dd></template>
          <dt>{{ t(`admin.accounts.canvasInfo.${account ? 'groups' : 'accounts'}`) }}</dt><dd>{{ node.relation_count ?? node.relations.length }}</dd>
        </dl>
        <p v-if="account && isConfirmedUngrouped(node.ungrouped)" class="loss">{{ t('admin.accounts.canvas.isolated') }}</p>
      </section>
      <section class="card notes-card">
        <div class="card-head">
          <h4>{{ t('admin.accounts.notes') }} <small>{{ account ? 'accounts.notes' : 'groups.description' }}</small></h4>
          <button v-if="!editingNote" type="button" class="btn-mini" @click="startNoteEdit">
            <Icon name="edit" size="xs" />{{ t('common.edit') }}
          </button>
        </div>
        <template v-if="editingNote">
          <textarea v-model="noteDraft" class="notes-input" rows="3" />
          <div class="notes-actions">
            <button type="button" class="btn-mini" @click="cancelNoteEdit">{{ t('common.cancel') }}</button>
            <button type="button" class="btn-mini primary" @click="saveNoteEdit">{{ t('common.save') }}</button>
          </div>
        </template>
        <p v-else class="notes-text">{{ noteText || t('admin.accounts.canvasInfo.noNotes') }}</p>
      </section>
      <div v-if="showNodeActions" class="actions column">
        <button type="button" class="btn btn-primary" @click="emit('edit', node.kind, node.id)">
          <Icon name="edit" size="sm" />{{ t('common.edit') }} · {{ t(`admin.accounts.canvas.${node.kind}`) }}
        </button>
        <button v-if="account" type="button" aria-haspopup="menu" @click="emit('more', node.id, $event)">{{ t('admin.accounts.moreActions') }}</button>
      </div>
      <section v-if="group && profit" class="card">
        <h4><Icon name="shield" size="xs" /> {{ t('admin.accounts.canvasInfo.profitControl') }}</h4>
        <dl>
          <dt>{{ t('admin.accounts.canvas.profit') }}</dt>
          <dd>{{ t(profit.profit_control_enabled ? 'common.enabled' : 'common.disabled') }}</dd>
          <dt>{{ t('admin.accounts.canvasInfo.profitThreshold') }}</dt>
          <dd>{{ format(profit.profit_min_margin, true) }}</dd>
          <template v-if="profit.profit_safety_buffer != null">
            <dt>{{ t('admin.accounts.canvasInfo.profitSafetyBuffer') }}</dt>
            <dd>{{ format(profit.profit_safety_buffer, true) }}</dd>
          </template>
          <dt>{{ t('admin.accounts.canvasInfo.spreadRange') }}</dt>
          <dd>{{ format(profit.min_spread) }}<template v-if="profit.min_spread !== profit.max_spread"> – {{ format(profit.max_spread) }}</template></dd>
        </dl>
        <p class="hint" :class="{ loss: belowThreshold > 0 }">
          {{ t('admin.accounts.canvasInfo.belowThreshold', { count: belowThreshold }) }}
        </p>
      </section>
      <section v-if="group && routing" class="card">
        <h4><Icon name="chart" size="xs" /> {{ t('admin.accounts.canvas.routing') }} <small>{{ t(routing.enabled ? 'common.enabled' : 'common.disabled') }}</small></h4>
        <p v-if="!routing.rules.length" class="hint">{{ t('admin.accounts.canvasInfo.noRules') }}</p>
        <div v-for="rule in routing.rules" :key="rule.pattern" class="rule">
          <code>{{ rule.pattern }}</code>
          <ol v-if="rule.targets.length" class="targets">
            <li v-for="(target, i) in rule.targets" :key="i">
              <button type="button" :disabled="target.id == null" @click="target.id != null && emit('locate', 'account', target.id)">
                {{ target.id == null ? t('admin.accounts.canvasInfo.unavailableTarget') : (target.name || `#${target.id}`) }}
              </button>
            </li>
          </ol>
          <p v-else class="hint">{{ t('admin.accounts.canvasInfo.noTargets') }}</p>
        </div>
      </section>
      <section v-if="group" class="card">
        <h4>{{ t('admin.accounts.canvasInfo.relationList') }} <small>{{ t('admin.accounts.canvasInfo.relationListHint') }}</small></h4>
        <VueDraggable
          tag="ol"
          class="priority-list"
          :model-value="memberRows.map(member => member.account_id)"
          handle=".grip"
          :disabled="!canReorder"
          @update:model-value="reorder"
        >
          <li v-for="(member, index) in memberRows" :key="member.account_id" class="priority-item">
            <span class="grip" :class="{ disabled: !canReorder }" aria-hidden="true">⋮⋮</span>
            <span class="seq">{{ index + 1 }}</span>
            <button type="button" class="pname" @click="emit('locateEdge', member.account_id, group.id)">{{ member.name }}</button>
            <span class="pmargin" :class="{ loss: (memberSpread(member) ?? 0) < 0 }">
              {{ memberSpread(member) == null ? '—' : `${memberSpread(member)! >= 0 ? '+' : ''}${memberSpread(member)}×` }}
            </span>
            <span v-if="memberDisabled(member)" class="pdisabled">{{ t('admin.accounts.canvasInfo.status.inactive') }}</span>
            <span class="pbadge">P{{ member.priority }}</span>
            <button type="button" class="step" :aria-label="t('admin.accounts.canvas.up')" :disabled="!canReorder || !index" @click="move(index, -1)"><Icon name="arrowUp" size="xs" /></button>
            <button type="button" class="step" :aria-label="t('admin.accounts.canvas.down')" :disabled="!canReorder || index === memberRows.length - 1" @click="move(index, 1)"><Icon name="arrowDown" size="xs" /></button>
          </li>
        </VueDraggable>
        <p v-if="!memberRows.length" class="hint">{{ t('admin.accounts.canvasInfo.noRelationsShort') }}</p>
        <p v-else-if="!canReorder" class="hint">{{ t('admin.accounts.canvasInfo.orderLocked') }}</p>
        <div class="actions">
          <button type="button" :disabled="!canSortByMargin" @click="sortMembersByMargin">{{ t('admin.accounts.canvas.sortByMargin') }}</button>
        </div>
      </section>
      <section v-if="account && node.relations.length" class="card">
        <h4>{{ t('admin.accounts.canvasInfo.groups') }} <small>{{ node.relations.length }}</small></h4>
        <ul class="relations">
          <li v-for="relation in node.relations" :key="relation.id">
            <button type="button" @click="emit('locate', relation.kind, relation.id)">
              <span>{{ relation.name }} <small>#{{ relation.id }}</small></span>
              <span class="pbadge">P{{ relation.priority }}</span>
            </button>
          </li>
        </ul>
      </section>
    </template>

    <div v-else class="placeholder">
      <p v-for="hint in ['inspectEdge', 'inspectAccount', 'inspectGroup']" :key="hint">{{ t(`admin.accounts.canvasView.${hint}`) }}</p>
    </div>
  </div>
</template>

<style scoped>
.canvas-inspector { font-size: .8125rem; }
.card { padding: .75rem; margin-bottom: .75rem; border: 1px solid var(--line); border-radius: .625rem; background: var(--surface); overflow-wrap: anywhere; }
.card h4 { display: flex; align-items: center; gap: .3rem; margin: 0 0 .55rem; color: var(--ink); font-size: .75rem; font-weight: 600; }
.card h4 small { color: var(--muted); font-size: .625rem; font-weight: 400; }
.card-head { display: flex; align-items: center; justify-content: space-between; gap: .5rem; }
.card-head h4 { margin: 0; }
.crumb { display: flex; align-items: center; gap: .375rem; margin: .1rem 0 .75rem; color: var(--muted); font-size: .6875rem; }
.crumb strong { color: var(--ink); font-size: .8125rem; }
.notes-text { margin-top: .5rem; color: #475569; font-size: .71875rem; line-height: 1.7; white-space: pre-wrap; word-break: break-word; }
.notes-input { width: 100%; margin-top: .5rem; padding: .4rem .5rem; border: 1px solid var(--line); border-radius: .4rem; background: var(--surface); color: var(--ink); font: inherit; font-size: .71875rem; line-height: 1.7; resize: vertical; }
.notes-actions { display: flex; justify-content: flex-end; gap: .375rem; margin-top: .4rem; }
.notes-actions .primary { background: var(--ink); border-color: var(--ink); color: var(--surface); }
.actions { display: flex; flex-wrap: wrap; gap: .375rem; margin-top: .5rem; }
.actions.column { flex-direction: column; margin: .25rem 0 .75rem; }
.actions button, .targets button, .btn-mini, .step { padding: .3rem .5rem; border: 1px solid var(--line); border-radius: .4rem; background: var(--surface); }
.btn-mini { display: inline-flex; align-items: center; gap: .25rem; font-size: .6875rem; }
.actions button:hover:enabled, .btn-mini:hover, .step:hover:enabled, .pname:hover { background: var(--subtle); color: var(--ink); }
dl { display: grid; grid-template-columns: 1fr auto; gap: .3rem; }
dt { color: var(--muted); }
dd { margin: 0; text-align: end; font-variant-numeric: tabular-nums; color: var(--ink); }
.hint { margin-top: .45rem; color: #9ca3af; font-size: .65625rem; line-height: 1.6; }
.warn-card { border-color: #fcd34d; background: #fffbeb; color: #92400e; }
.warn-card h4 { color: #92400e; }
.warn-card ul { margin-top: .4rem; list-style: disc inside; }
.loss, [role=alert] { color: #dc2626; }
.field { margin-bottom: .6rem; }
.field label { display: block; margin-bottom: .3rem; color: #475569; font-size: .6875rem; font-weight: 600; }
.field input { width: 100%; padding: .35rem .5rem; border: 1px solid var(--line); border-radius: .4rem; background: var(--surface); color: var(--ink); font: inherit; }
.field input[readonly], .field input:disabled { background: var(--subtle); color: var(--muted); cursor: not-allowed; }
.rule { border-top: 1px solid var(--line); padding-top: .5rem; margin-top: .5rem; }
.rule code { color: var(--ink); font-size: .6875rem; }
.targets { list-style: decimal; padding-inline-start: 1.4rem; }
.targets li { margin-top: .25rem; }
.targets button:disabled { color: var(--muted); }
.relations { max-height: 16rem; overflow-y: auto; }
.relations button { display: flex; width: 100%; align-items: center; justify-content: space-between; gap: .5rem; padding: .35rem 0; text-align: start; }
.relations small { color: var(--muted); }
.priority-list { display: grid; gap: .375rem; }
.priority-item { display: flex; align-items: center; gap: .4rem; padding: .45rem .55rem; border: 1px solid var(--line); border-radius: .5rem; background: var(--surface); font-size: .75rem; }
.priority-item:hover { border-color: #0d9488; }
.grip { color: #9ca3af; letter-spacing: -2px; font-size: .8125rem; cursor: grab; touch-action: none; }
.grip.disabled { cursor: default; opacity: .45; }
.seq { width: 18px; height: 18px; flex: 0 0 18px; display: inline-flex; align-items: center; justify-content: center; border-radius: 50%; background: #f3e8ff; color: #7c3aed; font-size: .6875rem; font-weight: 700; }
.pname { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: start; font-weight: 600; color: var(--ink); background: transparent; border: 0; }
.pmargin { font-size: .6875rem; color: #0f766e; font-variant-numeric: tabular-nums; }
.pmargin.loss { color: #dc2626; }
.pdisabled { color: #9ca3af; font-size: .625rem; }
.pbadge { color: #0f766e; font-size: .6875rem; font-variant-numeric: tabular-nums; }
.step { padding: .1rem .3rem; }
.step:disabled { opacity: .35; }
.placeholder { padding: 1.6rem .6rem; text-align: center; line-height: 1.9; color: var(--muted); }
</style>
