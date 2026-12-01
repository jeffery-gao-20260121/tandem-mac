import { RangeSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/people/$email')({
  validateSearch: RangeSearch,
  search: { middlewares: [stripSearchParams(RangeSearch.parse({}))] },
})
