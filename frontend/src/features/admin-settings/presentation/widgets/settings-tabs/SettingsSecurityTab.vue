<template>
  <div class="space-y-6">
    <SettingsSecurityApiKeysPanel v-if="authStore.isAdmin" />
    <SettingsAdminAccessKeysPanel v-if="authStore.isAdmin && activeTab === 'security'" :step-up="settingsStepUp" />
    <SettingsSecurityAccessPanel />
    <SettingsSecurityIdentityProvidersPanel />
    <SettingsOAuth2ProviderPanel data-settings-section="security-oauth2-provider" v-if="authStore.isAdmin" />
  </div>
</template>

<script setup lang="ts">
import SettingsSecurityApiKeysPanel from './SettingsSecurityApiKeysPanel.vue'
import SettingsAdminAccessKeysPanel from './SettingsAdminAccessKeysPanel.vue'
import SettingsSecurityAccessPanel from './SettingsSecurityAccessPanel.vue'
import SettingsSecurityIdentityProvidersPanel from './SettingsSecurityIdentityProvidersPanel.vue'
import SettingsOAuth2ProviderPanel from './SettingsOAuth2ProviderPanel.vue'
import { useAuthStore } from '@/features/auth'
import { useSettingsPageContext } from '@/features/admin-settings/presentation/composables/settingsPageContext'

const authStore = useAuthStore()
const { activeTab, settingsStepUp } = useSettingsPageContext()
</script>
