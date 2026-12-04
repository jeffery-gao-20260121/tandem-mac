import type { Language } from '@tandem/i18n'
import { languages, load } from '@tandem/i18n'
import { createGlobalState, useStorage } from '@vueuse/core'
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'

const fallback = (): Language => (navigator.language.startsWith('zh') ? 'zh-CN' : 'en-US')
const known = (value: string): value is Language => languages.some((item) => item.value === value)

export const usePreference = createGlobalState(() =>
  useStorage<Language>('tandem.language', fallback(), localStorage, { writeDefaults: false, serializer: { read: (raw) => (known(raw) ? raw : fallback()), write: (value) => value } }),
)

export function useLanguage() {
  const { locale, availableLocales, setLocaleMessage } = useI18n({ useScope: 'global' })
  const language = usePreference()
  watch(
    language,
    async (value) => {
      if (!availableLocales.includes(value)) setLocaleMessage(value, await load(value))
      locale.value = value
      document.documentElement.lang = value
    },
    { immediate: true },
  )
  return { language, languages }
}
