import { GroupsSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/groups')({
  validateSearch: GroupsSearch,
  search: { middlewares: [stripSearchParams(GroupsSearch.parse({}))] },
  staticData: { title: 'shell.pages.admin.groups', access: { permission: 'iam.groups.read' } },
})
