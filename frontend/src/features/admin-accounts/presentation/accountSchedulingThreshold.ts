import { SCHEDULING_THRESHOLD_PLATFORMS } from '@/features/admin-settings/data/dtos/systemSettingsDtos'

export const supportsSchedulingThreshold = (platform: string) =>
  SCHEDULING_THRESHOLD_PLATFORMS.some(candidate => candidate === platform)

export function readSchedulingThreshold(credentials?: Record<string, unknown>): number | null {
  const value = credentials?.account_scheduling_threshold
  if (typeof value !== 'string' && typeof value !== 'number') return null
  const percent = Math.trunc(Number(value))
  return percent >= 1 && percent <= 100 ? percent : null
}

export function schedulingThresholdPercent(value: number | string) {
  return Math.max(1, Math.min(100, Math.trunc(Number(value) || 100)))
}
