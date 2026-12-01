import { PeopleSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/people/')({
  validateSearch: PeopleSearch,
  search: { middlewares: [stripSearchParams(PeopleSearch.parse({}))] },
})
