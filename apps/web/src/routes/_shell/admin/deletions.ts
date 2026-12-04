import { getListAdminDeletionsQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/deletions')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListAdminDeletionsQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.admin.deletions', access: { permission: 'tandem.deletions.read' } },
})
