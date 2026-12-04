import { MembersSearch } from '@tandem/models'
import { getListMembersQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/members')({
  validateSearch: MembersSearch,
  search: { middlewares: [stripSearchParams(MembersSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListMembersQueryOptions({ limit: 1, status: ['active'] }))
  },
  staticData: { title: 'shell.pages.admin.members', access: { permission: 'iam.members.read' } },
})
