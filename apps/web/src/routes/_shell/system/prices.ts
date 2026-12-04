import { getGetSystemOverviewQueryOptions, getListSystemPricesQueryOptions, getListUnpricedModelsQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/system/prices')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListSystemPricesQueryOptions({ limit: 200 }))
    void context.queryClient.prefetchQuery(getListUnpricedModelsQueryOptions({ limit: 200 }))
    void context.queryClient.prefetchQuery(getGetSystemOverviewQueryOptions({ days: 30 }))
  },
  staticData: { title: 'shell.pages.system.prices' },
})
