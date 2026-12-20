import { onBeforeUnmount } from 'vue'
import type { Account, AccountListItem } from '@/types'
import { getById } from '../../data/datasources/adminAccountQueries'

// Lite rows never enter a dialog. Only the latest selection can open one.
export function useAccountDetail(onError: (error: unknown) => void) {
  let detailGeneration = 0
  const pendingDetails = new Map<number, Promise<Account>>()
  async function openAccountDetail(row: Pick<AccountListItem, 'id'>, open: (detail: Account) => void) {
    const generation = ++detailGeneration
    let request = pendingDetails.get(row.id)
    if (!request) {
      request = getById(row.id)
      pendingDetails.set(row.id, request)
    }
    try {
      const detail = await request
      if (generation === detailGeneration) open(detail)
    } catch (error) {
      if (generation === detailGeneration) onError(error)
    } finally {
      if (pendingDetails.get(row.id) === request) pendingDetails.delete(row.id)
    }
  }
  onBeforeUnmount(() => { detailGeneration++ })
  return openAccountDetail
}
