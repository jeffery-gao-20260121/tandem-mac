import { AuditSearch } from '@tandem/models'
import { getGetAuditSummaryQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/audit')({
  validateSearch: AuditSearch,
  search: { middlewares: [stripSearchParams(AuditSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getGetAuditSummaryQueryOptions({ days: 30 }))
  },
  staticData: { title: 'shell.pages.admin.audit', access: { permission: 'iam.audits.read' } },
})
