import { getGetTokenReportingQueryOptions, getListAdminTokensQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/tokens')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListAdminTokensQueryOptions({ limit: 1, state: ['active'] }))
    void context.queryClient.prefetchQuery(getGetTokenReportingQueryOptions({ days: 30 }))
  },
  staticData: { title: 'shell.pages.admin.tokens', access: { permission: 'tandem.tokens.read' } },
})
