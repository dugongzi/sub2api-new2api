import { apiClient } from '@/core/networks/client'

export type GrokMediaEligibilityMode = 'auto' | 'enabled' | 'disabled'
export interface GrokMediaEligibilityState {
  account_id: number
  mode: GrokMediaEligibilityMode
  eligible: boolean
  reason: string
}

export async function getGrokMediaEligibility(id: number): Promise<GrokMediaEligibilityState> {
  const { data } = await apiClient.get<GrokMediaEligibilityState>(
    `/admin/accounts/${id}/grok-media-eligibility`
  )
  return data
}

export async function updateGrokMediaEligibility(
  id: number,
  mode: GrokMediaEligibilityMode
): Promise<GrokMediaEligibilityState> {
  const { data } = await apiClient.put<GrokMediaEligibilityState>(
    `/admin/accounts/${id}/grok-media-eligibility`,
    { mode }
  )
  return data
}
