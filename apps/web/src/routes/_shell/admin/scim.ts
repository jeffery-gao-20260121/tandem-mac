import { getGetScimQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/scim')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getGetScimQueryOptions())
  },
  staticData: { title: 'shell.pages.admin.scim', access: { permission: 'iam.keys.write', anchors: ['organization'] } },
})
