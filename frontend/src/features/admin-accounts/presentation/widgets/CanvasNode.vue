<script setup lang="ts">
import { Handle, Position } from '@vue-flow/core';
import { useI18n } from 'vue-i18n';
import Icon from '@/common/widgets/icons/Icon.vue';
import PlatformIcon from '@/common/widgets/icons/PlatformIcon.vue';
import type { GroupPlatform } from '@/types';
import type { Target } from '../../data/datasources/accountGroupCanvas'
import { isConfirmedUngrouped } from '../accountGroupDraft';

defineProps<{
  node: Target;
  outside?: boolean;
  count?: number;
  spread?: string;
  linking?: boolean;
}>();
defineEmits<{ edit: [] }>();
const { t, locale } = useI18n();
const knownStatuses = new Set(['active', 'inactive', 'error', 'rate_limited', 'temp_unschedulable', 'overloaded']);
function statusLabel(status: string) {
  return knownStatuses.has(status) ? t(`admin.accounts.canvasInfo.status.${status}`) : status;
}
function formatPercent(value: number) {
  return new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 2 }).format(value);
}
function spreadRange(node: Target, batchSpread?: string) {
  if (node.min_spread == null && node.max_spread == null) return batchSpread;
  return `${node.min_spread == null ? '—' : `${node.min_spread}×`} … ${node.max_spread == null ? '—' : `${node.max_spread}×`}`;
}
</script>
<template>
  <article
    :class="[
      'entity-card',
      node.kind,
      { isolated: node.kind === 'account' && isConfirmedUngrouped(node.ungrouped), 'outside-batch': outside },
    ]"
  >
    <small v-if="outside" class="candidate">
      {{ t('admin.accounts.canvas.candidate') }}
    </small>
    <div class="card-head">
      <i />
      <PlatformIcon :platform="node.platform as GroupPlatform" />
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
      <small>{{ node.platform }}</small>
    </div>
    <small v-if="linking" class="link-start">{{ t('admin.accounts.canvasView.linkStart') }}</small>
    <div v-if="node.status != null || node.schedulable != null" class="runtime" :class="{ unavailable: node.schedulable === false || ['inactive', 'error'].includes(node.status ?? ''), warning: node.status != null && node.status !== 'active' && !['inactive', 'error'].includes(node.status) }">
      <span v-if="node.status != null">{{ statusLabel(node.status) }}</span>
      <span v-if="node.schedulable != null">{{ t(node.schedulable ? 'admin.accounts.canvasInfo.schedulable' : 'admin.accounts.canvasInfo.unschedulable') }}</span>
    </div>
    <div v-if="node.kind === 'group' && (node.profit_enabled != null || node.profit_control_enabled != null || node.profit_threshold != null || node.profit_min_margin != null || node.min_margin != null)" class="profit-state" :class="{ warning: node.min_margin != null && node.min_margin < 0 }">
        {{ t('admin.accounts.canvas.profit') }}:
        <template v-if="node.profit_enabled != null || node.profit_control_enabled != null">{{ t((node.profit_enabled ?? node.profit_control_enabled) ? 'common.enabled' : 'common.disabled') }}</template>
        <template v-if="node.profit_threshold != null || node.profit_min_margin != null"> · {{ t('admin.accounts.canvasInfo.profitThreshold') }} {{ formatPercent((node.profit_threshold ?? node.profit_min_margin)!) }}</template>
        <template v-if="node.min_margin != null"> · {{ t('admin.accounts.canvas.margin') }} {{ formatPercent(node.min_margin) }}</template>
      </div>
    <div class="card-body">
      <div class="metadata">
        <span>
          {{
            t(
              `admin.accounts.canvas.${node.kind === 'account' ? 'cost' : 'price'}`,
            )
          }}
          <b>
            {{
              node.rate_multiplier == null ? '—' : `${node.rate_multiplier}×`
            }}
          </b>
        </span>
        <small v-if="node.kind === 'account' && isConfirmedUngrouped(node.ungrouped)">
          {{ t('admin.accounts.canvas.isolated') }}
        </small>
        <span v-else-if="count != null">
          {{ t('admin.accounts.canvasView.batchLinks') }}
          <b>{{ count }}</b>
        </span>
      </div>
      <small v-if="outside && node.connected" class="connected">{{ t('admin.accounts.canvas.linked') }}</small>
      <div v-if="node.kind === 'group' && spreadRange(node, spread)" class="metadata">
        <span>{{ t(node.min_spread != null || node.max_spread != null ? 'admin.accounts.canvasInfo.groupSpread' : 'admin.accounts.canvasInfo.batchSpread') }}</span>
        <b>{{ spreadRange(node, spread) }}</b>
      </div>
      <p
        v-if="node.notes || node.description"
        :title="node.notes || node.description"
      >
        {{ node.notes || node.description }}
      </p>
    </div>
    <Handle
      :type="node.kind === 'account' ? 'source' : 'target'"
      :position="node.kind === 'account' ? Position.Right : Position.Left"
    />
  </article>
