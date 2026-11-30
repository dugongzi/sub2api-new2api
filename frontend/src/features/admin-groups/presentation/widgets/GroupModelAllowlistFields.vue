<script setup lang="ts">
import { useI18n } from "vue-i18n";
import Icon from "@/common/widgets/icons/Icon.vue";
import {
  invertModelAllowlistSelection,
  selectAllModelAllowlistItems,
} from "../groupModelAllowlist";
import type { GroupEditorDialogContext } from "../groupEditorContext";

const props = defineProps<{ context: GroupEditorDialogContext }>();
const { t } = useI18n();
const {
  addCustomModelAllowlistItem,
  modelAllowlistCustomEntry,
  modelAllowlistCustomError,
  modelAllowlistLoading,
  modelAllowlistSelectedCount,
  modelAllowlistState,
  moveModelAllowlistItem,
} = props.context;
</script>

<template>
  <section class="border-t pt-4" data-testid="group-model-allowlist">
    <div class="mb-3 flex items-center justify-between gap-3">
      <div>
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t("admin.groups.modelAllowlist.title") }}
        </label>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
          {{ t("admin.groups.modelAllowlist.hint") }}
        </p>
      </div>
      <button
        type="button"
        role="switch"
        :aria-checked="modelAllowlistState.enabled"
        :aria-label="t('admin.groups.modelAllowlist.title')"
        :class="[
          'relative inline-flex h-6 w-11 flex-shrink-0 items-center rounded-full transition-colors',
          modelAllowlistState.enabled
            ? 'bg-primary-500'
            : 'bg-gray-300 dark:bg-dark-600',
        ]"
        @click="modelAllowlistState.enabled = !modelAllowlistState.enabled"
      >
        <span
          :class="[
            'inline-block h-4 w-4 transform rounded-full bg-white shadow transition-transform',
            modelAllowlistState.enabled ? 'translate-x-6' : 'translate-x-1',
          ]"
        />
      </button>
    </div>

    <div
      v-if="modelAllowlistState.enabled"
      class="overflow-hidden rounded-lg border border-gray-200 bg-gray-50/50 dark:border-dark-600 dark:bg-dark-800/40"
    >
      <div
        v-if="!modelAllowlistLoading && modelAllowlistState.items.length > 0"
        class="flex items-center justify-between gap-2 border-b border-gray-200 bg-gray-50 px-3 py-2 text-xs dark:border-dark-600 dark:bg-dark-800"
      >
        <span class="text-gray-500 dark:text-gray-400">
          {{
            t("admin.groups.modelAllowlist.selectedSummary", {
              selected: modelAllowlistSelectedCount,
              total: modelAllowlistState.items.length,
            })
          }}
        </span>
        <div class="flex items-center gap-1.5">
          <button
            type="button"
            class="rounded px-2 py-1 font-medium text-primary-600 transition-colors hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20"
            @click="selectAllModelAllowlistItems(modelAllowlistState)"
          >
            {{ t("admin.groups.modelAllowlist.selectAll") }}
          </button>
          <button
            type="button"
            class="rounded px-2 py-1 font-medium text-gray-600 transition-colors hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700"
            @click="invertModelAllowlistSelection(modelAllowlistState)"
          >
            {{ t("admin.groups.modelAllowlist.invertSelection") }}
          </button>
        </div>
      </div>

      <div class="max-h-64 space-y-2 overflow-y-auto p-2">
        <p v-if="modelAllowlistLoading" class="text-xs text-gray-500 dark:text-gray-400">
          {{ t("admin.groups.modelAllowlist.loading") }}
        </p>
        <p
          v-else-if="modelAllowlistState.items.length === 0"
          class="text-xs text-gray-500 dark:text-gray-400"
        >
          {{ t("admin.groups.modelAllowlist.empty") }}
        </p>
        <div
          v-for="(item, index) in modelAllowlistState.items"
          :key="item.id"
          class="flex items-center gap-2 rounded border border-gray-200 bg-white px-3 py-2 dark:border-dark-600 dark:bg-dark-800"
        >
          <input
            v-model="item.selected"
            type="checkbox"
            :aria-label="item.id"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          />
          <span class="min-w-0 flex-1 break-all text-sm text-gray-700 dark:text-gray-300">
            {{ item.id }}
            <span
              v-if="item.id.includes('*')"
              class="ml-1 rounded bg-primary-50 px-1.5 py-0.5 text-[10px] font-medium text-primary-600 dark:bg-primary-900/30 dark:text-primary-400"
            >
              {{ t("admin.groups.modelAllowlist.wildcardTag") }}
            </span>
          </span>
          <button
            type="button"
            :disabled="index === 0"
            :aria-label="`up:${item.id}`"
            class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-700 disabled:opacity-40 dark:hover:bg-dark-600 dark:hover:text-gray-200"
            @click="moveModelAllowlistItem(index, index - 1)"
          >
            <Icon name="arrowUp" size="sm" />
          </button>
          <button
            type="button"
            :disabled="index === modelAllowlistState.items.length - 1"
            :aria-label="`down:${item.id}`"
            class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-700 disabled:opacity-40 dark:hover:bg-dark-600 dark:hover:text-gray-200"
            @click="moveModelAllowlistItem(index, index + 1)"
          >
            <Icon name="arrowDown" size="sm" />
          </button>
        </div>
      </div>

      <div class="border-t border-gray-200 p-3 dark:border-dark-600">
        <div class="flex items-center gap-2">
          <input
            v-model="modelAllowlistCustomEntry"
            type="text"
            :placeholder="t('admin.groups.modelAllowlist.customPlaceholder')"
            :aria-label="t('admin.groups.modelAllowlist.customPlaceholder')"
            class="min-w-0 flex-1 rounded border border-gray-300 bg-white px-2 py-1.5 text-sm text-gray-700 focus:border-primary-500 focus:outline-none dark:border-dark-500 dark:bg-dark-700 dark:text-gray-200"
            @keydown.enter.prevent="addCustomModelAllowlistItem"
          />
          <button
            type="button"
            class="rounded bg-primary-600 px-3 py-1.5 text-sm font-medium text-white transition-colors hover:bg-primary-700"
            @click="addCustomModelAllowlistItem"
          >
            {{ t("admin.groups.modelAllowlist.addCustom") }}
          </button>
        </div>
        <p
          v-if="modelAllowlistCustomError"
          role="alert"
          class="mt-1 text-xs text-red-500"
        >
          {{
            t(
              modelAllowlistCustomError === "empty"
                ? "admin.groups.modelAllowlist.errors.empty"
                : "admin.groups.modelAllowlist.errors.duplicate",
            )
          }}
        </p>
      </div>
    </div>
  </section>
</template>