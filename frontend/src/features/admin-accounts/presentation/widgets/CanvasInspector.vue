<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { VueDraggable } from 'vue-draggable-plus'
import { useI18n } from 'vue-i18n'
import Icon from '@/common/widgets/icons/Icon.vue'
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue'
import { platformIconClass } from '@/core/utils/platformColors'
import type { GroupPlatform } from '@/types'
import type { Kind, Relation, Member, Entity, CanvasDetails } from '../../data/datasources/accountGroupCanvas'
import { formatCanvasMultiplier, isConfirmedUngrouped, relationWarnings } from '../accountGroupDraft'
import { probeUpstreamBilling } from '../../data/datasources/adminAccountActions'
import { isUpstreamBillingProbeEligible } from '../upstreamBillingProbeEligibility'
import type { AccountPlatform, AccountType } from '@/types'
import { canvasCost } from '../canvasCost'
import CanvasMemberModels from './CanvasMemberModels.vue'

const costSourceKey = { probe: 'costSourceProbe', manual: 'costSourceManual', account: 'costSourceAccount' } as const

export type GroupPatch = { profit_control_enabled?: boolean; profit_min_margin?: number; model_routing_enabled?: boolean }

const props = defineProps<{
  node?: CanvasDetails
  editable?: boolean
  edge?: { relation: Relation; account: Entity; group: Entity; pending?: boolean; locked?: boolean; models?: string[]; savedModels?: string[] }
  memberOrder?: { groupId: number; members: Member[]; ids: number[]; price?: number | null; locked?: boolean }
  saveNote?: (kind: Kind, id: number, text: string) => Promise<boolean>
  saveGroup?: (id: number, patch: GroupPatch) => Promise<boolean>
}>()
const emit = defineEmits<{
  edit: [kind: Kind, id: number]
  rateSynced: []
  more: [accountId: number, event: MouseEvent]
  locate: [kind: Kind, id: number]
  locateEdge: [accountId: number, groupId: number]
  remove: [relation: Relation]
  reorder: [groupId: number, ids: number[]]
  priority: [groupId: number, accountId: number, priority: number]
  models: [groupId: number, accountId: number, models: string[]]
  sortGroup: [groupId: number]
}>()
const { t } = useI18n()
const p = (key: string, values?: Record<string, unknown>) => t(`admin.accounts.canvasPanel.${key}`, values ?? {})

const times = (value: number | null | undefined) => value == null ? '—' : `${formatCanvasMultiplier(value)}x`
const signed = (value: number | null | undefined) => value == null ? '—' : `${value >= 0 ? '+' : ''}${formatCanvasMultiplier(value)}x`

const group = computed(() => props.node?.kind === 'group' ? props.node : undefined)
const account = computed(() => props.node?.kind === 'account' ? props.node : undefined)
const probing = ref(false)
const probeFailed = ref(false)
watch(() => account.value?.id, () => { probeFailed.value = false })
async function syncRate(id: number) {
  if (probing.value) return
  probing.value = true
  probeFailed.value = false
  try {
    const result = await probeUpstreamBilling(id)
    if (account.value?.id !== id) return
    if (!result.error && result.snapshot?.status === 'ok') emit('rateSynced')
    else probeFailed.value = true
  } catch {
    if (account.value?.id === id) probeFailed.value = true
  } finally {
    probing.value = false
  }
}
const profit = computed(() => group.value?.profit)
const routing = computed(() => group.value?.routing)

const knownStatuses = new Set(['active', 'inactive', 'error', 'rate_limited', 'temp_unschedulable', 'overloaded'])
function statusLabel(status: string) {
  return knownStatuses.has(status) ? t(`admin.accounts.canvasInfo.status.${status}`) : status
}

