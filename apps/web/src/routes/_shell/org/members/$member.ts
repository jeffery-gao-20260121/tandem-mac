import { ScopeSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/members/$member')({
  validateSearch: ScopeSearch,
  search: { middlewares: [stripSearchParams(ScopeSearch.parse({}))] },
})
