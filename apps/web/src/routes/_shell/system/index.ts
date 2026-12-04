import { PlatformSearch } from '@tandem/models'
import { getGetSystemOverviewQueryOptions, getListSystemOrganizationsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/system/')({
  validateSearch: PlatformSearch,
  search: { middlewares: [stripSearchParams(PlatformSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ days: search.days }),
  loader: ({ context, deps }) => {
    void context.queryClient.prefetchQuery(getGetSystemOverviewQueryOptions(deps))
    void context.queryClient.prefetchQuery(getListSystemOrganizationsQueryOptions({ ...deps, sort: '-turns', limit: 5 }))
  },
  staticData: { title: 'shell.pages.system.overview' },
})
