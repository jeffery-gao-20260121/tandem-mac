import { RangeSearch } from '@tandem/models'
import { getGetMyReportQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/me/')({
  validateSearch: RangeSearch,
  search: { middlewares: [stripSearchParams(RangeSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ range: search.range }),
  loader: ({ context, deps }) => {
    void context.queryClient.prefetchQuery(getGetMyReportQueryOptions(deps))
  },
  staticData: { title: 'shell.pages.me.report' },
})
