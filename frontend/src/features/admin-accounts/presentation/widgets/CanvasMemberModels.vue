<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getAvailableModels } from '../../data/datasources/adminAccountQueries'

// Per-membership model allowlist picker. Options are the account's own models (public
// names, the same ones clients request); ticking none inherits all of them.
const props = defineProps<{ accountId: number; models: string[]; disabled?: boolean; pending?: boolean }>()
const emit = defineEmits<{ change: [models: string[]] }>()
const { t } = useI18n()
const p = (key: string, values?: Record<string, unknown>) => t(`admin.accounts.canvasPanel.${key}`, values ?? {})

const options = ref<string[]>([])
const loading = ref(false)
const failed = ref(false)
const query = ref('')
let loadVersion = 0
// One canvas session opens many edges of the same account; read its models once.
const cache = new Map<number, string[]>()

async function load(force = false) {
  const id = props.accountId
  const version = ++loadVersion
  failed.value = false
  const cached = cache.get(id)
  if (cached && !force) {
    options.value = cached
    return
  }
  loading.value = true
  try {
    const ids = [...new Set((await getAvailableModels(id)).map(model => model.id?.trim()).filter((model): model is string => !!model))]
    if (version !== loadVersion) return
    cache.set(id, ids)
    options.value = ids
  } catch {
    if (version === loadVersion) failed.value = true
  } finally {
    if (version === loadVersion) loading.value = false
  }
}
watch(() => props.accountId, () => { query.value = ''; void load() }, { immediate: true })

const selected = computed(() => new Set(props.models))
// Saved entries the account no longer lists (or * patterns) stay visible so they are never dropped silently.
const extras = computed(() => props.models.filter(model => !options.value.includes(model)))
const all = computed(() => [...options.value, ...extras.value])
const visible = computed(() => {
  const q = query.value.trim().toLowerCase()
  return q ? all.value.filter(model => model.toLowerCase().includes(q)) : all.value
})
const locked = computed(() => !!props.disabled || !!props.pending)

function commit(next: Set<string>) {
  emit('change', all.value.filter(model => next.has(model)))
}
async function toggle(model: string, event: Event) {
  const target = event.target as HTMLInputElement
  const next = new Set(selected.value)
  if (target.checked) next.add(model)
  else next.delete(model)
  if (!locked.value) commit(next)
  // The parent may refuse the change; resync the box with the prop either way.
  await nextTick()
  target.checked = selected.value.has(model)
}
function selectVisible() {
  if (!locked.value) commit(new Set([...selected.value, ...visible.value]))
}
function clear() {
  if (!locked.value) commit(new Set())
}
</script>

<template>
  <div class="member-models">
    <div class="mm-head">
      <span>{{ p('memberModels') }}</span>
      <small>{{ models.length ? p('memberModelsSelected', { count: models.length, total: all.length }) : p('memberModelsInherit') }}</small>
    </div>
    <p v-if="pending" class="mm-note">{{ p('memberModelsPending') }}</p>
    <template v-else>
      <p v-if="loading" class="mm-note" role="status">{{ p('memberModelsLoading') }}</p>
      <p v-else-if="failed" class="mm-note mm-error">
        {{ p('memberModelsError') }}
        <button type="button" class="mm-link" @click="load(true)">{{ p('memberModelsRetry') }}</button>
      </p>
      <template v-else>
        <div v-if="all.length" class="mm-tools">
          <input v-if="all.length > 8" v-model="query" type="search" :placeholder="p('memberModelsSearch')" :aria-label="p('memberModelsSearch')" />
          <button type="button" class="mm-link" :disabled="locked" @click="selectVisible">{{ p('memberModelsAll') }}</button>
          <button type="button" class="mm-link" :disabled="locked || !models.length" @click="clear">{{ p('memberModelsClear') }}</button>
        </div>
        <p v-if="!all.length" class="mm-note">{{ p('memberModelsEmpty') }}</p>
        <div v-else class="mm-list" role="group" :aria-label="p('memberModels')">
          <label v-for="model in visible" :key="model" class="mm-item" :class="{ extra: extras.includes(model) }">
            <input type="checkbox" :checked="selected.has(model)" :disabled="locked" @change="toggle(model, $event)" />
            <span class="mm-name" :title="model">{{ model }}</span>
            <small v-if="extras.includes(model)">{{ p('memberModelsExtra') }}</small>
          </label>
        </div>
      </template>
    </template>
  </div>
</template>

<style scoped>
.member-models { display: grid; gap: 6px; margin-top: 10px; }
.mm-head { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; font-size: 12px; color: var(--ink-2); }
.mm-head small { color: var(--ink-4); font-size: 11px; }
.mm-note { margin: 0; color: var(--ink-4); font-size: 11.5px; }
.mm-error { color: var(--danger); }
.mm-tools { display: flex; align-items: center; gap: 8px; }
.mm-tools input { flex: 1; min-width: 0; height: 28px; padding: 0 8px; border: 1px solid var(--border); border-radius: 7px; background: var(--surface); color: var(--text); font: inherit; font-size: 11.5px; }
.mm-tools input:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 0 2px var(--primary-soft); }
.mm-link { padding: 0; border: 0; background: none; color: var(--primary); font: inherit; font-size: 11.5px; cursor: pointer; white-space: nowrap; }
.mm-link:disabled { color: var(--faint); cursor: default; }
.mm-list { display: grid; max-height: 220px; overflow-y: auto; border: 1px solid var(--border); border-radius: 7px; background: var(--surface); }
.mm-item { display: flex; align-items: center; gap: 8px; min-height: 30px; padding: 0 9px; font-size: 11.5px; color: var(--text); cursor: pointer; }
.mm-item + .mm-item { border-top: 1px solid var(--border); }
.mm-item:hover { background: var(--subtle); }
.mm-item input { flex: none; margin: 0; }
.mm-name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mm-item small { flex: none; color: var(--warn-mid); font-size: 10.5px; }
</style>
