import { getListBindingsQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/bindings')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListBindingsQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.admin.bindings', access: { permission: 'iam.bindings.read' } },
})
