import { inject, onMounted, onUnmounted, provide, shallowRef, watch, type InjectionKey, type Ref } from 'vue'

import type { ModelPlazaGroup } from '../../data/datasources/modelPlazaDatasource'
import { modelTimePricing } from './plazaPeakPricing'

const clock: InjectionKey<Ref<Date>> = Symbol('plaza-clock')

// All price views share the same instant, including the moment a period ends.
export function providePlazaClock(groups: () => ModelPlazaGroup[]) {
  const now = shallowRef(new Date())
  provide(clock, now)
  let timer: number | undefined
  // Browser and IANA clock offsets are minute-aligned. Wake only for minutes
  // and configured second offsets, including second-precision model windows.
  const seconds = () => {
    const offsets = new Set<number>()
    for (const group of groups()) {
      if (group.peak_rate_enabled) offsets.add(0)
      for (const model of group.models) {
        const schedule = modelTimePricing(model)
        if (!schedule?.periods.length) continue
        offsets.add(0)
        for (const { start_time, end_time } of schedule.periods) {
          for (const time of [start_time, end_time]) {
            const second = Number(time.split(':')[2])
            if (second > 0 && second < 60) offsets.add(second)
          }
        }
      }
    }
    return [...offsets].sort((a, b) => a - b)
  }
  let boundaries: number[] = []
  const refresh = () => {
    window.clearTimeout(timer)
    if (document.hidden) return
    now.value = new Date()
    if (!boundaries.length) return
    const current = now.value.getSeconds()
    const next = boundaries.find(s => s > current) ?? 60
    timer = window.setTimeout(refresh, (next - current) * 1000 - now.value.getMilliseconds())
  }
  onMounted(() => {
    watch(seconds, value => {
      boundaries = value
      refresh()
    }, { immediate: true })
    document.addEventListener('visibilitychange', refresh)
  })
  onUnmounted(() => {
    window.clearTimeout(timer)
    document.removeEventListener('visibilitychange', refresh)
  })
  return now
}

export function usePlazaClock() {
  return inject(clock, () => shallowRef(new Date()), true)
}