const spread = computed(() => {
  const cost = canvasCost(props.edge?.account, props.edge?.group)
  const price = props.edge?.group.rate_multiplier
  return cost == null || price == null ? null : price - cost
})
const canEditPriority = computed(() => !!props.editable && !props.edge?.pending && (props.edge?.relation.priority ?? 0) > 0)
const edgeWarnings = computed(() => {
  const edge = props.edge
  if (!edge) return []
  return relationWarnings(edge.account, edge.group, spread.value).map(warning => ({
    level: warning.level,
    text: p(warning.key, warning.values?.status ? { ...warning.values, status: statusLabel(warning.values.status) } : warning.values),
  }))
})
// Pending edges have no membership row yet; a locked edge (saving or conflicted group) refuses edits.
const canEditModels = computed(() => !!props.editable && !props.edge?.pending && !props.edge?.locked)
function editModels(models: string[]) {
  const edge = props.edge
  if (!edge || !canEditModels.value) return
  emit('models', edge.group.id, edge.account.id, models)
}
function editPriority(event: Event) {
  const edge = props.edge
  if (!edge || !canEditPriority.value) return
  const value = Math.max(1, Math.min(999, Math.trunc(Number((event.target as HTMLInputElement).value) || 1)))
  emit('priority', edge.group.id, edge.account.id, value)
}

const memberRows = computed<Member[]>(() => {
  const order = props.memberOrder
  if (order && order.groupId === group.value?.id) {
    return order.ids.map((id, index) => {
      const member = order.members.find(item => item.account_id === id)
      return {
        account_id: id,
        name: member?.name || `#${id}`,
        priority: index + 1,
        status: member?.status ?? null,
        schedulable: member?.schedulable ?? null,
        rate_multiplier: member?.rate_multiplier ?? null,
      }
    })
  }
  return (group.value?.relations ?? [])
    .filter(relation => relation.kind === 'account')
    .map((relation, index) => ({
      account_id: relation.id,
      name: relation.name,
      priority: relation.priority ?? index + 1,
      status: relation.status ?? null,
      schedulable: relation.schedulable ?? null,
      rate_multiplier: relation.rate_multiplier ?? null,
    }))
})
const price = computed(() => props.memberOrder?.price ?? group.value?.rate_multiplier ?? null)
const canReorder = computed(() => !!props.memberOrder && props.memberOrder.groupId === group.value?.id && !props.memberOrder.locked && !!props.editable)
function memberSpread(member: Member) {
  return member.rate_multiplier == null || price.value == null ? null : price.value - member.rate_multiplier
}
function memberDisabled(member: Member) {
  return member.schedulable === false || member.status === 'inactive'
}
function reorder(ids: number[]) {
  if (!canReorder.value || !props.memberOrder) return
  emit('reorder', props.memberOrder.groupId, ids)
}
const belowThreshold = computed(() => {
  const threshold = profit.value?.profit_min_margin
  const value = price.value
  if (threshold == null || value == null || value <= 0) return 0
  return memberRows.value.filter(member => {
    const diff = memberSpread(member)
    return diff != null && diff / value < threshold
  }).length
})

const profitHidden = computed(() => profit.value?.profit_control_enabled == null)
const routingHidden = computed(() => !routing.value)
const groupSaving = ref(false)
async function patchGroup(patch: GroupPatch, input: HTMLInputElement, restore: () => void) {
  if (!group.value || !props.saveGroup || groupSaving.value) return restore()
  groupSaving.value = true
  input.disabled = true
  try {
    if (!(await props.saveGroup(group.value.id, patch))) restore()
  } finally {
    groupSaving.value = false
    input.disabled = false
  }
}
function toggleProfit(event: Event) {
  const input = event.target as HTMLInputElement
  const previous = !!profit.value?.profit_control_enabled
  void patchGroup({ profit_control_enabled: input.checked }, input, () => { input.checked = previous })
}
function changeProfitMin(event: Event) {
  const input = event.target as HTMLInputElement
  const previous = profit.value?.profit_min_margin
  const value = Math.max(0, Math.min(1, Number(input.value) || 0))
  input.value = String(value)
  void patchGroup({ profit_min_margin: value }, input, () => { input.value = previous == null ? '' : String(previous) })
}
function toggleRouting(event: Event) {
  const input = event.target as HTMLInputElement
  const previous = !!routing.value?.enabled
  void patchGroup({ model_routing_enabled: input.checked }, input, () => { input.checked = previous })
}

