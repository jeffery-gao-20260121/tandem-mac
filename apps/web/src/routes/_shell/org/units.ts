import { ReportSearch } from '@tandem/models'
import { getListOrgUnitsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/units')({
  validateSearch: ReportSearch,
  search: { middlewares: [stripSearchParams(ReportSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ scope: search.scope || undefined, project: search.project || undefined, range: search.range, limit: 200 }),
  loader: ({ context, deps }) => {
    void context.queryClient.prefetchQuery(getListOrgUnitsQueryOptions(deps))
  },
  staticData: { title: 'shell.pages.org.units' },
})
