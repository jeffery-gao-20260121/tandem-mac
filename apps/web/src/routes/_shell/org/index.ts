import { ReportSearch } from '@tandem/models'
import { getGetOrgOverviewQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/')({
  validateSearch: ReportSearch,
  search: { middlewares: [stripSearchParams(ReportSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ scope: search.scope || undefined, project: search.project || undefined, range: search.range }),
  loader: ({ context, deps }) => {
    void context.queryClient.prefetchQuery(getGetOrgOverviewQueryOptions(deps))
  },
  staticData: { title: 'shell.pages.org.overview' },
})
