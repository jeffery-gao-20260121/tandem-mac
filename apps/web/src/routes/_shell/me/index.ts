import { RangeSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/me/')({
  validateSearch: RangeSearch,
  search: { middlewares: [stripSearchParams(RangeSearch.parse({}))] },
  staticData: { title: 'shell.pages.me.report' },
})
