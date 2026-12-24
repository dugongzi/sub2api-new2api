<template>
  <BaseDialog :show="true" width="extra-wide" :title="label('report')" @close="emit('close')">
    <div class="space-y-4 text-sm text-gray-800 dark:text-dark-100">
      <form v-if="!uid" class="flex flex-wrap gap-2" @submit.prevent="load(0)">
        <input v-model="search" class="input w-full basis-full sm:min-w-[12rem] sm:flex-1 sm:basis-0" :placeholder="label('search')" />
        <button class="btn btn-secondary">{{ label('query') }}</button>
        <button type="button" class="btn btn-secondary" :disabled="busy" @click="summarize(false)">{{ label('summary') }}</button>
        <button type="button" class="btn btn-secondary" :disabled="busy" @click="summarize(true)">{{ label('export') }}</button>
      </form>
      <button v-else class="btn btn-secondary" @click="load(page)">← {{ label('report') }} · #{{ uid }}</button>
      <p v-if="error" role="alert" class="text-red-600 dark:text-red-400">{{ error }}</p>
      <p v-if="summary && !uid" class="rounded-lg bg-primary-50 p-3 dark:bg-primary-900/20">{{ summary }}</p>
      <p v-if="busy" role="status">{{ t('common.loading') }}</p>
      <div v-else-if="uid" class="space-y-2">
        <p v-if="!events.length">{{ label('empty') }}</p>
        <div v-for="(event,i) in events" :key="i" class="break-words border-b border-gray-200 py-2 dark:border-dark-700">
          {{ new Date(event.at).toLocaleString() }} · {{ label(event.kind) }} · ${{ event.amount }}
          <span v-if="event.actor"> · #{{ event.actor }} · {{ label('chances') }} {{ event.chances }} · {{ event.reason }}</span>
          <span v-else> → ${{ event.credited }}</span>
        </div>
      </div>
      <template v-else>
        <p v-if="!rows.length">{{ label('empty') }}</p>
        <div v-else class="overflow-x-auto">
          <table class="w-full whitespace-nowrap text-left text-xs">
            <thead><tr><th class="p-2">UID</th><th v-for="key in columns" :key="key" class="p-2">{{ label(key) }}</th></tr></thead>
            <tbody><tr v-for="row in rows" :key="row.user_id" class="border-t border-gray-200 dark:border-dark-700">
              <td class="p-2"><label><input v-model="selected" type="checkbox" :value="row.user_id" /> #{{ row.user_id }}</label></td>
              <td v-for="key in columns" :key="key" class="p-2 tabular-nums">
                <button v-if="key === 'email'" class="text-primary-600 underline dark:text-primary-400" @click="load(0,row.user_id)">{{ row.email }}</button>
                <span v-else>{{ row[key] }}</span>
              </td>
            </tr></tbody>
          </table>
        </div>
        <form v-if="selected.length" class="grid gap-2 sm:grid-cols-2" @submit.prevent="save">
          <label>{{ label('adjustment') }}<input v-model="amount" class="input" required inputmode="decimal" pattern="-?[0-9]{1,12}([.][0-9]{1,8})?" /></label>
          <label>{{ label('chances') }}<input v-model.number="chances" type="number" class="input" required :min="absolute ? 0 : -100000000" /></label>
          <label><input v-model="absolute" type="checkbox" /> {{ label('target') }}</label>
          <input v-model="reason" class="input" required :placeholder="label('reason')" />
          <button class="btn btn-primary" :disabled="saving || !reason.trim()">{{ t('common.save') }} ({{ selected.length }})</button>
        </form>
      </template>
      <div class="flex items-center justify-between">
        <button class="btn btn-secondary" :disabled="busy || !offset" @click="load(offset-100,uid)">{{ label('prev') }}</button>
        <span>{{ offset/100+1 }}</span>
        <button class="btn btn-secondary" :disabled="busy || (uid ? events : rows).length < 100" @click="load(offset+100,uid)">{{ label('next') }}</button>
      </div>
    </div>
  </BaseDialog>
</template>
<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import type { InflationStats } from '@/types'
import { quotaLabelKeys } from '../quotaLabels'
import { report, history, adjust, type InflationEvent } from '../../data/datasources/inflation'
const props = defineProps<{id:number}>()
const emit = defineEmits<{close:[]}>()
const { t } = useI18n()
const label = (key:string) => t(quotaLabelKeys[key as keyof typeof quotaLabelKeys] || key)
const columns = ['email','total','principal','online','during','adjustment','earned','adjusted','used','available','expired','bonus'] as const
const rows = ref<InflationStats[]>([])
const events = ref<InflationEvent[]>([])
const selected = ref<number[]>([])
const search = ref(''), error = ref(''), summary = ref(''), reason = ref('')
const busy = ref(false), saving = ref(false), absolute = ref(false)
const offset = ref(0), page = ref(0), uid = ref(0), chances = ref(0), amount = ref('0')
let controller = new AbortController()
async function run(fn:(signal:AbortSignal)=>Promise<void>) {
  controller.abort()
  controller = new AbortController()
  const { signal } = controller
  busy.value = true
  error.value = ''
  try { await fn(signal) } catch (e) {
    if (!signal.aborted) error.value = e instanceof Error ? e.message : t('activityCenter.recharge.loadError')
  } finally { if (!signal.aborted) busy.value = false }
}
function load(start:number, user = 0) {
  selected.value = []
  summary.value = ''
  rows.value = []
  events.value = []
  uid.value = user
  offset.value = start
  if (!user) page.value = start
  return run(async signal => {
    if (user) events.value = await history(props.id, user, start, signal)
    else rows.value = await report(props.id, search.value, start, signal)
  })
}
async function save() {
  if (saving.value) return
  saving.value = true
  try {
    await adjust(props.id,selected.value,amount.value,chances.value,reason.value,absolute.value)
    reason.value = ''
    amount.value = '0'
    chances.value = 0
    absolute.value = false
    await load(page.value)
  } catch(e) { error.value = e instanceof Error ? e.message : t('activityCenter.recharge.saveError') }
  finally { saving.value = false }
}
function summarize(download:boolean) {
  const query = search.value
  return run(async signal => {
    const sums:Record<string,number> = { participants: 0 }
    const lines = [['UID',...columns.map(label)].join(',')]
    for (let start = 0; !signal.aborted; start += 100) {
      const batch = await report(props.id,query,start,signal)
      for (const row of batch) {
        if (row.used) sums.participants++
        for (const key of columns) if (key !== 'email') sums[key] = (sums[key] || 0) + Number(row[key])
        if (download) lines.push([row.user_id,...columns.map(key => row[key])].map(v => '"'+String(v).replace(/^[=+@-]/,"'$&").replace(/"/g,'""')+'"').join(','))
      }
      if (batch.length < 100) break
    }
    if (signal.aborted) return
    summary.value = Object.entries(sums).map(([k,v]) => label(k)+' '+Number(v.toFixed(8))).join(' · ')
    if (download) {
      const link = document.createElement('a')
      link.href = URL.createObjectURL(new Blob(['﻿',lines.join('\r\n')], {type:'text/csv'}))
      link.download = 'inflation-'+props.id+'.csv'
      link.click()
      URL.revokeObjectURL(link.href)
    }
  })
}
onMounted(() => load(0))
onUnmounted(() => controller.abort())
</script>
