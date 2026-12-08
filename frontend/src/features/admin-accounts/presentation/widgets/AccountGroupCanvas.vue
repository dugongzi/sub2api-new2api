<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import CanvasInspector from './CanvasInspector.vue';
import CanvasNode from './CanvasNode.vue';
import CanvasSearch from './CanvasSearch.vue';
import CanvasMenu from './CanvasMenu.vue';
import CanvasEdge from './CanvasEdge.vue';
import CanvasNavigation from './CanvasNavigation.vue';
import { useEventListener, onClickOutside, refDebounced } from '@vueuse/core';
import Icon from '@/common/widgets/icons/Icon.vue';
import {
  ConnectionMode,
  Position,
  VueFlow,
  useVueFlow,
  type Node,
  type Connection,
  type NodeChange,
} from '@vue-flow/core';
import '@vue-flow/core/dist/style.css';
import '@vue-flow/core/dist/theme-default.css';
import {
  canvasApi,
  type CanvasOperation,
  type Entity,
  type Graph,
  type Kind,
  type Member,
  type Page,
  type Relation,
  type Target,
} from '../../data/datasources/accountGroupCanvas';
import { useClipboard } from '@/common/composables/useClipboard';
import { formatCanvasMultiplier, validEdges, canvasExportPayload, canvasCandidateParams, canvasGraphParams, platformForLocate, findCanvasRelation, proposedRelationPriority, canvasExportParams, canvasCandidateSource, canvasEdgeColor, relationWarningLevel, relationWarnings, relationBadge, moveOrderItem, sortMembersByMargin, canvasPositionMemory } from '../accountGroupDraft';
import { candidateLane, clusterLayout } from '../canvasClusterLayout';
import type { GroupPatch } from './CanvasInspector.vue';
import { useCanvasChanges } from '../composables/useCanvasChanges';
import { useCanvasViewport } from '../composables/useCanvasViewport';
import { extractApiErrorMessage } from '@/core/utils/apiError';
import { updateAccount } from '../../data/datasources/adminAccountActions';
import { update as updateGroup } from '@/features/admin-groups/data/datasources/adminGroupActions';
import { canvasCost } from '../canvasCost';

const emit = defineEmits<{
  close: [];
  saved: [];
  create: [kind: Kind];
  edit: [kind: Kind, id: number];
  more: [id: number, event: MouseEvent];
}>();
const { t } = useI18n();
const text = (key: string) => t(`admin.accounts.canvas.${key}`);
const draft = useCanvasChanges(text);
const { operations, conflicts, saving } = draft;
const { viewport, setViewport, findNode, setNodes, setEdges, endConnection } = useVueFlow(
  'account-group-canvas',
);
const viewText = (key: string) => t(`admin.accounts.canvasView.${key}`);
const toastText = (key: string, values?: Record<string, unknown>) => t(`admin.accounts.canvasToast.${key}`, values ?? {});
const toastMessage = ref('');
let toastTimer: ReturnType<typeof setTimeout> | undefined;
// Short status line like the prototype's toast; errors keep using the alert banner.
function toast(message: string) {
  toastMessage.value = message;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { toastMessage.value = ''; }, 1800);
}
const sheet = ref<HTMLElement>();
const menuElement = ref<HTMLElement>();
const contextElement = ref<HTMLElement>();
const contextPoint = ref<{ x: number; y: number }>();
const searchOpen = ref(false);
const searchKind = ref<Kind>('account');
const searchTerm = ref('');
const debouncedTerm = refDebounced(searchTerm, 180);
// Auto layout only re-flows what is drawn now; dragged positions elsewhere survive like in the prototype.
function resetLayout() {
  const drawn = nodes.value.map(node => node.id);
  clear();
  for (const id of drawn) positions.value.delete(id);
  void requestFit();
  toast(toastText('layout'));
}
function openSearch() {
  menu.value = false;
  searchTerm.value = '';
  searchIndex.value = 0;
  searchOpen.value = true;
}
const actionNode = ref<Target>();
function context(event: MouseEvent) {
  actionNode.value = undefined;
  menu.value = false;
  contextPoint.value = {
    x: Math.max(0, Math.min(event.clientX, window.innerWidth - 180)),
    y: Math.max(0, Math.min(event.clientY, window.innerHeight - 100)),
  };
}
onClickOutside(menuElement, () => {
  menu.value = false;
});
onClickOutside(contextElement, () => {
  actionNode.value = undefined;
  contextPoint.value = undefined;
}, { ignore: ['.vue-flow__node'] });
const graph = ref<Graph>();
const entityCache = new Map<string, Entity>();
const picked = ref<Target>();
const pending = ref<Target>();
const graphPlatform = ref('');
const edge = ref<Relation>();
const candidates = ref<Page<Target>>();
const nav = ref<Page<Target>>();
const kind = ref<Kind>('account');
const query = ref('');
const platform = ref('');
const searchHits = ref<Target[]>([]);
const searchState = ref<'loading' | 'error'>();
// Like the prototype, an empty term lists the first matches of the chosen type; the server applies the limit.
async function search() {
  const term = searchTerm.value.trim();
  const seq = ++searchSeq;
  if (!searchOpen.value) return;
  searchState.value = 'loading';
  try {
    // Search spans every platform like the prototype; choosing a hit switches the canvas to its platform.
    const result = await canvasApi.search(term, searchKind.value || undefined);
    if (seq === searchSeq && term === searchTerm.value.trim()) {
      searchHits.value = result.items;
      searchState.value = undefined;
      for (const item of result.items) entityCache.set(key(item.kind, item.id), item);
    }
  } catch (e) {
    if (seq === searchSeq) {
      searchHits.value = [];
      searchState.value = 'error';
      issue(e);
    }
  }
}
watch([debouncedTerm, searchOpen, searchKind], search);
watch(searchKind, () => {
  searchTerm.value = '';
  searchIndex.value = 0;
});
const searchIndex = ref(0);
const visibleHits = computed(() => searchHits.value);
function stepSearch(delta: number) {
  if (!visibleHits.value.length) return;
  searchIndex.value = (searchIndex.value + delta + visibleHits.value.length) % visibleHits.value.length;
}
const platformSelectionExplicit = ref(false);
function synchronizeNavigation(targetKind: Kind, targetPlatform?: string) {
  const navigationChanged = kind.value !== targetKind || query.value !== '';
  const nextPlatform = platformForLocate(platform.value, platformSelectionExplicit.value, targetPlatform);
  const platformChanged = platform.value !== nextPlatform;
  kind.value = targetKind;
  query.value = '';
  platform.value = nextPlatform;
  navTotals.value = {};
  page.value = 1;
  if (platformChanged || !navigationChanged) void navigate();
}
function chooseHit(hit?: Target) {
  if (!hit) return;
  searchOpen.value = false;
  synchronizeNavigation(hit.kind, hit.platform);
  void locateAcrossPlatforms(hit.kind, hit.id).then(ok => ok && toast(toastText(hit.kind === 'account' ? 'locatedAccount' : 'locatedGroup', { name: hit.name })));
}
async function exportGraph(scope: 'batch' | 'filtered') {
  if (!graph.value) return;
  try {
    const data = await canvasApi.export(canvasExportParams(scope, graph.value, platform.value));
    const payload = canvasExportPayload(scope, data.version, data.accounts, data.groups, data.edges);
    exportReview.value = { scope, payload };
    menu.value = false;
    await nextTick();
    exportPanel.value?.focus();
  } catch (e) {
    issue(e);
  }
}
const page = ref(1);
const error = ref('');
const loading = ref(false);
const review = ref(false);
const exportReview = ref<{ scope: 'batch' | 'filtered'; payload: ReturnType<typeof canvasExportPayload> }>();
const exportJson = computed(() => exportReview.value ? JSON.stringify(exportReview.value.payload, null, 2) : '');
const entityName = (kind: Kind, id: number) => entityCache.get(key(kind, id))?.name ?? (kind === 'group' ? draftGroups.get(id)?.name : undefined) ?? `#${id}`;
const orderedMemberRows = computed<Member[]>(() => {
  const currentIds = orderView.value?.members.map(member => member.account_id) ?? [];
  return (orderView.value ? draft.proposed(orderView.value.id, currentIds) : []).map((id, index) => ({
    ...(orderView.value?.members.find(member => member.account_id === id) ?? {
      account_id: id,
      name: entityName('account', id),
      platform: entityCache.get(key('account', id))?.platform,
      rate_multiplier: canvasCost(entityCache.get(key('account', id)), orderView.value ? entityCache.get(key('group', orderView.value.id)) : null),
    }),
    priority: index + 1,
  }));
});
function sortMembersByPriority(members: Member[]) {
  return [...members].sort((a, b) => a.priority - b.priority || a.account_id - b.account_id);
}
const { copyToClipboard } = useClipboard();
const menu = ref(false);
const drawer = ref<'navigation' | 'details'>();
const created = ref<number[]>([]);
const orderView = ref<
  Awaited<ReturnType<typeof draft.readMembers>> & { id: number }
