import { GroupsSearch } from '@tandem/models'
import { getListGroupsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/groups')({
  validateSearch: GroupsSearch,
  search: { middlewares: [stripSearchParams(GroupsSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListGroupsQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.admin.groups', access: { permission: 'iam.groups.read' } },
})