</template>
<style scoped>
.entity-card {
  --accent: #0d9488;
  width: 212px;
  position: relative;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 11px;
  box-shadow: 0 2px 8px #0f172a12;
  color: var(--ink);
}
.group {
  --accent: #7c3aed;
}
.runtime { display: flex; flex-wrap: wrap; gap: 6px; padding: 3px 10px; font-size: 11px; color: var(--teal); background: var(--soft); }
.warning { color: #b45309; background: #fffbeb; padding: 3px 8px; border-top: 1px solid #fde68a; font-size: 10px; }
.unavailable { color: #b91c1c; background: #fef2f2; padding: 3px 8px; border-top: 1px solid #fecaca; font-size: 10px; }
.profit-state { padding: 5px 10px; color: var(--muted); background: var(--subtle); border-bottom: 1px solid var(--line); font-size: 10px; line-height: 1.5; }
.profit-state.warning { color: #b91c1c; background: #fef2f2; border-color: #fecaca; }
.card-head,
.metadata {
  display: flex;
  align-items: center;
  gap: 8px;
}
.card-head {
  padding: 9px 10px;
  border-bottom: 1px solid var(--line);
  cursor: grab;
}
.card-head i {
  height: 8px;
  width: 8px;
  border-radius: 3px;
  background: var(--accent);
  flex: none;
}
.card-head strong,
.card-body p {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-head strong {
  flex: 1;
  font-size: 12.5px;
}
.card-head small,
.metadata small {
  border-radius: 10px;
  padding: 1px 6px;
  background: var(--subtle);
  font-size: 10px;
}
.card-body {
  padding: 8px 10px;
  font-size: 11px;
  color: var(--muted);
  line-height: 1.7;
}
.metadata {
  justify-content: space-between;
  gap: 4px;
}
.metadata b {
  color: var(--ink);
}
.card-body p {
  margin-top: 4px;
}
.candidate {
  position: absolute;
  right: 0;
  top: -12px;
  padding: 1px 6px;
  border-radius: 7px;
  background: #7c3aed;
  color: white;
  font-size: 9px;
}
.outside-batch { border-style: dashed; }
.edit { display: grid; place-items: center; min-width: 24px; min-height: 24px; border-radius: 4px; }
.edit:hover, .edit:focus-visible { color: var(--accent); background: var(--subtle); }
.connected { color: var(--ink); }
.link-start { display: block; padding: 2px 10px; color: var(--accent); font-weight: 700; }
.isolated {
  border-color: #fb923c;
}
.isolated .metadata small {
  color: #b45309;
}
.entity-card :deep(.vue-flow__handle) {
  width: 12px;
  height: 12px;
  border: 2px solid var(--surface);
  background: var(--accent);
}
</style>
