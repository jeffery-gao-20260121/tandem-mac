import { RosterSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/members/')({
  validateSearch: RosterSearch,
  search: { middlewares: [stripSearchParams(RosterSearch.parse({}))] },
})
