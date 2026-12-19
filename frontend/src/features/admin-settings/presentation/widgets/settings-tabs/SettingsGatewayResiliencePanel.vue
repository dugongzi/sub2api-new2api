<template>
  <div class="space-y-6">
    <!-- Codex OAuth A/B Simulation Settings -->
    <SettingsCodexSimulationCard data-settings-section="gateway-codex-simulation" />

    <!-- Global Temporary Unschedulable Settings -->
    <SettingsGlobalTempUnschedulableCard data-settings-section="gateway-temp-unschedulable" />

    <!-- Overload Cooldown (529) Settings -->
    <SettingsOverloadCooldownCard data-settings-section="gateway-overload-529" />

    <!-- Rate Limit Cooldown (429) Settings -->
    <SettingsRateLimit429CooldownCard data-settings-section="gateway-ratelimit-429" />
    <SettingsOpenAIImagesCooldownCard />

    <!-- OAuth 401 Cleanup Settings -->
    <SettingsOAuth401CleanupCard data-settings-section="gateway-oauth-401" />

    <!-- Stream Timeout Settings -->
    <SettingsStreamTimeoutCard data-settings-section="gateway-stream-timeout" />

    <!-- Request Rectifier Settings -->
    <SettingsRequestRectifierCard data-settings-section="gateway-rectifier" />

    <!-- Beta Policy Settings -->
    <SettingsBetaPolicyCard data-settings-section="gateway-beta-policy" />

    <!-- OpenAI Fast/Flex Policy Settings -->
    <SettingsOpenAIFastPolicyCard data-settings-section="gateway-openai-fast-policy" />
  </div>
</template>

<script setup lang="ts">
import SettingsCodexSimulationCard from './gateway-resilience/SettingsCodexSimulationCard.vue'
import SettingsGlobalTempUnschedulableCard from './gateway-resilience/SettingsGlobalTempUnschedulableCard.vue'
import SettingsOverloadCooldownCard from './gateway-resilience/SettingsOverloadCooldownCard.vue'
import SettingsRateLimit429CooldownCard from './gateway-resilience/SettingsRateLimit429CooldownCard.vue'
import SettingsOpenAIImagesCooldownCard from './gateway-resilience/SettingsOpenAIImagesCooldownCard.vue'
import SettingsOAuth401CleanupCard from './gateway-resilience/SettingsOAuth401CleanupCard.vue'
import SettingsStreamTimeoutCard from './gateway-resilience/SettingsStreamTimeoutCard.vue'
import SettingsRequestRectifierCard from './gateway-resilience/SettingsRequestRectifierCard.vue'
import SettingsBetaPolicyCard from './gateway-resilience/SettingsBetaPolicyCard.vue'
import SettingsOpenAIFastPolicyCard from './gateway-resilience/SettingsOpenAIFastPolicyCard.vue'
</script>
