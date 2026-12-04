import { ReportSearch } from '@tandem/models'
import { prefetchCollection } from '@tandem/composables'
import { getGetOrgOverviewQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'
import { roster } from '../../../../utils'

export const Route = createFileRoute('/_shell/org/members/')({
  validateSearch: ReportSearch,
  search: { middlewares: [stripSearchParams(ReportSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ scope: search.scope, project: search.project, range: search.range }),
  loader: ({ context, deps }) => {
    const options = roster(deps)
    void prefetchCollection(context.queryClient, options)
    void context.queryClient.prefetchQuery(getGetOrgOverviewQueryOptions(options.params))
  },
})
