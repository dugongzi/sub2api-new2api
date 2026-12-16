export function statusBarClass(status: string): string {
  switch (status) {
    case 'operational': return 'bg-emerald-400 dark:bg-emerald-500'
    case 'degraded': return 'bg-amber-400 dark:bg-amber-500'
    case 'failed':
    case 'error': return 'bg-rose-500 dark:bg-rose-500'
    default: return 'bg-gray-200 dark:bg-dark-700'
  }
}

export function statusTextClass(status?: string): string {
  switch (status) {
    case 'operational': return 'text-emerald-700 dark:text-emerald-300'
    case 'degraded': return 'text-amber-700 dark:text-amber-300'
    case 'failed':
    case 'error': return 'text-rose-700 dark:text-rose-300'
    default: return 'text-gray-400 dark:text-gray-500'
  }
}
