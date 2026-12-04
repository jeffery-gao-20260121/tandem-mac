import { covers, parse } from '@tandem/common'
import { SettingsSearch } from '@tandem/models'
import { getGetMeQueryOptions, getListSettingsQueryOptions } from '@tandem/queries/api'
import { createFileRoute, redirect, stripSearchParams } from '@tanstack/vue-router'
import { nodes } from '../../../utils'

export const Route = createFileRoute('/_shell/admin/settings')({
  validateSearch: SettingsSearch,
  search: { middlewares: [stripSearchParams(SettingsSearch.parse({}))] },
  beforeLoad: async ({ context, search }) => {
    const { permissions } = await context.queryClient.ensureQueryData(getGetMeQueryOptions())
    const readable = nodes(permissions, 'iam.settings.read')
    const project = parse(search.node).type === 'project'
    if (readable[0] && !readable.some((scope) => covers(scope, search.node) || (project && parse(scope).type === 'unit'))) {
      throw redirect({ to: '/admin/settings', search: { node: readable[0] }, replace: true })
    }
  },
  loaderDeps: ({ search }) => ({ node: search.node }),
  loader: ({ context, deps }) => {
    void context.queryClient.prefetchQuery(getListSettingsQueryOptions(deps))
  },
  staticData: { title: 'shell.pages.admin.settings', access: { permission: 'iam.settings.read' } },
})
