import { ScopeSearch } from '@tandem/models'
import { getListOrgProjectsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/projects')({
  validateSearch: ScopeSearch,
  search: { middlewares: [stripSearchParams(ScopeSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ scope: search.scope || undefined, range: search.range, limit: 200 }),
  loader: ({ context, deps }) => {
    void context.queryClient.prefetchQuery(getListOrgProjectsQueryOptions(deps))
  },
  staticData: { title: 'shell.pages.org.projects' },
})