const editingNote = ref(false)
const noteSaving = ref(false)
const noteDraft = ref('')
const noteText = computed(() => (account.value ? account.value.notes : group.value?.description) ?? '')
// groups.description and groups.rate_multiplier share one server projection; rate_multiplier is never null in storage,
// so both missing means the reader may not see the description, not that it is empty.
const noteHidden = computed(() => !!group.value && group.value.rate_multiplier == null && group.value.description == null)
function startNoteEdit() {
  noteDraft.value = noteText.value
  editingNote.value = true
}
function cancelNoteEdit() {
  editingNote.value = false
  noteDraft.value = ''
}
async function saveNoteEdit() {
  if (!props.node || !props.saveNote || noteSaving.value) return
  noteSaving.value = true
  try {
    if (await props.saveNote(props.node.kind, props.node.id, noteDraft.value.trim())) cancelNoteEdit()
  } finally {
    noteSaving.value = false
  }
}
watch(() => props.node && `${props.node.kind}-${props.node.id}`, () => cancelNoteEdit())
</script>

<template>
  <div class="canvas-inspector">
    <template v-if="edge">
      <div class="crumb">
        <Icon name="link" size="xs" />
        <span class="crumb-label">{{ p('edgeTitle') }}</span>
        <strong>{{ edge.account.name }} → {{ edge.group.name }}</strong>
      </div>
      <div class="card">
        <h4>{{ p('costTitle') }}</h4>
        <div class="kv"><span>{{ p('accountCostReadonly') }}</span><b>{{ times(canvasCost(edge.account, edge.group)) }}</b></div>
        <div class="kv"><span>{{ p('groupPrice') }}</span><b>{{ times(edge.group.rate_multiplier) }}</b></div>
        <div class="kv"><span>{{ p('marginSpace') }}</span><b :class="spread != null && spread < 0 ? 'bad' : 'good'">{{ signed(spread) }}</b></div>
        <div class="hint">{{ p('costHint') }}</div>
      </div>
      <div v-if="edgeWarnings.length" class="card warn-card">
        <h4>⚠ {{ p('warnTitle', { count: edgeWarnings.length }) }}</h4>
        <div v-for="warning in edgeWarnings" :key="warning.text" class="warn-line" :class="warning.level">{{ warning.text }}</div>
      </div>
      <div class="card">
        <h4>{{ p('groupAttributes') }}</h4>
        <div class="field">
          <label for="canvas-edge-priority">{{ p('priority') }} <small>{{ p('priorityHint') }}</small></label>
          <input
            id="canvas-edge-priority"
            type="number"
            min="1"
            max="999"
            step="1"
            :value="edge.pending ? '' : edge.relation.priority"
            :disabled="!canEditPriority"
            :placeholder="edge.pending ? t('admin.accounts.canvas.unassigned') : undefined"
            @change="editPriority"
          />
        </div>
        <CanvasMemberModels
          :account-id="edge.account.id"
          :models="edge.models ?? []"
          :disabled="!canEditModels"
          :pending="edge.pending"
          @change="editModels"
        />
        <div class="field">
          <label>{{ p('cost') }} <small>{{ p('costFromAccount') }}</small></label>
          <input type="text" class="readonly" :value="times(canvasCost(edge.account, edge.group))" readonly />
        </div>
        <div class="hint">{{ p('costNoOverride') }}</div>
      </div>
      <div class="action-row" style="margin-top: 12px">
        <button type="button" class="btn" :disabled="!editable || edge.pending" @click="emit('sortGroup', edge.group.id)">{{ p('sortByMargin') }}</button>
        <button type="button" class="btn btn-danger" @click="emit('remove', edge.relation)">{{ p('remove') }}</button>
      </div>
    </template>

    <template v-else-if="account">
      <div class="crumb">
        <PlatformIcon :platform="account.platform as GroupPlatform" :class="platformIconClass(account.platform)" size="xs" />
        <span class="crumb-label">{{ t('admin.accounts.canvas.account') }}</span>
        <strong>{{ account.name }}</strong>
      </div>
      <div class="card">
        <h4>{{ account.name }}</h4>
        <div class="kv"><span>{{ p('platform') }}</span><b>{{ account.platform }}</b></div>
        <div class="kv"><span>{{ p('type') }}</span><b>{{ account.type || '—' }}</b></div>
        <div class="kv">
          <span>{{ p('costReadonly') }}<small v-if="account.cost_source" class="cost-source">{{ p(costSourceKey[account.cost_source]) }}</small></span>
          <b>{{ times(account.rate_multiplier) }}</b>
        </div>
        <button v-if="isUpstreamBillingProbeEligible(account.platform as AccountPlatform, account.type as AccountType)"
          type="button" class="rate-action" data-testid="canvas-sync-rate" :disabled="probing" @click="syncRate(account.id)">
          {{ probing ? t('common.loading') : p('syncRate') }}
        </button>
        <div v-if="probeFailed" class="hint" role="status">
          {{ p('manualRateFallback') }}
          <button type="button" class="rate-action" data-testid="canvas-manual-rate" @click="emit('edit', 'account', account.id)">{{ t('admin.accounts.upstreamBilling.manualRate') }}</button>
        </div>
        <div v-else-if="account.cost_source === 'account'" class="hint">{{ p('costUnknownHint') }}</div>
        <div v-if="account.account_rate_multiplier != null && account.cost_source !== 'account'" class="kv"><span>{{ p('accountRate') }}</span><b>{{ times(account.account_rate_multiplier) }}</b></div>
        <div class="kv"><span>{{ p('status') }}</span><b>{{ account.status ? statusLabel(account.status) : '—' }}</b></div>
        <div class="kv"><span>{{ p('linkedGroups') }}</span><b>{{ account.relation_count ?? account.relations.length }}</b></div>
      </div>
    </template>

    <template v-else-if="group">
      <div class="crumb">{{ p('groupDetails') }}</div>
      <div class="card">
        <h4><PlatformIcon :platform="group.platform as GroupPlatform" :class="platformIconClass(group.platform)" size="xs" /> {{ group.name }}</h4>
        <div class="kv"><span>{{ p('platform') }}</span><b>{{ group.platform }}</b></div>
        <div class="kv"><span>{{ p('price') }}</span><b>{{ times(group.rate_multiplier) }}</b></div>
        <div class="kv"><span>{{ p('linkedAccounts') }}</span><b>{{ group.relation_count ?? memberRows.length }}</b></div>
      </div>
    </template>

    <template v-if="!edge && node">
      <div class="card notes-card">
        <div class="notes-head">
          <h4>{{ p('notes') }}<small>{{ p(account ? 'notesSourceAccount' : 'notesSourceGroup') }}</small></h4>
          <button v-if="!editingNote" type="button" class="btn notes-edit" :disabled="!saveNote || noteHidden" @click="startNoteEdit">
            <Icon name="edit" size="xs" /> {{ p('edit') }}
          </button>
        </div>
        <template v-if="editingNote">
          <textarea v-model="noteDraft" :placeholder="p('notesPlaceholder')" :disabled="noteSaving" />
          <div class="notes-actions">
            <button type="button" class="btn" :disabled="noteSaving" @click="cancelNoteEdit">{{ p('cancel') }}</button>
            <button type="button" class="btn btn-primary" :disabled="noteSaving" @click="saveNoteEdit">{{ p('save') }}</button>
          </div>
        </template>
        <div v-else class="notes-text" :class="{ 'notes-empty': !noteText }">{{ noteText || p(noteHidden ? 'fieldHidden' : 'notesEmpty') }}</div>
      </div>

      <h3>{{ p('operations') }}</h3>
      <div class="action-row" style="flex-direction: column">
        <template v-if="account">
          <button type="button" class="btn btn-primary" style="width: 100%" @click="emit('edit', 'account', account.id)">✎ {{ p('editAccount') }}</button>
          <button type="button" class="btn" style="width: 100%" aria-haspopup="menu" @click="emit('more', account.id, $event)">⋯ {{ p('more') }}</button>
        </template>
        <button v-else-if="group" type="button" class="btn btn-primary" style="width: 100%" @click="emit('edit', 'group', group.id)">
          <Icon name="edit" size="xs" /> {{ p('editGroup') }}
        </button>
      </div>
    </template>

    <template v-if="!edge && account">
      <p v-if="isConfirmedUngrouped(account.ungrouped)" class="hint bad-text">{{ t('admin.accounts.canvas.isolated') }}</p>
      <h3 class="section-title">{{ p('memberGroups') }} <small>{{ p('memberGroupsHint') }}</small></h3>
      <div class="group-list">
        <div
          v-for="relation in account.relations"
          :key="relation.id"
          class="group-item"
          role="button"
          tabindex="0"
          @click="emit('locate', relation.kind, relation.id)"
          @keydown.enter.prevent="emit('locate', relation.kind, relation.id)"
        >
          <div class="g-top"><span class="nm" :title="relation.name">{{ relation.name }}</span><span>P{{ relation.priority }}</span></div>
        </div>
        <div v-if="!account.relations.length" class="empty">{{ p('notLinked') }}</div>
      </div>
    </template>

    <template v-if="!edge && group">
      <div class="card">
        <h4><Icon name="shield" size="xs" /> {{ p('profitTitle') }} <small>{{ p('profitSource') }}</small></h4>
        <label class="toggle">
          <input type="checkbox" :checked="!!profit?.profit_control_enabled" :disabled="profitHidden || !saveGroup" @change="toggleProfit" />
          {{ p('profitEnable') }}
        </label>
        <div class="field">
          <label for="canvas-profit-min">{{ p('profitMin') }} <small>{{ p('profitMinHint') }}</small></label>
          <input
            id="canvas-profit-min"
            type="number"
            min="0"
            max="1"
            step="0.01"
            :value="profit?.profit_min_margin ?? ''"
            :disabled="profitHidden || !saveGroup"
            @change="changeProfitMin"
          />
        </div>
        <div class="hint">
          <template v-if="profitHidden">{{ p('fieldHidden') }}</template>
          <template v-else>{{ p('profitHint') }}<b>{{ p('profitBelow', { count: belowThreshold }) }}</b>{{ belowThreshold ? p('profitMarked') : '' }}{{ p('profitEnd') }}</template>
        </div>
      </div>

      <div class="card">
        <h4><Icon name="chart" size="xs" /> {{ p('routingTitle') }} <small>{{ p('routingSource') }}</small></h4>
        <label class="toggle">
          <input type="checkbox" :checked="!!routing?.enabled" :disabled="routingHidden || !saveGroup" @change="toggleRouting" />
          {{ p('routingEnable') }}
        </label>
        <template v-if="routing?.rules.length">
          <div v-for="rule in routing.rules" :key="rule.pattern" class="route-row">
            <span class="route-model">{{ rule.pattern }}</span>
            <span class="route-ids">
              <button
                v-for="(target, i) in rule.targets"
                :key="i"
                type="button"
                class="route-id"
                :class="{ missing: target.id == null }"
                @click="target.id != null && emit('locate', 'account', target.id)"
              >
                {{ target.id == null ? t('admin.accounts.canvasInfo.unavailableTarget') : (target.name || target.id) }}
              </button>
            </span>
          </div>
        </template>
        <div v-else class="hint">{{ routingHidden ? p('fieldHidden') : p('routingEmpty') }}</div>
        <div class="hint">{{ p('routingHint') }}</div>
      </div>

      <h3 class="section-title">{{ p('relationList') }} <small>{{ p('relationListHint') }}</small></h3>
      <i18n-t keypath="admin.accounts.canvasPanel.dragHint" tag="div" class="hint drag-hint" scope="global">
        <template #handle><b>⋮⋮</b></template>
        <template #smaller><b>{{ p('smallerFirst') }}</b></template>
      </i18n-t>
      <VueDraggable
        tag="div"
        class="priority-list"
        :model-value="memberRows.map(member => member.account_id)"
        :disabled="!canReorder"
        ghost-class="dragging"
        @update:model-value="reorder"
      >
        <div
          v-for="(member, index) in memberRows"
          :key="member.account_id"
          class="priority-item"
          :class="{ locked: !canReorder }"
          :title="p('dragTitle')"
          @click="emit('locateEdge', member.account_id, group.id)"
        >
          <span class="handle">⋮⋮</span>
          <span class="seq">{{ index + 1 }}</span>
          <span class="pname" :title="member.name">{{ member.name }}</span>
          <span class="pspread" :class="{ bad: (memberSpread(member) ?? 0) < 0 }">{{ signed(memberSpread(member)) }}</span>
          <span v-if="memberDisabled(member)" class="pdisabled">{{ p('disabled') }}</span>
          <span class="pbadge">P{{ member.priority }}</span>
        </div>
      </VueDraggable>
      <div v-if="!memberRows.length" class="empty">{{ p('notLinked') }}</div>
      <div v-else-if="memberOrder?.locked || editable === false" class="hint">{{ t('admin.accounts.canvasInfo.orderLocked') }}</div>
    </template>

    <div v-if="!edge && !node" class="placeholder">
      {{ p('placeholderEdge1') }}<br />{{ p('placeholderEdge2') }}<br /><br />
      {{ p('placeholderAccount1') }}<br />{{ p('placeholderAccount2') }}<br /><br />
      {{ p('placeholderGroup1') }}<br />{{ p('placeholderGroup2') }}
    </div>
  </div>
