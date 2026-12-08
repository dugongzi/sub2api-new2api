<script setup lang="ts">
import { computed } from 'vue';
import { Handle, Position } from '@vue-flow/core';
import { useI18n } from 'vue-i18n';
import Icon from '@/common/widgets/icons/Icon.vue';
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue';
import { platformIconClass } from '@/core/utils/platformColors';
import type { GroupPlatform } from '@/types';
import type { Target } from '../../data/datasources/accountGroupCanvas'
import { formatCanvasMultiplier, isConfirmedUngrouped, marginRangeClass } from '../accountGroupDraft';

const props = defineProps<{
  node: Target;
  outside?: boolean;
  count?: number;
  delta?: number;
  spread?: { min: number; max: number };
  linking?: boolean;
}>();
defineEmits<{ edit: [] }>();
const { t } = useI18n();

const account = computed(() => props.node.kind === 'account');
const ungrouped = computed(() => account.value && isConfirmedUngrouped(props.node.ungrouped));
const signed = (value: number) => `${value >= 0 ? '+' : ''}${formatCanvasMultiplier(value)}x`;

const state = computed(() => {
  const status = props.node.status;
  if (status == null && props.node.schedulable == null) return undefined;
  if (props.node.schedulable === false) return { label: t('admin.accounts.canvasInfo.unschedulable'), cls: 'danger' };
  if (status === 'error') return { label: t('admin.accounts.canvasInfo.status.error'), cls: 'danger' };
  if (status === 'inactive') return { label: t('admin.accounts.canvasInfo.status.inactive'), cls: 'off' };
  if (status != null && ['rate_limited', 'overloaded', 'temp_unschedulable'].includes(status))
    return { label: t(`admin.accounts.canvasInfo.status.${status}`), cls: 'warn' };
  if (status && status !== 'active') return { label: status, cls: 'warn' };
  if (props.node.expired) return { label: t('admin.accounts.canvasInfo.status.expired'), cls: 'danger' };
  if (status === 'active') return { label: t('admin.accounts.canvasInfo.status.active'), cls: 'ok' };
  return undefined;
});

const relationCount = computed(() => Math.max(0, (props.node.relation_count ?? props.count ?? 0) + (props.delta ?? 0)));
const range = computed(() => {
  const server = props.node.min_spread != null && props.node.max_spread != null ? { min: props.node.min_spread, max: props.node.max_spread } : undefined;
  // Unsaved membership drafts change the range, so the locally drawn relations win while a draft is pending.
  const value = props.delta && props.spread ? props.spread : server ?? props.spread;
  if (value) return { text: `${signed(value.min)} ~ ${signed(value.max)}`, cls: marginRangeClass(value.min, value.max) };
  // Members exist but cost is not visible to this reader: say so instead of claiming there are no links.
  if (relationCount.value > 0) return { text: t('admin.accounts.canvasPanel.metricHidden'), cls: '' };
  return { text: t('admin.accounts.canvasInfo.noRelationsShort'), cls: '' };
});
const note = computed(() => props.node.notes || props.node.description || '');
</script>
<template>
  <article
    :class="[
      'entity-card',
      node.kind,
      { isolated: ungrouped, 'outside-batch': outside },
    ]"
    :data-state="state?.cls"
  >
    <small v-if="outside" class="candidate">
      {{ t('admin.accounts.canvas.candidate') }}
    </small>
    <div class="card-head">
      <span class="kind-label">{{ node.kind === 'account' ? t('admin.accounts.canvas.account') : t('admin.accounts.canvas.group') }}</span>
      <PlatformIcon :platform="node.platform as GroupPlatform" :class="platformIconClass(node.platform)" />
      <strong :title="node.name">{{ node.name }}</strong>
      <button
        v-if="node.kind === 'group'"
        type="button"
        class="nodrag edit"
        :aria-label="`${t('common.edit')} ${node.name}`"
        :title="t('common.edit')"
        @pointerdown.stop
        @dblclick.stop
        @click.stop="$emit('edit')"
      >
        <Icon name="edit" size="xs" />
      </button>
      <span class="chip">{{ node.platform }}</span>
    </div>
    <div class="card-body">
      <div class="meta">
        <span>
          {{ t(`admin.accounts.canvasPanel.${account ? 'cost' : 'price'}`) }}
          <b>{{ node.rate_multiplier == null ? '—' : `${formatCanvasMultiplier(node.rate_multiplier)}x` }}</b>
        </span>
        <span v-if="!account">
          {{ t('admin.accounts.canvasInfo.relationCount') }} <b>{{ relationCount }}</b>
        </span>
        <span v-else class="st-badges">
          <span v-if="state" class="st-badge" :class="state.cls" :title="state.label">{{ state.label }}</span>
          <span v-if="ungrouped" class="st-badge ungrouped" :title="t('admin.accounts.canvas.isolated')">
            {{ t('admin.accounts.canvas.isolated') }}
          </span>
        </span>
      </div>
      <div v-if="!account" class="margin-range" :class="range.cls || 'none'">
        <span>{{ t('admin.accounts.canvasInfo.marginRangeLabel') }}</span>
        <b>{{ range.text }}</b>
      </div>
      <div class="node-note" :title="note || undefined">{{ note || '\u00a0' }}</div>
    </div>
    <Handle
      :type="account ? 'source' : 'target'"
      :position="account ? Position.Right : Position.Left"
    />
  </article>
