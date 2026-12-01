import type { Messages } from '@tandem/i18n'
import { datetimeFormats, messages, numberFormats } from '@tandem/i18n'
import { createRouter, RouterProvider } from '@tanstack/vue-router'
import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import { routeTree } from './routeTree.gen'
import './styles.css'

const router = createRouter({
  routeTree,
  defaultPreload: 'intent',
  scrollRestoration: true,
})

declare module '@tanstack/vue-router' {
  interface Register {
    router: typeof router
  }

  interface StaticDataRouteOption {
    area?: 'me' | 'org' | 'admin'
    title?: string
  }
}

declare module 'vue-i18n' {
  export interface DefineLocaleMessage extends Messages {}
}

createApp(RouterProvider, { router })
  .use(createI18n({ legacy: false, locale: 'zh-CN', fallbackLocale: 'zh-CN', messages, numberFormats, datetimeFormats }))
  .mount('#app')
