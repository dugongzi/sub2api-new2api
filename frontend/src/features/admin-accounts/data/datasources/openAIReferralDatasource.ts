import { apiClient } from '@/core/networks/client'
import type {
  OpenAIReferralRefreshResult,
  OpenAIReferralSendResult,
} from '../dtos/openAIReferralDtos'

export async function refreshOpenAIReferrals(id: number): Promise<OpenAIReferralRefreshResult> {
  const { data } = await apiClient.post<OpenAIReferralRefreshResult>(
    `/admin/openai/accounts/${id}/referrals/refresh`
  )
  return data
}

export async function sendOpenAIReferralInvite(
  id: number,
  input: { email: string; program_id: string; confirmed: boolean }
): Promise<OpenAIReferralSendResult> {
  const { data } = await apiClient.post<OpenAIReferralSendResult>(
    `/admin/openai/accounts/${id}/referrals/invite`, input, { timeout: 90_000 }
  )
  return data
}