</template>
<style scoped>
.entity-card {
  --accent: var(--c-account);
  width: 212px;
  position: relative;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 11px;
  box-shadow: 0 2px 8px color-mix(in srgb, var(--shadow) 7%, transparent);
  color: var(--ink);
}
.entity-card:hover { box-shadow: 0 6px 18px color-mix(in srgb, var(--shadow) 12%, transparent); }
.group {
  --accent: var(--c-group);
}
.card-head,
.meta {
  display: flex;
  align-items: center;
  gap: 8px;
}
.card-head {
  padding: 9px 10px;
  border-bottom: 1px solid color-mix(in srgb, var(--line) 50%, var(--surface));
  cursor: grab;
}
.kind-label { flex: none; font-weight: 700; color: var(--accent); font-size: .85em; }
.card-head strong,
.node-note {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-head strong {
  flex: 1;
  font-size: 12.5px;
}
.chip {
  flex: none;
  border-radius: 10px;
  padding: 1px 6px;
  background: var(--subtle);
  color: var(--muted);
  font-size: 10px;
}
.card-body {
  padding: 8px 10px;
  font-size: 11px;
  color: var(--muted);
  line-height: 1.7;
}
.meta {
  justify-content: space-between;
  gap: 6px;
}
/* Prototype: badges squeeze the cost text into an ellipsis; wrapping would grow the node and misplace edges. */
.meta > span:first-child { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.meta b {
  color: var(--ink);
}
.st-badges {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
}
.st-badge {
  padding: 1px 6px;
  border-radius: 999px;
  font-size: 10px;
  font-weight: 700;
  white-space: nowrap;
  line-height: 1.6;
}
.st-badge.ok { background: var(--ok-bg); color: var(--ok); }
.st-badge.warn { background: var(--warn-bg); color: var(--warn); }
.st-badge.danger { background: var(--danger-bg); color: var(--danger); }
.st-badge.off { background: var(--off-bg); color: var(--off); }
.st-badge.ungrouped { background: var(--orange-bg); color: var(--orange); border: 1px dashed var(--orange-line); }
.margin-range {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  margin-top: 5px;
  padding: 3px 7px;
  border-radius: 6px;
  font-size: 10.5px;
  background: var(--subtle);
}
.margin-range b { font-variant-numeric: tabular-nums; font-weight: 700; }
.margin-range.good { background: var(--ok-bg); color: var(--ok); }
.margin-range.good b { color: var(--ok); }
.margin-range.bad { background: var(--danger-bg); color: var(--danger); }
.margin-range.bad b { color: var(--danger); }
.margin-range.mixed { background: var(--warn-bg); color: var(--warn); }
.margin-range.mixed b { color: var(--warn); }
.margin-range.none { color: var(--faint); }
.node-note { margin-top: 4px; font-size: 11px; line-height: 1.7; }
.candidate {
  position: absolute;
  right: -1px;
  top: -11px;
  padding: 1px 6px;
  border-radius: 7px;
  background: var(--c-group-solid);
  color: var(--on-accent);
  font-size: 9px;
  line-height: 14px;
}
.outside-batch { border-style: dashed; border-color: var(--violet-mid); background: var(--violet-bg-2); opacity: .94; }
.edit { display: grid; place-items: center; min-width: 24px; min-height: 24px; border-radius: 4px; }
.edit:hover, .edit:focus-visible { color: var(--accent); background: color-mix(in srgb, var(--accent) 10%, var(--surface)); }
.isolated { border-color: var(--orange-line); background: var(--orange-bg-2); }
.isolated .card-head { background: var(--orange-bg); }
.entity-card :deep(.vue-flow__handle) {
  width: 14px;
  height: 14px;
  border: 2px solid var(--surface);
  background: var(--accent);
  box-shadow: 0 0 0 1px var(--accent);
  cursor: crosshair;
  transition: scale .12s;
}
.entity-card :deep(.vue-flow__handle:hover) { scale: 1.22; }
.group :deep(.vue-flow__handle) { cursor: default; }
/* Compact level of detail (canvas zoom below 60%): icon and name only, scaled by --lod-k to stay readable; status survives as a coloured edge. */
.lod-compact .entity-card { border-width: calc(1px * var(--lod-k)); }
.lod-compact .card-body,
.lod-compact .chip,
.lod-compact .edit { display: none; }
.lod-compact .card-head { gap: .3em; padding: .35em .5em; border-bottom: 0; font-size: calc(12.5px * var(--lod-k)); }
.lod-compact .card-head strong { display: -webkit-box; font-size: 1em; line-height: 1.2; white-space: normal; word-break: break-all; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
.lod-compact .card-head :deep(svg) { width: 1em; height: 1em; flex: none; }
.lod-compact .candidate { top: calc(-12px * var(--lod-k)); font-size: calc(9px * var(--lod-k)); }
.lod-compact .entity-card[data-state='danger'] { border-left: calc(5px * var(--lod-k)) solid var(--danger); }
.lod-compact .entity-card[data-state='warn'] { border-left: calc(5px * var(--lod-k)) solid var(--warn-mid); }
.lod-compact .entity-card[data-state='off'] { border-left: calc(5px * var(--lod-k)) solid var(--off-mid); }
.lod-compact .isolated { border-left: calc(5px * var(--lod-k)) dashed var(--orange-line); }
</style>
