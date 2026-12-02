<template>
  <div class="card" data-testid="opencode-go-usage-global-settings">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
        {{ t("admin.settings.opencodeGoUsage.title") }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t("admin.settings.opencodeGoUsage.description") }}
      </p>
    </div>
    <div class="space-y-5 p-6">
      <div v-if="opencodeGoUsageLoading" class="flex items-center gap-2 text-gray-500">
        <div class="h-4 w-4 animate-spin rounded-full border-b-2 border-primary-600"></div>
        {{ t("common.loading") }}
      </div>
      <template v-else>
        <div class="flex items-center justify-between gap-4">
          <div>
            <label class="font-medium text-gray-900 dark:text-white">
              {{ t("admin.settings.opencodeGoUsage.enabled") }}
            </label>
            <p class="text-sm text-gray-500 dark:text-gray-400">
              {{ t("admin.settings.opencodeGoUsage.enabledHint") }}
            </p>
          </div>
          <Toggle
            v-model="opencodeGoUsageForm.enabled"
            :aria-label="t('admin.settings.opencodeGoUsage.enabled')"
            data-testid="opencode-go-usage-global-enabled"
          />
        </div>
        <div v-if="opencodeGoUsageForm.enabled" class="space-y-4 border-t border-gray-100 pt-4 dark:border-dark-700">
          <div>
            <label class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300" for="opencode-go-usage-debounce">
              {{ t("admin.settings.opencodeGoUsage.debounceMinutes") }}
            </label>
            <input
              id="opencode-go-usage-debounce"
              v-model.number="opencodeGoUsageForm.debounce_minutes"
              type="number"
              min="1"
              max="60"
              class="input w-32"
              data-testid="opencode-go-usage-global-debounce"
              @keydown.enter.prevent="saveOpenCodeGoUsageSettings"
            />
            <p class="mt-1.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t("admin.settings.opencodeGoUsage.debounceHint") }}
            </p>
          </div>
          <div>
            <label class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300" for="opencode-go-usage-interval">
              {{ t("admin.settings.opencodeGoUsage.intervalMinutes") }}
            </label>
            <input
              id="opencode-go-usage-interval"
              v-model.number="opencodeGoUsageForm.interval_minutes"
              type="number"
              min="5"
              max="1440"
              class="input w-32"
              data-testid="opencode-go-usage-global-interval"
              @keydown.enter.prevent="saveOpenCodeGoUsageSettings"
            />
            <p class="mt-1.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t("admin.settings.opencodeGoUsage.intervalHint") }}
            </p>
          </div>
        </div>
        <div class="flex justify-end border-t border-gray-100 pt-4 dark:border-dark-700">
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="opencodeGoUsageSaving"
            data-testid="opencode-go-usage-global-save"
            @click="saveOpenCodeGoUsageSettings"
          >
            {{ opencodeGoUsageSaving ? t("common.saving") : t("common.save") }}
          </button>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/common/widgets/forms/Toggle.vue'
import { getOpenCodeGoUsageSettings, updateOpenCodeGoUsageSettings } from '@/features/admin-accounts/data/datasources/openCodeGoUsageDatasource'
import { useAppStore } from '@/core/stores/appStore'
import { extractApiErrorMessage } from '@/core/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()
const opencodeGoUsageLoading = ref(true)
const opencodeGoUsageSaving = ref(false)
const opencodeGoUsageForm = reactive({ enabled: false, interval_minutes: 15, debounce_minutes: 1 })

async function loadOpenCodeGoUsageSettings() {
  opencodeGoUsageLoading.value = true;
  try {
    Object.assign(
      opencodeGoUsageForm,
      await getOpenCodeGoUsageSettings(),
    );
  } catch {
    // Keep the fail-safe disabled defaults when this optional setting cannot be loaded.
  } finally {
    opencodeGoUsageLoading.value = false;
  }
}

async function saveOpenCodeGoUsageSettings() {
  if (opencodeGoUsageSaving.value) return;
  opencodeGoUsageSaving.value = true;
  try {
    const updated = await updateOpenCodeGoUsageSettings({
      ...opencodeGoUsageForm,
    });
    Object.assign(opencodeGoUsageForm, updated);
    appStore.showSuccess(t("admin.settings.opencodeGoUsage.saved"));
  } catch (error: unknown) {
    appStore.showError(
      extractApiErrorMessage(error, t("admin.settings.opencodeGoUsage.saveFailed")),
    );
  } finally {
    opencodeGoUsageSaving.value = false;
  }
}

onMounted(loadOpenCodeGoUsageSettings)
</script>
