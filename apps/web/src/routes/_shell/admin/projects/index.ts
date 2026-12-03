import { ProjectsSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/projects/')({
  validateSearch: ProjectsSearch,
  search: { middlewares: [stripSearchParams(ProjectsSearch.parse({}))] },
})
