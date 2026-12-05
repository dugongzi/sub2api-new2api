<script setup lang="ts">
import { ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEventListener } from '@vueuse/core'
import { useAuthStore } from '@/features/auth'
import type { AdminGroup } from '@/types'
import ConfirmDialog from '@/common/widgets/feedback/ConfirmDialog.vue'
import { getById } from './data/datasources/adminGroupQueries'
import { useGroupEditorRuntime } from './presentation/composables/useGroupEditorRuntime'
import { useCreateGroupController } from './presentation/composables/useCreateGroupController'
import { useEditGroupController } from './presentation/composables/useEditGroupController'
import CreateGroupDialog from './presentation/widgets/CreateGroupDialog.vue'
import EditGroupDialog from './presentation/widgets/EditGroupDialog.vue'
import BasicGroupDialog from './presentation/widgets/BasicGroupDialog.vue'

const props = defineProps<{ groups: AdminGroup[] }>()
const emit = defineEmits<{ saved: [id?: number] }>()
const { t } = useI18n()
const auth = useAuthStore()
const basic = ref<{ group?: AdminGroup }>()
const runtime = useGroupEditorRuntime()
const groups = toRef(props, 'groups')
const editingId = ref<number>()
const create = useCreateGroupController({ groups, runtime, loadGroups: id => emit('saved', id) })
const edit = useEditGroupController({ groups, runtime, loadGroups: () => emit('saved', editingId.value) })
useEventListener(document, 'click', runtime.handleDocumentClick)
async function openEdit(id: number) {
  editingId.value = id
  const group = await getById(id)
  if (auth.isSimpleMode) basic.value = { group }
  else await edit.handleEdit(group)
}
function openCreate() { if (auth.isSimpleMode) basic.value = {}; else create.openCreateModal() }
defineExpose({ openCreate, openEdit })
</script>
<template>
  <BasicGroupDialog v-if="basic" :group="basic.group" :platforms="runtime.platformOptions.value.filter(p => p.value !== 'composite')" @close="basic = undefined" @saved="id => { basic = undefined; emit('saved', id) }" />
  <CreateGroupDialog :context="create.dialogContext" />
  <EditGroupDialog :context="edit.dialogContext" />
  <ConfirmDialog :show="runtime.showUnsupportedLiveConfirm.value" :title="t('admin.groups.openaiLive.unsupportedTitle')" :message="t('admin.groups.openaiLive.unsupportedMessage')" @cancel="runtime.cancelUnsupportedLive" @confirm="runtime.confirmUnsupportedLive(create.form, edit.form)" />
</template>
