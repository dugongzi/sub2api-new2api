<script setup lang="ts">
import HelpTooltip from '@/common/widgets/feedback/HelpTooltip.vue'
import { useI18n } from "vue-i18n";
import Icon from "@/common/widgets/icons/Icon.vue";
import type { GroupEditorDialogContext } from "../groupEditorContext";

const { context } = defineProps<{ context: GroupEditorDialogContext }>();
const { t } = useI18n();
const { form, toggleScope } = context;
</script>

<template>
    <!-- 支持的模型系列（仅 antigravity 平台） -->
    <div v-if="form.platform === 'antigravity'" class="border-t pt-4">
      <div class="mb-1.5 flex items-center gap-1">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t("admin.groups.supportedScopes.title") }}
        </label>
        <!-- Help Tooltip -->
        <HelpTooltip :content="t('admin.groups.supportedScopes.tooltip')" width-class="w-72">
          <template #trigger>
            <Icon
              name="questionCircle"
              size="sm"
              :stroke-width="2"
              class="cursor-help text-gray-400 transition-colors hover:text-primary-500 dark:text-gray-500 dark:hover:text-primary-400"
            />
          </template>
        </HelpTooltip>
      </div>
      <div class="space-y-2">
        <label class="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            :checked="form.supported_model_scopes.includes('claude')"
            @change="toggleScope('claude')"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-700"
          />
          <span class="text-sm text-gray-700 dark:text-gray-300">{{
            t("admin.groups.supportedScopes.claude")
          }}</span>
        </label>
        <label class="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            :checked="
              form.supported_model_scopes.includes('gemini_text')
            "
            @change="toggleScope('gemini_text')"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-700"
          />
          <span class="text-sm text-gray-700 dark:text-gray-300">{{
            t("admin.groups.supportedScopes.geminiText")
          }}</span>
        </label>
        <label class="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            :checked="
              form.supported_model_scopes.includes('gemini_image')
            "
            @change="toggleScope('gemini_image')"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-700"
          />
          <span class="text-sm text-gray-700 dark:text-gray-300">{{
            t("admin.groups.supportedScopes.geminiImage")
          }}</span>
        </label>
      </div>
      <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
        {{ t("admin.groups.supportedScopes.hint") }}
      </p>
    </div>

    <!-- MCP XML 协议注入（仅 antigravity 平台） -->
    <div v-if="form.platform === 'antigravity'" class="border-t pt-4">
      <div class="mb-1.5 flex items-center gap-1">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t("admin.groups.mcpXml.title") }}
        </label>
        <HelpTooltip :content="t('admin.groups.mcpXml.tooltip')" width-class="w-72">
          <template #trigger>
            <Icon
              name="questionCircle"
              size="sm"
              :stroke-width="2"
              class="cursor-help text-gray-400 transition-colors hover:text-primary-500 dark:text-gray-500 dark:hover:text-primary-400"
            />
          </template>
        </HelpTooltip>
      </div>
      <div class="flex items-center gap-3">
        <button
          type="button"
          @click="form.mcp_xml_inject = !form.mcp_xml_inject"
          :class="[
            'relative inline-flex h-6 w-11 items-center rounded-full transition-colors',
            form.mcp_xml_inject
              ? 'bg-primary-500'
              : 'bg-gray-300 dark:bg-dark-600',
          ]"
        >
          <span
            :class="[
              'inline-block h-4 w-4 transform rounded-full bg-white shadow transition-transform',
              form.mcp_xml_inject ? 'translate-x-6' : 'translate-x-1',
            ]"
          />
        </button>
        <span class="text-sm text-gray-500 dark:text-gray-400">
          {{
            form.mcp_xml_inject
              ? t("admin.groups.mcpXml.enabled")
              : t("admin.groups.mcpXml.disabled")
          }}
        </span>
      </div>
    </div>

</template>
