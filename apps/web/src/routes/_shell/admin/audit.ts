import { AuditSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/audit')({
  validateSearch: AuditSearch,
  search: { middlewares: [stripSearchParams(AuditSearch.parse({}))] },
  staticData: { title: 'shell.pages.admin.audit', access: { permission: 'iam.audits.read' } },
})
