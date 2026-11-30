import type { Ref } from 'vue'
import { getUsage } from '@/features/admin-accounts/data/datasources/adminAccountQueries'
import { enqueueUsageRequest } from '@/core/utils/usageLoadQueue'
import type { Account, AccountUsageInfo } from '@/types'

type UsageSource = 'passive' | 'active'

export interface AccountUsageCacheEntry {
  data: AccountUsageInfo
  ts: number
}

interface AccountUsageLoaderOptions {
  account: () => Account
  unmounted: Ref<boolean>
  usageInfo: Ref<AccountUsageInfo | null>
  loading: Ref<boolean>
  activeQueryLoading: Ref<boolean>
  error: Ref<string | null>
  shouldFetch: () => boolean
  cache: Map<number, AccountUsageCacheEntry>
  cacheTTL: number
  errorMessage: () => string
}

// 账号行用量加载。账号身份（id/platform/type）切换或同账号发起新请求后，
// 过期响应不得覆盖当前用量、错误与加载状态。
export function useAccountUsageLoader(options: AccountUsageLoaderOptions) {
  let accountGeneration = 0
  let usageRequestGeneration = 0
  let usageLoadingRequestIdentity = 0
  let activeUsageRequestIdentity = 0

  const captureAccount = () => {
    const account = options.account()
    const generation = accountGeneration
    const isCurrentAccount = () => {
      const current = options.account()
      return (
        !options.unmounted.value &&
        generation === accountGeneration &&
        current.id === account.id &&
        current.platform === account.platform &&
        current.type === account.type
      )
    }
    return { account, isCurrentAccount }
  }

  const loadUsage = async (loadOptions?: { source?: UsageSource; bypassCache?: boolean }) => {
    if (!options.shouldFetch()) return

    const { account, isCurrentAccount } = captureAccount()
    const requestIdentity = ++usageRequestGeneration
    const loadingRequestIdentity = ++usageLoadingRequestIdentity
    const isCurrentRequest = () => requestIdentity === usageRequestGeneration && isCurrentAccount()

    if (!loadOptions?.bypassCache) {
      const cached = options.cache.get(account.id)
      if (cached && Date.now() - cached.ts < options.cacheTTL) {
        options.usageInfo.value = cached.data
        options.loading.value = false
        return
      }
    }

    options.loading.value = true
    options.error.value = null

    try {
      const fetchFn = () => loadOptions?.source
        ? getUsage(account.id, loadOptions.source)
        : getUsage(account.id)
      const result = await enqueueUsageRequest(account, fetchFn)
      if (isCurrentRequest()) {
        options.usageInfo.value = result
        options.cache.set(account.id, { data: result, ts: Date.now() })
      }
    } catch (e: any) {
      if (isCurrentRequest()) {
        options.error.value = options.errorMessage()
        console.error('Failed to load usage:', e)
      }
    } finally {
      if (isCurrentAccount() && loadingRequestIdentity === usageLoadingRequestIdentity) {
        options.loading.value = false
      }
    }
  }

  const loadActiveUsage = async () => {
    const { account, isCurrentAccount } = captureAccount()
    const requestIdentity = ++usageRequestGeneration
    const activeRequestIdentity = ++activeUsageRequestIdentity
    const isCurrentRequest = () => requestIdentity === usageRequestGeneration && isCurrentAccount()

    options.activeQueryLoading.value = true
    try {
      const result = await getUsage(account.id, 'active', true)
      if (isCurrentRequest()) {
        options.usageInfo.value = result
        options.error.value = null
      }
    } catch (e: any) {
      if (isCurrentRequest()) {
        console.error('Failed to load active usage:', e)
      }
    } finally {
      if (activeRequestIdentity === activeUsageRequestIdentity && isCurrentAccount()) {
        options.activeQueryLoading.value = false
      }
    }
  }

  // 账号身份切换时作废所有在途请求。
  const invalidateAccount = () => {
    accountGeneration += 1
    usageRequestGeneration += 1
    usageLoadingRequestIdentity += 1
    activeUsageRequestIdentity += 1
  }

  return { loadUsage, loadActiveUsage, invalidateAccount }
}
