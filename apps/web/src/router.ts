import type { Requirement } from '@tandem/common'
import { createRouter } from '@tanstack/vue-router'
import { routeTree } from './routeTree.gen'

export const router = createRouter({
  routeTree,
  context: { queryClient: undefined! },
  defaultPreload: 'intent',
  defaultPreloadStaleTime: 0,
  scrollRestoration: true,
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
