import { messages, type Locale, type MessageKey } from '~/i18n/messages'

export function useLocale() {
  const cookie = useCookie<Locale>('bs_lang', {
    maxAge: 60 * 60 * 24 * 365,
    sameSite: 'lax',
    path: '/'
  })
  const locale = useState<Locale>('locale', () => (cookie.value === 'en' ? 'en' : 'zh'))

  watch(locale, (value) => {
    cookie.value = value
  })

  function setLocale(value: Locale) {
    locale.value = value === 'en' ? 'en' : 'zh'
  }

  function toggleLocale() {
    setLocale(locale.value === 'zh' ? 'en' : 'zh')
  }

  function t(key: MessageKey | string, params?: Record<string, string | number>): string {
    const dict = messages[locale.value] || messages.zh
    let text = (dict as Record<string, string>)[key] ?? (messages.zh as Record<string, string>)[key] ?? key
    if (params) {
      for (const [name, value] of Object.entries(params)) {
        text = text.replaceAll(`{${name}}`, String(value))
      }
    }
    return text
  }

  return { locale, setLocale, toggleLocale, t }
}
