import type { createAccountUsageCache } from './useAccountUsageCache'
import type { Ref } from 'vue'
import { getUsage } from '@/features/admin-accounts/data/datasources/adminAccountQueries'
import { enqueueUsageRequest } from '@/core/utils/usageLoadQueue'
import type { Account, AccountUsageInfo } from '@/types'

type UsageSource = 'passive' | 'active'

interface AccountUsageLoaderOptions {
  account: () => Account
  unmounted: Ref<boolean>
  usageInfo: Ref<AccountUsageInfo | null>
  loading: Ref<boolean>
  activeQueryLoading: Ref<boolean>
  error: Ref<string | null>
  shouldFetch: () => boolean
  cache: ReturnType<typeof createAccountUsageCache>
  cacheKey: (source?: UsageSource) => string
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
    const session = options.cache.session.value
    const isCurrentAccount = () => {
      const current = options.account()
      return (
        !options.unmounted.value &&
        generation === accountGeneration &&
        session === options.cache.session.value &&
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
    const key = options.cacheKey(loadOptions?.source)
    const isCurrentRequest = () =>
      requestIdentity === usageRequestGeneration && isCurrentAccount() && key === options.cacheKey(loadOptions?.source)

    if (!loadOptions?.bypassCache) {
      const cached = options.cache.get(key)
      if (cached) {
        options.error.value = null
        options.usageInfo.value = cached
        options.loading.value = false
        return
      }
    }

    options.loading.value = true
    options.error.value = null

    try {
      const id = account.id
      const fetchFn = () => loadOptions?.source
        ? getUsage(id, loadOptions.source)
        : getUsage(id)
      const result = await options.cache.load(key, () => enqueueUsageRequest(account, fetchFn))
      if (isCurrentRequest()) {
        options.usageInfo.value = result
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
    const key = options.cacheKey('active')
    const isCurrentRequest = () =>
      requestIdentity === usageRequestGeneration && isCurrentAccount() && key === options.cacheKey('active')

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