</template>

<style scoped>
.canvas-inspector { --text: var(--ink); --border: var(--line); --primary: var(--c-account); --primary-hover: var(--teal); --primary-soft: var(--soft); --violet: var(--c-group); --violet-soft: var(--violet-bg); font-size: 12px; }
.canvas-inspector h3 { margin: 0 0 10px; font-size: 12px; font-weight: 700; color: var(--muted); letter-spacing: .04em; text-transform: uppercase; }
.canvas-inspector h3 small { font-weight: 400; letter-spacing: 0; text-transform: none; }
.crumb { display: flex; align-items: center; gap: 6px; margin-bottom: 12px; color: var(--muted); font-size: 11px; }
.crumb strong { color: var(--text); font-size: 13px; }
/* Long relation names wrap in the title instead of squeezing the label into one character per line. */
.crumb-label, .crumb :deep(svg) { flex: 0 0 auto; white-space: nowrap; }
.crumb strong { min-width: 0; overflow-wrap: anywhere; }
.card { padding: 12px; border: 1px solid var(--border); border-radius: 10px; background: var(--surface); margin-bottom: 12px; overflow-wrap: anywhere; }
.card h4 { display: flex; align-items: center; gap: 4px; margin: 0 0 9px; font-size: 12px; font-weight: 700; color: var(--ink-3); }
.card h4 small { color: var(--faint); font-weight: 400; }
.notes-card .notes-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.notes-card .notes-head h4 { margin: 0; }
.notes-card .notes-head h4 small { margin-left: 5px; color: var(--faint); font-size: 10px; font-weight: 400; }
.notes-card .notes-edit { min-height: 26px; padding: 0 9px; font-size: 11px; color: var(--primary-hover); border-color: var(--border); }
.notes-card .notes-text { margin-top: 8px; color: var(--ink-4); font-size: 11.5px; line-height: 1.7; white-space: pre-wrap; word-break: break-word; }
.notes-card .notes-empty { color: var(--faint); font-style: italic; }
.notes-card textarea { width: 100%; min-height: 70px; margin-top: 8px; padding: 8px 9px; border: 1px solid var(--border); border-radius: 7px; background: var(--surface); color: var(--text); font: inherit; font-size: 11.5px; line-height: 1.7; resize: vertical; }
.notes-card textarea:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 0 2px var(--primary-soft); }
.notes-card .notes-actions { display: flex; justify-content: flex-end; gap: 6px; margin-top: 8px; }
.notes-card .notes-actions .btn { min-height: 28px; padding: 0 11px; font-size: 11px; }
.btn { display: inline-flex; align-items: center; gap: 6px; min-height: 36px; padding: 0 14px; border: 1px solid var(--border); border-radius: 8px; background: var(--surface); color: var(--ink-2); font: inherit; font-size: 13px; cursor: pointer; }
.btn:hover:enabled { background: var(--subtle); }
.btn-primary { border-color: var(--c-account-solid); background: var(--c-account-solid); color: var(--on-accent); }
.btn-primary:hover:enabled { background: var(--c-account-solid-hover); }
.btn-danger { border-color: var(--danger-line); background: var(--danger-bg); color: var(--danger); }
.btn-danger:hover:enabled { background: var(--danger-bg-2); }
.btn:disabled { opacity: .45; cursor: not-allowed; }
.action-row { display: flex; gap: 8px; flex-wrap: wrap; }
.action-row .btn { flex: 1; justify-content: center; min-height: 32px; padding: 0 8px; font-size: 11.5px; }
.action-row + .section-title, .card + .section-title, .group-list + .card, .action-row + .card, .action-row + .hint { margin-top: 12px; }
.kv { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 4px 0; font-size: 11.5px; }
.kv span { color: var(--muted); }
.kv b { color: var(--text); font-variant-numeric: tabular-nums; }
.rate-action { color: var(--c-account); text-decoration: underline; }
.kv .cost-source { margin-left: 5px; color: var(--faint); font-size: 10px; }
.kv .good { color: var(--ok); }
.kv .bad { color: var(--danger); }
.field { margin: 0 0 11px; }
.field label { display: block; margin-bottom: 5px; color: var(--ink-4); font-size: 11.5px; font-weight: 600; }
.field label small { color: var(--faint); font-weight: 400; }
.field input { width: 100%; height: 34px; padding: 0 9px; border: 1px solid var(--border); border-radius: 7px; background: var(--surface); color: var(--text); font: inherit; }
.field input:focus { outline: 2px solid color-mix(in srgb, var(--c-account) 20%, transparent); border-color: var(--primary); }
.field input.readonly, .field input:disabled { background: var(--subtle); color: var(--muted); cursor: not-allowed; }
.hint { margin-top: 4px; color: var(--faint); font-size: 10.5px; }
.drag-hint { margin: -2px 0 8px; }
.bad-text { color: var(--danger); }
.toggle { display: flex; align-items: center; gap: 9px; padding: 6px 0; font-size: 12px; }
.toggle input { width: 16px; height: 16px; accent-color: var(--primary); }
.warn-card { border-color: var(--danger-line); background: var(--danger-bg); }
.warn-card h4 { color: var(--danger); }
.warn-line { padding: 5px 8px; margin-top: 5px; border-radius: 6px; font-size: 11.5px; line-height: 1.5; }
.warn-line.danger { background: var(--danger-bg-2); color: var(--danger-ink-2); }
.warn-line.warn { background: var(--warn-bg-2); color: var(--warn-ink); }
.warn-line.off { background: var(--off-bg); color: var(--off); }
.route-row { display: flex; align-items: flex-start; gap: 8px; padding: 6px 0; border-bottom: 1px solid var(--border); font-size: 11.5px; }
.route-row:last-of-type { border-bottom: 0; }
.route-model { flex: 0 0 84px; color: var(--ink-3); font-weight: 650; word-break: break-all; }
.route-ids { display: flex; flex-wrap: wrap; gap: 4px; }
.route-id { padding: 2px 7px; border: 1px solid var(--violet-line-2); border-radius: 999px; background: var(--violet-soft); color: var(--violet); font: inherit; font-size: 11px; cursor: pointer; }
.route-id:hover { background: var(--c-group-solid); color: var(--on-accent); }
.route-id.missing { border-color: var(--danger-line); background: var(--danger-bg); color: var(--danger); cursor: default; }
.group-list { display: grid; gap: 11px; }
.group-item { min-width: 0; padding: 12px; border: 1px solid var(--border); border-radius: 9px; background: var(--surface); cursor: pointer; }
.group-item:hover { border-color: var(--violet-line-2); background: var(--violet-soft); }
.group-item .g-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-size: 12px; font-weight: 650; }
.group-item .nm { min-width: 0; flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.priority-list { display: grid; gap: 6px; min-width: 0; }
.priority-item { min-width: 0; display: flex; align-items: center; gap: 8px; padding: 8px 10px; border: 1px solid var(--border); border-radius: 8px; background: var(--surface); font-size: 12px; cursor: grab; user-select: none; }
.priority-item.locked { cursor: pointer; }
.priority-item:hover { border-color: var(--primary); background: var(--primary-soft); }
.priority-item:active { cursor: grabbing; }
.priority-item.dragging { opacity: .45; border-style: dashed; }
.priority-item .handle { color: var(--faint); letter-spacing: -2px; font-size: 13px; }
.priority-item .seq { width: 18px; height: 18px; flex: 0 0 18px; display: inline-flex; align-items: center; justify-content: center; border-radius: 50%; background: var(--violet-soft); color: var(--violet); font-size: 11px; font-weight: 700; }
.priority-item .pname { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 600; }
.priority-item .pspread { flex: none; font-size: 11px; color: var(--primary); font-variant-numeric: tabular-nums; }
.priority-item .pspread.bad { color: var(--danger); }
.priority-item .pdisabled { flex: none; color: var(--faint); font-size: 10px; }
.priority-item .pbadge { flex: none; color: var(--primary); font-size: 11px; font-variant-numeric: tabular-nums; }
.placeholder { padding: 26px 10px; color: var(--faint); text-align: center; font-size: 12px; line-height: 1.9; }
</style>
