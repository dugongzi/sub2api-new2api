<template>
  <button v-if="isUpstreamBillingProbeEligible(account.platform, account.type) || (account.platform === 'antigravity' && account.type === 'upstream')"
                type="button" class="self-start text-xs text-primary-600" :disabled="syncing"
                @click="syncUpstreamGroup(account)">{{ t('admin.accounts.upstreamBilling.syncGroup') }}</button>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { previewUpstreamGroup, updateAccount } from '../../data/datasources/adminAccountActions'
import { useAppStore } from '@/core/stores/appStore'
import type { AccountListItem, Account } from '@/types'
import { isUpstreamBillingProbeEligible } from '../upstreamBillingProbeEligibility'

defineProps<{ account: AccountListItem }>()
const emit = defineEmits<{ updated: [account: Account] }>()
const { t } = useI18n()
const syncing = ref(false)
const appStore = useAppStore()
const syncUpstreamGroup = async (account: AccountListItem) => {
  if (syncing.value) return
  syncing.value = true
  try {
    const fields = await previewUpstreamGroup({ account_id: account.id })
    if (!fields.name && !fields.notes) {
      appStore.showInfo(t('admin.accounts.upstreamBilling.groupUnavailable'))
      return
    }
    if (fields.name === account.name) delete fields.name
    if (fields.notes === account.notes) delete fields.notes
    if (fields.name || fields.notes) {
      emit('updated', await updateAccount(account.id, fields))
    }
    appStore.showSuccess(t('admin.accounts.upstreamBilling.groupSynced'))
  } catch {
    appStore.showError(t('admin.accounts.upstreamBilling.groupFailed'))
  } finally {
    syncing.value = false
  }
}
</script>