>();
const draftGroups = new Map<number, Entity>();
const candidateHistory = ref<(string | undefined)[]>([]);
const currentCandidateCursor = ref<string>();
const candidatePage = computed(() => candidateHistory.value.length + 1);
const candidatePages = computed(() => {
  const total = candidates.value?.total ?? 0;
  const size = candidates.value?.page_size ?? candidates.value?.items.length ?? 1;
  return Math.max(1, Math.ceil(total / Math.max(1, size)));
});
const batchNumber = computed(() => {
  const offset = Number(graph.value?.cursor || 0);
  const step = Number(graph.value?.page_size ?? 0);
  return step > 0 ? 1 + Math.floor(offset / step) : 1;
});
// Layout coordinates outlive one opening of the canvas (they are not business data and are never saved).
const positions = ref(canvasPositionMemory);
const pane = ref<HTMLElement>();
const linking = computed(() => !!pending.value);
const navTotals = ref<Partial<Record<Kind, number>>>({});
let graphSeq = 0,
  candidateSeq = 0,
  navSeq = 0,
  searchSeq = 0,
  orderSeq = 0;
const key = (kind: Kind, id: number) => `${kind}-${id}`;
const issue = (e: unknown) => {
  error.value = extractApiErrorMessage(e, t('common.error'));
};
function clear() {
  actionNode.value = undefined;
  contextPoint.value = undefined;
  pending.value = undefined;
  candidateHistory.value = [];
  currentCandidateCursor.value = undefined;
  candidateSeq++;
  candidateLoading.value = false;
  orderSeq++;
  candidates.value = undefined;
  picked.value = undefined;
  edge.value = undefined;
  orderView.value = undefined;
  menu.value = false;
  drawer.value = undefined;
}
// Prototype clearSelection confirms only when something was selected; the view stays where the user left it.
function cancelSelection() {
  const had = !!(picked.value || edge.value || pending.value);
  clear();
  if (!had) return false;
  toast(toastText('cleared'));
  return true;
}
async function load(cursor?: string, focus_kind?: Kind, focus_id?: number, platformScope = platform.value) {
  const seq = ++graphSeq;
  clear();
  // The current batch stays drawn until the next one arrives, so loads do not blank the canvas and a failure keeps it.
  loading.value = true;
  error.value = '';
  try {
    const result = await canvasApi.graph(canvasGraphParams({
      cursor,
      focus_kind,
      focus_id,
      platform: platformScope,
    }));
    if (seq !== graphSeq) return false;
    graphPlatform.value = platformScope;
    const edges = validEdges(result.accounts, result.groups, result.edges);
    if (edges.length !== result.edges.length)
      console.warn(
        'Canvas omitted relationships with missing endpoints',
        result.edges.length - edges.length,
      );
    graph.value = { ...result, edges };
    for (const item of result.accounts) entityCache.set(key('account', item.id), item);
    for (const item of result.groups) entityCache.set(key('group', item.id), item);
    if (focus_kind) {
      const item = (
        focus_kind === 'account' ? result.accounts : result.groups
      ).find((n) => n.id === focus_id);
      if (item) picked.value = { ...item, kind: focus_kind };
    }
    await requestFit(focus_kind && focus_id != null ? [key(focus_kind, focus_id)] : []);
    return true;
  } catch (e) {
    if (seq === graphSeq) issue(e);
    return false;
  } finally {
    if (seq === graphSeq) loading.value = false;
  }
}
async function navigate() {
  const seq = ++navSeq;
  // The previous page stays listed until the next one arrives, so the pager does not flash an impossible page count.
  try {
    const result = await canvasApi.navigation({
      kind: kind.value,
      platform: platform.value || undefined,
      q: query.value,
      page: page.value,
      page_size: 15,
    });
    if (seq === navSeq) {
      nav.value = result;
      for (const item of result.items) entityCache.set(key(item.kind, item.id), item);
      navTotals.value[kind.value] = result.total;
      if (result.totals) navTotals.value = { ...result.totals };
    }
  } catch (e) {
    if (seq === navSeq) issue(e);
  }
}
watch([kind, query], () => {
  page.value = 1;
  void navigate();
});
const candidateLoading = ref(false);
// `history` is the page stack to commit on success; a failed page turn keeps the current page and its stack.
async function showCandidates(start: Target, cursor?: string, history?: (string | undefined)[]) {
  const source = canvasCandidateSource(pending.value, start);
  const seq = ++candidateSeq;
  const sameSource = pending.value?.kind === source.kind && pending.value.id === source.id;
  pending.value = source;
  picked.value = source;
  edge.value = undefined;
  cancelFit();
  if (!sameSource) candidates.value = undefined;
  candidateLoading.value = true;
  try {
    const result = await canvasApi.candidates(canvasCandidateParams(source, cursor, graph.value ? { cursor: graph.value.cursor, platform: graphPlatform.value, size: graph.value.page_size } : undefined));
    if (seq === candidateSeq) {
      candidates.value = result;
      for (const item of result.items) entityCache.set(key(item.kind, item.id), item);
      currentCandidateCursor.value = cursor;
      if (history) candidateHistory.value = history;
      await nextTick();
      const sourceKey = key(source.kind, source.id);
      if (seq === candidateSeq) reveal([sourceKey, ...result.items.map(item => key(item.kind, item.id))], 0, sourceKey);
    }
  } catch (e) {
    if (seq === candidateSeq) issue(e);
  } finally {
    if (seq === candidateSeq) candidateLoading.value = false;
  }
}
function pageCandidates(step: 1 | -1) {
  if (!pending.value || !candidates.value || candidateLoading.value) return;
  if (step > 0 && candidates.value.next_cursor)
    void showCandidates(pending.value, candidates.value.next_cursor, [...candidateHistory.value, currentCandidateCursor.value]);
  else if (step < 0 && candidateHistory.value.length)
    void showCandidates(pending.value, candidateHistory.value[candidateHistory.value.length - 1], candidateHistory.value.slice(0, -1));
}
const batch = computed<Target[]>(() => [
  ...(graph.value?.accounts ?? []).map((n) => ({
    ...n,
    kind: 'account' as const,
  })),
  ...(graph.value?.groups ?? []).map((n) => ({ ...n, kind: 'group' as const })),
]);
watch(visibleHits, () => { searchIndex.value = 0; });
const entities = computed(() => {
  const all = new Map(batch.value.map((n) => [key(n.kind, n.id), n]));
  for (const op of draft.memberships.value) {
    const group = draftGroups.get(op.group_id);
    if (
      group &&
      op.type === 'add' &&
      all.has(key('account', op.account_id)) &&
      !all.has(key('group', group.id))
    )
      all.set(key('group', group.id), { ...group, kind: 'group' });
  }
  for (const n of candidates.value?.items ?? [])
    if (!all.has(key(n.kind, n.id))) all.set(key(n.kind, n.id), n);
  return all;
});
// Relations indexed once per change; node cards look them up instead of filtering every relation per node.
const relationIndex = computed(() => {
  const byNode = new Map<string, Relation[]>();
  for (const e of relations.value)
    for (const id of [key('account', e.account_id), key('group', e.group_id)]) {
      const list = byNode.get(id);
      if (list) list.push(e);
      else byNode.set(id, [e]);
    }
  return byNode;
});
// While a node, a pending link or an edge is selected, everything unrelated is dimmed so its links stand out among hundreds.
const focusSet = computed(() => {
  if (edge.value) return new Set([key('account', edge.value.account_id), key('group', edge.value.group_id)]);
  const start = pending.value ?? picked.value;
  if (!start) return;
  const own = key(start.kind, start.id);
  const set = new Set([own]);
  for (const e of relationIndex.value.get(own) ?? []) set.add(start.kind === 'account' ? key('group', e.group_id) : key('account', e.account_id));
  for (const item of candidates.value?.items ?? []) set.add(key(item.kind, item.id));
  return set;
});
const nodes = computed<Node[]>(() => {
  const inBatch = new Set(batch.value.map(n => key(n.kind, n.id)));
  const candidateKeys = (candidates.value?.items ?? []).map(n => key(n.kind, n.id)).filter(id => !inBatch.has(id));
  const candidateRows = new Map(candidateKeys.map((id, index) => [id, index]));
  const entries = [...entities.value.entries()];
  // Batch nodes in ID order, then draft-only nodes (staged from an earlier candidate page); candidates have their own lane.
  // Draft-only nodes keep the order they were staged in (entities insertion order), so staging another never moves earlier ones.
  const staged = new Map(entries.map(([id], index) => [id, index]));
  const byId = (kind: Kind) => entries.filter(([id, item]) => item.kind === kind && !candidateRows.has(id))
    .sort(([a, x], [b, y]) => Number(inBatch.has(b)) - Number(inBatch.has(a)) || (inBatch.has(a) ? x.id - y.id : staged.get(a)! - staged.get(b)!)).map(([id]) => id);
  const linkedAccounts = new Map<string, string[]>();
  for (const e of graph.value?.edges ?? []) {
    const groupKey = key('group', e.group_id);
    linkedAccounts.set(groupKey, [...(linkedAccounts.get(groupKey) ?? []), key('account', e.account_id)]);
  }
  const layout = clusterLayout(byId('account'), byId('group'), linkedAccounts);
  const placedAt = (id: string) => positions.value.get(id) ?? layout.get(id) ?? { x: 90, y: 70 };
  const sourceKey = pending.value && key(pending.value.kind, pending.value.id);
  const source = sourceKey ? placedAt(sourceKey) : { x: 90, y: 70 };
  const draftDelta = new Map<number, number>();
  for (const op of draft.memberships.value) draftDelta.set(op.group_id, (draftDelta.get(op.group_id) ?? 0) + (op.type === 'add' ? 1 : -1));
  const focus = focusSet.value;
  // Candidates must not cover the start node or its linked nodes; dimmed unrelated cards may sit underneath.
  const lit = entries.filter(([id]) => !candidateRows.has(id) && (!focus || focus.has(id))).map(([id]) => placedAt(id));
  return entries.map(([id, item]) => {
    const outside = !inBatch.has(id);
    const selected =
      (picked.value?.kind === item.kind && picked.value.id === item.id) ||
      (edge.value &&
        (item.kind === 'account'
          ? edge.value.account_id
          : edge.value.group_id) === item.id);
    const candidateRow = candidateRows.get(id);
    const temporary = candidateRow != null;
    const position = temporary
      ? candidateLane(item.kind, source, lit, candidateRow, candidateKeys.length)
      : placedAt(id);
    const attached = relationIndex.value.get(id) ?? [];
    const spreads =
      item.kind === 'group' && item.rate_multiplier != null
        ? attached.flatMap((e) => {
            const cost = canvasCost(entities.value.get(key('account', e.account_id)), item);
            return cost == null
              ? []
              : [item.rate_multiplier! - cost];
          })
        : [];
    return {
      id,
      data: {
        ...item,
        outside: temporary,
        count: outside ? undefined : attached.length,
        delta: item.kind === 'group' ? draftDelta.get(item.id) ?? 0 : 0,
        spread: spreads.length ? { min: Math.min(...spreads), max: Math.max(...spreads) } : undefined,
      },
      label: item.name,
      type: 'entity',
      dragHandle: '.card-head',
      // Candidates are laid out around the start node each time; dragging them would not stick.
      draggable: !temporary,
      // Prototype layers: every node sits above every edge (edges use zIndex 0..2); temporary candidates sit on top of the batch.
      zIndex: temporary ? 20 : 10,
      class: { outside: temporary, active: !!selected, pending: !!selected && linking.value, endpoint: !!selected && !!edge.value, dimmed: !!focus && !focus.has(id) },
      style: selected && edge.value ? { '--edge-color': edgeColor(edge.value) } : {},
      position,
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
    };
  });
});
const relations = computed(() => {
  let rows = [...(graph.value?.edges ?? [])];
  // Prototype canvasScope: an out-of-batch candidate already linked to the start node is drawn with that saved link,
  // so a group whose members span batches shows them as linked instead of looking unrelated.
  const start = pending.value;
  if (start)
    for (const item of candidates.value?.items ?? []) {
      if (!item.connected) continue;
      const link = start.kind === 'account' ? { account_id: start.id, group_id: item.id } : { account_id: item.id, group_id: start.id };
      if (!rows.some(e => e.account_id === link.account_id && e.group_id === link.group_id))
        rows.push({ ...link, priority: item.link_priority ?? -1 });
    }
  for (const op of draft.memberships.value) {
    rows = rows.filter(
      (e) => e.account_id !== op.account_id || e.group_id !== op.group_id,
    );
    if (op.type === 'add')
      rows.push({
        account_id: op.account_id,
        group_id: op.group_id,
        priority: -1,
      });
  }
  return rows
    .filter(
      (e) =>
        entities.value.has(key('account', e.account_id)) &&
        entities.value.has(key('group', e.group_id)),
    )
    .map((relation) => {
      const added = draft.memberships.value.some(
        (op) => op.type === 'add' && op.account_id === relation.account_id && op.group_id === relation.group_id,
      );
      return {
        ...relation,
        priority: proposedRelationPriority(relation, draft.orders.value[relation.group_id], added),
      };
    });
});
const candidateAnchor = computed(() => {
  if (!pending.value) return;
  const ids = new Set((candidates.value?.items ?? []).map(n => key(n.kind, n.id)));
  // Temporary candidate nodes are the only undraggable ones.
  const own = nodes.value.filter(n => ids.has(n.id) && n.draggable === false);
  // Anchored above the candidate lane; with no candidates on this page, above the start node.
  const sourceNode = nodes.value.find(n => n.id === key(pending.value!.kind, pending.value!.id));
  const y = own.length ? Math.min(...own.map(n => n.position.y)) : sourceNode?.position.y;
  const x = own.length ? own[0].position.x : sourceNode?.position.x;
  if (y == null || x == null) return;
  const { x: vx, y: vy, zoom } = viewport.value;
  const rect = paneRect();
  // Kept inside the pane so the page buttons never scroll out of reach.
  const clamp = (value: number, max?: number) => Math.max(8, max == null ? value : Math.min(value, max));
  return {
    left: `${clamp(vx + x * zoom, rect && rect.width - 230)}px`,
    top: `${clamp(vy + y * zoom - 42, rect && rect.height - 110)}px`,
  };
});
const edgeDetails = computed(() => {
  if (!edge.value) return;
  const relation = findCanvasRelation(relations.value, edge.value.account_id, edge.value.group_id) ?? edge.value;
  const account = entities.value.get(key('account', relation.account_id));
  const group = entities.value.get(key('group', relation.group_id));
  if (!account || !group) return;
  const savedModels = relation.models ?? [];
  const models = draft.stagedModels(group.id, account.id) ?? savedModels;
  return { account, group, relation, models, savedModels, locked: saving.value || conflicts.value.includes(group.id), pending: draft.memberships.value.some(op => op.type === 'add' && op.account_id === account.id && op.group_id === group.id) };
});
function changeModels(groupId: number, accountId: number, models: string[]) {
  if (saving.value || conflicts.value.includes(groupId) || !groupOrderable(groupId)) return;
  const relation = findCanvasRelation(relations.value, accountId, groupId);
  try {
    draft.setModels(groupId, accountId, models, relation?.models ?? [], version(groupId));
  } catch (e) {
    issue(e);
  }
}
function relationSpread(e: Relation) {
  const group = entities.value.get(key('group', e.group_id));
  const cost = canvasCost(entities.value.get(key('account', e.account_id)), group);
  const price = group?.rate_multiplier;
  return cost == null || price == null ? null : price - cost;
}
function relationLevel(e: Relation) {
  const account = entities.value.get(key('account', e.account_id));
  const group = entities.value.get(key('group', e.group_id));
  if (!account || !group) return '' as const;
  return relationWarningLevel(account, group, relationSpread(e));
}
function relationTitle(e: Relation) {
  const account = entities.value.get(key('account', e.account_id));
  const group = entities.value.get(key('group', e.group_id));
  const spread = relationSpread(e);
  const status = (value: string) => ['active', 'inactive', 'error', 'rate_limited', 'temp_unschedulable', 'overloaded'].includes(value) ? t(`admin.accounts.canvasInfo.status.${value}`) : value;
  const warnings = account && group
    ? relationWarnings(account, group, spread).map(w => t(`admin.accounts.canvasPanel.${w.key}`, w.values?.status ? { ...w.values, status: status(w.values.status) } : w.values ?? {}))
    : [];
  return warnings.join('；') || t('admin.accounts.canvasPanel.marginTitle', { value: spread == null ? '—' : `${formatCanvasMultiplier(spread)}x` });
}
function edgeColor(e: Relation) {
  const level = relationLevel(e);
  if (level === 'danger') return 'var(--danger)';
  if (level === 'warn') return 'var(--warn-mid)';
  if (level === 'off') return 'var(--off-mid)';
  return canvasEdgeColor(e.account_id, e.group_id);
}
const edges = computed(() => {
  const focus = focusSet.value;
  const start = edge.value ? undefined : pending.value ?? picked.value;
  const own = start && key(start.kind, start.id);
  return relations.value.map((e) => {
    const active =
      edge.value?.account_id === e.account_id &&
      edge.value.group_id === e.group_id;
    // Related means the selected edge itself, or any edge of the selected/start node.
    const related = !focus || active || (!!own && (own === key('account', e.account_id) || own === key('group', e.group_id)));
    const level = relationLevel(e);
    const color = edgeColor(e);
    const label = relationBadge(level, e.priority);
    return {
      id: `${e.account_id}:${e.group_id}`,
      source: key('account', e.account_id),
      target: key('group', e.group_id),
      data: { ...e, level, title: relationTitle(e), label, color, active },
      type: 'canvas',
      label,
      style: {
        stroke: color,
        strokeWidth: level === 'danger' ? 2.4 : active ? 3.4 : 2,
        strokeDasharray: level === 'danger' ? '5 4' : level === 'warn' ? '2 4' : undefined,
        opacity: !related ? 0.12 : level === 'off' ? 0.55 : 1,
        // Prototype `.edge-group.selected .edge-line`: the glow also marks a selected danger edge, whose width stays 2.4.
        filter: active ? `drop-shadow(0 0 3px ${color})` : undefined,
      },
      zIndex: active ? 2 : related && focus ? 1 : 0,
      labelStyle: { fill: active ? 'var(--on-accent)' : color, fontWeight: 700 },
      labelBgStyle: { fill: active ? (level === 'danger' ? 'var(--danger-solid)' : level === 'warn' ? 'var(--warn-solid)' : level === 'off' ? 'var(--off-solid)' : color) : level === 'danger' ? 'var(--danger-bg)' : level === 'warn' ? 'var(--warn-bg)' : 'var(--surface)', stroke: color },
      labelBgBorderRadius: 6,
      interactionWidth: 16,
    };
  });
});
watch(nodes, (items) => setNodes(items), { immediate: true });
watch(edges, (items) => setEdges(items), { immediate: true });
const { paneRect, fitAll, reveal, requestFit, cancelFit, onNodesInitialized, markUserMoved } = useCanvasViewport({ pane, nodes, viewport, findNode, setViewport });
// Level of detail: below 60% cards show only icon and name; --lod-k scales names, borders and edges back up to a readable screen size.
const lod = computed(() => {
  const zoom = viewport.value.zoom || 1;
  return zoom < 0.6 ? { compact: true, k: Math.min(1 / zoom, 2.5) } : { compact: false, k: 1 };
});
function version(id: number, group?: Entity) {
  return (
    group?.version ??
    graph.value?.group_versions?.[id] ??
    graph.value?.groups.find((g) => g.id === id)?.version ??
    graph.value?.version
  );
}
async function connect(a: Target, b: Target) {
  if (a.kind === b.kind || saving.value) return;
  const account = a.kind === 'account' ? a : b,
    group = a.kind === 'group' ? a : b;
  const existing = relations.value.find(
    (e) => e.account_id === account.id && e.group_id === group.id,
  );
  const removed = draft.memberships.value.some(
    (op) => op.group_id === group.id && op.account_id === account.id && op.type === 'remove',
  );
  const known = candidates.value?.items.find(
    (n) => n.kind === b.kind && n.id === b.id,
  ) ?? b;
  if (known.connected && !existing && !removed) {
    synchronizeNavigation('account', account.platform);
    if (!(await load(undefined, 'account', account.id))) return;
    const real = findCanvasRelation(graph.value?.edges ?? [], account.id, group.id);
    if (real) {
      clear();
      edge.value = real;
      drawer.value = 'details';
      toast(toastText('existing'));
      await nextTick();
      revealEdge(account.id, group.id);
    }
    return;
  }
  if (!existing && (!known.connected || removed)) {
    if (
      account.platform !== group.platform &&
      group.platform !== 'composite' &&
      !candidates.value?.items.some(item => item.kind === b.kind && item.id === b.id)
    ) {
      clear();
      toast(toastText('platformMismatch', { account: account.platform, group: group.platform }));
      return;
    }
    draftGroups.set(group.id, group);
    try {
      draft.stage('add', account.id, group.id, version(group.id, group));
    } catch (e) {
      issue(e);
      return;
    }
  }
  toast(toastText(existing ? 'existing' : 'linked'));
  const accountOutside = !batch.value.some((n) => n.kind === 'account' && n.id === account.id);
  const groupOutside = !batch.value.some((n) => n.kind === 'group' && n.id === group.id);
  const needsReload = accountOutside || groupOutside;
  if (needsReload) {
    synchronizeNavigation('account', account.platform);
    if (!(await load(undefined, 'account', account.id))) return;
  }
  clear();
  edge.value = findCanvasRelation(relations.value, account.id, group.id);
  if (!edge.value) edge.value = { account_id: account.id, group_id: group.id, priority: -1 };
  drawer.value = 'details';
  await nextTick();
  revealEdge(account.id, group.id);
}
function select(item: Target, event?: MouseEvent | TouchEvent) {
  if (pending.value && pending.value.kind !== item.kind) {
    void connect(pending.value, item);
    return;
  }
  clear();
  actionNode.value = item;
  const point = event && ('changedTouches' in event ? event.changedTouches[0] : event);
  contextPoint.value = {
    x: Math.max(0, Math.min(point?.clientX ?? window.innerWidth / 2, window.innerWidth - 200)),
    y: Math.max(0, Math.min(point?.clientY ?? window.innerHeight / 2, window.innerHeight - 160)),
  };
}
function chooseNodeAction(action: 'details' | 'pair' | 'edit') {
  const item = actionNode.value;
  if (!item) return;
  clear();
  picked.value = item;
  if (action === 'details') drawer.value = 'details';
  if (action === 'edit') emit('edit', item.kind, item.id);
  if (action === 'pair') {
    void showCandidates(item);
    toast(toastText('picked', { kind: toastText(item.kind), name: item.name, other: toastText(item.kind === 'account' ? 'group' : 'account') }));
  }
}
// Drag linking (prototype port drag): nothing is loaded while the pointer is down, so the view and nodes stay still under it.
// A drop on any part of an opposite-kind card counts, not only on its small port; Esc aborts the drag.
let dragSource: Target | undefined;
let dragLinked = false;
let dragAborted = false;
function dragStart(id?: string) {
  dragLinked = false;
  dragAborted = false;
  dragSource = pending.value && id === key(pending.value.kind, pending.value.id) ? pending.value : undefined;
  if (dragSource) cancelFit();
}
function dragConnect(link: Connection) {
  if (dragAborted || !dragSource || link.source !== key(dragSource.kind, dragSource.id) && link.target !== key(dragSource.kind, dragSource.id)) return;
  const a = entities.value.get(link.source),
    b = entities.value.get(link.target);
  if (!a || !b || a.kind === b.kind) return;
  dragLinked = true;
  void connect(a, b);
}
function dragEnd(event?: MouseEvent | TouchEvent) {
  const source = dragSource;
  dragSource = undefined;
  if (!source || dragLinked || dragAborted) return;
  const point = event && ('changedTouches' in event ? event.changedTouches[0] : event);
  const element = point ? document.elementFromPoint(point.clientX, point.clientY) : null;
  const id = element?.closest?.('.vue-flow__node')?.getAttribute('data-id');
  const target = id ? entities.value.get(id) : undefined;
  if (target && target.kind !== source.kind) {
    void connect(source, target);
    return;
  }
  clear();
  toast(toastText('dropCancelled', { other: toastText(source.kind === 'account' ? 'group' : 'account') }));
}
// Keyboard moves and drags both end in a settled position change; remember it so the next redraw keeps the node there.
function persistMoves(changes: NodeChange[]) {
  for (const change of changes)
    if (change.type === 'position' && change.position && !change.dragging && !candidates.value?.items.some(item => key(item.kind, item.id) === change.id))
      positions.value.set(change.id, { ...change.position });
}
function abortDrag() {
  if (!dragSource) return false;
  dragAborted = true;
  dragSource = undefined;
  endConnection?.();
  clear();
  toast(toastText('cleared'));
  return true;
}
async function members(id: number) {
  const seq = ++orderSeq;
  orderView.value = undefined;
  try {
    const result = await draft.readMembers(id);
    if (orderSeq !== seq) return;
    for (const member of result.members) entityCache.set(key('account', member.account_id), { id: member.account_id, name: member.name, platform: member.platform ?? '', rate_multiplier: member.rate_multiplier ?? undefined });
    orderView.value = { ...result, members: sortMembersByPriority(result.members), id };
    drawer.value = 'details';
    if (!conflicts.value.includes(id)) draft.remember(id, result.version);
  } catch (e) {
    if (seq === orderSeq) issue(e);
  }
}
const detail = ref<Awaited<ReturnType<typeof canvasApi.details>>>();
const detailLoading = ref(false);
const detailRevision = ref(0);
watch([() => picked.value && key(picked.value.kind, picked.value.id), detailRevision], async (_, __, cleanup) => {
  let active = true;
  cleanup(() => { active = false; });
  detail.value = undefined;
  orderView.value = undefined;
  const target = picked.value;
  detailLoading.value = !!target;
  if (!target) return;
  try {
    const snapshot = await canvasApi.details(target.kind, target.id);
    if (!active || snapshot.id !== target.id || snapshot.kind !== target.kind) return;
    if (snapshot.kind === 'account') {
      // The graph and inspector are separate projections. The server omits null
      // prices, so explicitly clear old rates when the new projection lacks them.
      const { relations: _relations, kind: _kind, ...entity } = snapshot;
      patchEntity('account', snapshot.id, {
        ...entity,
        rate_multiplier: snapshot.rate_multiplier ?? null,
        account_rate_multiplier: snapshot.account_rate_multiplier ?? null,
        cost_source: snapshot.cost_source ?? null,
      });
    }
    detail.value = snapshot;
    if (snapshot.kind === 'group' && snapshot.version) {
      orderView.value = { id: snapshot.id, version: snapshot.version, members: snapshot.relations.map(row => ({ ...row, account_id: row.id })) };
      if (!conflicts.value.includes(snapshot.id)) draft.remember(snapshot.id, snapshot.version);
    }
  } catch (e) {
    if (active) issue(e);
  } finally {
    if (active) detailLoading.value = false;
  }
}, { flush: 'sync' });
const current = computed(
  () => orderView.value?.members.map((m) => m.account_id) ?? [],
);
const ordered = computed(() =>
  orderView.value ? draft.proposed(orderView.value.id, current.value) : [],
);
function reorder(id: number, ids: number[]) {
  if (orderView.value?.id !== id || conflicts.value.includes(id) || saving.value) return;
  draft.setOrder(id, current.value, ids);
}
function groupOrderable(id: number) {
  const group = entityCache.get(key('group', id)) ?? graph.value?.groups.find(item => item.id === id);
  return group?.orderable !== false;
}
async function changePriority(groupId: number, accountId: number, priority: number) {
  if (saving.value || conflicts.value.includes(groupId) || !groupOrderable(groupId)) return;
  if (orderView.value?.id !== groupId) await members(groupId);
  const view = orderView.value;
  if (!view || view.id !== groupId) return;
  const serverOrder = view.members.map(member => member.account_id);
  const ids = draft.proposed(groupId, serverOrder);
  draft.setOrder(groupId, serverOrder, moveOrderItem(ids, accountId, priority));
}
const groupPrice = computed(() => orderView.value ? draftGroups.get(orderView.value.id)?.rate_multiplier ?? entityCache.get(key('group', orderView.value.id))?.rate_multiplier ?? graph.value?.groups.find(item => item.id === orderView.value?.id)?.rate_multiplier : undefined);
const memberOrder = computed(() => orderView.value ? { groupId: orderView.value.id, members: orderedMemberRows.value, ids: ordered.value, price: groupPrice.value, locked: saving.value || conflicts.value.includes(orderView.value.id) } : undefined);
function removeEdge() {
  if (!edge.value) return;
  try {
    draft.stage(
      'remove',
      edge.value.account_id,
      edge.value.group_id,
      version(edge.value.group_id),
    );
    clear();
  } catch (e) {
    issue(e);
  }
}
// Save failures are shown inside the change dialog; the page alert sits underneath the modal and would be hidden.
const saveError = ref('');
watch([review, () => operations.value.length], () => { saveError.value = ''; });
async function save() {
  saveError.value = '';
  try {
    if (await draft.save()) {
      review.value = false;
      emit('saved');
      await load(graph.value?.cursor);
    }
  } catch (e) {
    saveError.value = extractApiErrorMessage(e, t('common.error'));
    review.value = true;
  }
}
function discardDraft() {
  if (saving.value || !window.confirm(text('closeDraft'))) return;
  draft.discard();
  draftGroups.clear();
  review.value = false;
}
function close() {
  if (
    !saving.value &&
    (!operations.value.length || window.confirm(text('closeDraft')))
  )
    emit('close');
}
const exportPanel = ref<HTMLElement>();
function changeColor(op: CanvasOperation) {
  return op.type === 'add' ? 'var(--c-account)' : op.type === 'remove' ? 'var(--danger)' : 'var(--warn-mid)';
}
function changeKind(op: CanvasOperation) {
  return op.type === 'add' ? text('changeAdd') : op.type === 'remove' ? text('changeRemove') : op.type === 'models' ? text('changeModels') : text('changeModify');
}
function changeText(op: CanvasOperation) {
  if (op.type === 'models') {
    const list = op.models.length ? op.models.join(', ') : text('modelsInherit');
    return `${entityName('account', op.account_id)} → ${entityName('group', op.group_id)}: ${list}`;
  }
  if (op.type === 'reorder') {
    // A big group's full order would fill the dialog; show the head of the new order and the member count.
    const head = op.account_ids.slice(0, 3).map(id => entityName('account', id)).join(' → ');
    return `${entityName('group', op.group_id)}: ${head}${op.account_ids.length > 3 ? ` … ${t('admin.accounts.canvas.memberTotal', { count: op.account_ids.length })}` : ''}`;
  }
  return `${entityName('account', op.account_id)} → ${entityName('group', op.group_id)}`;
}
const changeKey = (op: CanvasOperation) => `${op.type}-${op.group_id}-${op.type === 'reorder' ? 'order' : op.account_id}`;
function closeExport() {
  exportReview.value = undefined;
  sheet.value?.focus();
}
function escape() {
  if (exportReview.value) closeExport();
  else if (menu.value) menu.value = false;
  else if (review.value) review.value = false;
  else if (abortDrag()) return;
  else if (cancelSelection()) return;
  else if (drawer.value) drawer.value = undefined;
  else close();
}
// A target already drawn in this batch is selected and brought into view without reloading (prototype revealInBatch).
function revealDrawn(kind: Kind, id: number) {
  const item = (kind === 'account' ? graph.value?.accounts : graph.value?.groups)?.find(entry => entry.id === id);
  if (!item || loading.value || (graphPlatform.value && item.platform && graphPlatform.value !== item.platform)) return false;
  clear();
  picked.value = { ...item, kind };
  drawer.value = 'details';
  void nextTick(() => reveal([key(kind, id)], 0.6));
  return true;
}
async function locateAcrossPlatforms(kind: Kind, id: number) {
  if (revealDrawn(kind, id)) return true;
  const cachedPlatform = entityCache.get(key(kind, id))?.platform;
  if (platformSelectionExplicit.value && platform.value === '') {
    synchronizeNavigation(kind);
    return load(undefined, kind, id, '');
  }
  if (cachedPlatform) {
    synchronizeNavigation(kind, cachedPlatform);
    return load(undefined, kind, id);
  }
  if (!(await load(undefined, kind, id, ''))) return false;
  const actual = (kind === 'account' ? graph.value?.accounts : graph.value?.groups)?.find(item => item.id === id);
  if (!actual?.platform) return true;
  synchronizeNavigation(kind, actual.platform);
  return load(undefined, kind, id);
}
async function locateMemberEdge(accountId: number, groupId: number) {
  // Both ends drawn: select the edge in place, keeping the batch and the group's member list.
  const drawn = findCanvasRelation(relations.value, accountId, groupId);
  if (!drawn) {
    const member = orderView.value?.members.find(item => item.account_id === accountId);
    synchronizeNavigation('account', member?.platform ?? entityCache.get(key('account', accountId))?.platform);
    if (!(await load(undefined, 'account', accountId))) return;
  }
  const relation = drawn ?? findCanvasRelation(graph.value?.edges ?? [], accountId, groupId);
  if (!relation) return;
  if (drawn) clear();
  picked.value = undefined;
  edge.value = relation;
  drawer.value = 'details';
  await nextTick();
  revealEdge(accountId, groupId);
}
// A reload started by linking leaves its fit pending until the new nodes are measured; drop it so it cannot pan away from the new edge.
function revealEdge(accountId: number, groupId: number) {
  cancelFit();
  reveal([key('account', accountId), key('group', groupId)], 0.5);
}
// entityCache shares raw objects with the graph: write through the reactive refs first, or the later proxy write sees no change and node cards never redraw.
function patchEntity(kind: Kind, id: number, patch: Partial<Entity>) {
  const drawn = (kind === 'account' ? graph.value?.accounts : graph.value?.groups)?.find(item => item.id === id)
  const candidate = candidates.value?.items.find(item => item.kind === kind && item.id === id)
  for (const item of [drawn, candidate, entityCache.get(key(kind, id))]) if (item) Object.assign(item, patch)
}
async function saveNote(kind: Kind, id: number, text: string) {
  try {
    if (kind === 'account') await updateAccount(id, { notes: text })
    else await updateGroup(id, { description: text })
    patchEntity(kind, id, kind === 'account' ? { notes: text } : { description: text })
    if (detail.value && detail.value.kind === kind && detail.value.id === id) {
      detail.value = await canvasApi.details(kind, id)
    }
    error.value = ''
    toast(toastText('notesSaved'))
    return true
  } catch (e) {
    issue(e)
    return false
  }
}
async function saveGroup(id: number, patch: GroupPatch) {
  try {
    await updateGroup(id, patch)
    const fields: Partial<Entity> = {}
    if (patch.profit_control_enabled != null) fields.profit_control_enabled = patch.profit_control_enabled
    if (patch.profit_min_margin != null) fields.profit_min_margin = patch.profit_min_margin
    patchEntity('group', id, fields)
    if (detail.value?.kind === 'group' && detail.value.id === id) detail.value = await canvasApi.details('group', id)
    error.value = ''
    toast(toastText(patch.profit_min_margin != null ? 'profitMinSaved' : patch.profit_control_enabled != null ? (patch.profit_control_enabled ? 'profitOn' : 'profitOff') : (patch.model_routing_enabled ? 'routingOn' : 'routingOff')))
    return true
  } catch (e) {
    issue(e)
    return false
  }
}
async function sortGroupByMargin(groupId: number) {
  if (saving.value || conflicts.value.includes(groupId) || !groupOrderable(groupId)) return
  if (orderView.value?.id !== groupId) await members(groupId)
  const view = orderView.value
  if (!view || view.id !== groupId) return
  const rows = orderedMemberRows.value.map(member => ({ id: member.account_id, rate_multiplier: member.rate_multiplier }))
  draft.setOrder(groupId, view.members.map(member => member.account_id), sortMembersByMargin(rows, groupPrice.value ?? undefined).map(row => row.id))
}
function refreshed(kind: Kind, ids: number[]) {
  if (kind === 'account') created.value = ids;
  if (ids.length) void locateAcrossPlatforms(kind, ids[0]);
  else {
    synchronizeNavigation(kind);
    void load(graph.value?.cursor);
  }
}
function accountUpdated(id: number) {
  if (picked.value?.kind === 'account' && picked.value.id === id) {
    detailRevision.value++;
  } else {
    void locateAcrossPlatforms('account', id);
  }
}
defineExpose({ refreshed, accountUpdated });
function changePlatform() {
  platformSelectionExplicit.value = true;
  navTotals.value = {};
  page.value = 1;
  void navigate();
  void load();
}
// Like the prototype, clearing the search filter keeps the platform and the canvas batch.
function clearSearchFilter() {
  const queryChanged = query.value !== '';
  query.value = '';
  searchTerm.value = '';
  page.value = 1;
  if (!queryChanged) void navigate();
  toast(toastText('searchCleared'));
}
async function switchBatch(cursor?: string) {
  if (await load(cursor)) toast(toastText('batch', { page: batchNumber.value }));
}
function locateNavigationItem(item: Target) {
  if (revealDrawn(item.kind, item.id)) return;
  // The item comes from the current navigation page: keep that page unless the platform has to change.
  if (platformForLocate(platform.value, platformSelectionExplicit.value, item.platform) !== platform.value)
    synchronizeNavigation(item.kind, item.platform);
  void load(undefined, item.kind, item.id);
}
function create(kind: Kind) {
  menu.value = false;
  contextPoint.value = undefined;
  emit('create', kind);
}
function shortcut(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null;
  const typing = !!target && (['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) || target.isContentEditable);
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k' || event.key === '/' && !typing) {
    event.preventDefault();
    // The canvas is modal: keep the app-wide Ctrl/⌘+K command palette from opening underneath it.
    event.stopPropagation();
    openSearch();
  }
}
function dismiss() {
  if (searchOpen.value) searchOpen.value = false;
  else if (contextPoint.value) { contextPoint.value = undefined; actionNode.value = undefined; }
  else escape();
}
useEventListener(sheet, 'keydown', shortcut);
// Full screen fills the viewport and asks the browser for document-level full screen, so dialogs teleported to body stay visible.
const fullscreen = ref(false);
const fullscreenLabel = computed(() => fullscreen.value ? t('admin.accounts.canvasMenu.exitFullscreen') : t('admin.accounts.canvasMenu.fullscreen'));
async function toggleFullscreen() {
  fullscreen.value = !fullscreen.value;
  const root = document.documentElement;
  try {
    if (fullscreen.value && !document.fullscreenElement) await root.requestFullscreen?.();
    else if (!fullscreen.value && document.fullscreenElement) await document.exitFullscreen?.();
  } catch {
    // Browsers may refuse full screen; the canvas still fills the window.
  }
  sheet.value?.focus();
}
// Leaving browser full screen with its own Esc/F11 also restores the framed canvas.
useEventListener(document, 'fullscreenchange', () => {
  if (!document.fullscreenElement) fullscreen.value = false;
});
onBeforeUnmount(() => {
  if (fullscreen.value && document.fullscreenElement) void document.exitFullscreen?.().catch(() => undefined);
});
onMounted(() => {
  sheet.value?.focus();
  void navigate();
  void load();
});
</script>
<template>
  <div class="canvas-mask" :class="{ full: fullscreen }" @click.self="close">
    <section
      ref="sheet"
      class="canvas"
      role="dialog"
      aria-modal="true"
      tabindex="-1"
      :aria-label="viewText('title')"
      @keydown.esc.stop="dismiss"
    >
      <header>
        <h2>
          {{ viewText('title') }}
          <small>{{ viewText('subtitle') }}</small>
        </h2>
        <div ref="menuElement" class="tools">
          <button
            type="button"
            class="fullscreen-toggle"
            :aria-pressed="fullscreen"
            :title="fullscreenLabel"
            :aria-label="fullscreenLabel"
            @click="toggleFullscreen"
          >
            <Icon :name="fullscreen ? 'compress' : 'expand'" size="sm" />
          </button>
          <button
            aria-haspopup="true"
            :aria-expanded="menu"
            @click="menu = !menu"
          >
            <Icon name="menu" size="sm" /> {{ viewText('menu') }}
          </button>
          <CanvasMenu
            v-if="menu"
            :platform="platform"
            :export-disabled="!!pending"
            @update:platform="platform = $event"
            @platform-change="platformSelectionExplicit = true; changePlatform()"
            @search="openSearch"
            @create="create"
            @layout="menu = false; resetLayout()"
            @fit="menu = false; fitAll()"
            @reset="menu = false; clearSearchFilter()"
            @export="exportGraph('filtered')"
            @close="close"
          />
          <button type="button" class="canvas-close" :title="t('common.close')" :aria-label="t('common.close')" @click="close">
            <Icon name="x" size="sm" />
          </button>
        </div>
      </header>
      <CanvasSearch
        v-if="searchOpen"
        :term="searchTerm"
        :kind="searchKind"
        :hits="visibleHits"
        :index="searchIndex"
        :state="searchState"
        @update:term="searchTerm = $event"
        @update:kind="searchKind = $event"
        @step="stepSearch"
        @hover="searchIndex = $event"
        @choose="chooseHit"
        @close="searchOpen = false"
      />
      <div
        v-if="contextPoint"
        ref="contextElement"
        class="ctx-menu"
        role="menu"
        :style="{ left: contextPoint.x + 'px', top: contextPoint.y + 'px' }"
      >
        <template v-if="actionNode">
          <div class="ctx-tip">{{ actionNode.name }}</div>
          <button type="button" role="menuitem" class="ctx-item" data-testid="node-details" @click="chooseNodeAction('details')">{{ t('admin.accounts.canvasView.nodeDetails') }}</button>
          <button type="button" role="menuitem" class="ctx-item" data-testid="node-pair" :disabled="saving" @click="chooseNodeAction('pair')">{{ t('admin.accounts.canvasView.startPair') }}</button>
          <button type="button" role="menuitem" class="ctx-item" @click="chooseNodeAction('edit')">{{ t('admin.accounts.canvasPanel.edit') }}</button>
        </template>
        <template v-else>
        <div class="ctx-tip">{{ t('admin.accounts.canvasMenu.createTip') }}</div>
        <button type="button" class="ctx-item" role="menuitem" @click="create('account')">
          <Icon name="user" size="sm" />{{ t('admin.accounts.canvasMenu.addAccount') }}
        </button>
        <button type="button" class="ctx-item" role="menuitem" @click="create('group')">
          <Icon name="folder" size="sm" />{{ t('admin.accounts.canvasMenu.addGroup') }}
        </button>
        </template>
      </div>
      <p v-if="error" class="canvas-error" role="alert">
        {{ error }}
        <button :aria-label="t('common.close')" @click="error = ''">×</button>
      </p>
      <div class="workspace">
        <button
          v-if="drawer"
          class="drawer-mask"
          :aria-label="t('common.close')"
          @click="drawer = undefined"
        />
        <aside class="navigation" :class="{ open: drawer === 'navigation' }">
          <div class="drawer-head">
            <b>{{ t('admin.accounts.canvasMenu.panel') }}</b>
            <button :title="t('admin.accounts.canvasMenu.closePanel')" :aria-label="t('admin.accounts.canvasMenu.closePanel')" @click="drawer = undefined">
              ×
            </button>
          </div>
          <CanvasNavigation
            :stats="graph ? { accounts: [...entities.values()].filter(n => n.kind === 'account').length, groups: [...entities.values()].filter(n => n.kind === 'group').length, links: relations.length } : undefined"
            :totals="navTotals"
            :kind="kind"
            :items="nav?.items"
            :total="nav?.total ?? 0"
            :page="page"
            :page-size="15"
            :active-id="picked?.kind === kind ? picked.id : undefined"
            @update:kind="kind = $event"
            @page="page = $event; navigate()"
            @locate="locateNavigationItem"
          />
          <template v-if="created.length > 1">
            <h3>{{ text('created') }}</h3>
            <button
              v-for="id in created"
              :key="id"
              @click="locateAcrossPlatforms('account', id)"
            >
              #{{ id }}
            </button>
          </template>
        </aside>
        <main ref="pane" :class="{ 'lod-compact': lod.compact }" :style="{ '--lod-k': lod.k }" @contextmenu.prevent="context" @wheel.passive="markUserMoved" @pointerdown="markUserMoved">
          <VueFlow
            id="account-group-canvas"
            :min-zoom="0.2"
            :delete-key-code="null"
            :selection-key-code="null"
            :multi-selection-key-code="null"
            :connection-radius="40"
            only-render-visible-elements
            :connection-mode="ConnectionMode.Loose"
            @nodes-initialized="onNodesInitialized"
            :nodes-connectable="linking"
            :connect-on-click="false"
            @node-click="select($event.node.data, $event.event)"
            @nodes-change="persistMoves"
            @edge-click="
              clear();
              edge = $event.edge.data;
              drawer = 'details';
            "
            @connect-start="dragStart($event.nodeId)"
            @connect="dragConnect"
            @connect-end="dragEnd"
            @pane-click="cancelSelection"
          >
            <template #node-entity="{ data }">
              <CanvasNode
                :node="data"
                :count="data.count"
                :delta="data.delta"
                :spread="data.spread"
                :outside="data.outside"
                :linking="linking && picked?.kind === data.kind && picked?.id === data.id"
                @edit="emit('edit', data.kind, data.id)"
              />
            </template>
            <template #edge-canvas="edgeProps">
              <CanvasEdge v-bind="edgeProps" />
            </template>
          </VueFlow>
          <button type="button" class="mobile left" :title="t('admin.accounts.canvasMenu.openPanel')" @click="drawer = 'navigation'">
            ☰ {{ t('admin.accounts.canvasMenu.operations') }}
          </button>
          <button type="button" class="mobile right" :title="t('admin.accounts.canvasMenu.openDetails')" @click="drawer = drawer === 'details' ? undefined : 'details'">
            {{ drawer === 'details' ? '× ' + t('admin.accounts.canvasMenu.closeDetails') : '▤ ' + t('admin.accounts.canvasMenu.details') }}
          </button>
          <div v-if="!nodes.length" class="empty">
            {{ loading ? t('common.loading') : text('empty') }}
          </div>
          <button
            v-if="operations.length"
            type="button"
            class="change-fab"
            @click="review = true"
          >
            <Icon name="sync" size="sm" />{{ t('admin.accounts.canvasPanel.pendingCount', { count: operations.length }) }}
          </button>
          <div
            v-if="pending && candidateAnchor"
            class="candidate-pager" role="group" :aria-label="text('candidates')"
            :style="candidateAnchor"
          >
            <button
              type="button"
              class="batch-btn"
              :disabled="!candidateHistory.length || candidateLoading"
              :title="text('previous')"
              @click="pageCandidates(-1)"
            >
              ‹
            </button>
            <span class="batch-info">{{ text(picked?.kind === 'account' ? 'candidateGroup' : 'candidateAccount') }} {{ candidatePage }}/{{ candidatePages }}</span>
            <button
              type="button"
              class="batch-btn"
              :disabled="!candidates?.next_cursor || candidateLoading"
              :title="text('next')"
              @click="pageCandidates(1)"
            >
              ›
            </button>
            <button type="button" class="batch-btn" :title="text('cancelLink')" :aria-label="text('cancelLink')" @click="cancelSelection">×</button>
          </div>
          <div class="batch-bar">
            <span class="batch-toggle">{{ t('admin.accounts.canvasPanel.batchToggle') }}</span>
            <button
              v-if="!pending"
              type="button"
              class="batch-btn"
              :disabled="!graph?.prev_cursor"
              :title="t('admin.accounts.canvasPanel.batchPrev')"
              @click="switchBatch(graph?.prev_cursor)"
            >
              ‹
            </button>
            <span class="batch-info">{{ t('admin.accounts.canvasPanel.batchLabel', { page: graph ? batchNumber : 1, pages: graph?.total_batches ?? 1 }) }}</span>
            <button
              v-if="!pending"
              type="button"
              class="batch-btn"
              :disabled="!graph?.next_cursor"
              :title="t('admin.accounts.canvasPanel.batchNext')"
              @click="switchBatch(graph?.next_cursor)"
            >
              ›
            </button>
            <span v-if="graph" class="batch-detail">{{ t('admin.accounts.canvasPanel.batchDetail', { accounts: graph.accounts.length, groups: graph.groups.length, links: relations.length, total: graph.total_accounts ?? '—' }) }}<template v-if="pending && candidates">{{ t(`admin.accounts.canvasPanel.${pending.kind === 'account' ? 'candidateGroupTip' : 'candidateAccountTip'}`, { page: candidatePage, pages: candidatePages, count: candidates.items.length, total: candidates.total }) }}</template></span>
          </div>
          <div class="canvas-hint">{{ viewText('hint') }}</div>
          <output class="zoom-info">{{ Math.round(viewport.zoom * 100) }}%</output>
          <div class="canvas-toast" :class="{ show: !!toastMessage }" role="status" aria-live="polite">{{ toastMessage }}</div>
        </main>
        <aside class="inspector" :class="{ open: drawer === 'details' }">
          <p v-if="picked && !edge && detailLoading" role="status">{{ t('common.loading') }}</p>
          <CanvasInspector
            v-else
            :node="picked && !edge ? detail : undefined"
            :edge="picked && !edge ? undefined : edgeDetails"
            :editable="picked && !edge ? picked.kind !== 'group' || picked.orderable !== false : edgeDetails?.group.orderable !== false"
            :member-order="memberOrder"
            @rate-synced="detailRevision++"
            :save-note="saveNote"
            :save-group="saveGroup"
            @edit="(k, id) => emit('edit', k, id)"
            @more="(id, event) => emit('more', id, event)"
            @locate="locateAcrossPlatforms"
            @locate-edge="locateMemberEdge"
            @reorder="reorder"
            @priority="changePriority"
            @models="changeModels"
            @remove="removeEdge"
            @sort-group="sortGroupByMargin"
          />
          <section v-if="orderView && conflicts.includes(orderView.id)">
            <p>{{ text('current') }}: {{ current.join(' → ') }}</p>
            <button
              @click="
                draft.accept(orderView.id, current, orderView.version);
                review = true;
              "
            >
              {{ text('rebase') }}
            </button>
          </section>
        </aside>
      </div>
      <div v-if="exportReview" class="dialog">
        <div ref="exportPanel" class="dialog-card json-card" role="dialog" aria-modal="true" tabindex="-1" :aria-label="t('admin.accounts.canvasMenu.exportTitle')">
          <h3>{{ t('admin.accounts.canvasMenu.exportTitle') }} <span class="dialog-sub">{{ t('admin.accounts.canvasMenu.exportNote') }} · {{ text(exportReview.scope === 'batch' ? 'exportBatch' : 'exportAll') }}</span></h3>
          <pre class="json">{{ exportJson }}</pre>
          <div class="dialog-actions">
            <button type="button" class="btn" @click="copyToClipboard(exportJson)">{{ t('common.copy') }}</button>
            <button type="button" class="btn btn-primary" @click="closeExport">{{ t('common.close') }}</button>
          </div>
        </div>
      </div>
      <div v-if="review" class="modal" @click.self="!saving && (review = false)">
        <div class="dialog-card change-card" role="dialog" aria-modal="true" :aria-label="text('review')">
          <div class="reuse-head">
            <h3>{{ text('review') }} <small>{{ t('admin.accounts.canvasMenu.changeCount', { count: operations.length }) }}</small></h3>
            <button type="button" class="reuse-close" :aria-label="t('common.close')" :disabled="saving" @click="review = false">×</button>
          </div>
          <div class="dialog-body">
            <p v-if="saveError" class="conflict save-error" role="alert">{{ saveError }}</p>
            <template v-if="conflicts.length">
              <p class="conflict">{{ text('conflict') }}</p>
              <button
                v-for="id in conflicts"
                :key="id"
                type="button"
                class="btn conflict-btn"
                @click="
                  review = false;
                  members(id);
                "
              >
                {{ text('members') }} · {{ entityName('group', id) }}
              </button>
            </template>
            <div class="change-list">
              <div v-for="op in operations" :key="changeKey(op)" class="change-item">
                <span class="cdot" :style="{ background: changeColor(op) }" />
                <span class="ctext" :title="changeText(op)">{{ changeText(op) }}</span>
                <span class="cdel">{{ changeKind(op) }}</span>
                <button type="button" class="change-undo" :disabled="saving" :title="text('undo')" :aria-label="`${text('undo')} ${changeText(op)}`" @click="draft.revert(op)">↺</button>
              </div>
              <div v-if="!operations.length" class="change-empty">{{ t('admin.accounts.canvasMenu.noChanges') }}</div>
            </div>
          </div>
          <div class="dialog-actions">
            <button v-if="operations.length" type="button" class="btn btn-danger discard" :disabled="saving" @click="discardDraft">{{ text('discard') }}</button>
            <button type="button" class="btn" :disabled="saving" @click="review = false">{{ t('common.cancel') }}</button>
            <button type="button" class="btn btn-primary" :disabled="saving || !operations.length || !!conflicts.length" @click="save">{{ t('admin.accounts.canvasMenu.saveAll') }}</button>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
<style scoped>
.workspace aside {
  padding: 16px 14px;
  min-height: 0;
  background: var(--subtle);
  overflow: auto;
}
.workspace .navigation {
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--line);
}
.workspace .inspector {
  border-left: 1px solid var(--line);
}
.canvas h3 {
  font-size: 12px;
  color: var(--muted);
  margin: 0 0 10px;
  font-weight: 650;
}
main {
  position: relative;
  overflow: hidden;
  min-height: 0;
  background: var(--grid) radial-gradient(var(--dots) 1px, transparent 1px) 0
    0/22px 22px;
}
.empty {
  position: absolute;
  inset: 44% 0 auto;
  text-align: center;
  pointer-events: none;
  color: var(--muted);
}
.canvas :deep(.outside .entity-card) {
  border: 1px dashed var(--violet-mid);
}
.canvas :deep(.active .entity-card) {
  border-color: var(--accent);
  box-shadow: 0 0 0 calc(2px * var(--lod-k, 1)) color-mix(in srgb, var(--accent) 18%, transparent);
}
.canvas :deep(.vue-flow__edge-text) {
  font-size: 10px;
}
.canvas :deep(.vue-flow__connection-path) {
  stroke: var(--c-account);
  stroke-dasharray: 5 4;
}
.batch-bar { position: absolute; left: 14px; bottom: 46px; z-index: 5; display: inline-flex; align-items: center; gap: 6px; padding: 6px 9px; border: 1px solid var(--line); border-radius: 9px; background: color-mix(in srgb, var(--surface) 95%, transparent); box-shadow: 0 2px 8px color-mix(in srgb, var(--shadow) 7%, transparent); font-size: 11px; color: var(--muted); }
.batch-toggle { display: inline-flex; align-items: center; gap: 5px; font-weight: 650; color: var(--ink-3); white-space: nowrap; }
.batch-toggle::before { content: ''; width: 6px; height: 6px; border-radius: 50%; background: var(--c-account); }
.canvas .batch-btn { width: 22px; height: 22px; padding: 0; border: 1px solid var(--line); border-radius: 6px; background: var(--surface); color: var(--ink-4); font-size: 15px; line-height: 1; }
.canvas .batch-btn:hover:enabled { border-color: var(--c-account); color: var(--c-account); background: var(--surface); }
.canvas .batch-btn:disabled { opacity: .4; cursor: not-allowed; }
.batch-info { font-variant-numeric: tabular-nums; font-weight: 700; color: var(--teal); min-width: 48px; text-align: center; }
.batch-detail { padding-left: 6px; border-left: 1px solid var(--line); font-variant-numeric: tabular-nums; white-space: nowrap; }
.candidate-pager { position: absolute; z-index: 6; display: inline-flex; align-items: center; gap: 4px; padding: 5px 7px; border: 1px solid var(--violet-line); border-radius: 9px; background: color-mix(in srgb, var(--surface) 96%, transparent); box-shadow: 0 2px 8px color-mix(in srgb, var(--shadow) 7%, transparent); color: var(--c-group); white-space: nowrap; }
.canvas .candidate-pager .batch-btn { border-color: var(--violet-line); color: var(--c-group); }
.candidate-pager .batch-info { min-width: 58px; color: var(--c-group); }
.canvas-hint { position: absolute; left: 14px; bottom: 14px; z-index: 4; padding: 7px 11px; border: 1px solid var(--line); border-radius: 8px; background: color-mix(in srgb, var(--surface) 94%, transparent); color: var(--muted); font-size: 11px; pointer-events: none; }
.zoom-info { position: absolute; right: 14px; bottom: 14px; z-index: 4; padding: 5px 9px; border: 1px solid var(--line); border-radius: 8px; background: color-mix(in srgb, var(--surface) 94%, transparent); color: var(--muted); font-size: 11px; font-variant-numeric: tabular-nums; pointer-events: none; }
.canvas .change-fab { position: absolute; right: 14px; top: 14px; z-index: 5; display: inline-flex; align-items: center; gap: 7px; padding: 7px 12px; border: 1px solid var(--warn-line); border-radius: 9px; background: var(--warn-bg); color: var(--warn-ink); font-size: 12px; font-weight: 650; box-shadow: 0 3px 10px color-mix(in srgb, var(--shadow) 8%, transparent); }
.canvas .change-fab:hover { background: var(--warn-bg-2); color: var(--warn-ink); }
.mobile { position: absolute; z-index: 4; border: 1px solid var(--line); border-radius: 9px; background: var(--surface); color: var(--muted); font-size: 11px; }
</style>
<style scoped src="./accountGroupCanvasControls.css"></style>
