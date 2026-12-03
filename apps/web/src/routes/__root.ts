import type { QueryClient } from '@tanstack/vue-query'
import { createRootRouteWithContext } from '@tanstack/vue-router'

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()()
