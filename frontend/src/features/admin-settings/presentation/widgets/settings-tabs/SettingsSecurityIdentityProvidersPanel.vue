<template>
<div class="space-y-6">
  <!-- LinuxDo Connect OAuth 登录 -->
  <SettingsIdentityLinuxDoCard data-settings-section="security-identity-linuxdo" />

  <!-- GitHub / Google 邮箱快捷登录 -->
  <SettingsIdentityEmailOAuthCard data-settings-section="security-identity-email-oauth" />

  <!-- WeChat Connect OAuth 登录 -->
  <SettingsIdentityWeChatCard data-settings-section="security-identity-wechat" />

  <!-- DingTalk Connect OAuth 登录 -->
  <SettingsIdentityDingTalkCard data-settings-section="security-identity-dingtalk" />

  <!-- Generic OIDC OAuth 登录 -->
  <SettingsIdentityOIDCCard data-settings-section="security-identity-oidc" />
</div>
</template>

<script setup lang="ts">
import SettingsIdentityLinuxDoCard from './identity-providers/SettingsIdentityLinuxDoCard.vue'
import SettingsIdentityEmailOAuthCard from './identity-providers/SettingsIdentityEmailOAuthCard.vue'
import SettingsIdentityWeChatCard from './identity-providers/SettingsIdentityWeChatCard.vue'
import SettingsIdentityDingTalkCard from './identity-providers/SettingsIdentityDingTalkCard.vue'
import SettingsIdentityOIDCCard from './identity-providers/SettingsIdentityOIDCCard.vue'
</script>
