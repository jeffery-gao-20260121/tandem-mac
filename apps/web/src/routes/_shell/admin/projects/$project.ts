import { ProjectSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/projects/$project')({
  validateSearch: ProjectSearch,
  search: { middlewares: [stripSearchParams(ProjectSearch.parse({}))] },
})
