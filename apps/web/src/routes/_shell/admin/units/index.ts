import { UnitsSearch } from '@tandem/models'
import { getListUnitsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/units/')({
  validateSearch: UnitsSearch,
  search: { middlewares: [stripSearchParams(UnitsSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListUnitsQueryOptions())
  },
})
