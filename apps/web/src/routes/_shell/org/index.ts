import { ReportSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/')({
  validateSearch: ReportSearch,
  search: { middlewares: [stripSearchParams(ReportSearch.parse({}))] },
  staticData: { title: 'shell.pages.org.overview' },
})
