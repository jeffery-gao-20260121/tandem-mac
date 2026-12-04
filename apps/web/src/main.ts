import type { Messages } from '@tandem/i18n'
import { usePreference } from '@tandem/composables'
import { datetimeFormats, load, numberFormats } from '@tandem/i18n'
import { code, createQueryClient, status } from '@tandem/queries'
import { VueQueryPlugin } from '@tanstack/vue-query'
import { RouterProvider } from '@tanstack/vue-router'
import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { router } from './router'
import './styles.css'

declare module 'vue-i18n' {
  export interface DefineLocaleMessage extends Messages {}
}

const language = usePreference().value
const i18n = createI18n({ legacy: false, locale: language, fallbackLocale: language, messages: { [language]: await load(language) }, numberFormats, datetimeFormats })

const queryClient = createQueryClient((error) => {
  if (status(error) === 401) return router.navigate({ to: '/login', search: { next: router.state.location.href }, reloadDocument: true })
  toast.error(i18n.global.t(`error.${code(error)}`))
})

router.update({ context: { queryClient } })

createApp(RouterProvider, { router })
  .use(i18n)
  .use(VueQueryPlugin, { queryClient })
  .mount('#app')
