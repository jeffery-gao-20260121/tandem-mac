import { BindingsSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/bindings')({
  validateSearch: BindingsSearch,
  search: { middlewares: [stripSearchParams(BindingsSearch.parse({}))] },
  staticData: { title: 'shell.pages.admin.bindings', access: { permission: 'iam.bindings.read' } },
})
