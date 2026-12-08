<template>
  <section class="card p-5" data-testid="card-shop-redeem-form">
    <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('payment.cardShopRedeemLink') }}</h3>
    <form class="mt-4 space-y-3" @submit.prevent="redeemCode">
      <div>
        <label for="card-shop-redeem-code" class="input-label">{{ t('redeem.redeemCodeLabel') }}</label>
        <input
          id="card-shop-redeem-code"
          v-model="code"
          type="text"
          required
          :disabled="submitting"
          :placeholder="t('redeem.redeemCodePlaceholder')"
          class="input mt-1 py-3"
        />
        <p class="input-hint">{{ t('redeem.redeemCodeHint') }}</p>
      </div>
      <button type="submit" class="btn btn-primary w-full" :disabled="!code.trim() || submitting">
        {{ submitting ? t('redeem.redeeming') : t('redeem.redeemButton') }}
      </button>
      <p v-if="errorMessage" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ errorMessage }}</p>
      <p v-if="successMessage" role="status" class="text-sm text-green-700 dark:text-green-400">{{ successMessage }}</p>
    </form>
  </section>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/features/auth'
import { useSubscriptionStore } from '@/features/subscriptions/subscriptionStore'
import { redeemAPI } from '@/features/billing/data/datasources/redeemDatasource'
import { extractApiErrorMessage } from '@/core/utils/apiError'

const emit = defineEmits<{ redeemed: [] }>()
const { t } = useI18n()
const authStore = useAuthStore()
const subscriptionStore = useSubscriptionStore()
const code = ref('')
const submitting = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

async function redeemCode() {
  const value = code.value.trim()
  if (!value || submitting.value) return
  submitting.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const result = await redeemAPI.redeem(value)
    code.value = ''
    successMessage.value = result.message || t('redeem.codeRedeemSuccess')
    emit('redeemed')
    try {
      await authStore.refreshUser()
    } catch (error) {
      console.error('Failed to refresh user after redeem:', error)
    }
    if (result.type === 'subscription') {
      try {
        await subscriptionStore.fetchActiveSubscriptions(true)
      } catch (error) {
        console.error('Failed to refresh subscriptions after redeem:', error)
      }
    }
  } catch (error) {
    errorMessage.value = extractApiErrorMessage(error, t('redeem.failedToRedeem'))
  } finally {
    submitting.value = false
  }
}
</script>
