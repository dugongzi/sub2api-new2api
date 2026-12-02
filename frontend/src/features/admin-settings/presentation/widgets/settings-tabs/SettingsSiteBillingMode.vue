<template>
  <section class="space-y-2 border-t border-gray-100 pt-4 dark:border-dark-700">
    <h3 class="font-medium text-gray-900 dark:text-white">{{ t('title') }}</h3>
    <p id="billing-mode-description" class="text-sm text-gray-500 dark:text-gray-400">{{ t('description') }}</p>
    <fieldset class="space-y-2" aria-describedby="billing-mode-description billing-mode-hint">
      <legend class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('label') }}</legend>
      <div class="flex flex-wrap gap-x-5 gap-y-2">
        <label v-for="mode in SITE_BILLING_MODES" :key="mode" class="inline-flex items-center gap-2 text-sm">
          <input
            v-model="billingMode"
            type="radio"
            name="site-billing-mode"
            :value="mode"
            :data-testid="mode === 'recharge_and_subscription' ? 'subscription_enabled' : undefined"
            @click="bothDisabled && (billingMode = mode)"
          />
          {{ t(`options.${SITE_BILLING_MODE_I18N_KEYS[mode]}`) }}
        </label>
      </div>
      <p id="billing-mode-hint" aria-live="polite" class="text-sm text-gray-500 dark:text-gray-400">
        {{ bothDisabled ? t('bothDisabled') : t(`hints.${SITE_BILLING_MODE_I18N_KEYS[billingMode]}`) }}
      </p>
    </fieldset>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { siteBillingModeMessages } from '@/core/i18n/locales/siteBillingMode'
import {
  SITE_BILLING_MODES,
  SITE_BILLING_MODE_I18N_KEYS,
  billingModeToSettings,
  resolveSiteBillingMode,
  type SiteBillingMode,
} from '@/core/utils/siteBillingMode'
import { useSettingsPageContext } from '@/features/admin-settings/presentation/composables/settingsPageContext'

const { form } = useSettingsPageContext()
const { t } = useI18n({ useScope: 'local', messages: siteBillingModeMessages })
const billingMode = computed<SiteBillingMode>({
  get: () => resolveSiteBillingMode(form),
  set: mode => Object.assign(form, billingModeToSettings(mode)),
})
// Both off resolves to recharge-only. Clicking that already-checked radio must also apply it.
const bothDisabled = computed(() => form.subscription_enabled === false && form.payment_balance_disabled === true)
</script>
