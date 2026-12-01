<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { GroupEditorDialogContext } from "../groupEditorContext";

const { context } = defineProps<{
  context: Pick<GroupEditorDialogContext, "form">;
}>();
const { t } = useI18n();
const { form } = context;
</script>

<template>
  <section
    v-if="form.platform === 'grok'"
    class="border-t border-gray-200 pt-4 dark:border-dark-400"
    data-testid="grok-explicit-pricing"
  >
    <h4 class="mb-1 text-sm font-medium text-gray-700 dark:text-gray-300">
      {{ t("admin.groups.explicitPricing.title") }}
    </h4>
    <p class="mb-3 text-xs text-gray-500 dark:text-gray-400">
      {{ t("admin.groups.explicitPricing.description") }}
    </p>
    <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
      <label class="block">
        <span class="input-label">{{
          t("admin.groups.explicitPricing.searchPricePer1k")
        }}</span>
        <input
          v-model.number="form.search_price_per_1k"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.pricePlaceholder')"
          data-testid="group-search-price-per-1k"
        />
      </label>
      <label class="block">
        <span class="input-label">{{
          t("admin.groups.voicePricing.audioRealtimePerMin")
        }}</span>
        <input
          v-model.number="form.audio_realtime_price_per_min"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.voicePricing.pricePlaceholder')"
          data-testid="group-audio-realtime-price"
        />
      </label>
      <label class="block">
        <span class="input-label">{{
          t("admin.groups.voicePricing.audioTtsPerMillionChars")
        }}</span>
        <input
          v-model.number="form.audio_tts_price_per_million_chars"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.voicePricing.pricePlaceholder')"
          data-testid="group-audio-tts-price"
        />
      </label>
      <label class="block">
        <span class="input-label">{{
          t("admin.groups.voicePricing.audioSttPerHour")
        }}</span>
        <input
          v-model.number="form.audio_stt_price_per_hour"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.voicePricing.pricePlaceholder')"
          data-testid="group-audio-stt-price"
        />
      </label>
    </div>
  </section>
</template>
