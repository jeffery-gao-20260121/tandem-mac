import { OrganizationsSearch } from '@tandem/models'
import { prefetchCollection } from '@tandem/composables'
import { getGetSystemOverviewQueryOptions, getListSystemOrganizationsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'
import { directory } from '../../../utils'

export const Route = createFileRoute('/_shell/system/organizations')({
  validateSearch: OrganizationsSearch,
  search: { middlewares: [stripSearchParams(OrganizationsSearch.parse({}))] },
  loaderDeps: ({ search }) => ({ days: search.days, status: search.status }),
  loader: ({ context, deps }) => {
    void prefetchCollection(context.queryClient, directory(deps))
    void context.queryClient.prefetchQuery(getGetSystemOverviewQueryOptions({ days: deps.days }))
    void context.queryClient.prefetchQuery(getListSystemOrganizationsQueryOptions({ days: deps.days, sort: '-cost', limit: 4 }))
  },
  staticData: { title: 'shell.pages.system.organizations' },
})
