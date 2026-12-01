import type {
  OpenCodeGoUsageSettings,
  OpenCodeGoUsageState
} from '../dtos/openCodeGoUsageDtos'
import { apiClient } from '@/core/networks/client'

export async function getOpenCodeGoUsageSettings(): Promise<OpenCodeGoUsageSettings> {
  const { data } = await apiClient.get<OpenCodeGoUsageSettings>(
    '/admin/accounts/opencode-go-usage/settings'
  )
  return data
}

export async function updateOpenCodeGoUsageSettings(
  settings: OpenCodeGoUsageSettings
): Promise<OpenCodeGoUsageSettings> {
  const { data } = await apiClient.put<OpenCodeGoUsageSettings>(
    '/admin/accounts/opencode-go-usage/settings',
    settings
  )
  return data
}

export async function getOpenCodeGoUsage(id: number): Promise<OpenCodeGoUsageState> {
  const { data } = await apiClient.get<OpenCodeGoUsageState>(
    `/admin/accounts/${id}/opencode-go-usage`
  )
  return data
}

export async function setOpenCodeGoUsageAutoRefresh(
  id: number,
  enabled: boolean
): Promise<OpenCodeGoUsageState> {
  const { data } = await apiClient.put<OpenCodeGoUsageState>(
    `/admin/accounts/${id}/opencode-go-usage/auto-refresh`,
    { enabled }
  )
  return data
}

export async function refreshOpenCodeGoUsage(id: number): Promise<OpenCodeGoUsageState> {
  const { data } = await apiClient.post<OpenCodeGoUsageState>(
    `/admin/accounts/${id}/opencode-go-usage/refresh`
  )
  return data
}
