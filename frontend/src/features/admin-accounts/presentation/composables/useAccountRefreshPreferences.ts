import { ref } from 'vue'

export function useAccountRefreshPreferences() {
  const AUTO_REFRESH_STORAGE_KEY = 'account-auto-refresh'
  const autoRefreshIntervals = [5, 10, 15, 30] as const
  const autoRefreshEnabled = ref(false)
  const autoRefreshIntervalSeconds = ref<(typeof autoRefreshIntervals)[number]>(30)

  const loadSavedAutoRefresh = () => {
    try {
      const saved = localStorage.getItem(AUTO_REFRESH_STORAGE_KEY)
      if (!saved) return
      const parsed = JSON.parse(saved) as { enabled?: boolean; interval_seconds?: number }
      autoRefreshEnabled.value = parsed.enabled === true
      const interval = Number(parsed.interval_seconds)
      const allowed = autoRefreshIntervals.find(seconds => seconds === interval)
      if (allowed) {
        autoRefreshIntervalSeconds.value = allowed
      }
    } catch (e) {
      console.error('Failed to load saved auto refresh settings:', e)
    }
  }

  const saveAutoRefreshToStorage = () => {
    try {
      localStorage.setItem(
        AUTO_REFRESH_STORAGE_KEY,
        JSON.stringify({
          enabled: autoRefreshEnabled.value,
          interval_seconds: autoRefreshIntervalSeconds.value
        })
      )
    } catch (e) {
      console.error('Failed to save auto refresh settings:', e)
    }
  }

  return { autoRefreshIntervals, autoRefreshEnabled, autoRefreshIntervalSeconds, loadSavedAutoRefresh, saveAutoRefreshToStorage }
}
