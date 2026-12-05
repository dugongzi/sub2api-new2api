<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { saveAs } from 'file-saver';
import CanvasInspector from './CanvasInspector.vue';
import CanvasNode from './CanvasNode.vue';
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue';
import Pagination from '@/common/widgets/data/Pagination.vue';
import type { GroupPlatform } from '@/types';
import { useEventListener, onClickOutside, refDebounced, useResizeObserver } from '@vueuse/core';
import Icon from '@/common/widgets/icons/Icon.vue';
import { GROUP_PLATFORM_OPTIONS } from '@/core/constants/platforms';
import { platformLabel } from '@/core/utils/platformColors';
import {
  ConnectionMode,
  Position,
  VueFlow,
  useVueFlow,
  type Node,
  type Connection,
} from '@vue-flow/core';
import '@vue-flow/core/dist/style.css';
import '@vue-flow/core/dist/theme-default.css';
import {
  canvasApi,
  type Entity,
  type Graph,
  type Kind,
  type Member,
  type Page,
  type Relation,
  type Target,
} from '../../data/datasources/accountGroupCanvas';
import { useClipboard } from '@/common/composables/useClipboard';
import { validEdges, canvasExportPayload, canvasSelectionIntent, canvasCandidateParams, canvasGraphParams, platformForLocate, findCanvasRelation, proposedRelationPriority, canvasExportParams, canvasCandidateSource } from '../accountGroupDraft';
import { useCanvasChanges } from '../composables/useCanvasChanges';
import { extractApiErrorMessage } from '@/core/utils/apiError';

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
const { fitView, viewport, setViewport, setCenter, findNode, setNodes, setEdges } = useVueFlow(
  'account-group-canvas',
);
const viewText = (key: string) => t(`admin.accounts.canvasView.${key}`);
const sheet = ref<HTMLElement>();
const menuElement = ref<HTMLElement>();
const contextElement = ref<HTMLElement>();
const contextPoint = ref<{ x: number; y: number }>();
const searchOpen = ref(false);
const searchInput = ref<HTMLInputElement>();
const searchKind = ref<Kind | ''>('');
const searchTerm = ref('');
const debouncedTerm = refDebounced(searchTerm, 180);
function resetLayout() {
  clear();
  positions.value = new Map();
  void nextTick(initialized);
}
function openSearch() {
  menu.value = false;
  searchOpen.value = true;
  void nextTick(() => searchInput.value?.focus());
}
function context(event: MouseEvent) {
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
  contextPoint.value = undefined;
});
function focusNode(kind: Kind, id: number) {
  const node = findNode(key(kind, id));
  if (node)
    void setCenter(node.position.x + 106, node.position.y + 45, { zoom: 1 });
}
const graph = ref<Graph>();
const entityCache = new Map<string, Entity>();
const picked = ref<Target>();
const pending = ref<Target>();
const edge = ref<Relation>();
const candidates = ref<Page<Target>>();
const nav = ref<Page<Target>>();
const kind = ref<Kind>('account');
const query = ref('');
const platform = ref('');
const searchHits = ref<Target[]>([]);
async function search() {
  const term = searchTerm.value.trim();
  const seq = ++searchSeq;
  searchHits.value = [];
  if (!term || !searchOpen.value) return;
  try {
    const result = await canvasApi.search(term, searchKind.value || undefined, platform.value || undefined);
    if (seq === searchSeq && term === searchTerm.value.trim()) {
      searchHits.value = result.items;
      for (const item of result.items) entityCache.set(key(item.kind, item.id), item);
    }
  } catch (e) {
    if (seq === searchSeq) issue(e);
  }
}
watch([debouncedTerm, searchOpen, searchKind, platform], search);
const searchIndex = ref(0);
const visibleHits = computed(() => searchTerm.value.trim() ? searchHits.value : batch.value.filter(hit => !searchKind.value || hit.kind === searchKind.value));
function stepSearch(delta: number) {
  if (!visibleHits.value.length) return;
  searchIndex.value = (searchIndex.value + delta + visibleHits.value.length) % visibleHits.value.length;
  sheet.value?.querySelectorAll('.search-result')[searchIndex.value]?.scrollIntoView({ block: 'nearest' });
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
  void locateAcrossPlatforms(hit.kind, hit.id);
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
const previewName = computed(() => exportReview.value ? `account-group-${exportReview.value.scope}.json` : '');
const entityName = (kind: Kind, id: number) => entityCache.get(key(kind, id))?.name ?? (kind === 'group' ? draftGroups.get(id)?.name : undefined) ?? `#${id}`;
const orderedMemberRows = computed<Member[]>(() => {
  const currentIds = orderView.value?.members.map(member => member.account_id) ?? [];
  return (orderView.value ? draft.proposed(orderView.value.id, currentIds) : []).map((id, index) => ({
    ...(orderView.value?.members.find(member => member.account_id === id) ?? {
      account_id: id,
      name: entityName('account', id),
      platform: entityCache.get(key('account', id))?.platform,
      rate_multiplier: entityCache.get(key('account', id))?.rate_multiplier,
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
const batchNumber = computed(() => {
  const offset = Number(graph.value?.cursor || 0);
  const step = Number(graph.value?.next_cursor ?? graph.value?.prev_cursor ?? 0);
  return step > 0 ? 1 + Math.floor(offset / step) : 1;
});
const positions = ref(new Map<string, { x: number; y: number }>());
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
  pending.value = undefined;
  candidateHistory.value = [];
  currentCandidateCursor.value = undefined;
  candidateSeq++;
  orderSeq++;
  candidates.value = undefined;
  picked.value = undefined;
  edge.value = undefined;
  orderView.value = undefined;
  menu.value = false;
  drawer.value = undefined;
}
async function load(cursor?: string, focus_kind?: Kind, focus_id?: number, platformScope = platform.value) {
  const seq = ++graphSeq;
  clear();
  graph.value = undefined;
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
    await nextTick();
    initialized();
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
  nav.value = undefined;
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
    }
  } catch (e) {
    if (seq === navSeq) issue(e);
  }
}
watch([kind, query], () => {
  page.value = 1;
  void navigate();
});
async function showCandidates(start: Target, cursor?: string) {
  const source = canvasCandidateSource(pending.value, start);
  const seq = ++candidateSeq;
  pending.value = source;
  picked.value = source;
  edge.value = undefined;
  drawer.value = 'details';
  candidates.value = undefined;
  try {
    const result = await canvasApi.candidates(canvasCandidateParams(source, cursor));
    if (seq === candidateSeq) {
      candidates.value = result;
      for (const item of result.items) entityCache.set(key(item.kind, item.id), item);
      currentCandidateCursor.value = cursor;
      await nextTick();
      if (seq === candidateSeq) initialized();
    }
  } catch (e) {
    if (seq === candidateSeq) issue(e);
  }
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
const nodes = computed<Node[]>(() => {
  const rows = { account: 0, group: 0 };
  const batchRows = new Map<string, number>();
  for (const kind of ['account', 'group'] as const) {
    let previous: number | undefined;
    for (const item of batch.value.filter(n => n.kind === kind).sort((a, b) => a.id - b.id)) {
      // Separate discontinuous visible ID runs by one empty lane, not by the size of the ID gap.
      if (previous !== undefined && item.id - previous > 1) rows[kind]++;
      batchRows.set(key(kind, item.id), rows[kind]++);
      previous = item.id;
    }
  }
  const start = picked.value;
  const candidateRow = start ? batchRows.get(key(start.kind, start.id)) ?? 0 : 0;
  let candidateIndex = 0;
  return [...entities.value.entries()].map(([id, item]) => {
    const outside = !batch.value.some(
      (n) => n.kind === item.kind && n.id === item.id,
    );
    const selected =
      (picked.value?.kind === item.kind && picked.value.id === item.id) ||
      (edge.value &&
        (item.kind === 'account'
          ? edge.value.account_id
          : edge.value.group_id) === item.id);
    const temporary =
      outside &&
      candidates.value?.items.some(
        (n) => n.kind === item.kind && n.id === item.id,
      );
    const index = temporary
      ? candidateRow + candidateIndex++
      : batchRows.get(id) ?? rows[item.kind]++;
    const account = item.kind === 'account';
    const x = account ? (temporary ? -200 : 70) : temporary ? 1100 : 830;
    const y = account ? 80 + index * 120 : 110 + index * 160;
    const attached = relations.value.filter(
      (e) => (item.kind === 'account' ? e.account_id : e.group_id) === item.id,
    );
    const spreads =
      item.kind === 'group' && item.rate_multiplier != null
        ? attached.flatMap((e) => {
            const cost = entities.value.get(
              key('account', e.account_id),
            )?.rate_multiplier;
            return cost == null
              ? []
              : [Number((item.rate_multiplier! - cost).toFixed(4))];
          })
        : [];
    return {
      id,
      data: {
        ...item,
        outside: temporary,
        count: outside ? undefined : attached.length,
        spread: spreads.length
          ? `${Math.min(...spreads)} … ${Math.max(...spreads)}×`
          : undefined,
      },
      label: item.name,
      type: 'entity',
      dragHandle: '.card-head',
      class: { outside: temporary, active: !!selected, pending: !!selected && linking.value, endpoint: !!selected && !!edge.value },
      style: selected && edge.value ? { '--edge-color': relationColor(edge.value) } : {},
      position: positions.value.get(id) ?? { x, y },
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
    };
  });
});
const relations = computed(() => {
  let rows = [...(graph.value?.edges ?? [])];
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
  const items = candidates.value?.items ?? [];
  const target = items.find(n => !batch.value.some(b => b.kind === n.kind && b.id === n.id)) ?? items[0];
  if (!target) return;
  const node = nodes.value.find(n => n.id === key(target.kind, target.id));
  if (!node) return;
  return {
    left: `${viewport.value.x + node.position.x * viewport.value.zoom}px`,
    top: `${viewport.value.y + node.position.y * viewport.value.zoom - 42}px`,
  };
});
const edgeDetails = computed(() => {
  if (!edge.value) return;
  const relation = findCanvasRelation(relations.value, edge.value.account_id, edge.value.group_id) ?? edge.value;
  const account = entities.value.get(key('account', relation.account_id));
  const group = entities.value.get(key('group', relation.group_id));
  if (!account || !group) return;
  return { account, group, relation, pending: draft.memberships.value.some(op => op.type === 'add' && op.account_id === account.id && op.group_id === group.id) };
});
const colors = ['#0d9488', '#7c3aed', '#2563eb', '#0891b2', '#4f46e5'];
function negativeSpread(e: Relation) {
  const cost = entities.value.get(key('account', e.account_id))?.rate_multiplier;
  const price = entities.value.get(key('group', e.group_id))?.rate_multiplier;
  return cost != null && price != null && price < cost;
}
function relationColor(e: Relation) {
  return negativeSpread(e) ? '#dc2626' : colors[(e.account_id + e.group_id) % colors.length];
}
const edges = computed(() =>
  relations.value.map((e) => {
    const active =
      edge.value?.account_id === e.account_id &&
      edge.value.group_id === e.group_id;
    const color = relationColor(e);
    return {
      id: `${e.account_id}:${e.group_id}`,
      source: key('account', e.account_id),
      target: key('group', e.group_id),
      data: e,
      label: `${negativeSpread(e) ? '! ' : ''}${e.priority < 0 ? text('unassigned') : `P${e.priority}`}`,
      style: { stroke: color, strokeWidth: active ? 3.4 : 2, strokeDasharray: negativeSpread(e) ? '5 4' : undefined },
      zIndex: active ? 1 : 0,
      labelStyle: { fill: active ? 'white' : color, fontWeight: 700 },
      labelBgStyle: { fill: active ? color : 'var(--surface)', stroke: color },
      labelBgBorderRadius: 6,
      interactionWidth: 16,
    };
  }),
);
watch(nodes, (items) => setNodes(items), { immediate: true });
watch(edges, (items) => setEdges(items), { immediate: true });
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
      await nextTick(() => focusNode('account', account.id));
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
  if (needsReload) await nextTick(() => focusNode('account', account.id));
}
function select(item: Target) {
  const intent = canvasSelectionIntent(picked.value, pending.value, item);
  if (intent === 'connect' && pending.value) {
    void connect(pending.value, item);
    return;
  }
  if (intent === 'start') {
    clear();
    candidateHistory.value = [];
    currentCandidateCursor.value = undefined;
    void showCandidates(item);
    return;
  }
  clear();
  picked.value = item;
  drawer.value = 'details';
}
let dragLinked = false;
function dragStart(id?: string) {
  dragLinked = false;
  const start = id && entities.value.get(id);
  if (start) {
    clear();
    void showCandidates(start);
  }
}
function dragConnect(link: Connection) {
  dragLinked = true;
  const a = entities.value.get(link.source),
    b = entities.value.get(link.target);
  if (a && b) void connect(a, b);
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
const current = computed(
  () => orderView.value?.members.map((m) => m.account_id) ?? [],
);
const ordered = computed(() =>
  orderView.value ? draft.proposed(orderView.value.id, current.value) : [],
);
async function locateMember(id: number) {
  const groupId = orderView.value?.id;
  if (groupId == null || !(await locateAcrossPlatforms('account', id))) return
  const relation = findCanvasRelation(graph.value?.edges ?? [], id, groupId)
  if (!relation) return
  picked.value = undefined
  edge.value = relation
  drawer.value = 'details'
  await nextTick(() => focusNode('account', id))
}
function reorder(id: number, ids: number[]) {
  if (orderView.value?.id !== id || conflicts.value.includes(id) || saving.value) return;
  draft.orders.value[id] = [...ids];
}
const groupPrice = computed(() => orderView.value ? draftGroups.get(orderView.value.id)?.rate_multiplier ?? entityCache.get(key('group', orderView.value.id))?.rate_multiplier ?? graph.value?.groups.find(item => item.id === orderView.value?.id)?.rate_multiplier : undefined);
function downloadExport() {
  if (exportReview.value) saveAs(new Blob([exportJson.value], { type: 'application/json' }), previewName.value);
}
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
async function save() {
  try {
    if (await draft.save()) {
      review.value = false;
      emit('saved');
      await load(graph.value?.cursor);
    }
  } catch (e) {
    issue(e);
    review.value = true;
  }
}
function close() {
  if (
    !saving.value &&
    (!operations.value.length || window.confirm(text('closeDraft')))
  )
    emit('close');
}
const exportPanel = ref<HTMLElement>();
function closeExport() {
  exportReview.value = undefined;
  sheet.value?.focus();
}
function escape() {
  if (exportReview.value) closeExport();
  else if (menu.value) menu.value = false;
  else if (review.value) review.value = false;
  else if (drawer.value) drawer.value = undefined;
  else if (picked.value || edge.value) {
    clear();
    void nextTick(initialized);
  }
  else close();
}
async function locateAcrossPlatforms(kind: Kind, id: number) {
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
  const member = orderView.value?.members.find(item => item.account_id === accountId);
  synchronizeNavigation('account', member?.platform ?? entityCache.get(key('account', accountId))?.platform);
  if (!(await load(undefined, 'account', accountId))) return;
  const relation = findCanvasRelation(graph.value?.edges ?? [], accountId, groupId);
  if (!relation) return;
  picked.value = undefined;
  edge.value = relation;
  drawer.value = 'details';
  await nextTick(() => focusNode('account', accountId));
}
function refreshed(kind: Kind, ids: number[]) {
  if (kind === 'account') created.value = ids;
  if (ids.length) void locateAcrossPlatforms(kind, ids[0]);
  else {
    synchronizeNavigation(kind);
    void load(graph.value?.cursor);
  }
}
defineExpose({ refreshed });
function initialized() {
  const start = picked.value;
  if (!start) {
    const rect = pane.value?.getBoundingClientRect();
    if (!rect?.width || !rect.height || !nodes.value.length) return;
    const left = Math.min(...nodes.value.map(node => node.position.x));
    const top = Math.min(...nodes.value.map(node => node.position.y));
    const width = Math.max(...nodes.value.map(node => node.position.x + (findNode(node.id)?.dimensions.width || 212))) - left;
    const logicalBottom = Math.max(...nodes.value.map(node => node.position.y)) + 86;
    const centerY = (top + logicalBottom) / 2;
    const renderedBottom = Math.max(...nodes.value.map(node => node.position.y + (findNode(node.id)?.dimensions.height || 86)));
    const height = 2 * (Math.max(logicalBottom, renderedBottom) - centerY);
    const zoom = Math.max(0.08, Math.min(1.25,
      (rect.width - Math.min(90, rect.width * 0.12)) / width,
      (rect.height - Math.min(90, rect.height * 0.12)) / height,
    ));
    void setViewport({
      x: (rect.width - width * zoom) / 2 - left * zoom,
      y: rect.height / 2 - centerY * zoom,
      zoom,
    });
    return;
  }
  const candidate =
    candidates.value?.items.find(
      (n) =>
        !batch.value.some((item) => item.kind === n.kind && item.id === n.id),
    ) ?? candidates.value?.items[0];
  if (candidate)
    void fitView({
      nodes: [key(start.kind, start.id), key(candidate.kind, candidate.id)],
      padding: 0.12,
      maxZoom: 1,
    });
  else focusNode(start.kind, start.id);
}
useResizeObserver(pane, initialized);
function changePlatform() {
  platformSelectionExplicit.value = true;
  navTotals.value = {};
  page.value = 1;
  void navigate();
  void load();
}
function resetPlatformScope() {
  const queryChanged = query.value !== '';
  platformSelectionExplicit.value = false;
  platform.value = '';
  query.value = '';
  searchTerm.value = '';
  navTotals.value = {};
  page.value = 1;
  if (!queryChanged) void navigate();
  void load();
}
function locateNavigationItem(item: Target) {
  synchronizeNavigation(item.kind, item.platform);
  void load(undefined, item.kind, item.id);
}
function create(kind: Kind) {
  menu.value = false;
  contextPoint.value = undefined;
  emit('create', kind);
}
function shortcut(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k' || event.key === '/' && !['INPUT', 'TEXTAREA'].includes((event.target as HTMLElement)?.tagName)) {
    event.preventDefault();
    openSearch();
  }
}
function dismiss() {
  if (searchOpen.value) searchOpen.value = false;
  else if (contextPoint.value) contextPoint.value = undefined;
  else escape();
}
useEventListener(sheet, 'keydown', shortcut);
onMounted(() => {
  sheet.value?.focus();
  void navigate();
  void load();
});
</script>
<template>
  <div class="canvas-mask" @click.self="close">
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
            aria-haspopup="true"
            :aria-expanded="menu"
            @click="menu = !menu"
          >
            <Icon name="menu" size="sm" /> {{ viewText('menu') }}
          </button>
          <div v-if="menu" class="popover menu">
            <button @click="openSearch">
              <Icon name="search" size="sm" /> {{ text('search') }}
              <kbd>Ctrl K</kbd>
            </button>
            <label>
              {{ t('admin.accounts.platform') }}
              <select v-model="platform" @change="platformSelectionExplicit = true; changePlatform()">
                <option value="">{{ t('common.all') }}</option>
                <option
                  v-for="p in GROUP_PLATFORM_OPTIONS"
                  :key="p.value"
                  :value="p.value"
                >
                  {{ p.label }}
                </option>
              </select>
            </label>
            <button @click="create('account')">
              ＋ {{ t('admin.accounts.createAccount') }}
            </button>
            <button @click="create('group')">
              ＋ {{ t('admin.groups.createGroup') }}
            </button>
            <button
              @click="
                menu = false;
                resetLayout();
              "
            >
              {{ viewText('layout') }}
            </button>
            <button
              @click="
                menu = false;
                fitView();
              "
            >
              {{ text('fit') }}
            </button>
            <button
              @click="
                menu = false;
                resetPlatformScope();
              "
            >
              {{ viewText('reset') }}
            </button>
            <button
              v-for="scope in ['batch', 'filtered'] as const"
              :key="scope"
              :disabled="!!pending"
              @click="exportGraph(scope)"
            >
              {{ text(scope === 'batch' ? 'exportBatch' : 'exportAll') }}
            </button>
            <button @click="close">{{ t('common.close') }}</button>
          </div>
        </div>
      </header>
      <div v-if="searchOpen"
        class="search-mask"
        @click.self="searchOpen = false"
      >
        <section class="search-box">
          <div class="search-head">
            <input
              ref="searchInput"
              v-model="searchTerm"
              @keydown.down.prevent="stepSearch(1)"
              @keydown.up.prevent="stepSearch(-1)"
              @keydown.enter.prevent="chooseHit(visibleHits[searchIndex])"
              :placeholder="text('search')"
              :aria-label="text('search')"
            />
            <button @click="searchOpen = false">Esc</button>
          </div>
          <div class="controls">
            <button
              v-for="k in ['', 'account', 'group'] as const"
              :key="k"
              :aria-pressed="searchKind === k"
              @click="searchKind = k"
            >
              {{ k ? text(k) : t('common.all') }}
            </button>
          </div>
          <button
            v-for="(hit, i) in visibleHits"
            :key="key(hit.kind, hit.id)"
            class="row search-result"
            :class="{ current: searchIndex === i }"
            @mouseenter="searchIndex = i"
            @click="chooseHit(hit)"
          >
            <PlatformIcon :platform="hit.platform as GroupPlatform" />
            <span><b>{{ hit.name }}</b><small>{{ text(hit.kind) }} #{{ hit.id }}</small></span>
            <small>{{ platformLabel(hit.platform) }}</small>
          </button>
          <p v-if="!visibleHits.length" class="no-results">{{ t('common.noData') }}</p>
        </section>
      </div>
      <div
        v-if="contextPoint"
        ref="contextElement"
        class="popover context"
        :style="{ left: contextPoint.x + 'px', top: contextPoint.y + 'px' }"
      >
        <button @click="create('account')">
          ＋ {{ t('admin.accounts.createAccount') }}
        </button>
        <button @click="create('group')">
          ＋ {{ t('admin.groups.createGroup') }}
        </button>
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
            {{ viewText('operations') }}
            <button :aria-label="t('common.close')" @click="drawer = undefined">
              ×
            </button>
          </div>
          <p class="note">{{ viewText('note') }}</p>
          <h3>{{ viewText('legend') }}</h3>
          <div class="legend">
            <span><Icon name="user" size="sm" /> {{ text('account') }} · {{ text('cost') }}</span>
            <span><Icon name="users" size="sm" /> {{ text('group') }} · {{ text('price') }}</span>
            <span><Icon name="link" size="sm" /> {{ viewText('links') }} · {{ viewText('priority') }}</span>
          </div>
          <h3>{{ viewText('overview') }}</h3>
          <div class="stats">
            <div
              v-for="[label, value] in [
                [text('account'), graph?.accounts.length],
                [text('group'), graph?.groups.length],
                [viewText('links'), relations.length],
              ]"
              :key="label"
            >
              <b>{{ graph ? value : '—' }}</b>
              {{ label }}
            </div>
          </div>
          <div class="tabs">
            <button
              v-for="k in ['account', 'group'] as const"
              :key="k"
              :aria-pressed="kind === k"
              @click="kind = k"
            >
              {{ text(k) }}
              <small>{{ navTotals[k] ?? '—' }}</small>
            </button>
          </div>
          <div class="nav-list">
            <button
              v-for="n in nav?.items"
              :key="n.id"
              class="row"
              :aria-pressed="picked?.id === n.id && picked.kind === kind"
              @click="locateNavigationItem(n)"
            >
              <PlatformIcon :platform="n.platform as GroupPlatform" />
              <span>
                <b>{{ n.name }}</b>
                <small>{{ platformLabel(n.platform) }} · #{{ n.id }}</small>
              </span>
              <strong v-if="n.rate_multiplier != null">
                {{ n.rate_multiplier }}×
              </strong>
            </button>
          </div>
          <Pagination
            v-if="nav?.total"
            class="pager"
            :total="nav.total"
            :page="page"
            :page-size="15"
            :show-page-size-selector="false"
            @update:page="
              page = $event;
              navigate();
            "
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
        <main ref="pane" @contextmenu.prevent="context">
          <VueFlow
            id="account-group-canvas"
            :min-zoom="0.08"
            :delete-key-code="null"
            :connection-mode="ConnectionMode.Loose"
            @nodes-initialized="initialized"
            @node-click="select($event.node.data)"
            @node-drag-stop="
              positions.set($event.node.id, { ...$event.node.position })
            "
            @edge-click="
              clear();
              edge = $event.edge.data;
              drawer = 'details';
            "
            @connect-start="dragStart($event.nodeId)"
            @connect="dragConnect"
            @connect-end="!dragLinked && clear()"
            @pane-click="clear"
          >
            <template #node-entity="{ data }">
              <CanvasNode
                :node="data"
                :count="data.count"
                :spread="data.spread"
                :outside="data.outside"
                :linking="linking && picked?.kind === data.kind && picked?.id === data.id"
                @edit="emit('edit', data.kind, data.id)"
              />
            </template>
          </VueFlow>
          <button class="mobile left" @click="drawer = 'navigation'">
            ☰ {{ viewText('operations') }}
          </button>
          <button class="mobile right" @click="drawer = 'details'">
            ▤ {{ text('details') }}
          </button>
          <div v-if="!nodes.length" class="empty">
            {{ loading ? t('common.loading') : text('empty') }}
          </div>
          <button
            v-if="operations.length"
            class="changes"
            @click="review = true"
          >
            {{ operations.length }} · {{ text('review') }}
          </button>
          <div
            v-if="pending && candidates && candidateAnchor"
            class="candidate-tools" role="group" :aria-label="text('candidates')"
            :style="candidateAnchor"
          >
            <button
              :disabled="!candidateHistory.length"
              @click="showCandidates(pending!, candidateHistory.pop())"
            >
              ‹
            </button>
            {{ text(pending?.kind === 'account' ? 'group' : 'account') }} · {{ candidateHistory.length + 1 }}
            <button
              :disabled="!candidates.next_cursor"
              @click="
                candidateHistory.push(currentCandidateCursor);
                showCandidates(pending!, candidates.next_cursor);
              "
            >
              ›
            </button>
          </div>
          <div v-if="!pending" class="batch">
            <b>{{ text('batch') }} <template v-if="graph">{{ batchNumber }}</template></b>
            <button
              :disabled="!graph?.prev_cursor"
              :aria-label="text('previous')"
              @click="load(graph?.prev_cursor)"
            >
              ‹
            </button>
            <span v-if="graph">
              {{ text('account') }} {{ graph.accounts.length }} ·
              {{ text('group') }} {{ graph.groups.length }}
            </span>
            <button
              :disabled="!graph?.next_cursor"
              :aria-label="text('next')"
              @click="load(graph?.next_cursor)"
            >
              ›
            </button>
          </div>
          <div class="hint" aria-live="polite">
            <template v-if="linking && picked">{{ picked.name }} → {{ text(picked.kind === 'account' ? 'group' : 'account') }} · Esc</template>
            <template v-else>{{ viewText('hint') }}</template>
          </div>
          <output class="zoom">{{ Math.round(viewport.zoom * 100) }}%</output>
        </main>
        <aside class="inspector" :class="{ open: drawer === 'details' }">
          <div class="drawer-head">
            {{ text('details') }}
            <button :aria-label="t('common.close')" @click="drawer = undefined">
              ×
            </button>
          </div>
          <h3>{{ text('details') }}</h3>
          <template v-if="picked && !edge">
            <div class="crumb">{{ text(picked.kind) }} <strong>{{ picked.name }}</strong></div>
            <section class="summary-card">
              <h4>{{ picked.name }} <small>#{{ picked.id }}</small></h4>
              <dl><dt>{{ t('admin.accounts.platform') }}</dt><dd>{{ picked.platform }}</dd>
                <dt>{{ text(picked.kind === 'group' ? 'price' : 'cost') }}</dt><dd>{{ picked.rate_multiplier == null ? '—' : `${picked.rate_multiplier}×` }}</dd>
              </dl>
              <p v-if="picked.notes || picked.description">{{ picked.notes || picked.description }}</p>
            </section>
            <CanvasInspector
              :key="key(picked.kind, picked.id)"
              :node="picked"
              show-node-actions
              @edit="(k, id) => emit('edit', k, id)"
              @more="(id, event) => emit('more', id, event)"
              @members="members"
              @locate="locateAcrossPlatforms"
              @locate-edge="locateMemberEdge"
            />
            <button v-if="!candidates" @click="showCandidates(picked!)">
              {{ text('candidates') }}
            </button>
            <template v-if="candidates">
              <h3>{{ text('candidates') }}</h3>
              <button
                v-for="n in candidates.items"
                :key="n.id"
                class="row"
                @click="connect(pending!, n)"
              >
                {{ n.name }} #{{ n.id }} {{ n.connected ? text('linked') : '' }}
              </button>
              <button
                v-if="candidateHistory.length"
                @click="showCandidates(pending!, candidateHistory.pop())"
              >
                {{ text('previous') }}
              </button>
              <button
                v-if="candidates.next_cursor"
                @click="
                  candidateHistory.push(currentCandidateCursor);
                  showCandidates(pending!, candidates.next_cursor);
                "
              >
                {{ text('next') }}
              </button>
            </template>
          </template>
          <CanvasInspector v-else-if="edgeDetails" :edge="edgeDetails" @remove="removeEdge" @members="members" />
          <div v-else class="placeholder">
            <p
              v-for="hint in ['inspectEdge', 'inspectAccount', 'inspectGroup']"
              :key="hint"
            >
              {{ viewText(hint) }}
            </p>
          </div>
          <section v-if="orderView">
            <p v-if="conflicts.includes(orderView.id)">
              {{ text('current') }}: {{ current.join(' → ') }}
            </p>
            <CanvasInspector :member-order="{ groupId: orderView.id, members: orderedMemberRows, ids: ordered, price: groupPrice, locked: saving || conflicts.includes(orderView.id) }" @reorder="reorder" @locate="(kind, id) => kind === 'account' && locateMember(id)" @locate-edge="locateMemberEdge" />
            <button
              v-if="conflicts.includes(orderView.id)"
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
      <section v-if="exportReview" ref="exportPanel" tabindex="-1" class="review export-review">
        <h3>{{ viewText('exportPreview') }} · {{ text(exportReview.scope === 'batch' ? 'exportBatch' : 'exportAll') }}</h3>
        <p>{{ previewName }}</p>
        <pre>{{ exportJson }}</pre>
        <button @click="copyToClipboard(exportJson)">{{ t('common.copy') }}</button>
        <button @click="downloadExport">{{ t('common.download') }}</button>
        <button @click="closeExport">{{ t('common.close') }}</button>
      </section>
      <section v-if="review" class="review">
        <h3>{{ text('review') }}</h3>
        <p v-if="conflicts.length">{{ text('conflict') }}</p>
        <button
          v-for="id in conflicts"
          :key="id"
          @click="
            review = false;
            members(id);
          "
        >
          {{ text('members') }} #{{ id }}
        </button>
        <p v-for="(op, i) in operations" :key="i">
          {{ text(op.type) }} · {{ entityName('group', op.group_id) }} ·
          {{
            op.type === 'reorder'
              ? op.account_ids.map(id => entityName('account', id)).join(' → ')
              : entityName('account', op.account_id)
          }}
        </p>
        <button :disabled="saving" @click="review = false">
          {{ t('common.cancel') }}
        </button>
        <button
          :disabled="saving"
          @click="
            draft.discard();
            review = false;
            orderView = undefined;
          "
        >
          {{ text('discard') }}
        </button>
        <button
          :disabled="saving || !operations.length || !!conflicts.length"
          @click="save"
        >
          {{ t('common.save') }}
        </button>
      </section>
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
.note {
  margin-bottom: 16px;
  border: 1px solid #99f6e4;
  border-radius: 9px;
  background: var(--soft);
  color: var(--teal);
  padding: 10px 11px;
  line-height: 1.65;
  font-size: 11.5px;
}
.legend {
  display: grid;
  gap: 7px;
  margin-bottom: 18px;
  color: var(--muted);
  font-size: 11.5px;
}
.legend i {
  display: inline-block;
  width: 9px;
  height: 9px;
  margin: 0 9px 0 2px;
  border-radius: 3px;
  background: #0d9488;
}
.legend span:nth-child(2) i {
  background: #7c3aed;
}
.stats {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
  margin-bottom: 18px;
}
.stats div {
  background: var(--surface);
  border: 1px solid var(--line);
  padding: 8px 4px;
  text-align: center;
  border-radius: 8px;
  font-size: 10px;
  color: var(--muted);
}
.stats b {
  display: block;
  font-size: 17px;
  color: var(--ink);
}
.tabs {
  border-bottom: 1px solid var(--line);
  margin-bottom: 10px;
}
.tabs button {
  flex: 1;
  height: 32px;
  border-bottom: 2px solid transparent;
}
.tabs button[aria-pressed='true'] {
  border-color: var(--teal);
}
.tabs small {
  padding: 1px 5px;
  border-radius: 10px;
  background: var(--surface);
}
.nav-list {
  flex: 1;
  min-height: 80px;
  overflow: auto;
  overscroll-behavior: contain;
}
.row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 8px;
  border-radius: 7px;
  text-align: left;
}
.row span {
  flex: 1;
  min-width: 0;
}
.row b,
.row small {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.row small,
.row strong {
  font-size: 10px;
  color: var(--muted);
}
.pager {
  padding: 6px 0 0;
  background: transparent;
}
.pager :deep(> div:first-child) {
  display: flex;
}
.pager :deep(> div:last-child) {
  display: none;
}
.pager :deep(button),
.pager :deep(span) {
  padding: 3px 5px;
  font-size: 11px;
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
  border: 1px dashed #a78bfa;
}
.canvas :deep(.active .entity-card) {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}
.canvas :deep(.vue-flow__edge-text) {
  font-size: 10px;
}
.canvas :deep(.vue-flow__connection-path) {
  stroke: #0d9488;
  stroke-dasharray: 5 4;
}
.batch,
.hint,
.zoom,
.changes,
.candidate-tools,
.mobile {
  position: absolute;
  z-index: 4;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--surface);
  color: var(--muted);
  font-size: 11px;
}
.batch,
.candidate-tools {
  left: 14px;
  bottom: 46px;
  padding: 6px 9px;
  box-shadow: 0 2px 8px #0f172a12;
}
.batch b {
  color: var(--teal);
}
.batch button,
.candidate-tools button {
  min-width: 24px;
  height: 24px;
  border: 1px solid var(--line);
  border-radius: 6px;
}
.candidate-tools {
  bottom: auto;
  border-color: #ddd6fe;
  color: #7c3aed;
  white-space: nowrap;
}
.hint {
  left: 14px;
  bottom: 14px;
  padding: 7px 11px;
  pointer-events: none;
}
.zoom {
  right: 14px;
  bottom: 14px;
  padding: 5px 9px;
}
.changes {
  right: 14px;
  top: 14px;
  padding: 7px 12px;
  border-color: #fbbf24;
  background: #fffbeb;
  color: #92400e;
}
.inspector p {
  margin: 6px 0;
  color: var(--muted);
}
.inspector strong {
  font-size: 14px;
}
.inspector section,
.inspector .space-y-2 {
  margin: 10px 0;
  padding: 10px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 9px;
}
.inspector button {
  margin: 2px;
}
.member span {
  flex: 1;
}
.member {
  padding: 5px 0;
  border-bottom: 1px solid var(--line);
}
.inspector .placeholder {
  text-align: center;
  padding: 26px 10px;
  line-height: 1.9;
}
</style>
<style scoped src="./accountGroupCanvasControls.css"></style>
