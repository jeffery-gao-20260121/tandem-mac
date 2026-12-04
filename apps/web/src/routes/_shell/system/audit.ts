import { SystemAuditSearch } from '@tandem/models'
import { getGetSystemAuditSummaryQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/system/audit')({
  validateSearch: SystemAuditSearch,
  search: { middlewares: [stripSearchParams(SystemAuditSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getGetSystemAuditSummaryQueryOptions({ days: 30 }))
  },
  staticData: { title: 'shell.pages.system.audit' },
})
