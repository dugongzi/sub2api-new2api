import en from '@/core/i18n/locales/en/authRegistration'
import zh from '@/core/i18n/locales/zh/authRegistration'
import { useI18n } from 'vue-i18n'
import { buildAuthErrorMessage } from '@/core/utils/authError'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/core/utils/apiError'

export function useRegistrationError() {
  const { t } = useI18n({ useScope: 'global' })
  const { t: registrationText } = useI18n({
    useScope: 'local',
    messages: { en, zh },
  })

  return (error: unknown, fallback: string): string => {
    if (extractApiErrorCode(error) === 'EMAIL_DOMAIN_REGISTRATION_LIMIT') return registrationText('domainLimit')
    return extractI18nErrorMessage(error, t, 'auth.errors', buildAuthErrorMessage(error, { fallback }))
  }
}
