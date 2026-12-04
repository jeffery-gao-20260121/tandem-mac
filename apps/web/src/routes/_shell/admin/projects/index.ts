import { ProjectsSearch } from '@tandem/models'
import { getListProjectsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/projects/')({
  validateSearch: ProjectsSearch,
  search: { middlewares: [stripSearchParams(ProjectsSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListProjectsQueryOptions({ limit: 200 }))
  },
})
