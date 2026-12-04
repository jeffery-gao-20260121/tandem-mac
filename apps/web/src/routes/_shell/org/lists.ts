import { ListsSearch } from '@tandem/models'
import { prefetchCollection } from '@tandem/composables'
import { getGetOrgOverviewQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'
import { cohort } from '../../../utils'

export const Route = createFileRoute('/_shell/org/lists')({
  validateSearch: ListsSearch,
  search: { middlewares: [stripSearchParams(ListsSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ scope: search.scope, kind: search.kind }),
  loader: ({ context, deps }) => {
    void prefetchCollection(context.queryClient, cohort(deps))
    void context.queryClient.prefetchQuery(getGetOrgOverviewQueryOptions({ scope: deps.scope || undefined, range: 'week' }))
  },
  staticData: { title: 'shell.pages.org.lists' },
})
