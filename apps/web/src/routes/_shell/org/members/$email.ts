import { ScopeSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/members/$email')({
  validateSearch: ScopeSearch,
  search: { middlewares: [stripSearchParams(ScopeSearch.parse({}))] },
})
