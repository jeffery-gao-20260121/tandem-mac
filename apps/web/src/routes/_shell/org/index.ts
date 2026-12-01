import { OverviewSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/')({
  validateSearch: OverviewSearch,
  search: { middlewares: [stripSearchParams(OverviewSearch.parse({}))] },
  staticData: { title: 'shell.pages.overview' },
})
