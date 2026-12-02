import type { Messages } from '@tandem/i18n'
import { datetimeFormats, messages, numberFormats } from '@tandem/i18n'
import { RouterProvider } from '@tanstack/vue-router'
import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import { router } from './router'
import './styles.css'

declare module 'vue-i18n' {
  export interface DefineLocaleMessage extends Messages {}
}

const i18n = createI18n({ legacy: false, locale: 'zh-CN', fallbackLocale: 'zh-CN', messages, numberFormats, datetimeFormats })

createApp(RouterProvider, { router })
  .use(i18n)
  .mount('#app')
