import { getListAdminSilencesQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/silence')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListAdminSilencesQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.admin.silence', access: { permission: 'tandem.silences.read' } },
})
