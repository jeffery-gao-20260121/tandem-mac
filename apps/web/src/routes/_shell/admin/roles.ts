import { RolesSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/roles')({
  validateSearch: RolesSearch,
  search: { middlewares: [stripSearchParams(RolesSearch.parse({}))] },
  staticData: { title: 'shell.pages.admin.roles', access: { permission: 'iam.roles.read' } },
})
