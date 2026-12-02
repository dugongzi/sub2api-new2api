import { safeLocalStorage } from '@/core/utils/safeStorage'
import { CONCRETE_PLATFORM_OPTIONS } from '@/core/constants/platforms'

const platforms = new Set<string>(CONCRETE_PLATFORM_OPTIONS.map(option => option.value))

export const ACCOUNT_FILTER_STORAGE_KEY = 'account-filter-values'
export type AccountFilterState = { platform: string; status: string }
const statuses = new Set(['active', 'inactive', 'error', 'rate_limited', 'temp_unschedulable', 'unschedulable'])

export const loadInitialAccountFilterState = (
  storage: Pick<Storage, 'getItem'> = safeLocalStorage,
): AccountFilterState => {
  const fallback = { platform: '', status: '' }
  try {
    const raw = storage.getItem(ACCOUNT_FILTER_STORAGE_KEY)
    if (!raw) return fallback
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return fallback
    const values = parsed as Record<string, unknown>
    return {
      platform: typeof values.platform === 'string' && platforms.has(values.platform) ? values.platform : '',
      status: typeof values.status === 'string' && statuses.has(values.status) ? values.status : '',
    }
  } catch { return fallback }
}

export const saveAccountFilterState = (
  values: AccountFilterState,
  storage: Pick<Storage, 'setItem'> = safeLocalStorage,
): void => {
  try { storage.setItem(ACCOUNT_FILTER_STORAGE_KEY, JSON.stringify({ platform: values.platform, status: values.status })) }
  catch { /* Filtering remains available when storage is unavailable. */ }
}
