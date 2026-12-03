import { SystemAuditSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/system/audit')({
  validateSearch: SystemAuditSearch,
  search: { middlewares: [stripSearchParams(SystemAuditSearch.parse({}))] },
  staticData: { title: 'shell.pages.system.audit' },
})
