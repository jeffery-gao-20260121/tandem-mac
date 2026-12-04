import type { Requirement } from '@tandem/common'
import { createRouter, defaultParseSearch, defaultStringifySearch } from '@tanstack/vue-router'
import { routeTree } from './routeTree.gen'

const verbatim = ['client_id', 'redirect_uri', 'code_challenge', 'code_challenge_method', 'state', 'user_code']

export const router = createRouter({
  routeTree,
  context: { queryClient: undefined! },
  defaultPreload: 'intent',
  defaultPreloadStaleTime: 0,
  scrollRestoration: true,
  parseSearch: (search) => {
    const values: Record<string, unknown> = defaultParseSearch(search)
    const raw = new URLSearchParams(search)
    for (const name of verbatim) if (raw.has(name)) values[name] = raw.get(name)
    return values
  },
  stringifySearch: (search) => {
    const typed = defaultStringifySearch(Object.fromEntries(Object.entries(search).filter(([name]) => !verbatim.includes(name))))
    const raw = new URLSearchParams(Object.entries(search).flatMap(([name, value]) => (verbatim.includes(name) && value !== undefined ? [[name, String(value)]] : []))).toString()
    const joined = [typed.slice(1), raw].filter(Boolean).join('&')
    return joined ? `?${joined}` : ''
  },
})

declare module '@tanstack/vue-router' {
  interface Register {
    router: typeof router
  }

  interface StaticDataRouteOption {
    area?: 'me' | 'org' | 'admin' | 'system'
    title?: string
    access?: Requirement
  }
}
