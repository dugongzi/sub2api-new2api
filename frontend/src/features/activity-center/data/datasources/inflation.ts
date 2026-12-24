import { apiClient } from '@/core/networks/client'
import type { InflationStats } from '@/types'

const url = '/admin/activity-center/inflation'
export interface InflationEvent {
  at: string
  kind: 'online' | 'code' | 'adjust'
  amount: string
  credited: string
  actor: number
  chances: number
  reason: string
}
export async function report(id: number, search: string, offset: number, signal: AbortSignal) {
  return (await apiClient.get<InflationStats[]>(url, { params: { id, search, offset }, signal })).data
}
export async function history(id: number, uid: number, offset: number, signal: AbortSignal) {
  return (await apiClient.get<InflationEvent[]>(url, { params: { id, uid, offset }, signal })).data
}
export async function adjust(id: number, users: number[], amount: string, chances: number, reason: string, absolute: boolean) {
  const changes = users.map(user_id => ({ user_id, amount, chances, reason, target: absolute ? chances : undefined }))
  await apiClient.post(url, { id, changes })
}
