<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import Select from '@/common/widgets/forms/Select.vue'
import { useAppStore } from '@/core/stores/appStore'
import { extractApiErrorMessage } from '@/core/utils/apiError'
import { create, update } from '../../data/datasources/adminGroupActions'
import type { AdminGroup } from '../../data/dtos/adminGroupDtos'
import type { GroupPlatform } from '@/types/group'
import GroupI18nField from './GroupI18nField.vue'

const props = defineProps<{ group?: AdminGroup; platforms: { value: string; label: string }[] }>()
const emit = defineEmits<{ close: []; saved: [id: number] }>()
const { t } = useI18n()
const app = useAppStore()
const name = ref(props.group?.name ?? '')
const description = ref(props.group?.description ?? '')
const i18n = ref({ ...props.group?.i18n })
const platform = ref<GroupPlatform>(props.group?.platform ?? 'anthropic')
const saving = ref(false)

async function save() {
  if (saving.value) return
  if (!name.value.trim()) {
    app.showError(t('admin.groups.nameRequired'))
    return
  }
  saving.value = true
  try {
    const fields = { name: name.value, description: description.value, i18n: i18n.value }
    const saved = props.group ? await update(props.group.id, fields) : await create({ ...fields, platform: platform.value })
    app.showSuccess(t(props.group ? 'admin.groups.groupUpdated' : 'admin.groups.groupCreated'))
    emit('saved', saved.id)
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t(props.group ? 'admin.groups.failedToUpdate' : 'admin.groups.failedToCreate')))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <BaseDialog :show="true" :title="t(group ? 'admin.groups.editGroup' : 'admin.groups.createGroup')" @close="!saving && emit('close')">
    <form id="basic-group-form" class="space-y-5" @submit.prevent="save">
      <GroupI18nField v-model="name" v-model:i18n="i18n" field="name" :label="t('admin.groups.form.name')" required />
      <GroupI18nField v-model="description" v-model:i18n="i18n" field="description" :label="t('admin.groups.form.description')" multiline />
      <div>
        <label class="input-label">{{ t('admin.groups.form.platform') }}</label>
        <Select v-model="platform" :options="platforms" :disabled="!!group" />
      </div>
    </form>
    <template #footer>
      <button class="btn btn-secondary" :disabled="saving" @click="emit('close')">{{ t('common.cancel') }}</button>
      <button class="btn btn-primary" type="submit" form="basic-group-form" :disabled="saving">{{ t(group ? 'common.update' : 'common.create') }}</button>
    </template>
  </BaseDialog>
</template>
