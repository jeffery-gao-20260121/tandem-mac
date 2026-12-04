import { RolesSearch } from '@tandem/models'
import { getListRolesQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/roles')({
  validateSearch: RolesSearch,
  search: { middlewares: [stripSearchParams(RolesSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListRolesQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.admin.roles', access: { permission: 'iam.roles.read' } },
})
