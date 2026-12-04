import { getListSystemPricesQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/system/prices')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListSystemPricesQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.system.prices' },
})
