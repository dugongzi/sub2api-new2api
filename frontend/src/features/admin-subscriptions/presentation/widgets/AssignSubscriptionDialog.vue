<template>
  <BaseDialog
    :show="true"
    :title="t('admin.subscriptions.assignSubscription')"
    width="normal"
    :show-close-button="!submitting"
    :close-on-escape="!submitting"
    @close="closeAssignModal"
  >
    <form
      id="assign-subscription-form"
      @submit.prevent="handleAssignSubscription"
      class="space-y-5"
    >
      <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
        <input v-model="batchAssignEnabled" type="checkbox" :disabled="submitting" @change="resetAssignUsers" />
        {{ t('admin.subscriptions.batchAssign.enable') }}
      </label>
      <p v-if="batchAssignEnabled" class="input-hint">{{ t('admin.subscriptions.batchAssign.hint') }}</p>
      <div>
        <label class="input-label">{{ t('admin.subscriptions.form.user') }}</label>
        <UserSearchSelect
          :key="Number(batchAssignEnabled)"
          v-model="selectedUser"
          data-assign-user-search
          search-key="assign-subscription"
          :placeholder="t('admin.usage.searchUserPlaceholder')"
          :disabled="submitting || (batchAssignEnabled && assignUsers.length >= 100)"
          :clear-after-select="batchAssignEnabled"
          :load-users="searchCurrentUsers"
          @select="selectUser"
          @clear="assignForm.user_id = null"
        />
        <div v-if="batchAssignEnabled && assignUsers.length > 0" class="mt-2 space-y-2" data-test="assign-users">
          <p class="text-sm text-gray-600 dark:text-gray-400">
            {{ t('admin.subscriptions.batchAssign.selected', { count: assignUsers.length }) }}
          </p>
          <ul class="max-h-40 space-y-1 overflow-y-auto">
            <li v-for="user in assignUsers" :key="user.id" class="flex items-center justify-between gap-2 rounded-lg bg-gray-50 px-3 py-1 text-sm dark:bg-dark-700">
              <span class="truncate">{{ user.email }} <span class="text-gray-500">#{{ user.id }}</span></span>
              <button
                type="button"
                :disabled="submitting"
                :aria-label="t('admin.subscriptions.batchAssign.removeUser', { email: user.email })"
                @click="assignUsers = assignUsers.filter((selected) => selected.id !== user.id)"
              >
                <Icon name="x" size="sm" />
              </button>
            </li>
          </ul>
        </div>
      </div>
      <div>
        <label class="input-label">{{ t('admin.subscriptions.form.group') }}</label>
        <Select
          v-model="assignForm.group_id"
          :disabled="submitting"
          :options="subscriptionGroupOptions"
          :placeholder="t('admin.subscriptions.selectGroup')"
        >
          <template #selected="{ option }">
            <GroupBadge
              v-if="option"
              :name="(option as unknown as GroupOption).label"
              :platform="(option as unknown as GroupOption).platform"
              :subscription-type="(option as unknown as GroupOption).subscriptionType"
              :rate-multiplier="(option as unknown as GroupOption).rate"
            />
            <span v-else class="text-gray-400">{{ t('admin.subscriptions.selectGroup') }}</span>
          </template>
          <template #option="{ option, selected }">
            <GroupOptionItem
              :name="(option as unknown as GroupOption).label"
              :platform="(option as unknown as GroupOption).platform"
              :subscription-type="(option as unknown as GroupOption).subscriptionType"
              :rate-multiplier="(option as unknown as GroupOption).rate"
              :description="(option as unknown as GroupOption).description"
              :selected="selected"
            />
          </template>
        </Select>
        <p class="input-hint">{{ t('admin.subscriptions.groupHint') }}</p>
      </div>
      <div>
        <label class="input-label">{{ t('admin.subscriptions.form.validityDays') }}</label>
        <input v-model.number="assignForm.validity_days" type="number" min="1" max="36500" step="1" :disabled="submitting" class="input" />
        <p class="input-hint">{{ t('admin.subscriptions.validityHint') }}</p>
      </div>
      <div v-if="batchAssignResult" class="space-y-2 text-sm" role="status" data-test="batch-assign-result">
        <p>{{ t('admin.subscriptions.batchAssign.result', { success: batchAssignResult.success_count, failed: batchAssignResult.failed_count }) }}</p>
        <ul v-if="batchAssignResult.errors.length" class="max-h-40 space-y-1 overflow-y-auto text-red-600 dark:text-red-400">
          <li v-for="(error, index) in batchAssignResult.errors" :key="index">{{ error }}</li>
        </ul>
        <p v-if="batchAssignResult.failed_count > 0" class="input-hint">{{ t('admin.subscriptions.batchAssign.retryHint') }}</p>
      </div>
    </form>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button @click="closeAssignModal" type="button" :disabled="submitting" class="btn btn-secondary">
          {{ batchAssignResult ? t('common.close') : t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="assign-subscription-form"
          :disabled="submitting || (batchAssignEnabled && assignUsers.length === 0)"
          class="btn btn-primary"
        >
          <svg
            v-if="submitting"
            class="-ml-1 mr-2 h-4 w-4 animate-spin"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle
              class="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="4"
            ></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
          {{ submitting ? t('admin.subscriptions.assigning') : t('admin.subscriptions.assign') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { extractApiErrorMessage } from '@/core/utils/apiError'
import { useAppStore } from '@/core/stores/appStore'
import { list as listUsers } from '@/features/admin-users/data/datasources/adminUsersDatasource'
import { assign, bulkAssign, type BulkAssignSubscriptionResult } from '@/features/admin-subscriptions/data/datasources/adminSubscriptionsDatasource'
import UserSearchSelect from './UserSearchSelect.vue'
import type { SimpleUser } from '@/features/admin-usage/data/datasources/adminUsageDatasource'
import type { Group, GroupPlatform, SubscriptionType } from '@/types'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import Select from '@/common/widgets/forms/Select.vue'
import GroupBadge from '@/common/widgets/data/GroupBadge.vue'
import GroupOptionItem from '@/common/widgets/data/GroupOptionItem.vue'
import Icon from '@/common/widgets/icons/Icon.vue'

const props = defineProps<{ groups: Group[] }>()
const emit = defineEmits<{ close: []; completed: [] }>()
const appStore = useAppStore()
const { t } = useI18n()
const submitting = ref(false)

interface GroupOption {
  value: number
  label: string
  description: string | null
  platform: GroupPlatform
  subscriptionType: SubscriptionType
  rate: number
}

const selectedUser = ref<SimpleUser | null>(null)
const batchAssignEnabled = ref(false)
const assignUsers = ref<SimpleUser[]>([])
const batchAssignResult = ref<BulkAssignSubscriptionResult | null>(null)

const assignForm = reactive({
  user_id: null as number | null,
  group_id: null as number | null,
  validity_days: 30
})

// Group options for assign (only subscription type groups)
const subscriptionGroupOptions = computed(() =>
  props.groups
    .filter((g) => g.subscription_type === 'subscription' && g.status === 'active')
    .map((g) => ({
      value: g.id,
      label: g.name,
      description: g.description,
      platform: g.platform,
      subscriptionType: g.subscription_type,
      rate: g.rate_multiplier
    }))
)

// The usage filter also includes deleted users, which cannot receive subscriptions.
async function searchCurrentUsers(search: string, signal: AbortSignal): Promise<SimpleUser[]> {
  const { items } = await listUsers(1, 30, { search, sort_by: 'email', sort_order: 'asc' }, { signal })
  return items
    .filter(user => !batchAssignEnabled.value || !assignUsers.value.some(selected => selected.id === user.id))
    .map(({ id, email }) => ({ id, email, deleted: false }))
}

const selectUser = (user: SimpleUser) => {
  if (submitting.value) return
  if (batchAssignEnabled.value) {
    if (assignUsers.value.length < 100 && !assignUsers.value.some((selected) => selected.id === user.id)) {
      assignUsers.value = [...assignUsers.value, user]
    }
    return
  }
  assignForm.user_id = user.id
}

const resetAssignUsers = () => {
  selectedUser.value = null
  assignForm.user_id = null
  assignUsers.value = []
  batchAssignResult.value = null
}

function closeAssignModal() {
  if (!submitting.value) emit('close')
}

const handleAssignSubscription = async () => {
  if (submitting.value) return
  if (batchAssignEnabled.value ? assignUsers.value.length === 0 : !assignForm.user_id) {
    appStore.showError(t('admin.subscriptions.pleaseSelectUser'))
    return
  }
  if (!assignForm.group_id) {
    appStore.showError(t('admin.subscriptions.pleaseSelectGroup'))
    return
  }
  if (!Number.isInteger(assignForm.validity_days) || assignForm.validity_days < 1 || assignForm.validity_days > 36500) {
    appStore.showError(t('admin.subscriptions.validityDaysRequired'))
    return
  }

  submitting.value = true
  try {
    if (batchAssignEnabled.value) {
      batchAssignResult.value = await bulkAssign({
        user_ids: assignUsers.value.map((user) => user.id),
        group_id: assignForm.group_id,
        validity_days: assignForm.validity_days
      })
      const result = batchAssignResult.value
      const successIds = new Set(result.subscriptions.map((subscription) => subscription.user_id))
      assignUsers.value = assignUsers.value.filter((user) => !successIds.has(user.id))
      if (result.success_count > 0) {
        appStore.showSuccess(t('admin.subscriptions.batchAssign.result', { success: result.success_count, failed: result.failed_count }))
        emit('completed')
      }
      return
    }
    await assign({
      user_id: assignForm.user_id!,
      group_id: assignForm.group_id,
      validity_days: assignForm.validity_days
    })
    appStore.showSuccess(t('admin.subscriptions.subscriptionAssigned'))
    submitting.value = false
    closeAssignModal()
    emit('completed')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.subscriptions.failedToAssign')))
    console.error('Error assigning subscription:', error)
  } finally {
    submitting.value = false
  }
}
</script>
