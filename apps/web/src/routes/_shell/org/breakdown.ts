import { ScopeSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/breakdown')({
  validateSearch: ScopeSearch,
  search: { middlewares: [stripSearchParams(ScopeSearch.parse({}))] },
  staticData: { title: 'shell.pages.breakdown' },
})
